package campaign

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/subscription"
)

const monthlyProCredits = subscription.MonthlyProSMSCredits

type MonthlyAllowance struct {
	Quantity  int       `json:"quantity"`
	Available int       `json:"available"`
	EndsAt    time.Time `json:"ends_at"`
	startsAt  time.Time
}

// proAllowanceAt derives the current period rather than posting bulk credits
// at checkout or relying on a cron job. Connected Pro grants share the earliest
// anchor so an overlapping complimentary grant cannot replenish the allowance.
func proAllowanceAt(ctx context.Context, tx pgx.Tx, actor int64, now time.Time) (*MonthlyAllowance, error) {
	if _, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(actor, 10)); err != nil {
		return nil, err
	}
	var anchor, coverageEnd time.Time
	err := tx.QueryRow(ctx, `WITH RECURSIVE eligible AS MATERIALIZED (
 SELECT g.starts_at,g.ends_at,g.anchor_at
 FROM subscription_grants g JOIN businesses b ON b.id=g.business_id
 LEFT JOIN subscription_orders o ON o.id=g.source_order_id AND o.business_id=b.id
 WHERE b.owner_id=$1 AND g.state='active' AND
 ((g.source_kind='manual' AND g.policy_version='admin-pro-grant-v1') OR
  (g.source_kind='paid' AND o.state='paid' AND o.offer_snapshot->>'plan'='pro'))
), connected(starts_at,ends_at,anchor_at) AS (
 SELECT starts_at,ends_at,anchor_at FROM eligible WHERE starts_at<=$2 AND ends_at>$2
 UNION
 SELECT e.starts_at,e.ends_at,e.anchor_at FROM eligible e JOIN connected c
 ON e.starts_at<=c.ends_at AND e.ends_at>=c.starts_at
)
SELECT min(anchor_at),max(ends_at) FROM connected HAVING count(*)>0`, actor, now).Scan(&anchor, &coverageEnd)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	start, end, err := subscription.PersianMonthWindow(anchor, now)
	if err != nil {
		return nil, err
	}
	if coverageEnd.Before(end) {
		end = coverageEnd
	}
	var used int64
	// A rejection before vendor acceptance releases only the original window's
	// allocation. Undelivered and previously accepted messages remain charged.
	if err = tx.QueryRow(ctx, `SELECT COALESCE(sum(p.segments),0)
 FROM sms_pro_allocations p JOIN sms_recipients r ON r.id=p.recipient_id
 WHERE p.provider_id=$1 AND p.period_start=$2 AND (r.state<>'rejected' OR r.accepted_at IS NOT NULL)`, actor, start).Scan(&used); err != nil {
		return nil, err
	}
	return &MonthlyAllowance{Quantity: monthlyProCredits, Available: int(max(0, monthlyProCredits-used)), EndsAt: end, startsAt: start}, nil
}

// Lock the provider's existing credit row before allocating either funding
// source. All campaign orders for the provider therefore share one lock,
// including when the account has never purchased an SMS credit.
func lockSMSFunds(ctx context.Context, tx pgx.Tx, actor int64) (int64, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO sms_balances(provider_id) VALUES($1) ON CONFLICT DO NOTHING`, actor); err != nil {
		return 0, err
	}
	var available int64
	err := tx.QueryRow(ctx, `SELECT available FROM sms_balances WHERE provider_id=$1 FOR UPDATE`, actor).Scan(&available)
	return available, err
}
