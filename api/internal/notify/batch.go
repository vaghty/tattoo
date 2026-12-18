package notify

import (
	"bytes"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
)

// Batch processes only queued notices. Recovery uses the same original local
// IDs and never reauthorizes an already submitting message.
func (s *Store) Batch(ctx context.Context, ids []int64) error {
	if !s.Enabled || len(ids) == 0 {
		return nil
	}
	// Confirmations and reminders recheck the active appointment immediately before submission.
	rowsByRoute, err := s.Money.DB.Query(ctx, `SELECT n.id,e.kind FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE n.id=ANY($1) AND n.state='queued' ORDER BY n.id`, ids)
	if err != nil {
		return err
	}
	var regular, confirmations []int64
	for rowsByRoute.Next() {
		var id int64
		var kind string
		if err := rowsByRoute.Scan(&id, &kind); err != nil {
			rowsByRoute.Close()
			return err
		}
		if kind == "confirmed" || kind == "reminder" {
			confirmations = append(confirmations, id)
		} else {
			regular = append(regular, id)
		}
	}
	rowsByRoute.Close()
	if err := rowsByRoute.Err(); err != nil {
		return err
	}
	for _, id := range confirmations {
		if err := s.Process(ctx, id); err != nil {
			if _, dbErr := s.Money.DB.Exec(ctx, `UPDATE sms_notices SET next_at=clock_timestamp()+interval '1 minute' WHERE id=$1 AND state='queued'`, id); dbErr != nil {
				return dbErr
			}
		}
	}
	ids = regular
	if len(ids) == 0 {
		return nil
	}
	ctx, x := context.WithTimeout(ctx, 25*time.Second)
	defer x()
	release, e := s.Money.AcquireWorker(ctx)
	if e != nil {
		return e
	}
	defer release()
	conn, e := s.Money.DB.Acquire(ctx)
	if e != nil {
		return e
	}
	defer conn.Release()
	keys := []string{}
	defer func() {
		c, x := context.WithTimeout(context.Background(), time.Second)
		defer x()
		for _, key := range keys {
			if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
				_ = conn.Conn().Close(c)
				break
			}
		}
	}()
	candidates := []int64{}
	for _, id := range ids {
		key := fmt.Sprintf("sms-notice:%d", id)
		var got bool
		if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&got); e != nil {
			return e
		}
		if got {
			keys = append(keys, key)
			candidates = append(candidates, id)
		}
	}
	tx, e := conn.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	rows, e := tx.Query(ctx, `SELECT n.id,n.event_id,n.role,n.phone_cipher,n.body_cipher,n.segments,e.provider_id,e.kind,a.status,
 CASE WHEN n.role='customer' THEN e.customer_phone ELSE e.provider_phone END,CASE WHEN n.role='customer' THEN COALESCE(cu.phone_cipher,c.phone_cipher) ELSE p.phone_cipher END,
 e.created_at,CASE WHEN e.kind IN ('confirmed','rescheduled') THEN a.status IN ('confirmed','in_progress') AND a.starts_at=(e.facts->>'start')::timestamptz WHEN e.kind='in_progress' THEN a.status='in_progress' ELSE true END FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id JOIN appointments a ON a.id=e.appointment_id JOIN shop_clients c ON c.id=a.client_id JOIN providers p ON p.id=e.provider_id LEFT JOIN customers cu ON cu.id=a.customer_id WHERE n.id=ANY($1) AND n.state='queued' ORDER BY n.id FOR UPDATE OF n`, candidates)
	if e != nil {
		return e
	}
	type item struct {
		valid                          bool
		id, event, owner               int64
		role, kind, status             string
		phone, body, snapshot, current []byte
		segments                       int
		created                        time.Time
	}
	items := []item{}
	for rows.Next() {
		var i item
		if e = rows.Scan(&i.id, &i.event, &i.role, &i.phone, &i.body, &i.segments, &i.owner, &i.kind, &i.status, &i.snapshot, &i.current, &i.created, &i.valid); e != nil {
			rows.Close()
			return e
		}
		items = append(items, i)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	messages := []sms.Message{}
	owners := map[int64]int64{}
	total := 0
	for _, i := range items {
		if i.kind == "payment" || !i.valid || !bytes.Equal(i.snapshot, i.current) || (i.kind == "confirmed" || i.kind == "payment") && i.status == "cancelled" || time.Since(i.created) > 24*time.Hour {
			if _, e = tx.Exec(ctx, `UPDATE sms_notices SET state='suppressed',error_code='superseded_or_expired' WHERE id=$1`, i.id); e != nil {
				return e
			}
			continue
		}
		phone, e := s.Identity.ReadContact(i.phone)
		if e != nil {
			return e
		}
		body, e := s.Identity.ReadSMS(fmt.Sprintf("event:%d:%s", i.event, i.role), i.body)
		if e != nil {
			return e
		}
		if s.Transport.Control != nil {
			if e = s.Transport.Control.Authorize(ctx, tx, "transactional", i.id, i.owner, i.segments); e != nil {
				return e
			}
		}
		messages = append(messages, sms.Message{Local: i.id, Phone: phone, Text: body})
		owners[i.id] = i.owner
		total += i.segments
	}
	if len(messages) > 0 && s.Transport.Control != nil {
		if e = s.Transport.Control.CanSend(ctx, "transactional", total); e != nil {
			return e
		}
	}
	locals := []int64{}
	for _, m := range messages {
		locals = append(locals, m.Local)
	}
	if len(locals) > 0 {
		if _, e = tx.Exec(ctx, `INSERT INTO sms_batches(id,purpose,local_ids) VALUES($1,'transactional',$2)`, identity.NewID("batch"), locals); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_notices SET state='submitting',submitted_at=COALESCE(submitted_at,clock_timestamp()),attempts=attempts+1,next_at=clock_timestamp()+interval '1 minute' WHERE id=ANY($1)`, locals); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	if len(messages) == 0 {
		return nil
	}
	for _, message := range messages {
		local := message.Local
		d, err := s.Transport.Send(ctx, local, message.Phone, message.Text)
		if err != nil {
			continue
		}
		if d.State == "unknown" {
			continue
		}
		if e = s.finish(ctx, local, owners[local], d); e != nil {
			return e
		}
	}
	return nil
}
func (s *Store) finish(ctx context.Context, id, owner int64, d sms.Delivery) error {
	return postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		state := d.State
		if state == "retry" {
			state = "queued"
		}
		if _, e := tx.Exec(ctx, `UPDATE sms_notices SET submitted_at=CASE WHEN $2='queued' THEN NULL ELSE submitted_at END,state=$2,external_id=COALESCE(NULLIF($3::bigint,0),external_id),raw_status=$4,error_code=$5,next_at=clock_timestamp()+interval '5 minutes',accepted_at=CASE WHEN $2 IN ('accepted','delivered','undelivered') THEN COALESCE(accepted_at,clock_timestamp()) ELSE accepted_at END WHERE id=$1 AND state IN ('submitting','accepted')`, id, state, d.ID, d.Status, fmt.Sprint(d.Code)); e != nil {
			return e
		}
		return sms.Record(ctx, tx, s.Transport.Account(), "transactional", id, owner, "", d)
	})
}
func (s *Store) Recover(ctx context.Context, ids []int64) error {
	release, e := s.Money.AcquireWorker(ctx)
	if e != nil {
		return e
	}
	defer release()
	rows, e := s.Money.DB.Query(ctx, `SELECT n.id,COALESCE(n.external_id,0),e.provider_id,e.kind,COALESCE(n.submitted_at,n.created_at) FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE n.id=ANY($1) AND n.state IN ('submitting','accepted')`, ids)
	if e != nil {
		return e
	}
	owners := map[int64]int64{}
	in := []sms.Inquiry{}
	expired := []int64{}
	for rows.Next() {
		var local, external, owner int64
		var kind string
		var first time.Time
		if e = rows.Scan(&local, &external, &owner, &kind, &first); e != nil {
			rows.Close()
			return e
		}
		if kind == "confirmed" && external == 0 && time.Since(first) < time.Minute {
			continue
		}
		if external == 0 && (kind == "confirmed" || time.Since(first) > 11*time.Hour) || external > 0 && time.Since(first) > 47*time.Hour {
			expired = append(expired, local)
			continue
		}
		owners[local] = owner
		in = append(in, sms.Inquiry{Local: local, External: external})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	if len(expired) > 0 {
		if _, e = s.Money.DB.Exec(ctx, `UPDATE sms_notices SET state='review',error_code='inquiry_window' WHERE id=ANY($1) AND state IN ('submitting','accepted')`, expired); e != nil {
			return e
		}
	}
	if len(in) == 0 {
		return nil
	}
	results, e := s.Transport.StatusMany(ctx, in)
	if e != nil {
		return e
	}
	for id, d := range results {
		if d.State == "unknown" {
			continue
		}
		if e = s.finish(ctx, id, owners[id], d); e != nil {
			return e
		}
	}
	return nil
}
