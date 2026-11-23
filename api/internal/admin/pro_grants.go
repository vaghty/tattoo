package admin

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type ProGrantInput struct {
	EndsAt time.Time `json:"ends_at"`
	Reason string    `json:"reason"`
}

func (s *Service) GrantPro(ctx context.Context, p Principal, key, businessID, requestID string, in ProGrantInput) (postgres.Result, error) {
	if p.Role != "super_admin" {
		return postgres.Result{}, ErrDenied
	}
	if in.EndsAt.IsZero() || !validText(in.Reason, 8, 500) {
		return postgres.Result{}, ErrInvalid
	}
	in.EndsAt = in.EndsAt.UTC()
	body, err := json.Marshal(struct {
		Business string
		ProGrantInput
	}{businessID, in})
	if err != nil {
		return postgres.Result{}, ErrInvalid
	}
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Key: key, Operation: "business.pro.grant", Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if err := s.management(ctx, tx, p, "businesses.manage"); err != nil {
			return postgres.Result{}, err
		}
		var now time.Time
		err := tx.QueryRow(ctx, `SELECT statement_timestamp() FROM businesses WHERE id=$1 FOR UPDATE`, businessID).Scan(&now)
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if err != nil {
			return postgres.Result{}, err
		}
		if !in.EndsAt.After(now) {
			return postgres.Result{}, ErrInvalid
		}
		id := identity.NewID("grant")
		_, err = tx.Exec(ctx, `INSERT INTO subscription_grants
 (id,business_id,source_kind,source_reference,reason,recorded_by,policy_version,state,starts_at,ends_at,anchor_at)
 VALUES($1,$2,'manual',$1,$3,$4,'admin-pro-grant-v1','active',$5,$6,$5)`, id, businessID, in.Reason, p.ID, now, in.EndsAt)
		if err != nil {
			return postgres.Result{}, err
		}
		if err = audit(ctx, tx, p, "business.pro.grant", businessID, in.Reason, requestID); err != nil {
			return postgres.Result{}, err
		}
		return result(map[string]any{"id": id, "business_id": businessID, "ends_at": in.EndsAt})
	})
}
