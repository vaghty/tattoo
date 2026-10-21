package campaign

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
)

// DispatchBatch authorizes a durable set before I/O. Existing per-recipient
// session locks also fence an old single-message worker during the rollout.
func (s *Store) DispatchBatch(ctx context.Context, ids []int64) error {
	k, ok := s.Sender.(Kavenegar)
	if !ok || !s.Enabled {
		return nil
	}
	if len(ids) > 200 {
		ids = ids[:200]
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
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
	locked := []string{}
	defer func() {
		c, x := context.WithTimeout(context.Background(), time.Second)
		defer x()
		for _, key := range locked {
			if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
				_ = conn.Conn().Close(c)
				break
			}
		}
	}()
	candidates := []int64{}
	for _, id := range ids {
		key := fmt.Sprintf("sms-worker:%d", id)
		var got bool
		if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&got); e != nil {
			return e
		}
		if got {
			locked = append(locked, key)
			candidates = append(candidates, id)
		}
	}
	type item struct {
		id, owner              int64
		segments               int
		campaign, client, text string
		phone, body            []byte
		eligible               bool
	}
	items := []item{}
	messages := []sms.Message{}
	tx, e := conn.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	rows, e := tx.Query(ctx, `SELECT r.id,c.provider_id,r.segments,r.campaign_id,r.client_id,r.message,r.phone_cipher,r.body_cipher,
 COALESCE(p.consent AND NOT p.opted_out AND NOT sc.archived AND sc.phone_key=r.phone_key AND NOT c.cancelled AND NOT EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=r.phone_key),false)
 FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id JOIN shop_clients sc ON sc.id=r.client_id LEFT JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=r.phone_key
 WHERE r.id=ANY($1) AND r.state='queued' AND r.next_at<=clock_timestamp() ORDER BY r.id FOR UPDATE OF r`, candidates)
	if e != nil {
		return e
	}
	for rows.Next() {
		var i item
		if e = rows.Scan(&i.id, &i.owner, &i.segments, &i.campaign, &i.client, &i.text, &i.phone, &i.body, &i.eligible); e != nil {
			rows.Close()
			return e
		}
		items = append(items, i)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	total := 0
	for _, i := range items {
		if !i.eligible {
			continue
		}
		phone, e := s.Identity.ReadContact(i.phone)
		if e != nil {
			return e
		}
		text := i.text
		if len(i.body) > 0 {
			text, e = s.Identity.ReadSMS("campaign:"+i.campaign+":"+i.client, i.body)
			if e != nil {
				return e
			}
		}
		messages = append(messages, sms.Message{Local: i.id, Phone: phone, Text: text})
		total += i.segments
	}
	if len(messages) > 0 && k.Control != nil {
		if e = k.Control.CanSend(ctx, "campaign", total); e != nil {
			return e
		}
	}
	batchIDs := []int64{}
	for _, m := range messages {
		batchIDs = append(batchIDs, m.Local)
	}
	if len(batchIDs) > 0 {
		if k.Control != nil {
			for _, i := range items {
				if i.eligible {
					if e = k.Control.Authorize(ctx, tx, "campaign", i.id, i.owner, i.segments); e != nil {
						return e
					}
				}
			}
		}
		if _, e = tx.Exec(ctx, `INSERT INTO sms_batches(id,purpose,local_ids) VALUES($1,'campaign',$2)`, identity.NewID("batch"), batchIDs); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_recipients SET state='submitting',submitted_at=COALESCE(submitted_at,clock_timestamp()),attempts=attempts+1,next_at=clock_timestamp()+interval '30 seconds' WHERE id=ANY($1)`, batchIDs); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	results := map[int64]Delivery{}
	if len(messages) > 0 {
		results, e = k.Batch(ctx, messages)
		if e != nil {
			return e
		}
	}
	for _, i := range items {
		d, found := results[i.id]
		if !i.eligible {
			d = Delivery{State: "rejected"}
			found = true
		}
		if !found {
			continue
		}
		if e = s.finalize(ctx, i.id, i.owner, i.segments, i.campaign, d); e != nil {
			return e
		}
	}
	return nil
}

func (s *Store) RecoverBatch(ctx context.Context, ids []int64) error {
	k, ok := s.Sender.(Kavenegar)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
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
	type pending struct {
		id, owner int64
		segments  int
		campaign  string
	}
	pendingItems := map[int64]pending{}
	inquiries := []sms.Inquiry{}
	for _, id := range ids {
		key := fmt.Sprintf("sms-worker:%d", id)
		var got bool
		if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&got); e != nil {
			return e
		}
		if !got {
			continue
		}
		keys = append(keys, key)
		var p pending
		var external int64
		var first time.Time
		e = s.Money.DB.QueryRow(ctx, `SELECT r.id,c.provider_id,r.segments,r.campaign_id,COALESCE(r.external_id,0),COALESCE(r.submitted_at,r.created_at) FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id WHERE r.id=$1 AND r.state IN ('submitting','accepted')`, id).Scan(&p.id, &p.owner, &p.segments, &p.campaign, &external, &first)
		if e == pgx.ErrNoRows {
			continue
		}
		if e != nil {
			return e
		}
		if external == 0 && time.Since(first) > 11*time.Hour || external > 0 && time.Since(first) > 47*time.Hour {
			if _, e = s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET state='review',error_code='inquiry_window' WHERE id=$1`, id); e != nil {
				return e
			}
			continue
		}
		pendingItems[id] = p
		inquiries = append(inquiries, sms.Inquiry{Local: id, External: external})
	}
	if len(inquiries) == 0 {
		return nil
	}
	results, e := k.Transport().StatusMany(ctx, inquiries)
	if e != nil {
		return e
	}
	for _, i := range inquiries {
		d, ok := results[i.Local]
		if !ok || d.State == "unknown" {
			_, _ = s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET next_at=clock_timestamp()+interval '1 minute' WHERE id=$1`, i.Local)
			continue
		}
		p := pendingItems[i.Local]
		if e = s.finalize(ctx, p.id, p.owner, p.segments, p.campaign, d); e != nil {
			return e
		}
	}
	return nil
}
