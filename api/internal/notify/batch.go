package notify

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
)

// Claim each notice immediately before I/O, leaving untouched work queued
// on shutdown. Recovery owns all previously submitted local IDs.
func (s *Store) Batch(ctx context.Context, ids []int64) error {
	if !s.Enabled || len(ids) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := s.process(ctx, id, true); err != nil {
			if _, dbErr := s.Money.DB.Exec(ctx, `UPDATE sms_notices SET next_at=clock_timestamp()+interval '1 minute' WHERE id=$1 AND state='queued'`, id); dbErr != nil {
				return dbErr
			}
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
		if external == 0 && time.Since(first) > 11*time.Hour || external > 0 && time.Since(first) > 47*time.Hour {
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
