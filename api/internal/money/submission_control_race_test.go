package money

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

type submissionGateway struct {
	Gateway
	mu                       sync.Mutex
	inquiries, refundSources []string
}

func (g *submissionGateway) Inquiry(ctx context.Context, id string) (ExternalResult, error) {
	g.mu.Lock()
	g.inquiries = append(g.inquiries, id)
	g.mu.Unlock()
	return g.Gateway.Inquiry(ctx, id)
}
func (g *submissionGateway) Refund(ctx context.Context, id, source string, n int64) (ExternalResult, error) {
	g.mu.Lock()
	g.refundSources = append(g.refundSources, source)
	g.mu.Unlock()
	return g.Gateway.Refund(ctx, id, source, n)
}

func additionalOutgoing(t *testing.T, s *Store, out Outgoing) Outgoing {
	t.Helper()
	ctx := context.Background()
	var actor int64
	if err := s.DB.QueryRow(ctx, `SELECT actor_id FROM money_outgoing WHERE id=$1`, out.ID).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if out.Kind == "payout" {
		r, err := s.Withdraw(ctx, actor, identity.NewID("key"), "50000")
		return decode[Outgoing](t, r, err)
	}
	r, err := s.Refund(ctx, actor, identity.NewID("key"), "50000")
	items := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, err)
	return items.Items[0]
}

type submissionTraceKey struct{}
type submissionReadBarrier struct {
	entered, release chan struct{}
	once             sync.Once
}

func (b *submissionReadBarrier) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.HasPrefix(data.SQL, "SELECT kind,realm,state,actor_id") {
		return context.WithValue(ctx, submissionTraceKey{}, true)
	}
	return ctx
}
func (b *submissionReadBarrier) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if ctx.Value(submissionTraceKey{}) == true {
		b.once.Do(func() {
			close(b.entered)
			select {
			case <-b.release:
			case <-ctx.Done():
			}
		})
	}
}

