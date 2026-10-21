package money

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// Hold the first Process at its session-lock query so a second direct caller
// gets a deterministic opportunity to consume the other small-pool connection.
type workerLockBarrier struct {
	first, second chan struct{}
	release       chan struct{}
	started       atomic.Int32
}

func budgetPool(t *testing.T, size int32) *pgxpool.Pool {
	t.Helper()
	config, err := pgxpool.ParseConfig("postgres://fixture@127.0.0.1:1/fixture")
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns, config.MinConns = size, 0
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestWorkerBudgetBoundsAndCancellation(t *testing.T) {
	for _, size := range []int32{2, 3, 16} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			store := &Store{DB: budgetPool(t, size)}
			for i := 0; i < 3; i++ {
				releases := []func(){}
				for range min(2, int(size)-1) {
					release, err := store.AcquireWorker(context.Background())
					if err != nil {
						t.Fatal(err)
					}
					releases = append(releases, release)
				}
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
				_, err := store.AcquireWorker(ctx)
				cancel()
				for _, release := range releases {
					release()
				}
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("worker exceeded retained-lock capacity: %v", err)
				}
			}
		})
	}
}

func TestDirectWorkerAndReconciliationRejectPoolOne(t *testing.T) {
	store := &Store{DB: budgetPool(t, 1), Gateway: &fakeGateway{}}
	if err := store.Process(context.Background(), "payment", "unused"); !errors.Is(err, ErrWorkerCapacity) {
		t.Fatalf("direct Process did not fail before DB acquisition: %v", err)
	}
	if err := store.Reconcile(context.Background(), "payment", "unused", "operator", "test pool validation"); !errors.Is(err, ErrWorkerCapacity) {
		t.Fatalf("Reconcile did not fail before audit/DB acquisition: %v", err)
	}
}

func TestWorkerBudgetRejectsPoolReplacement(t *testing.T) {
	store := &Store{DB: budgetPool(t, 2)}
	release, err := store.AcquireWorker(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	release()
	store.DB = budgetPool(t, 16)
	if _, err := store.AcquireWorker(context.Background()); !errors.Is(err, ErrWorkerPoolChanged) {
		t.Fatalf("changed pool reused a stale guard: %v", err)
	}
}

func TestPendingWorkIncludesEveryKindUnderPaymentBacklog(t *testing.T) {
	s, customer, provider, _ := fixture(t)
	ctx := context.Background()
	topup(t, s, customer, 100000)
	for range 25 {
		r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
		payment := decode[Payment](t, r, err)
		// These synthetic old payments form a backlog without bypassing or
		// exhausting the unchanged twenty-new-payments-per-hour admission rule.
		if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET created_at=clock_timestamp()-interval '2 hours',updated_at=clock_timestamp()-interval '1 hour' WHERE id=$1`, payment.ID); err != nil {
			t.Fatal(err)
		}
	}
	r, err := s.Refund(ctx, customer, identity.NewID("key"), "50000")
	var out struct {
		Items []Outgoing `json:"items"`
	}
	out = decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, err)
	if _, err := s.DB.Exec(ctx, `UPDATE money_outgoing SET updated_at=clock_timestamp()-interval '1 hour' WHERE id=$1`, out.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	protected, err := s.seal(Identity{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4,state,updated_at) VALUES($1,$2,'9002','pending',clock_timestamp()-interval '1 hour')`, provider, protected); err != nil {
		t.Fatal(err)
	}
	work, err := s.pendingWork(ctx)
	if err != nil || len(work) != 3 {
		t.Fatalf("bounded mixed work missing: %+v %v", work, err)
	}
	for index, kind := range []string{"payment", "outgoing", "kyc"} {
		if work[index].kind != kind {
			t.Fatalf("payment backlog starved %s: %+v", kind, work)
		}
	}
}

func TestIndependentCredentialCallbackHasDeadline(t *testing.T) {
	s, _, _, _ := fixture(t)
	adapter := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) > 15*time.Second || time.Until(deadline) <= 0 {
			t.Error("independent renewal lacks a finite deadline")
		}
		return reply(`{"access_token":"fresh-access","refresh_token":"fresh-refresh","expires_in":432000}`), nil
	})}}
	source := s.TokenSource(identity.NewID("business"), "seed", "seed-refresh", adapter)
	if token, err := source(context.Background()); err != nil || token != "fresh-access" {
		t.Fatalf("independent renewal failed: %q %v", token, err)
	}
}

type timeoutOperationGateway struct {
	Gateway
	poison  string
	started chan struct{}
}

func (g timeoutOperationGateway) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	if id == g.poison {
		if g.started != nil {
			close(g.started)
		}
		<-ctx.Done()
		return "", ctx.Err()
	}
	return g.Gateway.Request(ctx, id, amount, callback)
}

