package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/testfixture"
)

func TestRunWorkerPreservesCommittedPushDisposition(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	pool := testfixture.IsolatedPushQueue(t, ctx)
	var e error
	key := identity.NewID("job")
	if e = postgres.InTx(ctx, pool, func(tx pgx.Tx) error {
		return postgres.Enqueue(ctx, tx, "notification.push.device", key, []byte(`{}`), time.Now().Add(-time.Second))
	}); e != nil {
		t.Fatal(e)
	}
	claimCtx, stop := context.WithCancel(ctx)
	defer stop()
	got := make(chan error, 1)
	done := make(chan struct{})
	floor := time.Now().Add(2 * time.Minute)
	go func() {
		defer close(done)
		RunWorker(claimCtx, ctx, pool, map[string]Handler{
			"notification.push.device": func(delivery context.Context, j *postgres.Job) error {
				e := postgres.InTx(delivery, pool, func(tx pgx.Tx) error {
					_, err := postgres.FinishPushTx(delivery, tx, j, postgres.PushOutcome{Code: "push.rate_limited", RetryAt: floor, ExpiresAt: floor.Add(time.Hour)})
					return err
				})
				got <- e
				stop()
				if e != nil {
					return e
				}
				return postgres.ErrPushHandled
			},
		})
	}()
	select {
	case e := <-got:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("worker never invoked")
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("worker failed to drain")
	}
	var state, code string
	var at time.Time
	if e = pool.QueryRow(ctx, `SELECT state,last_error_code,available_at FROM jobs WHERE dedupe_key=$1`, key).Scan(&state, &code, &at); e != nil || state != "queued" || code != "push.rate_limited" || at.Before(floor) {
		t.Fatal(state, code, at, e)
	}
	// Resolve isolated fixture without external sender.
	if _, e = pool.Exec(ctx, `UPDATE jobs SET state='dead' WHERE dedupe_key=$1`, key); e != nil {
		t.Fatal(e)
	}
}
