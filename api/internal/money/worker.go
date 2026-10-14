package money

import (
	"context"
	"log/slog"
	"strconv"
	"time"
)

// Process uses a database session lock across external I/O. Persisted submitting
// states ensure even a crash after remote acceptance cannot cause a blind resend.
func (s *Store) Process(ctx context.Context, kind, id string) error {
	if s.Gateway == nil {
		return ErrUnavailable
	}
	conn, e := s.DB.Acquire(ctx)
	if e != nil {
		return e
	}
	defer conn.Release()
	key := "money-worker:" + kind + ":" + id
	var locked bool
	if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); e != nil {
		return e
	}
	if !locked {
		return nil
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
			_ = conn.Conn().Close(c)
		}
	}()
	switch kind {
	case "payment":
		e = s.processPayment(ctx, id)
	case "outgoing":
		e = s.processOutgoing(ctx, id)
	case "kyc":
		actor, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return err
		}
		e = s.processKYC(ctx, actor)
	default:
		return ErrInvalid
	}
	if e != nil {
		// Only fixed diagnostics are persisted; never upstream errors or payloads.
		switch kind {
		case "payment":
			_, _ = s.DB.Exec(ctx, `UPDATE money_payments SET error_code='verification.pending',updated_at=clock_timestamp() WHERE id=$1 AND state NOT IN ('paid','failed')`, id)
		case "outgoing":
			_, _ = s.DB.Exec(ctx, `UPDATE money_outgoing SET error_code='settlement.pending',updated_at=clock_timestamp() WHERE id=$1 AND state NOT IN ('settled','failed')`, id)
		case "kyc":
			_, _ = s.DB.Exec(ctx, `UPDATE money_kyc SET error_code='identity.pending',updated_at=clock_timestamp() WHERE provider_id::text=$1 AND state='pending'`, id)
		}
	}
	return e
}
func (s *Store) Run(ctx context.Context) {
	if s.Gateway == nil {
		return
	}
	timer := time.NewTicker(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			rows, e := s.DB.Query(ctx, `SELECT 'payment',id FROM money_payments WHERE state IN ('created','ready','verifying','requesting') AND updated_at<clock_timestamp()-interval '10 seconds' UNION ALL SELECT 'outgoing',id FROM money_outgoing WHERE state IN ('created','submitting','pending') AND updated_at<clock_timestamp()-interval '15 seconds' UNION ALL SELECT 'kyc',provider_id::text FROM money_kyc WHERE state='pending' AND updated_at<clock_timestamp()-interval '15 seconds' LIMIT 20`)
			if e != nil {
				continue
			}
			type work struct{ kind, id string }
			items := []work{}
			for rows.Next() {
				var w work
				if rows.Scan(&w.kind, &w.id) == nil {
					items = append(items, w)
				}
			}
			rows.Close()
			for _, w := range items {
				c, cancel := context.WithTimeout(ctx, 25*time.Second)
				e = s.Process(c, w.kind, w.id)
				cancel()
				if e != nil {
					slog.Warn("financial operation awaiting reconciliation", "kind", w.kind, "id", w.id)
				}
			}
		}
	}
}
