package money

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Check before scheduling metadata or audit-driven state transitions change.
// processPayment independently verifies order, owner and amount before I/O.
func (s *Store) admitOperation(ctx context.Context, kind, id string) error {
	if !s.subscriptionOnly {
		return nil
	}
	if kind != "payment" {
		return ErrUnavailable
	}
	var allowed bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM money_payments WHERE id=$1 AND purpose='subscription' AND realm='provider' AND booking_id IS NULL AND quantity=0)`, id).Scan(&allowed); err != nil {
		return err
	}
	if !allowed {
		return ErrUnavailable
	}
	return nil
}

// Process uses a database session lock across external I/O. Persisted submitting
// states ensure even a crash after remote acceptance cannot cause a blind resend.
func (s *Store) Process(ctx context.Context, kind, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := s.admitOperation(ctx, kind, id); err != nil {
		return err
	}
	release, e := s.AcquireWorker(ctx)
	if e != nil {
		return e
	}
	defer release()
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
	// Record scheduling progress before remote I/O, on the connection already
	// holding the operation lock. A deadline can prevent the later error update;
	// it must not leave one poison row perpetually first in its kind. This changes
	// no state, created_at, original external identity, or reserved amount.
	if e = recordAttempt(ctx, conn, kind, id); e != nil {
		return e
	}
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
	if e == nil {
		return nil
	}
	return classifyWorkerFailure(ctx, kind, id, e, func(ctx context.Context, query, id string) error {
		_, err := conn.Exec(ctx, query, id)
		return err
	})
}

var errWorkerClassification = errors.New("financial operation classification could not be persisted")

const workerClassificationTimeout = time.Second

// Classify a failed attempt while its existing advisory lock is still held.
// The attempt deadline can already have elapsed, so this is a fresh, short
// budget used only for one local write, never for another vendor request.
func classifyWorkerFailure(ctx context.Context, kind, id string, operationErr error, exec func(context.Context, string, string) error) error {
	var query string
	if errors.Is(operationErr, ErrConflict) {
		const update = " SET state='review',error_code='external.mismatch' WHERE "
		const guard = " AND state NOT IN ('paid','failed','settled','partial','verified','rejected')"
		switch kind {
		case "payment":
			query = "UPDATE money_payments" + update + "id=$1" + guard
		case "outgoing":
			query = "UPDATE money_outgoing" + update + "id=$1" + guard
		case "kyc":
			query = "UPDATE money_kyc" + update + "provider_id::text=$1" + guard
		}
	} else {
		switch kind {
		case "payment":
			query = `UPDATE money_payments SET error_code='verification.pending',updated_at=clock_timestamp() WHERE id=$1 AND state NOT IN ('paid','failed','review')`
		case "outgoing":
			query = `UPDATE money_outgoing SET error_code='settlement.pending',updated_at=clock_timestamp() WHERE id=$1 AND state NOT IN ('settled','partial','failed','review')`
		case "kyc":
			query = `UPDATE money_kyc SET error_code='identity.pending',updated_at=clock_timestamp() WHERE provider_id::text=$1 AND state='pending'`
		}
	}
	if query == "" {
		return operationErr
	}

	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), workerClassificationTimeout)
	defer cancel()
	if err := exec(persist, query, id); err != nil {
		// Do not return or log driver errors, which may contain row details.
		return errors.Join(operationErr, errWorkerClassification)
	}
	return operationErr
}

func recordAttempt(ctx context.Context, conn *pgxpool.Conn, kind, id string) error {
	switch kind {
	case "payment":
		_, err := conn.Exec(ctx, `UPDATE money_payments SET updated_at=clock_timestamp(),attempts=attempts+1,next_attempt_at=clock_timestamp()+make_interval(secs=>LEAST(900,10*power(2,LEAST(attempts,6)))+mod(abs(hashtext(id )::bigint),7)) WHERE id=$1 AND (state IN ('created','ready','verifying','requesting') OR (state='review' AND token IS NOT NULL))`, id)
		return err
	case "outgoing":
		_, err := conn.Exec(ctx, `UPDATE money_outgoing SET updated_at=clock_timestamp(),attempts=attempts+1,next_attempt_at=clock_timestamp()+make_interval(secs=>LEAST(900,10*power(2,LEAST(attempts,6)))+mod(abs(hashtext(id )::bigint),7)) WHERE id=$1 AND state IN ('created','submitting','pending')`, id)
		return err
	case "kyc":
		actor, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return err
		}
		_, err = conn.Exec(ctx, `UPDATE money_kyc SET updated_at=clock_timestamp(),attempts=attempts+1,next_attempt_at=clock_timestamp()+make_interval(secs=>LEAST(900,15*power(2,LEAST(attempts,6)))) WHERE provider_id=$1 AND state='pending'`, actor)
		return err
	default:
		return ErrInvalid
	}
}

// Wake coalesces local scheduling hints into one bounded slot. The durable
// database queue remains authoritative; periodic scans recover restarts and
// work committed by another process. No request owns the admitted attempt.
func (s *Store) Wake() {
	select {
	case s.wakeChannel() <- struct{}{}:
	default:
	}
}

func (s *Store) wakeChannel() chan struct{} {
	s.workerWakeOnce.Do(func() { s.workerWake = make(chan struct{}, 1) })
	return s.workerWake
}

type pendingOperation struct{ kind, id string }

// Each kind gets one oldest eligible item before another batch can be chosen.
// A backlog of collection payments must not hide outgoing or KYC inquiry work.
func (s *Store) pendingWork(ctx context.Context) ([]pendingOperation, error) {
	if s.subscriptionOnly {
		var id string
		err := s.DB.QueryRow(ctx, `SELECT COALESCE((SELECT id FROM money_payments
 WHERE purpose='subscription' AND realm='provider' AND booking_id IS NULL AND quantity=0
 AND (state IN ('created','ready','verifying','requesting') OR (state='review' AND token IS NOT NULL))
 AND next_attempt_at<=clock_timestamp() AND (state='created' OR updated_at<clock_timestamp()-interval '10 seconds')
 ORDER BY updated_at,id LIMIT 1),'')`).Scan(&id)
		if err != nil || id == "" {
			return nil, err
		}
		return []pendingOperation{{kind: "payment", id: id}}, nil
	}
	// This snapshot only avoids paused rows crowding out inquiries. Permission
	// is rechecked under the control row lock by the authorization transaction.
	// A failed/slow control read must not cancel the independent inquiry query.
	control, cancelControl := context.WithTimeout(ctx, 500*time.Millisecond)
	state, controlErr := s.SubmissionState(control)
	cancelControl()
	allowCreated := controlErr == nil && !state.Frozen
	rows, err := s.DB.Query(ctx, `SELECT kind,id FROM (
 SELECT 'payment' AS kind,id,0 AS priority FROM (
  SELECT id FROM money_payments WHERE (state IN ('created','ready','verifying','requesting') OR (state='review' AND token IS NOT NULL)) AND next_attempt_at<=clock_timestamp() AND (state='created' OR updated_at<clock_timestamp()-interval '10 seconds') ORDER BY updated_at,id LIMIT 1
 ) payments
 UNION ALL
 SELECT 'outgoing',id,1 FROM (
  SELECT id FROM money_outgoing
  WHERE (state IN ('submitting','pending') OR (state='created' AND ($1 OR (
    kind='refund' AND created_at<=clock_timestamp()-make_interval(secs=>$2::int)
  )))) AND next_attempt_at<=clock_timestamp() AND updated_at<clock_timestamp()-interval '15 seconds'
  ORDER BY updated_at,id LIMIT 1
 ) outgoing
 UNION ALL
 SELECT 'kyc',id,2 FROM (
  SELECT provider_id::text AS id FROM money_kyc WHERE state='pending' AND next_attempt_at<=clock_timestamp() AND updated_at<clock_timestamp()-interval '15 seconds' ORDER BY updated_at,provider_id LIMIT 1
 ) kyc
 ) work ORDER BY priority`, allowCreated, refundLifetimeSeconds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]pendingOperation, 0, 3)
	for rows.Next() {
		var item pendingOperation
		if err := rows.Scan(&item.kind, &item.id); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Run(ctx context.Context) {
	s.RunWorker(ctx, ctx)
}

// RunWorker stops selecting when claims is cancelled while an already admitted
// attempt retains its separate finite context until completion or forced drain.
func (s *Store) RunWorker(claims, attempts context.Context) {
	if s.Gateway == nil {
		return
	}
	timer := time.NewTicker(3 * time.Second)
	defer timer.Stop()
	wake := s.wakeChannel()
	s.Wake()
	for {
		select {
		case <-claims.Done():
			return
		case <-timer.C:
		case <-wake:
		}
		if claims.Err() != nil {
			return
		}
		query, cancelQuery := context.WithTimeout(claims, 5*time.Second)
		items, e := s.pendingWork(query)
		cancelQuery()
		if e != nil {
			continue
		}
		for _, w := range items {
			if claims.Err() != nil {
				return
			}
			c, cancel := context.WithTimeout(attempts, 25*time.Second)
			e = s.Process(c, w.kind, w.id)
			cancel()
			if e != nil {
				slog.Warn("financial operation awaiting reconciliation", "kind", w.kind, "id", w.id,
					"classification_write_failed", errors.Is(e, errWorkerClassification))
			}
		}
		if len(items) > 0 {
			// Drain eligible work in fair batches without waiting a tick per
			// payment. recordAttempt preserves retry deadlines before I/O.
			s.Wake()
		}
	}
}
