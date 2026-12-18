package shop

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/businesspolicy"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

var ErrEnrollmentClosed = errors.New("shop.enrollment_closed")

type Enrollment struct {
	ConfirmExisting bool                        `json:"confirm_existing,omitempty"`
	Name            string                      `json:"name"`
	Type            businesspolicy.BusinessType `json:"business_type"`
}
type EnrollmentResult struct {
	ID   string `json:"business_id"`
	Next string `json:"next_action"`
}

// Enroll creates only an unpublished draft. No trial, operational projection,
// activation or gateway request belongs to this transaction.
func (s Store) Enroll(ctx context.Context, actor int64, key string, in Enrollment) (postgres.Result, error) {
	in.Name = strings.TrimSpace(in.Name)
	if actor <= 0 || !in.Type.Valid() || (!in.ConfirmExisting && ValidateProfileField("name", in.Name, true) != nil) || (in.ConfirmExisting && in.Name != "") {
		return postgres.Result{}, ErrInvalid
	}
	body, err := json.Marshal(in)
	if err != nil {
		return postgres.Result{}, err
	}
	owner := strconv.FormatInt(actor, 10)
	cmd := postgres.Command{Realm: "provider", ActorID: owner, Operation: "business.enroll", Key: key, Body: body}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		var zero postgres.Result
		if _, e := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "shop:"+owner); e != nil {
			return zero, e
		}
		var account string
		if e := tx.QueryRow(ctx, "SELECT account_kind FROM providers WHERE id=$1 FOR UPDATE", actor).Scan(&account); e != nil {
			return zero, e
		}
		if account != "business" {
			return zero, ErrMissing
		}
		var id, name, kind string
		e := tx.QueryRow(ctx, `SELECT id,COALESCE(document->>'name',''),COALESCE(business_type,'') FROM businesses WHERE owner_id=$1 FOR UPDATE`, actor).Scan(&id, &name, &kind)
		switch {
		case errors.Is(e, pgx.ErrNoRows):
			if in.ConfirmExisting {
				return zero, ErrMissing
			}
			if _, e = tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, owner); e != nil {
				return zero, e
			}
			open, e := subscription.ProSalesOpenTx(ctx, tx)
			if e != nil {
				return zero, e
			}
			if !open {
				return zero, ErrEnrollmentClosed
			}
			d := empty().Document
			d.Name = in.Name
			id = identity.NewID("biz")
			if _, e = tx.Exec(ctx, "INSERT INTO businesses(id,owner_id,document,business_type) VALUES($1,$2,$3,$4)", id, actor, d, in.Type); e != nil {
				return zero, e
			}
			if _, e = tx.Exec(ctx, "INSERT INTO locations(id,business_id) VALUES($1,$2)", identity.NewID("loc"), id); e != nil {
				return zero, e
			}
			if _, e = tx.Exec(ctx, "INSERT INTO practitioners(id,business_id,provider_id) VALUES($1,$2,$3)", identity.NewID("staff"), id, actor); e != nil {
				return zero, e
			}
		case e != nil:
			return zero, e
		case in.ConfirmExisting:
			if kind != "" && kind != string(in.Type) {
				return zero, ErrStale
			}
			if kind == "" {
				if _, e = tx.Exec(ctx, "UPDATE businesses SET business_type=$2,version=version+1 WHERE id=$1 AND business_type IS NULL", id, in.Type); e != nil {
					return zero, e
				}
			}
			out, e := json.Marshal(EnrollmentResult{id, "refresh"})
			return postgres.Result{Status: 200, Body: out}, e
		case kind != string(in.Type) || name != in.Name:
			return zero, ErrStale
		}
		out, e := json.Marshal(EnrollmentResult{id, "payment_required"})
		return postgres.Result{Status: 200, Body: out}, e
	})
}
