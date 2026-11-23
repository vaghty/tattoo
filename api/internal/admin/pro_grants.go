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
	cmd := postgres.Command{Realm: "admin", ActorID: p.ID, Key: key, Operation: "business.pro.grant", Body: body,
		Authorize: func(tx pgx.Tx) error { return s.management(ctx, tx, p, "businesses.manage") }}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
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

// GrantHistory projects grant facts under the restricted admin DB role.
// Grant IDs provide a stable cursor independent of the effective period.
func (s *Service) GrantHistory(ctx context.Context, p Principal, businessID, cursor, requestID string) (out List, err error) {
	if len(cursor) > 80 {
		return out, ErrInvalid
	}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := s.management(ctx, tx, p, "subscription.read"); err != nil {
			return err
		}
		var present bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1), statement_timestamp()`, businessID).Scan(&present, &out.AsOf); err != nil {
			return err
		}
		if !present {
			return ErrMissing
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE business_id=$1`, businessID).Scan(&out.Total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,jsonb_build_object('id',id,'source_kind',source_kind,'state',state,'starts_at',starts_at,'ends_at',ends_at,'version',version,'created_at',created_at,'effective',state='active' AND starts_at<=$3 AND ends_at>$3) FROM subscription_grants WHERE business_id=$1 AND ($2='' OR id<$2) ORDER BY id DESC LIMIT 21`, businessID, cursor, out.AsOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Items = []json.RawMessage{}
		var last string
		for rows.Next() {
			var id string
			var item json.RawMessage
			if err := rows.Scan(&id, &item); err != nil {
				return err
			}
			if len(out.Items) == 20 {
				out.Next = last
				break
			}
			out.Items = append(out.Items, item)
			last = id
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		return audit(ctx, tx, p, "subscription.read", businessID, p.Purpose, requestID)
	})
	return
}
