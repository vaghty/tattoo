package sms

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/postgres"
)

type Control struct {
	DB             *pgxpool.Pool
	Transactionals bool
}

// A shared database slot caps all account callers at two requests/second.
// Recovery bypasses submission freezes. No sleep holds a transaction or lock.
func (c *Control) Wait(ctx context.Context, purpose string, submission bool) error {
	if purpose == "otp" && submission {
		if _, e := c.DB.Exec(ctx, `UPDATE sms_controls SET otp_until=clock_timestamp()+interval '3 seconds' WHERE singleton`); e != nil {
			return ErrUnavailable
		}
	}
	for {
		var claimed bool
		e := c.DB.QueryRow(ctx, `WITH slot AS (UPDATE sms_controls SET next_at=clock_timestamp()+interval '500 milliseconds' WHERE singleton AND next_at<=clock_timestamp() AND blocked_until<=clock_timestamp()
 AND (NOT $1 OR $2='otp' OR otp_until<=clock_timestamp()) AND (NOT $1 OR $2<>'campaign' OR NOT $3 OR NOT EXISTS(SELECT 1 FROM sms_notices WHERE state='queued') AND NOT EXISTS(SELECT 1 FROM sms_notification_events WHERE state='pending')) RETURNING 1) SELECT EXISTS(SELECT 1 FROM slot)`, submission, purpose, c.Transactionals).Scan(&claimed)
		if e != nil {
			return ErrUnavailable
		}
		if claimed {
			return nil
		}
		timer := time.NewTimer(150 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ErrUnavailable
		case <-timer.C:
		}
	}
}
func (c *Control) Block(ctx context.Context, code int) {
	delay := 0
	switch code {
	case 429, 451:
		delay = 60
	case 401, 403, 407, 416:
		delay = 300
	case 418:
		delay = 60
	}
	if delay > 0 {
		_, _ = c.DB.Exec(ctx, `UPDATE sms_controls SET blocked_until=GREATEST(blocked_until,clock_timestamp()+$1*interval '1 second') WHERE singleton`, delay)
	}
}
func Record(ctx context.Context, tx pgx.Tx, account, purpose string, local, provider int64, campaign string, d Delivery) error {
	if d.ID <= 0 {
		return nil
	}
	var owner any
	if provider > 0 {
		owner = provider
	}
	var lid any
	if local > 0 {
		lid = local
	}
	tag, e := tx.Exec(ctx, `INSERT INTO sms_costs(account,message_id,purpose,local_id,provider_id,campaign_id,cost_rial,raw_status,adjustment_pending,vendor_date) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
 ON CONFLICT(account,message_id) DO UPDATE SET cost_review=sms_costs.cost_review OR sms_costs.cost_rial IS NOT NULL AND EXCLUDED.cost_rial IS NOT NULL AND sms_costs.cost_rial<>EXCLUDED.cost_rial,vendor_date=COALESCE(sms_costs.vendor_date,EXCLUDED.vendor_date),cost_rial=COALESCE(sms_costs.cost_rial,EXCLUDED.cost_rial),raw_status=EXCLUDED.raw_status,adjustment_pending=sms_costs.adjustment_pending OR EXCLUDED.adjustment_pending,observed_at=clock_timestamp() WHERE sms_costs.local_id IS NULL OR EXCLUDED.local_id IS NULL OR sms_costs.local_id=EXCLUDED.local_id`, account, d.ID, purpose, lid, owner, campaign, d.Cost, d.Status, d.Status == 13 || d.Status == 14, d.SentAt)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrUnavailable
	}
	if d.Cost != nil && *d.Cost > 0 && local > 0 {
		if _, e = tx.Exec(ctx, `INSERT INTO sms_tariff_observations(account,message_id,per_segment_rial) SELECT $1,$2,($3+a.segments-1)/a.segments FROM sms_authorizations a WHERE a.local_id=$4 AND NOT EXISTS(SELECT 1 FROM sms_tariff_observations WHERE account=$1 AND message_id=$2) LIMIT 1`, account, d.ID, *d.Cost, local); e != nil {
			return e
		}
	}
	if d.Cost != nil && *d.Cost > 0 && local > 0 {
		if _, e = tx.Exec(ctx, `UPDATE sms_controls SET estimate_per_segment_rial=GREATEST(COALESCE(estimate_per_segment_rial,0),($1+a.segments-1)/a.segments),tariff_at=clock_timestamp() FROM sms_authorizations a WHERE singleton AND a.local_id=$2`, *d.Cost, local); e != nil {
			return e
		}
	}
	_, e = tx.Exec(ctx, `INSERT INTO sms_observations(account,message_id,cost_rial,raw_status) SELECT $1,$2,$3,$4 WHERE NOT EXISTS(SELECT 1 FROM sms_observations WHERE account=$1 AND message_id=$2 AND cost_rial IS NOT DISTINCT FROM $3::bigint AND raw_status=$4)`, account, d.ID, d.Cost, d.Status)
	return e
}
func (c *Control) Observe(ctx context.Context, account, purpose string, d Delivery) error {
	tx, e := c.DB.Begin(ctx)
	if e != nil {
		return ErrUnavailable
	}
	defer tx.Rollback(ctx)
	if e = Record(ctx, tx, account, purpose, 0, 0, "", d); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (c *Control) Refresh(ctx context.Context, t Transport) error {
	var due bool
	if e := c.DB.QueryRow(ctx, `SELECT balance_at IS NULL OR balance_at<clock_timestamp()-interval '1 minute' FROM sms_controls WHERE singleton`).Scan(&due); e != nil {
		return e
	}
	if !due {
		return nil
	}
	value, e := t.Balance(ctx)
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `UPDATE sms_controls SET balance_rial=$1,balance_at=clock_timestamp() WHERE singleton`, value); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO sms_panel_snapshots(account,balance_rial) VALUES($1,$2)`, t.Account(), value)
		return e
	})
}
func (c *Control) CanSend(ctx context.Context, purpose string, segments int) error {
	var allowed bool
	e := c.DB.QueryRow(ctx, `SELECT NOT frozen AND blocked_until<=clock_timestamp() AND
 CASE WHEN $1='campaign' THEN balance_at>clock_timestamp()-interval '5 minutes' AND estimate_per_segment_rial IS NOT NULL AND tariff_at>clock_timestamp()-interval '30 days' AND balance_rial>($2+100)*estimate_per_segment_rial ELSE true END
 AND (SELECT count(*) FROM sms_costs WHERE purpose=$1 AND observed_at>date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran')<CASE WHEN $1='campaign' THEN campaign_daily_limit ELSE transaction_daily_limit END FROM sms_controls WHERE singleton`, purpose, segments).Scan(&allowed)
	if e != nil || !allowed {
		return ErrUnavailable
	}
	return nil
}
func (c *Control) Change(ctx context.Context, action string, version int64, reference, operator, reason string, value int64) error {
	if reference == "" || len(reference) > 100 || operator == "" || len(reason) < 8 || len(reason) > 500 {
		return ErrUnavailable
	}
	tx, e := c.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// Exact command replay is immutable and scoped; audit carries all arguments.
	args, _ := json.Marshal([]any{action, version, operator, reason, value})
	request := "sms:" + reference
	var old string
	e = tx.QueryRow(ctx, `SELECT reason FROM audit_entries WHERE request_id=$1`, request).Scan(&old)
	if e == nil {
		if old != string(args) {
			return ErrUnavailable
		}
		return nil
	}
	if e != pgx.ErrNoRows {
		return e
	}
	var current int64
	if e = tx.QueryRow(ctx, `SELECT version FROM sms_controls WHERE singleton FOR UPDATE`).Scan(&current); e != nil {
		return e
	}
	if current != version {
		var replay string
		if e := tx.QueryRow(ctx, `SELECT reason FROM audit_entries WHERE request_id=$1`, request).Scan(&replay); e == nil && replay == string(args) {
			return nil
		}
		return ErrUnavailable
	}
	switch action {
	case "freeze", "resume":
		_, e = tx.Exec(ctx, `UPDATE sms_controls SET frozen=$1,version=version+1 WHERE singleton`, action == "freeze")
	case "tariff":
		if value <= 0 {
			return ErrUnavailable
		}
		_, e = tx.Exec(ctx, `UPDATE sms_controls SET estimate_per_segment_rial=$1,tariff_at=clock_timestamp(),version=version+1 WHERE singleton`, value)
	default:
		return ErrUnavailable
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,$2,'sms',$3,$4)`, operator, "sms."+action, string(args), request)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (c *Control) Report(ctx context.Context, w io.Writer) error {
	var version int64
	var frozen bool
	var balance, tariff *int64
	var at *time.Time
	if e := c.DB.QueryRow(ctx, `SELECT version,frozen,balance_rial,balance_at,estimate_per_segment_rial FROM sms_controls WHERE singleton`).Scan(&version, &frozen, &balance, &at, &tariff); e != nil {
		return e
	}
	out := map[string]any{"version": version, "frozen": frozen, "panel_balance_rial": balance, "balance_observed_at": at, "estimated_segment_rial": tariff}
	rows, e := c.DB.Query(ctx, `SELECT provider_id::text,source,sum(quantity*unit_price_rial)::text,sum(remaining*unit_price_rial)::text FROM sms_purchase_lots GROUP BY provider_id,source ORDER BY provider_id,source`)
	if e != nil {
		return e
	}
	items := []map[string]string{}
	for rows.Next() {
		var p, s, sales, prepaid string
		if e = rows.Scan(&p, &s, &sales, &prepaid); e != nil {
			rows.Close()
			return e
		}
		items = append(items, map[string]string{"provider_id": p, "source": s, "credit_sales_rial": sales, "remaining_obligation_rial": prepaid})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["purchases"] = items
	var revenue, cost, refund int64
	var missing, unknown, stale int64
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(sum(c.quantity*l.unit_price_rial),0)::bigint FROM sms_consumption c JOIN sms_purchase_lots l ON l.id=c.lot_id`).Scan(&revenue); e != nil {
		return e
	}
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(sum(cost_rial),0)::bigint,count(*) FILTER(WHERE cost_rial IS NULL) FROM sms_costs`).Scan(&cost, &missing); e != nil {
		return e
	}
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(sum(refund_rial),0)::bigint FROM sms_cost_adjustments`).Scan(&refund); e != nil {
		return e
	}
	if e = c.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM sms_notices WHERE state IN ('submitting','review'))+(SELECT count(*) FROM sms_recipients WHERE state IN ('submitting','review'))`).Scan(&unknown); e != nil {
		return e
	}
	if e = c.DB.QueryRow(ctx, `SELECT count(*) FROM sms_notices WHERE state IN ('queued','submitting','accepted','review') AND created_at<clock_timestamp()-interval '30 minutes'`).Scan(&stale); e != nil {
		return e
	}
	out["recognized_revenue_rial"] = strconv.FormatInt(revenue, 10)
	out["reported_vendor_cost_rial"] = strconv.FormatInt(cost-refund, 10)
	out["provisional_contribution_before_fees_rial"] = strconv.FormatInt(revenue-cost+refund, 10)
	out["missing_costs"] = missing
	out["unknown_sends"] = unknown
	out["stale_notices"] = stale
	out["historical_cost_coverage"] = "legacy history may be unattributed"

	rows, e = c.DB.Query(ctx, `SELECT c.provider_id::text,c.id,
 COALESCE((SELECT sum(z.quantity*l.unit_price_rial) FROM sms_recipients r JOIN sms_consumption z ON z.entry_id='dispatch:'||r.id JOIN sms_purchase_lots l ON l.id=z.lot_id WHERE r.campaign_id=c.id),0)::text,
 COALESCE((SELECT sum(cost_rial) FROM sms_costs x WHERE x.campaign_id=c.id),0)::text,
 (SELECT count(*) FROM sms_costs x WHERE x.campaign_id=c.id AND x.cost_rial IS NULL)
 FROM sms_campaigns c WHERE c.state<>'draft' ORDER BY c.created_at DESC LIMIT 1000`)
	if e != nil {
		return e
	}
	campaigns := []map[string]any{}
	for rows.Next() {
		var provider, id, revenue, cost string
		var missing int64
		if e = rows.Scan(&provider, &id, &revenue, &cost, &missing); e != nil {
			rows.Close()
			return e
		}
		campaigns = append(campaigns, map[string]any{"provider_id": provider, "campaign_id": id, "recognized_revenue_rial": revenue, "reported_gross_vendor_cost_rial": cost, "missing_costs": missing})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["campaigns"] = campaigns
	out["campaigns_limit"] = 1000
	rows, e = c.DB.Query(ctx, `SELECT l.id,l.provider_id::text,l.source,l.quantity,l.remaining,l.unit_price_rial::text,f.source_reference,f.amount_rial::text FROM sms_purchase_lots l JOIN sms_purchase_funding f ON f.purchase_id=l.id ORDER BY l.created_at DESC,l.id LIMIT 1000`)
	if e != nil {
		return e
	}
	funding := []map[string]any{}
	for rows.Next() {
		var id, provider, source, price, reference, amount string
		var quantity, remaining int64
		if e = rows.Scan(&id, &provider, &source, &quantity, &remaining, &price, &reference, &amount); e != nil {
			rows.Close()
			return e
		}
		funding = append(funding, map[string]any{"purchase_id": id, "provider_id": provider, "source": source, "quantity": quantity, "remaining": remaining, "unit_price_rial": price, "funding_reference": reference, "amount_rial": amount})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["purchase_funding"] = funding
	out["purchase_funding_limit"] = 1000
	var adjustments int64
	if e = c.DB.QueryRow(ctx, `SELECT count(*) FROM sms_costs x WHERE adjustment_pending AND NOT EXISTS(SELECT 1 FROM sms_cost_adjustments a WHERE a.account=x.account AND a.message_id=x.message_id)`).Scan(&adjustments); e != nil {
		return e
	}
	out["pending_cost_adjustments"] = adjustments
	var fees string
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(sum(t.amount),0)::text FROM money_transfers t JOIN money_payments p ON p.id=t.reference WHERE t.kind='gateway.fee' AND p.purpose='sms'`).Scan(&fees); e != nil {
		return e
	}
	out["direct_sms_gateway_fees_rial"] = fees

	var reviewCosts int64
	if e = c.DB.QueryRow(ctx, `SELECT count(*) FROM sms_costs WHERE cost_review`).Scan(&reviewCosts); e != nil {
		return e
	}
	out["cost_discrepancies"] = reviewCosts
	rows, e = c.DB.Query(ctx, `SELECT x.starts_at,x.ends_at,x.cost_rial::text,COALESCE(sum(c.cost_rial),0)::text,count(c.message_id) FROM sms_outbox_totals x LEFT JOIN sms_costs c ON c.account=x.account AND c.vendor_date>=x.starts_at AND c.vendor_date<x.ends_at GROUP BY x.account,x.starts_at,x.ends_at,x.cost_rial ORDER BY x.starts_at DESC LIMIT 72`)
	if e != nil {
		return e
	}
	totals := []map[string]any{}
	for rows.Next() {
		var start, end time.Time
		var reported, attributed string
		var messages int64
		if e = rows.Scan(&start, &end, &reported, &attributed, &messages); e != nil {
			rows.Close()
			return e
		}
		totals = append(totals, map[string]any{"start": start, "end": end, "vendor_cost_rial": reported, "attributed_gross_cost_rial": attributed, "attributed_messages": messages})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["hourly_cost_comparison"] = totals
	var panelFunding string
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(sum(credited_rial),0)::text FROM sms_panel_funding`).Scan(&panelFunding); e != nil {
		return e
	}
	out["recorded_panel_topups_rial"] = panelFunding

	var queued int64
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE((SELECT sum(segments) FROM sms_recipients WHERE state='queued'),0)+COALESCE((SELECT sum(segments) FROM sms_notices WHERE state='queued'),0)`).Scan(&queued); e != nil {
		return e
	}
	out["queued_segments"] = queued
	out["balance_stale"] = at == nil || time.Since(*at) > 5*time.Minute
	var daily int64
	if e = c.DB.QueryRow(ctx, `SELECT (COALESCE(sum(cost_rial),0)/7)::bigint FROM sms_costs WHERE COALESCE(vendor_date,observed_at)>clock_timestamp()-interval '7 days'`).Scan(&daily); e != nil {
		return e
	}
	out["seven_day_average_daily_cost_rial"] = strconv.FormatInt(daily, 10)
	if tariff != nil {
		out["queued_estimated_cost_rial"] = new(big.Int).Mul(big.NewInt(queued), big.NewInt(*tariff)).String()
		out["transactional_reserve_estimate_rial"] = new(big.Int).Mul(big.NewInt(100), big.NewInt(*tariff)).String()
	}
	var fundingFees int64
	if e = c.DB.QueryRow(ctx, `SELECT COALESCE(round(sum(t.amount::numeric*f.amount_rial/p.amount)),0)::bigint FROM sms_purchase_funding f JOIN money_payments p ON p.id=f.source_reference JOIN money_transfers t ON t.reference=p.id AND t.kind='gateway.fee'`).Scan(&fundingFees); e != nil {
		return e
	}
	out["allocated_sms_funding_fees_rial"] = strconv.FormatInt(fundingFees, 10)
	out["provisional_contribution_after_known_fees_rial"] = strconv.FormatInt(revenue-cost+refund-fundingFees, 10)
	var runway *int64
	if e = c.DB.QueryRow(ctx, `SELECT CASE WHEN $1::bigint>0 AND balance_rial IS NOT NULL THEN floor(balance_rial::numeric*24/$1)::bigint ELSE NULL END FROM sms_controls WHERE singleton`, daily).Scan(&runway); e != nil {
		return e
	}
	out["panel_runway_hours_estimate"] = runway

	rows, e = c.DB.Query(ctx, `SELECT x.account,x.message_id::text,COALESCE(x.local_id::text,''),COALESCE(x.provider_id::text,''),x.purpose,COALESCE(x.campaign_id,''),x.cost_rial::text,(x.cost_rial-COALESCE((SELECT sum(refund_rial) FROM sms_cost_adjustments a WHERE a.account=x.account AND a.message_id=x.message_id),0))::text,x.raw_status,x.adjustment_pending,x.cost_review FROM sms_costs x ORDER BY x.observed_at DESC LIMIT 1000`)
	if e != nil {
		return e
	}
	deliveries := []map[string]any{}
	for rows.Next() {
		var account, message, local, owner, purpose, campaign string
		var gross, net *string
		var status int
		var pending, review bool
		if e = rows.Scan(&account, &message, &local, &owner, &purpose, &campaign, &gross, &net, &status, &pending, &review); e != nil {
			rows.Close()
			return e
		}
		deliveries = append(deliveries, map[string]any{"account_alias": account, "vendor_message_id": message, "local_id": local, "provider_id": owner, "purpose": purpose, "campaign_id": campaign, "gross_cost_rial": gross, "net_reported_cost_rial": net, "vendor_status": status, "adjustment_pending": pending, "cost_review": review})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["deliveries"] = deliveries
	out["deliveries_limit"] = 1000
	rows, e = c.DB.Query(ctx, `SELECT 'campaign',id::text,state,submitted_at FROM sms_recipients WHERE state IN ('submitting','review') UNION ALL SELECT 'transactional',id::text,state,submitted_at FROM sms_notices WHERE state IN ('submitting','review') LIMIT 100`)
	if e != nil {
		return e
	}
	operations := []map[string]any{}
	for rows.Next() {
		var kind, id, state string
		var submitted *time.Time
		if e = rows.Scan(&kind, &id, &state, &submitted); e != nil {
			rows.Close()
			return e
		}
		operations = append(operations, map[string]any{"kind": kind, "local_id": id, "state": state, "first_submitted_at": submitted})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	out["unresolved_operations"] = operations
	out["unresolved_operations_limit"] = 100
	if e = json.NewEncoder(w).Encode(out); e != nil {
		return e
	}
	if missing+unknown+stale+reviewCosts+adjustments > 0 {
		return fmt.Errorf("sms requires reconciliation")
	}
	return nil
}

// Authorize is the durable freeze/budget cutoff. The caller commits it with
// submitting state before I/O. A prior authorization is never a resend license.
func (c *Control) Authorize(ctx context.Context, tx pgx.Tx, purpose string, local, provider int64, segments int) error {
	var frozen bool
	var daily int64
	if e := tx.QueryRow(ctx, `SELECT frozen,CASE WHEN $1='campaign' THEN campaign_daily_limit ELSE transaction_daily_limit END FROM sms_controls WHERE singleton FOR UPDATE`, purpose).Scan(&frozen, &daily); e != nil {
		return e
	}
	if frozen {
		return ErrUnavailable
	}
	var total, ownerTotal int64
	if e := tx.QueryRow(ctx, `SELECT COALESCE(sum(segments),0)::bigint,COALESCE(sum(segments) FILTER(WHERE provider_id=$2),0)::bigint FROM sms_authorizations WHERE purpose=$1 AND created_at>date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran'`, purpose, provider).Scan(&total, &ownerTotal); e != nil {
		return e
	}
	if total+int64(segments) > daily || purpose == "campaign" && ownerTotal+int64(segments) > 10000 {
		return ErrUnavailable
	}
	_, e := tx.Exec(ctx, `INSERT INTO sms_authorizations(local_id,purpose,provider_id,segments) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, local, purpose, provider, segments)
	return e
}

// Two leased HTTP slots bound in-flight calls across replicas. Expiry exceeds
// the transport deadline; token fencing prevents a late owner releasing reuse.
func (c *Control) Acquire(ctx context.Context, purpose string) (func(), error) {
	raw := make([]byte, 16)
	if _, e := rand.Read(raw); e != nil {
		return nil, ErrUnavailable
	}
	token := hex.EncodeToString(raw)
	for {
		var id int
		e := c.DB.QueryRow(ctx, `WITH candidate AS(SELECT id FROM sms_http_slots WHERE expires_at<clock_timestamp() AND ($2='otp' OR id=1) ORDER BY id DESC FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE sms_http_slots s SET token=$1,expires_at=clock_timestamp()+interval '30 seconds' FROM candidate x WHERE s.id=x.id RETURNING s.id`, token, purpose).Scan(&id)
		if e == nil {
			return func() {
				cctx, x := context.WithTimeout(context.Background(), time.Second)
				defer x()
				_, _ = c.DB.Exec(cctx, `UPDATE sms_http_slots SET expires_at='-infinity' WHERE id=$1 AND token=$2`, id, token)
			}, nil
		}
		if e != pgx.ErrNoRows {
			return nil, ErrUnavailable
		}
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ErrUnavailable
		case <-timer.C:
		}
	}
}

func (c *Control) HTTPBackoff(ctx context.Context, status int, retry string) {
	if status != 429 && status != 503 {
		return
	}
	seconds := int64(60)
	if n, e := strconv.ParseInt(retry, 10, 64); e == nil {
		seconds = max(1, min(n, 3600))
	} else if at, e := http.ParseTime(retry); e == nil {
		seconds = max(1, min(int64(time.Until(at).Seconds()), 3600))
	}
	_, _ = c.DB.Exec(ctx, `UPDATE sms_controls SET blocked_until=GREATEST(blocked_until,clock_timestamp()+$1*interval '1 second') WHERE singleton`, seconds)
}
