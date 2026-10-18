package shop

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

const PlanInterestNotice = "plans-2026-10-18-v1"

type PlanInterest struct {
	Plan       string     `json:"plan"`
	Interested bool       `json:"interested"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type PlanInterestList struct {
	Items []PlanInterest `json:"items"`
}

func (s Store) PlanInterests(ctx context.Context, actor int64) (PlanInterestList, error) {
	out := PlanInterestList{Items: []PlanInterest{{Plan: "pro"}, {Plan: "enterprise"}}}
	rows, err := s.DB.Query(ctx, `SELECT plan,interested,updated_at FROM provider_plan_interest WHERE provider_id=$1`, actor)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var item PlanInterest
		if err = rows.Scan(&item.Plan, &item.Interested, &item.UpdatedAt); err != nil {
			return out, err
		}
		for i := range out.Items {
			if out.Items[i].Plan == item.Plan {
				out.Items[i] = item
			}
		}
	}
	return out, rows.Err()
}

func (s Store) SetPlanInterest(ctx context.Context, actor int64, key, plan string, interested bool) (postgres.Result, error) {
	if actor < 1 || (plan != "pro" && plan != "enterprise") {
		return postgres.Result{}, ErrInvalid
	}
	input, err := json.Marshal(struct {
		Plan       string `json:"plan"`
		Interested bool   `json:"interested"`
	}{plan, interested})
	if err != nil {
		return postgres.Result{}, err
	}
	// This operation deliberately works before a business workspace is created.
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(actor, 10), Operation: "plan.interest", Key: key, Body: input}, func(tx pgx.Tx) (postgres.Result, error) {
		var out PlanInterest
		err := tx.QueryRow(ctx, `INSERT INTO provider_plan_interest(provider_id,plan,interested,notice_version)
		 VALUES($1,$2,$3,$4) ON CONFLICT(provider_id,plan) DO UPDATE SET
		 interested=EXCLUDED.interested,notice_version=EXCLUDED.notice_version,
		 updated_at=CASE WHEN provider_plan_interest.interested IS DISTINCT FROM EXCLUDED.interested
		 OR provider_plan_interest.notice_version IS DISTINCT FROM EXCLUDED.notice_version
		 THEN clock_timestamp() ELSE provider_plan_interest.updated_at END
		 RETURNING plan,interested,updated_at`, actor, plan, interested, PlanInterestNotice).Scan(&out.Plan, &out.Interested, &out.UpdatedAt)
		if err != nil {
			return postgres.Result{}, err
		}
		body, err := json.Marshal(out)
		return postgres.Result{Status: 200, Body: body}, err
	})
}
