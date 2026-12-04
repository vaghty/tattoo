package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/reviews"
)

const ReviewPermission = "reviews.manage"

type BlockRule struct {
	ID      string `json:"id"`
	Phrase  string `json:"phrase"`
	Enabled bool   `json:"enabled"`
	Version int64  `json:"version"`
}
type ReviewBlocklist struct {
	Items []BlockRule `json:"items"`
}
type BlockRuleChange struct {
	ID      string `json:"id,omitempty"`
	Phrase  string `json:"phrase,omitempty"`
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}
type ReviewModeration struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Version int64  `json:"version"`
}

func (s *Service) reviewScope(ctx context.Context, tx pgx.Tx, p Principal, fresh bool) error {
	var e error
	if fresh {
		e = s.management(ctx, tx, p, ReviewPermission)
	} else {
		e = s.authorize(ctx, tx, p, ReviewPermission)
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `SELECT set_config('vaghty.review_staff','on',true)`)
	return e
}
func (s *Service) ReviewBlocklist(ctx context.Context, p Principal) (out ReviewBlocklist, err error) {
	out.Items = []BlockRule{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.reviewScope(ctx, tx, p, false); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT id,phrase,enabled,version FROM review_blocklist ORDER BY enabled DESC,phrase,id`)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var r BlockRule
			if e = rows.Scan(&r.ID, &r.Phrase, &r.Enabled, &r.Version); e != nil {
				return e
			}
			out.Items = append(out.Items, r)
		}
		return rows.Err()
	})
	return
}

func (s *Service) ReviewBlockRule(ctx context.Context, p Principal, key, requestID string, version int64, in BlockRuleChange) (postgres.Result, error) {
	reason, ok := reviews.Reason(in.Reason)
	if !ok || version < 1 || len(in.ID) > 48 {
		return postgres.Result{}, ErrInvalid
	}
	phrase := strings.TrimSpace(in.Phrase)
	match, valid := reviews.RuleKey(phrase)
	if in.ID == "" && (!valid || version != 1) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		Version int64
		Change  BlockRuleChange
	}{version, in})
	cmd := postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "reviews.blocklist", Key: key, Body: body, Authorize: func(tx pgx.Tx) error { return s.reviewScope(ctx, tx, p, true) }}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('reviews:blocklist',0))`); e != nil {
			return postgres.Result{}, e
		}
		var e error
		if in.ID == "" {
			var n int
			if e = tx.QueryRow(ctx, `SELECT count(*) FROM review_blocklist`).Scan(&n); e != nil {
				return postgres.Result{}, e
			}
			if n >= reviews.MaxBlockRules {
				return postgres.Result{}, ErrInvalid
			}
			in.ID = identity.NewID("rule")
			tag, e := tx.Exec(ctx, `INSERT INTO review_blocklist(id,phrase,match_key,enabled) VALUES($1,$2,$3,$4) ON CONFLICT(match_key) DO NOTHING`, in.ID, phrase, match, in.Enabled)
			if e != nil {
				return postgres.Result{}, e
			}
			if tag.RowsAffected() != 1 {
				return postgres.Result{}, ErrConflict
			}
		} else {
			var current int64
			var currentPhrase string
			e = tx.QueryRow(ctx, `SELECT phrase,version FROM review_blocklist WHERE id=$1 FOR UPDATE`, in.ID).Scan(&currentPhrase, &current)
			if errors.Is(e, pgx.ErrNoRows) {
				return postgres.Result{}, ErrMissing
			}
			if e != nil {
				return postgres.Result{}, e
			}
			if current != version {
				return postgres.Result{}, ErrConflict
			}
			if phrase != "" && phrase != currentPhrase {
				return postgres.Result{}, ErrInvalid
			}
			if _, e = tx.Exec(ctx, `UPDATE review_blocklist SET enabled=$2,version=version+1 WHERE id=$1`, in.ID, in.Enabled); e != nil {
				return postgres.Result{}, e
			}
		}
		action := "reviews.blocklist.disable"
		if in.Enabled {
			action = "reviews.blocklist.enable"
		}
		if e = audit(ctx, tx, p, action, in.ID, reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return reviews.Result(version + 1)
	})
}

func validReviewID(id string) bool { return len(id) <= 48 && strings.HasPrefix(id, "rev_") }
func (s *Service) ReviewForModeration(ctx context.Context, p Principal, id string) (out ReviewModeration, err error) {
	if !validReviewID(id) {
		return out, ErrInvalid
	}
	out.ID = id
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.reviewScope(ctx, tx, p, false); e != nil {
			return e
		}
		e := tx.QueryRow(ctx, `SELECT state,version FROM business_reviews WHERE id=$1`, id).Scan(&out.State, &out.Version)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrMissing
		}
		return e
	})
	return
}
func (s *Service) HideReview(ctx context.Context, p Principal, id, key, requestID string, version int64, raw string) (postgres.Result, error) {
	reason, ok := reviews.Reason(raw)
	if !validReviewID(id) || !ok || version < 1 {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		ID, Reason string
		Version    int64
	}{id, reason, version})
	cmd := postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "reviews.hide", Key: key, Body: body, Authorize: func(tx pgx.Tx) error { return s.reviewScope(ctx, tx, p, true) }}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		tag, e := tx.Exec(ctx, `UPDATE business_reviews SET state='admin_hidden',version=version+1,updated_at=clock_timestamp()
   WHERE id=$1 AND version=$2 AND state='active'`, id, version)
		if e != nil {
			return postgres.Result{}, e
		}
		if tag.RowsAffected() != 1 {
			return postgres.Result{}, ErrConflict
		}
		if e = audit(ctx, tx, p, "reviews.hide", id, reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return reviews.Result(version + 1)
	})
}