func (g timeoutOperationGateway) Inquiry(ctx context.Context, id string) (ExternalResult, error) {
	if strings.TrimPrefix(id, "refund:") == g.poison {
		if g.started != nil {
			close(g.started)
		}
		<-ctx.Done()
		return ExternalResult{}, ctx.Err()
	}
	return g.Gateway.Inquiry(ctx, id)
}

func TestTimedOutOldestOperationDoesNotStarveLaterWork(t *testing.T) {
	for _, kind := range []string{"payment", "outgoing"} {
		t.Run(kind, func(t *testing.T) {
			s, customer, _, _ := fixture(t)
			ctx := context.Background()
			ids := []string{}
			table := "money_payments"
			wantState := "requesting"
			if kind == "outgoing" {
				table, wantState = "money_outgoing", "pending"
				topup(t, s, customer, 100000)
			}
			for range 2 {
				if kind == "payment" {
					r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
					ids = append(ids, decode[Payment](t, r, err).ID)
				} else {
					r, err := s.Refund(ctx, customer, identity.NewID("key"), "50000")
					out := decode[struct {
						Items []Outgoing `json:"items"`
					}](t, r, err)
					ids = append(ids, out.Items[0].ID)
				}
			}
			var oldest time.Time
			// Suites share an isolated persistent fixture. Prior interrupted runs
			// may leave old work: place only these new rows ahead of that work.
			if err := s.DB.QueryRow(ctx, "SELECT COALESCE(min(updated_at),clock_timestamp())-interval '2 days' FROM "+table).Scan(&oldest); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if _, err := s.DB.Exec(cleanup, "UPDATE "+table+" SET updated_at=clock_timestamp() WHERE id=ANY($1)", ids); err != nil {
					t.Error("restore synthetic scheduling timestamps", err)
				}
			})
			for index, id := range ids {
				at := oldest.AddDate(0, 0, index)
				// Table names are the fixed allowlist above, never external input.
				if _, err := s.DB.Exec(ctx, "UPDATE "+table+" SET updated_at=$2,next_attempt_at=$2 WHERE id=$1", id, at); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "outgoing" {
				if _, err := s.DB.Exec(ctx, `UPDATE money_outgoing SET state='pending',external_id=id WHERE id=ANY($1)`, ids); err != nil {
					t.Fatal(err)
				}
			}
			var createdBefore time.Time
			if err := s.DB.QueryRow(ctx, "SELECT created_at FROM "+table+" WHERE id=$1", ids[0]).Scan(&createdBefore); err != nil {
				t.Fatal(err)
			}
			started := make(chan struct{})
			s.Gateway = timeoutOperationGateway{Gateway: s.Gateway, poison: ids[0], started: started}
			attempt, cancel := context.WithCancel(ctx)
			done := make(chan error, 1)
			go func() { done <- s.Process(attempt, kind, ids[0]) }()
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				cancel()
				t.Fatal("gateway did not start")
			}
			cancel()
			err := <-done
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("timeout poison fixture did not time out: %v", err)
			}
			work, err := s.pendingWork(ctx)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, item := range work {
				if item.kind == kind {
					found = true
					if item.id != ids[1] {
						t.Errorf("timed-out oldest %s starved the later operation: selected %s, want %s", kind, item.id, ids[1])
					}
				}
			}
			if !found {
				t.Errorf("no later %s selected", kind)
			}
			var state string
			var createdAfter time.Time
			if err := s.DB.QueryRow(ctx, "SELECT state,created_at FROM "+table+" WHERE id=$1", ids[0]).Scan(&state, &createdAfter); err != nil || state != wantState || !createdAfter.Equal(createdBefore) {
				t.Fatalf("scheduling changed unknown state or original age: %s %s %v", state, createdAfter, err)
			}
			if kind == "outgoing" {
				checkBalance(t, s, "outgoing:"+ids[0], 50000)
			}
		})
	}
}

func (b *workerLockBarrier) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.Contains(data.SQL, "pg_try_advisory_lock") && len(data.Args) == 1 {
		key, _ := data.Args[0].(string)
		if strings.HasPrefix(key, "money-worker:") {
			switch b.started.Add(1) {
			case 1:
				close(b.first)
			case 2:
				close(b.second)
			}
			select {
			case <-b.release:
			case <-ctx.Done():
			}
		}
	}
	return ctx
}

