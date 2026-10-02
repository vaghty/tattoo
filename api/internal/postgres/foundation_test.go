package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/migrations"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is required for real Postgres acceptance")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err = migrations.Apply(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestMigrationsConcurrentAndRepeat(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := migrations.Apply(ctx, pool); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if err := migrations.Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil || count < 1 {
		t.Fatal("missing migrations", err)
	}
}

func TestAtomicIdempotencyAndRollback(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprint(time.Now().UnixNano())
	c := Command{Realm: "customer", ActorID: "cus_test_" + suffix, Operation: "test.create", Key: "operation-" + suffix, Body: []byte(`{"value":1}`)}
	calls := 0
	fn := func(tx pgx.Tx) (Result, error) {
		calls++
		if err := Enqueue(ctx, tx, "test.event", c.Key, json.RawMessage(`{"event":"created"}`), time.Now()); err != nil {
			return Result{}, err
		}
		return Result{Status: 201, Body: json.RawMessage(`{"id":"test_record"}`)}, nil
	}
	first, err := Execute(ctx, pool, c, fn)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Execute(ctx, pool, c, fn)
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != again.Status || calls != 1 {
		t.Fatal("replay executed twice")
	}
	var got map[string]string
	if err = json.Unmarshal(again.Body, &got); err != nil || got["id"] != "test_record" {
		t.Fatal("replay lost result")
	}
	changed := c
	changed.Body = []byte(`{"value":2}`)
	if _, err = Execute(ctx, pool, changed, fn); !errors.Is(err, ErrKeyReused) {
		t.Fatal("body reuse accepted", err)
	}
	failed := c
	failed.Key += "rollback"
	expected := errors.New("business guard failed")
	_, err = Execute(ctx, pool, failed, func(tx pgx.Tx) (Result, error) {
		if err := Enqueue(ctx, tx, "test.event", failed.Key, json.RawMessage(`{}`), time.Now()); err != nil {
			return Result{}, err
		}
		return Result{}, expected
	})
	if !errors.Is(err, expected) {
		t.Fatal(err)
	}
	var n int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE dedupe_key=$1", failed.Key).Scan(&n); err != nil || n != 0 {
		t.Fatal("rollback leaked outbox", err)
	}
	if _, err = Execute(ctx, pool, failed, func(pgx.Tx) (Result, error) { return Result{Status: 201, Body: json.RawMessage(`{}`)}, nil }); err != nil {
		t.Fatal("rollback poisoned key", err)
	}
	// Same logical key in another principal/realm is a distinct operation.
	other := c
	other.Realm = "provider"
	if _, err = Execute(ctx, pool, other, func(pgx.Tx) (Result, error) { return Result{Status: 201, Body: json.RawMessage(`{}`)}, nil }); err != nil {
		t.Fatal("realm leaked", err)
	}
}

func TestConcurrentCommandIsInFlight(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	c := Command{Realm: "provider", ActorID: "prv_test", Operation: "test.race", Key: "race-" + fmt.Sprint(time.Now().UnixNano()), Body: []byte(`{}`)}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := Execute(ctx, pool, c, func(pgx.Tx) (Result, error) {
			close(started)
			<-release
			return Result{201, json.RawMessage(`{}`)}, nil
		})
		done <- err
	}()
	<-started
	_, err := Execute(ctx, pool, c, func(pgx.Tx) (Result, error) { t.Error("concurrent duplicate executed"); return Result{}, nil })
	close(release)
	if !errors.Is(err, ErrInFlight) {
		t.Fatal("expected in-flight", err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
}

func TestLeaseRecoveryFencingAndDeadLetter(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	kind := "test.lease." + fmt.Sprint(time.Now().UnixNano())
	if err := InTx(ctx, pool, func(tx pgx.Tx) error { return Enqueue(ctx, tx, kind, kind, json.RawMessage(`{}`), time.Now()) }); err != nil {
		t.Fatal(err)
	}
	first, err := Claim(ctx, pool, []string{kind}, time.Second)
	if err != nil || first == nil {
		t.Fatal("claim", err)
	}
	second, err := Claim(ctx, pool, []string{kind}, time.Second)
	if err != nil || second != nil {
		t.Fatal("two owners of live lease", err)
	}
	// Simulate database time crossing a killed worker's lease; no wall-clock sleep.
	if _, err = pool.Exec(ctx, "UPDATE jobs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1", first.ID); err != nil {
		t.Fatal(err)
	}
	recovered, err := Claim(ctx, pool, []string{kind}, time.Minute)
	if err != nil || recovered == nil {
		t.Fatal("not recovered", err)
	}
	if err = Finish(ctx, pool, first, ""); !errors.Is(err, ErrLeaseLost) {
		t.Fatal("stale lease accepted", err)
	}
	if _, err = pool.Exec(ctx, "UPDATE jobs SET max_attempts=attempts WHERE id=$1", recovered.ID); err != nil {
		t.Fatal(err)
	}
	if err = Finish(ctx, pool, recovered, "job.delivery_failed"); err != nil {
		t.Fatal(err)
	}
	if err = Replay(ctx, pool, recovered.ID, "adm_test", "fixture recovery", "req_test"); err != nil {
		t.Fatal(err)
	}
	final, err := Claim(ctx, pool, []string{kind}, time.Minute)
	if err != nil || final == nil {
		t.Fatal(err)
	}
	if err = Finish(ctx, pool, final, ""); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM audit_entries WHERE resource_id=$1 AND action='job.replay'", fmtID(first.ID)).Scan(&n); err != nil || n != 1 {
		t.Fatal("missing replay audit", err)
	}
	if _, err = pool.Exec(ctx, "DELETE FROM audit_entries WHERE resource_id=$1", fmtID(first.ID)); err == nil {
		t.Fatal("audit was mutable")
	}
}

func TestFinalAttemptCrashBecomesDead(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	kind := "test.crash." + fmt.Sprint(time.Now().UnixNano())
	if err := InTx(ctx, pool, func(tx pgx.Tx) error { return Enqueue(ctx, tx, kind, kind, json.RawMessage(`{}`), time.Now()) }); err != nil {
		t.Fatal(err)
	}
	j, err := Claim(ctx, pool, []string{kind}, time.Second)
	if err != nil || j == nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, "UPDATE jobs SET max_attempts=attempts,lease_until=clock_timestamp()-interval '1 second' WHERE id=$1", j.ID); err != nil {
		t.Fatal(err)
	}
	next, err := Claim(ctx, pool, []string{kind}, time.Second)
	if err != nil || next != nil {
		t.Fatal("unexpected claim", err)
	}
	var state string
	if err = pool.QueryRow(ctx, "SELECT state FROM jobs WHERE id=$1", j.ID).Scan(&state); err != nil || state != "dead" {
		t.Fatal("final crash stranded", state, err)
	}
}