func TestFreezeCommitWinsAgainstAlreadyReadCreatedOperation(t *testing.T) {
	for _, kind := range []string{"refund", "payout"} {
		t.Run(kind, func(t *testing.T) {
			s, out, _ := outgoingFixture(t, kind)
			unfrozenSubmissionControl(t, s)
			barrier := &submissionReadBarrier{entered: make(chan struct{}), release: make(chan struct{})}
			config := s.DB.Config()
			config.ConnConfig.Tracer = barrier
			db, err := pgxpool.NewWithConfig(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(db.Close)
			var release sync.Once
			unblock := func() { release.Do(func() { close(barrier.release) }) }
			t.Cleanup(unblock)
			instance := &Store{DB: db, Key: s.Key, Gateway: s.Gateway}
			result := make(chan error, 1)
			go func() { result <- instance.Process(context.Background(), "outgoing", out.ID) }()
			select {
			case <-barrier.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("worker did not read created row")
			}
			setSubmissionControl(t, s, true)
			unblock()
			select {
			case err := <-result:
				if !errors.Is(err, ErrSubmissionFrozen) {
					t.Fatalf("stale created read bypassed committed freeze: %v", err)
				}
			case <-time.After(6 * time.Second):
				t.Fatal("authorization failed to finish")
			}
			var state string
			if err := s.DB.QueryRow(context.Background(), `SELECT state FROM money_outgoing WHERE id=$1`, out.ID).Scan(&state); err != nil || state != "created" {
				t.Fatalf("freeze lost cutoff: %s %v", state, err)
			}
			if gateway := s.Gateway.(*fakeGateway); gateway.calls != 0 {
				t.Fatalf("freeze sent %d requests", gateway.calls)
			}
			checkBalance(t, s, "outgoing:"+out.ID, 50000)
		})
	}
}

func waitForBlockedControl(t *testing.T, db *pgxpool.Pool, owner uint32) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for {
		var blocked bool
		if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1::integer=ANY(pg_blocking_pids(pid)))`, int64(owner)).Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("freeze did not wait for authorization row owner")
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func TestAuthorizationCommitPrecedesFreezeAndRestartOnlyInquires(t *testing.T) {
	for _, kind := range []string{"refund", "payout"} {
		t.Run(kind, func(t *testing.T) {
			s, out, _ := outgoingFixture(t, kind)
			unfrozenSubmissionControl(t, s)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			state, err := s.SubmissionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := s.DB.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.Background())
			if err = authorizeOutgoingTx(ctx, tx, out.ID); err != nil {
				t.Fatal(err)
			}
			result := make(chan error, 1)
			go func() {
				_, err := s.ChangeSubmissionFreeze(ctx, true, state.Version, identity.NewID("freeze"), "fixture-operator", "Freeze racing durable authorization")
				result <- err
			}()
			waitForBlockedControl(t, s.DB, tx.Conn().PgConn().PID())
			select {
			case err := <-result:
				t.Fatalf("freeze crossed uncommitted authorization: %v", err)
			default:
			}
			if err = tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-result:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal("freeze did not commit after authorization")
			}
			gateway := &submissionGateway{Gateway: s.Gateway}
			restarted := &Store{DB: s.DB, Key: s.Key, Gateway: gateway}
			// No request was sent, but committed authorization is potentially in flight.
			// The fake vendor reports unknown. It must not be replaced by a new send.
			if err = restarted.Process(ctx, "outgoing", out.ID); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("unexpected unknown inquiry result: %v", err)
			}
			expected := out.ID
			if kind == "refund" {
				expected = "refund:" + out.ID
			}
			if len(gateway.inquiries) != 1 || gateway.inquiries[0] != expected || s.Gateway.(*fakeGateway).calls != 0 {
				t.Fatalf("restart did not only inquire original ID: %+v", gateway.inquiries)
			}
			if err = s.DB.QueryRow(ctx, `SELECT state FROM money_outgoing WHERE id=$1`, out.ID).Scan(&expected); err != nil || expected != "submitting" {
				t.Fatalf("unknown authorization changed: %s %v", expected, err)
			}
			checkBalance(t, s, "outgoing:"+out.ID, 50000)
		})
	}
}

func TestFrozenOutgoingInquirySettlesOriginalIdentityAndConservesFunds(t *testing.T) {
	for _, kind := range []string{"refund", "payout"} {
		t.Run(kind, func(t *testing.T) {
			s, out, payment := outgoingFixture(t, kind)
			unfrozenSubmissionControl(t, s)
			fake := s.Gateway.(*fakeGateway)
			fake.outState = "partial"
			gateway := &submissionGateway{Gateway: fake}
			s.Gateway = gateway
			ctx := context.Background()
			if err := s.Process(ctx, "outgoing", out.ID); err != nil {
				t.Fatal(err)
			}
			setSubmissionControl(t, s, true)
			for range 2 {
				if err := s.Process(ctx, "outgoing", out.ID); err != nil {
					t.Fatal(err)
				}
			}
			expected := out.ID
			if kind == "refund" {
				expected = "refund:" + out.ID
				if len(gateway.refundSources) != 1 || gateway.refundSources[0] != "bank:"+payment {
					t.Fatalf("changed original refund source: %+v", gateway.refundSources)
				}
			}
			if fake.calls != 1 || len(gateway.inquiries) != 1 || gateway.inquiries[0] != expected {
				t.Fatalf("duplicate/changed identity: calls=%d inquiries=%+v", fake.calls, gateway.inquiries)
			}
			checkBalance(t, s, "outgoing:"+out.ID, 0)
			var state string
			var settled, returned, entries, total int64
			if err := s.DB.QueryRow(ctx, `SELECT state,settled_rial,returned_rial FROM money_outgoing WHERE id=$1`, out.ID).Scan(&state, &settled, &returned); err != nil || state != "partial" || settled != 25000 || returned != 25000 {
				t.Fatalf("bad partial settlement: %s %d %d %v", state, settled, returned, err)
			}
			if err := s.DB.QueryRow(ctx, `SELECT count(*),COALESCE(sum(amount),0) FROM money_transfers WHERE id IN ($1,$2)`, "settle:"+out.ID, "release:"+out.ID).Scan(&entries, &total); err != nil || entries != 2 || total != 50000 {
				t.Fatalf("duplicate/unbalanced settlement: %d %d %v", entries, total, err)
			}
			if kind == "refund" {
				var available int64
				if err := s.DB.QueryRow(ctx, `SELECT available FROM money_lots WHERE payment_id=$1`, payment).Scan(&available); err != nil || available != 175000 {
					t.Fatalf("source lot not returned exactly once: %d %v", available, err)
				}
			}
		})
	}
}

type unavailableSubmissionControl struct{}

func (unavailableSubmissionControl) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.HasPrefix(data.SQL, "SELECT frozen,version,changed_at FROM money_submission_control") {
		<-ctx.Done()
	}
	return ctx
}
func (unavailableSubmissionControl) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {
}

func TestUnavailableControlPreservesFairInquirySelection(t *testing.T) {
	for _, mode := range []string{"frozen", "missing", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			s, out, _ := outgoingFixture(t, "refund")
			unfrozenSubmissionControl(t, s)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := s.Process(ctx, "outgoing", out.ID); err != nil {
				t.Fatal(err)
			}
			created := additionalOutgoing(t, s, out)
			var oldest time.Time
			if err := s.DB.QueryRow(ctx, `SELECT COALESCE(min(updated_at),clock_timestamp())-interval '2 days' FROM money_outgoing`).Scan(&oldest); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DB.Exec(ctx, `UPDATE money_outgoing SET updated_at=$2,next_attempt_at=$2 WHERE id=$1`, created.ID, oldest); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DB.Exec(ctx, `UPDATE money_outgoing SET updated_at=$2,next_attempt_at=$2 WHERE id=$1`, out.ID, oldest.Add(24*time.Hour)); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if _, err := s.DB.Exec(context.Background(), `UPDATE money_outgoing SET updated_at=clock_timestamp() WHERE id=ANY($1)`, []string{created.ID, out.ID}); err != nil {
					t.Error(err)
				}
			})
			selection := s
			switch mode {
			case "frozen":
				setSubmissionControl(t, s, true)
			case "missing":
				state, err := s.SubmissionState(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = s.DB.Exec(ctx, `DELETE FROM money_submission_control WHERE singleton`); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if _, err := s.DB.Exec(context.Background(), `INSERT INTO money_submission_control(singleton,frozen,version,changed_at) VALUES(true,$1,$2,$3)`, state.Frozen, state.Version, state.ChangedAt); err != nil {
						t.Error(err)
					}
				})
				if err = s.Process(ctx, "outgoing", created.ID); !errors.Is(err, ErrUnavailable) {
					t.Fatalf("missing control authorized new request: %v", err)
				}
				if _, err = s.DB.Exec(ctx, `UPDATE money_outgoing SET updated_at=$2,next_attempt_at=$2 WHERE id=$1`, created.ID, oldest); err != nil {
					t.Fatal(err)
				}
			case "timeout":
				config := s.DB.Config()
				config.ConnConfig.Tracer = unavailableSubmissionControl{}
				db, err := pgxpool.NewWithConfig(ctx, config)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(db.Close)
				selection = &Store{DB: db, Key: s.Key, Gateway: s.Gateway}
			}
			work, err := selection.pendingWork(ctx)
			if err != nil || ctx.Err() != nil {
				t.Fatalf("control failure canceled independent selection: %v %v", err, ctx.Err())
			}
			found := false
			for _, item := range work {
				if item.kind == "outgoing" {
					found = true
					if item.id != out.ID {
						t.Fatalf("paused created row crowded out inquiry: %s want %s", item.id, out.ID)
					}
				}
			}
			if !found {
				t.Fatal("submitted inquiry missing")
			}
			if err := selection.Process(ctx, "outgoing", out.ID); err != nil {
				t.Fatalf("control failure blocked existing inquiry: %v", err)
			}
			if s.Gateway.(*fakeGateway).calls != 1 {
				t.Fatal("control mode created a replacement request")
			}
		})
	}
}