func (*workerLockBarrier) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestSmallPoolDirectWorkersDoNotRetainEveryConnection(t *testing.T) {
	s, customer, _, _ := fixture(t)
	payments := make([]Payment, 2)
	for i := range payments {
		r, err := s.Purchase(context.Background(), "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
		payments[i] = decode[Payment](t, r, err)
	}
	barrier := &workerLockBarrier{first: make(chan struct{}), second: make(chan struct{}), release: make(chan struct{})}
	config := s.DB.Config()
	config.MaxConns = 2
	config.MinConns = 0
	config.ConnConfig.Tracer = barrier
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	worker := &Store{DB: pool, Gateway: s.Gateway, Origin: s.Origin}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var once sync.Once
	release := func() { once.Do(func() { close(barrier.release) }) }
	defer release()
	results := make(chan error, 2)
	go func() { results <- worker.Process(ctx, "payment", payments[0].ID) }()
	select {
	case <-barrier.first:
	case <-ctx.Done():
		t.Fatal("first worker did not acquire a session connection")
	}
	go func() { results <- worker.Process(ctx, "payment", payments[1].ID) }()
	select {
	case <-barrier.second:
		t.Error("two direct workers retained every connection of a pool of two")
	case <-time.After(250 * time.Millisecond):
	}
	release()
	for range payments {
		if err := <-results; err != nil {
			t.Errorf("small-pool worker did not make bounded progress: %v", err)
		}
	}
}

type waitForHTTPGateway struct {
	Gateway
	httpEntered <-chan struct{}
	calls       atomic.Int32
}

func (g *waitForHTTPGateway) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	g.calls.Add(1)
	select {
	case <-g.httpEntered:
		return g.Gateway.Request(ctx, id, amount, callback)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestSmallPoolWorkerProgressWithIndependentRenewalHTTPAndJobs(t *testing.T) {
	s, customer, _, _ := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
	payment := decode[Payment](t, r, err)
	kind := identity.NewID("job-kind")
	if err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		return postgres.Enqueue(ctx, tx, kind, identity.NewID("job"), []byte(`{}`), time.Now().Add(-time.Second))
	}); err != nil {
		t.Fatal(err)
	}
	barrier := &workerLockBarrier{first: make(chan struct{}), second: make(chan struct{}), release: make(chan struct{})}
	config := s.DB.Config()
	config.MaxConns, config.MinConns = 2, 0
	config.ConnConfig.Tracer = barrier
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	refreshEntered, releaseRefresh := make(chan struct{}), make(chan struct{})
	httpEntered, releaseHTTP := make(chan struct{}), make(chan struct{})
	var refreshOnce, httpOnce, barrierOnce sync.Once
	defer func() {
		refreshOnce.Do(func() { close(releaseRefresh) })
		httpOnce.Do(func() { close(releaseHTTP) })
		barrierOnce.Do(func() { close(barrier.release) })
	}()
	worker := &Store{DB: pool, Key: s.Key, Origin: s.Origin}
	gateway := &waitForHTTPGateway{Gateway: s.Gateway, httpEntered: httpEntered}
	worker.Gateway = gateway
	var refreshes atomic.Int32
	adapter := Vandar{Client: &http.Client{Transport: transport(func(request *http.Request) (*http.Response, error) {
		if refreshes.Add(1) == 1 {
			close(refreshEntered)
		}
		select {
		case <-releaseRefresh:
			return reply(`{"access_token":"fresh","refresh_token":"fresh-refresh","expires_in":432000}`), nil
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
	})}}
	source := worker.TokenSource(identity.NewID("business"), "seed", "refresh", adapter)
	results := make(chan error, 4)
	go func() { _, err := source(ctx); results <- err }()
	select {
	case <-refreshEntered:
	case <-ctx.Done():
		t.Fatal("independent renewal did not retain its connection")
	}
	process := make(chan error, 1)
	go func() { process <- worker.Process(ctx, "payment", payment.ID) }()
	select {
	case <-barrier.first:
	case <-ctx.Done():
		t.Fatal("money worker did not acquire the other pool connection")
	}
	go func() {
		results <- postgres.InTx(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SELECT 1"); err != nil {
				return err
			}
			close(httpEntered)
			select {
			case <-releaseHTTP:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	go func() {
		job, err := postgres.Claim(ctx, pool, []string{kind}, 45*time.Second)
		if err == nil {
			if job == nil {
				err = errors.New("synthetic job not claimed")
			} else {
				err = postgres.Finish(ctx, pool, job, "")
			}
		}
		results <- err
	}()
	go func() { _, err := source(ctx); results <- err }()
	barrierOnce.Do(func() { close(barrier.release) })
	refreshOnce.Do(func() { close(releaseRefresh) })
	select {
	case <-httpEntered:
	case <-ctx.Done():
		t.Fatal("HTTP-sized transaction did not make progress")
	}
	// The retained operation lock plus the HTTP transaction occupy both slots.
	// Process must wait for the spare instead of bypassing the pool's bound.
	if pool.Stat().AcquiredConns() != 2 {
		t.Fatalf("expected worker/HTTP contention within the pool: %+v", pool.Stat())
	}
	httpOnce.Do(func() { close(releaseHTTP) })
	for range 4 {
		if err := <-results; err != nil {
			t.Errorf("mixed small-pool work did not recover: %v", err)
		}
	}
	if err := <-process; err != nil {
		t.Fatal("money operation did not recover", err)
	}
	if refreshes.Load() != 1 || gateway.calls.Load() != 1 {
		t.Fatal("contention duplicated refresh or collection request", refreshes.Load(), gateway.calls.Load())
	}
}
