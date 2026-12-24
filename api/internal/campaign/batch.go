package campaign

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
)

// Claim only the recipient about to be sent. A crash or timeout leaves
// untouched recipients queued and uncertain submissions available for inquiry.
func (s *Store) DispatchBatch(ctx context.Context, ids []int64) error {
	k, ok := s.Sender.(Kavenegar)
	if !ok || !s.canSubmit() {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var failures error
	for _, id := range ids[:min(len(ids), 200)] {
		if ctx.Err() != nil {
			return errors.Join(failures, ctx.Err())
		}
		if err := s.dispatchRecipient(ctx, k, id); err != nil {
			failures = errors.Join(failures, err)
		}
	}
	return failures
}

func (s *Store) dispatchRecipient(ctx context.Context, k Kavenegar, id int64) error {
	if !s.canSubmit() {
		return nil
	}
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
	key := fmt.Sprintf("sms-worker:%d", id)
	var got bool
	if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&got); e != nil || !got {
		return e
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, err := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); err != nil {
			_ = conn.Conn().Close(c)
		}
	}()
	var owner int64
	var segments int
	var campaign, client, text string
	var phone, body []byte
	var eligible bool
	tx, e := conn.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	e = tx.QueryRow(ctx, `SELECT c.provider_id,r.segments,r.campaign_id,r.client_id,r.message,r.phone_cipher,r.body_cipher,
 COALESCE(p.consent AND NOT p.opted_out AND NOT sc.archived AND sc.phone_key=r.phone_key AND NOT c.cancelled AND NOT EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=r.phone_key),false)
 FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id JOIN shop_clients sc ON sc.id=r.client_id LEFT JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=r.phone_key
 WHERE r.id=$1 AND r.state='queued' AND r.next_at<=clock_timestamp() FOR UPDATE OF r`, id).Scan(&owner, &segments, &campaign, &client, &text, &phone, &body, &eligible)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	if !eligible {
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		return s.finalize(ctx, id, owner, segments, campaign, Delivery{State: "rejected"})
	}
	plain, e := s.Identity.ReadContact(phone)
	if e != nil {
		return e
	}
	if len(body) > 0 {
		text, e = s.Identity.ReadSMS("campaign:"+campaign+":"+client, body)
		if e != nil {
			return e
		}
	}
	if k.Control != nil {
		if e = k.Control.CanSend(ctx, "campaign", segments); e != nil {
			return e
		}
		if e = k.Control.Authorize(ctx, tx, "campaign", id, owner, segments); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, `INSERT INTO sms_batches(id,purpose,local_ids) VALUES($1,'campaign',$2)`, identity.NewID("batch"), []int64{id}); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, `UPDATE sms_recipients SET state='submitting',submitted_at=clock_timestamp(),attempts=attempts+1,next_at=clock_timestamp()+interval '30 seconds' WHERE id=$1`, id); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	d, e := k.Send(ctx, id, plain, text)
	if e != nil {
		return e
	}
	return s.finalize(ctx, id, owner, segments, campaign, d)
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
