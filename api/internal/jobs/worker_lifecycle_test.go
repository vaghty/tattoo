package jobs

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/migrations"
)

func TestRunWorkerStopsClaimsAndAcknowledgesAdmittedJob(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	kind := identity.NewID("job-kind")
	if err := postgres.InTx(ctx, pool, func(tx pgx.Tx) error {
		for range 2 {
			if err := postgres.Enqueue(ctx, tx, kind, identity.NewID("job"), []byte(`{}`), time.Now().Add(-time.Second)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	claims, stopClaims := context.WithCancel(ctx)
	attempts, cancelAttempts := context.WithTimeout(ctx, 5*time.Second)
	entered := make(chan context.Context, 2)
	finish := make(chan struct{})
	var once sync.Once
	var calls atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		RunWorker(claims, attempts, pool, map[string]Handler{kind: func(delivery context.Context, _ *postgres.Job) error {
			calls.Add(1)
			select {
			case entered <- delivery:
			default:
			}
			select {
			case <-finish:
				return nil
			case <-delivery.Done():
				return delivery.Err()
			}
		}})
	}()
	t.Cleanup(func() { stopClaims(); once.Do(func() { close(finish) }); cancelAttempts(); <-done })
	var admitted context.Context
	select {
	case admitted = <-entered:
	case <-attempts.Done():
		t.Fatal("job worker did not admit fixture work")
	}
	stopClaims()
	if admitted.Err() != nil {
		t.Fatal("claim cancellation killed admitted job")
	}
	once.Do(func() { close(finish) })
	select {
	case <-done:
	case <-attempts.Done():
		t.Fatal("job worker did not finish acknowledgment and stop")
	}
	var complete, queued int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE state='complete'),count(*) FILTER (WHERE state='queued') FROM jobs WHERE kind=$1`, kind).Scan(&complete, &queued); err != nil {
		t.Fatal(err)
	}
	if complete != 1 || queued != 1 || calls.Load() != 1 {
		t.Fatalf("drain lost acknowledgment or claimed another job: %d complete %d queued %d handlers", complete, queued, calls.Load())
	}
}
