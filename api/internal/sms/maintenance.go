package sms

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/url"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/postgres"
)

// Maintenance runs bounded, read-only vendor inquiries; it never submits SMS.
func (c *Control) Maintenance(ctx context.Context, t Transport) error {
	if e := c.Refresh(ctx, t); e != nil {
		return e
	}
	rows, e := c.DB.Query(ctx, `SELECT message_id,purpose,COALESCE(local_id,0),COALESCE(provider_id,0),COALESCE(campaign_id,'') FROM sms_costs WHERE account=$1 AND cost_rial IS NULL AND observed_at>clock_timestamp()-interval '2 days' ORDER BY observed_at LIMIT 10`, t.Account())
	if e != nil {
		return e
	}
	type item struct {
		id, local, owner  int64
		purpose, campaign string
	}
	items := []item{}
	for rows.Next() {
		var i item
		if e = rows.Scan(&i.id, &i.purpose, &i.local, &i.owner, &i.campaign); e != nil {
			rows.Close()
			return e
		}
		items = append(items, i)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	for _, i := range items {
		d, e := t.Details(ctx, i.id)
		if e != nil {
			continue
		}
		if e = postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error { return Record(ctx, tx, t.Account(), i.purpose, i.local, i.owner, i.campaign, d) }); e != nil {
			return e
		}
	}
	return c.ReconcileCount(ctx, t)
}

// Blocked retrieves one page at a time; callers store the cursor only after
// persisting every suppression, so restart can repeat a page safely.
func (t Transport) Blocked(ctx context.Context, page int) ([]string, bool, error) {
	var entries []struct {
		Number string `json:"number"`
	}
	code, e := t.call(ctx, "line/blocked", "list", url.Values{"linenumber": {t.Line}, "pagenumber": {strconv.Itoa(page)}, "startdate": {"0"}}, &entries)
	if e != nil || code != 200 {
		return nil, false, ErrUnavailable
	}
	numbers := []string{}
	for _, r := range entries {
		numbers = append(numbers, r.Number)
	}
	return numbers, len(entries) == 200, nil
}

// Hint only expedites authenticated status inquiry for a known message. It
// cannot assert delivery, alter money, or authorize a send.
func (c *Control) Hint(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrUnavailable
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		var inserted bool
		e := tx.QueryRow(ctx, `WITH h AS(INSERT INTO sms_callback_hints(message_id) SELECT $1 WHERE EXISTS(SELECT 1 FROM sms_costs WHERE message_id=$1) ON CONFLICT(message_id) DO UPDATE SET received_at=clock_timestamp() WHERE sms_callback_hints.received_at<clock_timestamp()-interval '1 minute' RETURNING 1) SELECT EXISTS(SELECT 1 FROM h)`, id).Scan(&inserted)
		if e != nil || !inserted {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_notices SET next_at=LEAST(next_at,clock_timestamp()) WHERE external_id=$1 AND state='accepted'`, id); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE sms_recipients SET next_at=LEAST(next_at,clock_timestamp()) WHERE external_id=$1 AND state='accepted'`, id)
		return e
	})
}
func (c *Control) Funding(ctx context.Context, ref, operator, reason string, cash, credited int64) error {
	if ref == "" || len(ref) > 100 || operator == "" || len(reason) < 8 || cash <= 0 || credited <= 0 {
		return ErrUnavailable
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		var oldCash, oldCredit int64
		var oldOp, oldReason string
		e := tx.QueryRow(ctx, `SELECT cash_rial,credited_rial,operator,reason FROM sms_panel_funding WHERE reference=$1`, ref).Scan(&oldCash, &oldCredit, &oldOp, &oldReason)
		if e == nil {
			if oldCash != cash || oldCredit != credited || oldOp != operator || oldReason != reason {
				return ErrUnavailable
			}
			return nil
		}
		if e != pgx.ErrNoRows {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO sms_panel_funding(reference,cash_rial,credited_rial,operator,reason) VALUES($1,$2,$3,$4,$5)`, ref, cash, credited, operator, reason)
		return e
	})
}
func (c *Control) Adjustment(ctx context.Context, account string, message, amount int64, ref, operator, reason string) error {
	if ref == "" || operator == "" || len(reason) < 8 || amount <= 0 {
		return ErrUnavailable
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		var cost *int64
		if e := tx.QueryRow(ctx, `SELECT cost_rial FROM sms_costs WHERE account=$1 AND message_id=$2 FOR UPDATE`, account, message).Scan(&cost); e != nil {
			return e
		}
		var oldMessage, oldAmount int64
		var oldAccount, oldOp, oldReason string
		e := tx.QueryRow(ctx, `SELECT account,message_id,refund_rial,operator,reason FROM sms_cost_adjustments WHERE reference=$1`, ref).Scan(&oldAccount, &oldMessage, &oldAmount, &oldOp, &oldReason)
		if e == nil {
			if oldAccount != account || oldMessage != message || oldAmount != amount || oldOp != operator || oldReason != reason {
				return ErrUnavailable
			}
			return nil
		}
		if e != pgx.ErrNoRows {
			return e
		}
		var previous int64
		if e = tx.QueryRow(ctx, `SELECT COALESCE(sum(refund_rial),0)::bigint FROM sms_cost_adjustments WHERE account=$1 AND message_id=$2`, account, message).Scan(&previous); e != nil {
			return e
		}
		if cost == nil || previous+amount > *cost {
			return ErrUnavailable
		}
		if _, e = tx.Exec(ctx, `INSERT INTO sms_cost_adjustments(reference,account,message_id,refund_rial,operator,reason) VALUES($1,$2,$3,$4,$5,$6)`, ref, account, message, amount, operator, reason); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE sms_costs SET adjustment_pending=false,cost_review=false WHERE account=$1 AND message_id=$2`, account, message)
		return e
	})
}

