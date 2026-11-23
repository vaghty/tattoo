package admin

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
)

type ProfileCorrection struct {
	Field   string  `json:"field"`
	Value   *string `json:"value"`
	Version int64   `json:"version"`
	Reason  string  `json:"reason"`
}

func (s *Service) CorrectProfile(ctx context.Context, p Principal, id, key, requestID string, in ProfileCorrection) (postgres.Result, error) {
	if !Allowed(p.Role, "businesses.profile.write") {
		return postgres.Result{}, ErrDenied
	}
	if in.Value == nil || !validText(in.Reason, 8, 500) || in.Version < 1 || requestID == "" {
		return postgres.Result{}, ErrInvalid
	}
	if err := shop.ValidateProfileField(in.Field, *in.Value, false); err != nil {
		return postgres.Result{}, err
	}
	body, _ := json.Marshal(struct {
		ID string
		ProfileCorrection
	}{id, in})
	cmd := postgres.Command{Realm: "admin", ActorID: p.ID, Key: key, Operation: "businesses.profile.write", Body: body}
	cmd.Authorize = func(tx pgx.Tx) error { return s.management(ctx, tx, p, "businesses.profile.write") }
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		var version int64
		var published bool
		var oldValue string
		err := tx.QueryRow(ctx, `SELECT version,published,COALESCE(document->>($2::text),'') FROM businesses WHERE id=$1 FOR UPDATE`, id, in.Field).Scan(&version, &published, &oldValue)
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if err != nil {
			return postgres.Result{}, err
		}
		if version != in.Version {
			return postgres.Result{}, ErrConflict
		}
		if oldValue == *in.Value {
			return postgres.Result{}, ErrInvalid
		}
		if err = shop.ValidateProfileField(in.Field, *in.Value, published); err != nil {
			return postgres.Result{}, err
		}
		if _, err = tx.Exec(ctx, `UPDATE businesses SET document=jsonb_set(document,ARRAY[$2::text],to_jsonb($3::text)),version=version+1 WHERE id=$1`, id, in.Field, *in.Value); err != nil {
			return postgres.Result{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id,change_summary)
VALUES ('admin',$1,'businesses.profile.write',$2,$3,$4,jsonb_build_object('field',$5::text,'before_present',$6::boolean,'after_present',$7::boolean,'before_version',$8::bigint,'after_version',$9::bigint))`, p.ID, id, in.Reason, requestID, in.Field, oldValue != "", *in.Value != "", version, version+1)
		if err != nil {
			return postgres.Result{}, err
		}
		return result(map[string]any{"id": id, "version": version + 1, "request_id": requestID})
	})
}
