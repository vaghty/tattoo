// Package jobs dispatches only registered durable work in the API process.
package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/postgres"
)

type Handler func(context.Context, *postgres.Job) error

// Run deliberately leaves unknown job kinds untouched during compatible rolling
// releases. Handlers must be idempotent by job/domain operation ID: a lease
// cannot guarantee exactly-once external delivery after a process crash.
func Run(ctx context.Context, pool *pgxpool.Pool, handlers map[string]Handler) {
	RunWorker(ctx, ctx, pool, handlers)
}

func RunWorker(claims, attempts context.Context, pool *pgxpool.Pool, handlers map[string]Handler) {
	kinds := make([]string, 0, len(handlers))
	for kind := range handlers {
		kinds = append(kinds, kind)
	}
	if len(kinds) == 0 {
		return
	}
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-claims.Done():
			return
		case <-timer.C:
		}
		claim, cancelClaim := context.WithTimeout(claims, 5*time.Second)
		job, err := postgres.Claim(claim, pool, kinds, 45*time.Second)
		cancelClaim()
		if err != nil {
			if claims.Err() == nil {
				slog.Error("job claim failed")
			}
			continue
		}
		if job == nil {
			continue
		}
		if claims.Err() != nil {
			return
		}
		delivery, cancel := context.WithTimeout(attempts, 20*time.Second)
		err = invoke(delivery, handlers[job.Kind], job)
		cancel()
		if attempts.Err() != nil {
			return
		} // Lease expiry safely recovers interrupted work.
		if job.Kind == "notification.push.device" {
			// A committed push disposition includes the fenced job state change.
			// If the result could not be persisted after I/O, do not shorten its
			// recovery lease with the generic retry schedule.
			if errors.Is(err, postgres.ErrPushHandled) {
				continue
			}
			if errors.Is(err, postgres.ErrPushOutcomeUnpersisted) {
				slog.Warn("push outcome could not be persisted", "job_id", job.ID)
				continue
			}
		}
		code := ""
		if err != nil {
			code = "job.delivery_failed"
		}
		ack, ackCancel := context.WithTimeout(attempts, 5*time.Second)
		err = postgres.Finish(ack, pool, job, code)
		ackCancel()
		if err != nil {
			slog.Warn("job acknowledgment failed", "job_id", job.ID)
		}
	}
}

func invoke(ctx context.Context, h Handler, job *postgres.Job) (err error) {
	defer func() {
		if recover() != nil {
			err = context.Canceled
		}
	}()
	return h(ctx, job)
}