type OutboxTotal struct {
	Count    int64 `json:"sumcount"`
	Segments int64 `json:"sumpart"`
	Cost     int64 `json:"cost"`
}

func (t Transport) Count(ctx context.Context, start, end time.Time) (OutboxTotal, error) {
	var entries []OutboxTotal
	code, e := t.call(ctx, "sms", "countoutbox", url.Values{"startdate": {strconv.FormatInt(start.Unix(), 10)}, "enddate": {strconv.FormatInt(end.Unix(), 10)}}, &entries)
	if e != nil || code != 200 || len(entries) != 1 {
		return OutboxTotal{}, ErrUnavailable
	}
	return entries[0], nil
}
func (c *Control) ReconcileCount(ctx context.Context, t Transport) error {
	var due bool
	if e := c.DB.QueryRow(ctx, `SELECT outbox_at IS NULL OR outbox_at<clock_timestamp()-interval '1 hour' FROM sms_controls WHERE singleton`).Scan(&due); e != nil {
		return e
	}
	if !due {
		return nil
	}
	end := time.Now().UTC().Truncate(time.Hour)
	start := end.Add(-time.Hour)
	var cursor *time.Time
	if e := c.DB.QueryRow(ctx, `SELECT max(ends_at) FROM sms_outbox_totals WHERE account=$1`, t.Account()).Scan(&cursor); e != nil {
		return e
	}
	if cursor != nil && cursor.Before(end) {
		start = *cursor
	}
	if start.Before(end.Add(-70 * time.Hour)) {
		start = end.Add(-70 * time.Hour)
	}
	pageEnd := start.Add(time.Hour)
	value, e := t.Count(ctx, start, pageEnd.Add(-time.Second))
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `INSERT INTO sms_outbox_totals(account,starts_at,ends_at,messages,segments,cost_rial) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(account,starts_at,ends_at) DO UPDATE SET messages=EXCLUDED.messages,segments=EXCLUDED.segments,cost_rial=EXCLUDED.cost_rial,observed_at=clock_timestamp()`, t.Account(), start, pageEnd, value.Count, value.Segments, value.Cost); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `UPDATE sms_controls SET outbox_at=CASE WHEN $1::boolean THEN clock_timestamp()-interval '61 minutes' ELSE clock_timestamp() END WHERE singleton`, pageEnd.Before(end))
		return e
	})
}
func (t Transport) Configuration(ctx context.Context) (map[string]string, error) {
	var raw map[string]any
	code, e := t.call(ctx, "account", "config", nil, &raw)
	if e != nil || code != 200 {
		return nil, ErrUnavailable
	}
	out := map[string]string{}
	for k, v := range raw {
		out[k] = fmt.Sprint(v)
	}
	return out, nil
}

func (c *Control) Redact(ctx context.Context, operator, reason string) error {
	if operator == "" || len(reason) < 8 {
		return ErrUnavailable
	}
	return postgres.InTx(ctx, c.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `UPDATE sms_notices SET body_cipher=''::bytea,phone_cipher=''::bytea WHERE created_at<clock_timestamp()-interval '90 days' AND state IN ('delivered','undelivered','rejected','suppressed')`); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE sms_notification_events e SET customer_phone=''::bytea,provider_phone=''::bytea WHERE created_at<clock_timestamp()-interval '90 days' AND state IN ('expanded','suppressed') AND NOT EXISTS(SELECT 1 FROM sms_notices n WHERE n.event_id=e.id AND n.state IN ('queued','submitting','accepted','review'))`); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE sms_recipients SET body_cipher=''::bytea,message='',phone_cipher=''::bytea WHERE created_at<clock_timestamp()-interval '90 days' AND state IN ('delivered','undelivered','rejected')`); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE sms_campaigns c SET message='',message_cipher=''::bytea WHERE created_at<clock_timestamp()-interval '90 days' AND state='complete' AND NOT EXISTS(SELECT 1 FROM sms_recipients r WHERE r.campaign_id=c.id AND r.state IN ('queued','submitting','accepted','review'))`); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,'sms.redact','sms',$2,$3)`, operator, reason, fmt.Sprintf("sms-redact:%d", time.Now().UnixNano()))
		return e
	})
}

type Template struct {
	Name       string `json:"name"`
	Approval   string `json:"approvalStatus"`
	SMSMessage string `json:"smsMessage"`
}

func (t Transport) ApprovedTemplate(ctx context.Context, name string) error {
	_, err := t.approvedTemplate(ctx, name)
	return err
}

func (t Transport) ApprovedDomainOTPTemplate(ctx context.Context, name string) error {
	template, err := t.approvedTemplate(ctx, name)
	if err != nil {
		return err
	}
	text := strings.ReplaceAll(template.SMSMessage, "\r\n", "\n")
	lastLine := text[strings.LastIndexByte(text, '\n')+1:]
	if lastLine != "@%token2 #%token" {
		return ErrUnavailable
	}
	return nil
}

func (t Transport) approvedTemplate(ctx context.Context, name string) (Template, error) {
	if name == "" {
		return Template{}, ErrUnavailable
	}
	for page := 1; page <= 20; page++ {
		var entries []Template
		code, e := t.call(ctx, "verify", "templatelist", url.Values{"page": {strconv.Itoa(page)}}, &entries)
		if e != nil || code != 200 {
			return Template{}, ErrUnavailable
		}
		for _, v := range entries {
			if v.Name == name {
				if v.Approval != "Approved" {
					return Template{}, ErrUnavailable
				}
				return v, nil
			}
		}
		if len(entries) < 200 {
			break
		}
	}
	return Template{}, ErrUnavailable
}
