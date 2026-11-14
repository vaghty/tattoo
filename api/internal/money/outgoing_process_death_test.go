package money

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

const outgoingDeathBarrier = "barbers-outgoing-death-barrier"

type outgoingDeathConfig struct {
	ID, Kind, Stage, Vendor, Expected string
}

// The parent kills the real test worker. Nothing here starts the application,
// changes production code, or simulates process death by returning an error.
func TestOutgoingProcessDeath(t *testing.T) {
	for _, kind := range []string{"refund", "payout"} {
		for _, stage := range []string{"before-authorization", "before-http", "after-acceptance"} {
			t.Run(kind+"/"+stage, func(t *testing.T) {
				s, out, payment := outgoingFixture(t, kind)
				unfrozenSubmissionControl(t, s)
				before := readOutgoingDeathSnapshot(t, s, out.ID, payment)
				if before.state != "created" || before.reserved != 50000 || before.transfers != 1 || before.transferred != 50000 {
					t.Fatalf("unexpected reserved fixture: %+v", before)
				}
				other := outgoingDeathOtherActor(t, s, before.realm)
				assertOutgoingDeathVisibility(t, s, out.ID, before.realm, before.actor, other)
				vendor := newOutgoingDeathVendor(t, kind, out.ID, payment, stage == "after-acceptance")
				config := outgoingDeathConfig{ID: out.ID, Kind: kind, Stage: stage, Vendor: vendor.server.URL}
				worker := startOutgoingDeathHelper(t, config)
				ready := worker.output.barrier
				if stage == "after-acceptance" {
					ready = vendor.acceptedSignal
				}
				worker.awaitBarrier(t, ready)
				assertOutgoingDeathLock(t, s, out.ID, false)
				setSubmissionControl(t, s, true)
				wantState := "submitting"
				if stage == "before-authorization" {
					wantState = "created"
				}
				assertOutgoingDeathReserved(t, s, out.ID, payment, before, wantState)
				worker.killAndWait(t)
				assertOutgoingDeathLock(t, s, out.ID, true)
				assertOutgoingDeathReserved(t, s, out.ID, payment, before, wantState)
				posts := 0
				if stage == "after-acceptance" {
					posts = 1
				}
				vendor.assertCalls(t, posts, 0)

				config.Stage = "recover"
				switch stage {
				case "before-authorization":
					config.Expected = "frozen"
				case "before-http":
					config.Expected = "unknown"
				}
				startOutgoingDeathHelper(t, config).waitSuccess(t)
				if stage == "after-acceptance" {
					assertOutgoingDeathSettled(t, s, out.ID, payment, before)
					// A second independently constructed process cannot post the
					// same settlement or source return again while frozen.
					startOutgoingDeathHelper(t, config).waitSuccess(t)
				} else {
					assertOutgoingDeathReserved(t, s, out.ID, payment, before, wantState)
				}
				setSubmissionControl(t, s, false)
				if stage == "before-authorization" {
					config.Expected = ""
					startOutgoingDeathHelper(t, config).waitSuccess(t)
					pending := readOutgoingDeathSnapshot(t, s, out.ID, payment)
					wantExternal := out.ID
					if kind == "refund" {
						wantExternal = "remote:" + out.ID
					}
					if pending.state != "pending" || pending.external != wantExternal || pending.reserved != before.reserved || pending.owner != before.owner || pending.lot != before.lot || pending.transfers != 1 {
						t.Fatalf("safe unsent restart did not retain its reservation: %+v", pending)
					}
				}
				startOutgoingDeathHelper(t, config).waitSuccess(t)
				if stage == "before-http" {
					// Authorization is an unknown-outcome boundary even though
					// this fake vendor has no accepted request. Do not invent a
					// rejection or resend merely because admission resumed.
					assertOutgoingDeathReserved(t, s, out.ID, payment, before, "submitting")
					vendor.assertCalls(t, 0, 2)
				} else {
					assertOutgoingDeathSettled(t, s, out.ID, payment, before)
					startOutgoingDeathHelper(t, config).waitSuccess(t)
					assertOutgoingDeathSettled(t, s, out.ID, payment, before)
					vendor.assertCalls(t, 1, 1)
				}
				assertOutgoingDeathVisibility(t, s, out.ID, before.realm, before.actor, other)
				assertOutgoingDeathLock(t, s, out.ID, true)
			})
		}
	}
}

// Only the explicitly selected current test binary enters this helper. Its
// transport has no path to a real vendor, including redirects or proxy fallback.
func TestOutgoingProcessDeathHelper(t *testing.T) {
	raw := os.Getenv("BARBERS_OUTGOING_DEATH_HELPER")
	if raw == "" {
		return
	}
	var config outgoingDeathConfig
	if err := json.Unmarshal([]byte(raw), &config); err != nil || config.ID == "" || (config.Kind != "refund" && config.Kind != "payout") {
		t.Fatal("invalid outgoing test helper configuration")
	}
	endpoint, err := url.Parse(config.Vendor)
	if err != nil || endpoint.Scheme != "http" || !net.ParseIP(endpoint.Hostname()).IsLoopback() || endpoint.Port() == "" || endpoint.User != nil || endpoint.Path != "" || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		t.Fatal("outgoing helper requires the parent loopback vendor")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	poolConfig, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("invalid isolated fixture configuration")
	}
	// The parent suite already uses this isolated fixture. Refuse any other
	// database rather than silently targeting a default PostgreSQL database.
	if (poolConfig.ConnConfig.Database != "barbers_test" && poolConfig.ConnConfig.Database != "barbers_test_adminfinal" && poolConfig.ConnConfig.Database != "barbers_test_commerce") || poolConfig.ConnConfig.User != "barbers_test" || poolConfig.ConnConfig.Host != "127.0.0.1" || (poolConfig.ConnConfig.Port != 15432 && poolConfig.ConnConfig.Port != 25432) {
		t.Fatal("outgoing helper requires the isolated barbers_test fixture on 15432 or 25432")
	}
	poolConfig.MaxConns, poolConfig.MinConns = 2, 0
	if config.Stage == "before-authorization" {
		poolConfig.ConnConfig.Tracer = outgoingDeathAuthorizationBarrier{}
	}
	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wire := &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: time.Second}).DialContext}
	defer wire.CloseIdleConnections()
	adapter := Vandar{Business: "crash-fixture", AccessToken: "synthetic-token", RefundAmountUnit: "rial", Client: &http.Client{
		Timeout: 12 * time.Second,
		Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Scheme != "https" || r.URL.Host != "api.vandar.io" {
				return nil, errors.New("outgoing test transport denied non-fixture endpoint")
			}
			local := r.Clone(r.Context())
			address := *r.URL
			address.Scheme, address.Host = endpoint.Scheme, endpoint.Host
			local.URL, local.Host = &address, endpoint.Host
			return wire.RoundTrip(local)
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	var gateway Gateway = adapter
	if config.Stage == "before-http" {
		gateway = outgoingDeathBeforeHTTP{Gateway: adapter}
	}
	store := &Store{DB: db, Key: bytes.Repeat([]byte{5}, 32), Gateway: gateway}
	err = store.Process(ctx, "outgoing", config.ID)
	if config.Stage != "recover" {
		t.Fatalf("worker returned instead of remaining at its kill barrier: %v", err)
	}
	switch config.Expected {
	case "frozen":
		if !errors.Is(err, ErrSubmissionFrozen) {
			t.Fatalf("frozen created recovery: %v", err)
		}
	case "unknown":
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf("unknown authorized recovery: %v", err)
		}
	default:
		if err != nil {
			t.Fatal(err)
		}
	}
	if db.Config().MaxConns != 2 || db.Stat().TotalConns() > 2 || db.Stat().AcquiredConns() != 0 {
		t.Fatal("test worker exceeded or retained its two-connection pool")
	}
}

type outgoingDeathAuthorizationBarrier struct{}

func (outgoingDeathAuthorizationBarrier) TraceQueryStart(ctx context.Context, _ *pgx.Conn, query pgx.TraceQueryStartData) context.Context {
	if query.SQL == "SELECT frozen FROM money_submission_control WHERE singleton FOR UPDATE" {
		outgoingDeathWaitForKill()
	}
	return ctx
}
func (outgoingDeathAuthorizationBarrier) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {
}

type outgoingDeathBeforeHTTP struct{ Gateway }

func (outgoingDeathBeforeHTTP) Payout(context.Context, string, int64, Identity) (ExternalResult, error) {
	outgoingDeathWaitForKill()
	return ExternalResult{}, errors.New("unreachable test barrier")
}
func (outgoingDeathBeforeHTTP) Refund(context.Context, string, string, int64) (ExternalResult, error) {
	outgoingDeathWaitForKill()
	return ExternalResult{}, errors.New("unreachable test barrier")
}
func outgoingDeathWaitForKill() {
	fmt.Println(outgoingDeathBarrier)
	select {} // Parent SIGKILL is required; cancellation cannot mimic death.
}

type outgoingDeathOutput struct {
	mu      sync.Mutex
	data    bytes.Buffer
	pending string
	barrier chan struct{}
	once    sync.Once
}

func (out *outgoingDeathOutput) Write(p []byte) (int, error) {
	out.mu.Lock()
	defer out.mu.Unlock()
	out.data.Write(p)
	out.pending += string(p)
	for {
		line, rest, ok := strings.Cut(out.pending, "\n")
		if !ok {
			break
		}
		out.pending = rest
		if line == outgoingDeathBarrier {
			out.once.Do(func() { close(out.barrier) })
		}
	}
	return len(p), nil
}
func (out *outgoingDeathOutput) String() string {
	out.mu.Lock()
	defer out.mu.Unlock()
	return out.data.String()
}

type outgoingDeathProcess struct {
	cmd    *exec.Cmd
	ctx    context.Context
	wait   chan error
	output *outgoingDeathOutput
	reaped bool
}

func startOutgoingDeathHelper(t *testing.T, config outgoingDeathConfig) *outgoingDeathProcess {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	worker := &outgoingDeathProcess{ctx: ctx, wait: make(chan error, 1), output: &outgoingDeathOutput{barrier: make(chan struct{})}}
	worker.cmd = exec.CommandContext(ctx, executable, "-test.run=^TestOutgoingProcessDeathHelper$", "-test.count=1")
	worker.cmd.Env = append(os.Environ(), "BARBERS_OUTGOING_DEATH_HELPER="+string(raw))
	worker.cmd.Stdout, worker.cmd.Stderr = worker.output, worker.output
	if err = worker.cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	go func() { worker.wait <- worker.cmd.Wait() }()
	t.Cleanup(func() {
		defer cancel()
		if !worker.reaped {
			_ = worker.cmd.Process.Kill()
			select {
			case <-worker.wait:
				worker.reaped = true
			case <-time.After(3 * time.Second):
				t.Error("outgoing test helper could not be reaped")
			}
		}
	})
	return worker
}
func (worker *outgoingDeathProcess) awaitBarrier(t *testing.T, ready <-chan struct{}) {
	t.Helper()
	select {
	case <-ready:
	case err := <-worker.wait:
		worker.reaped = true
		t.Fatalf("helper exited before its kill barrier: %v\n%s", err, worker.output.String())
	case <-worker.ctx.Done():
		t.Fatalf("helper did not reach its kill barrier\n%s", worker.output.String())
	}
}
func (worker *outgoingDeathProcess) killAndWait(t *testing.T) {
	t.Helper()
	if worker.ctx.Err() != nil {
		t.Fatal("test helper deadline expired before the deliberate kill")
	}
	if err := worker.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-worker.wait:
		worker.reaped = true
		status, ok := worker.cmd.ProcessState.Sys().(syscall.WaitStatus)
		if err == nil || !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
			t.Fatalf("helper did not die from SIGKILL: %v\n%s", err, worker.output.String())
		}
	case <-time.After(3 * time.Second):
		t.Fatal("killed outgoing helper was not reaped")
	}
}
func (worker *outgoingDeathProcess) waitSuccess(t *testing.T) {
	t.Helper()
	select {
	case err := <-worker.wait:
		worker.reaped = true
		if err != nil || !worker.cmd.ProcessState.Success() {
			t.Fatalf("restarted helper failed: %v\n%s", err, worker.output.String())
		}
	case <-worker.ctx.Done():
		t.Fatalf("restarted outgoing helper exceeded its deadline\n%s", worker.output.String())
	}
}

type outgoingDeathVendor struct {
	mu             sync.Mutex
	server         *httptest.Server
	kind, id, paid string
	posts, reads   int
	accepted       bool
	block          bool
	acceptedSignal chan struct{}
	acceptedOnce   sync.Once
	problems       []string
}

func newOutgoingDeathVendor(t *testing.T, kind, id, payment string, block bool) *outgoingDeathVendor {
	t.Helper()
	vendor := &outgoingDeathVendor{kind: kind, id: id, paid: payment, block: block, acceptedSignal: make(chan struct{})}
	vendor.server = httptest.NewServer(http.HandlerFunc(vendor.serveHTTP))
	t.Cleanup(vendor.server.Close)
	return vendor
}
func (vendor *outgoingDeathVendor) serveHTTP(w http.ResponseWriter, r *http.Request) {
	vendor.mu.Lock()
	problem := ""
	if r.Header.Get("Authorization") != "Bearer synthetic-token" {
		problem = "missing synthetic authorization"
	}
	if r.Method == http.MethodPost {
		var body struct {
			TrackID       string `json:"track_id"`
			PaymentNumber string `json:"payment_number"`
			Amount        int64  `json:"amount"`
			IBAN          string `json:"iban"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			problem = "invalid synthetic submission JSON"
		} else if vendor.kind == "payout" {
			if r.URL.Path != "/v3/business/crash-fixture/settlement/store" || body.TrackID != vendor.id || body.Amount != 5000 || body.IBAN != "IR820540102680020817909002" {
				problem = "changed payout identity, amount or destination"
			}
		} else if r.URL.Path != "/v3/business/crash-fixture/transaction/bank:"+vendor.paid+"/refund" || body.PaymentNumber != vendor.id || body.Amount != 50000 {
			problem = "changed refund identity, original payment or amount"
		}
		vendor.posts++
		vendor.accepted = problem == ""
		if problem != "" {
			vendor.problems = append(vendor.problems, problem)
		}
		vendor.acceptedOnce.Do(func() { close(vendor.acceptedSignal) })
		vendor.mu.Unlock()
		if problem != "" {
			http.Error(w, "invalid synthetic submission", http.StatusBadRequest)
			return
		}
		if vendor.block {
			<-r.Context().Done() // Accepted remotely, response never reaches worker.
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": 1, "data": map[string]any{"results": []map[string]string{{"id": "remote:" + vendor.id}}}})
		return
	}
	if r.Method != http.MethodGet {
		problem = "unexpected synthetic vendor method"
	} else if vendor.kind == "payout" {
		if r.URL.Path != "/v4/business/crash-fixture/settlement/"+vendor.id || r.URL.RawQuery != "" {
			problem = "changed payout inquiry identity"
		}
	} else if r.URL.Path != "/v4/business/crash-fixture/settlement" || r.URL.Query().Get("per_page") != "100" || r.URL.Query().Get("page") != "1" || r.URL.Query().Get("order") != "desc" {
		problem = "changed refund inquiry route"
	}
	vendor.reads++
	if problem != "" {
		vendor.problems = append(vendor.problems, problem)
	}
	accepted := vendor.accepted
	vendor.mu.Unlock()
	rows := []map[string]any{}
	if vendor.kind == "refund" {
		// A different accepted refund must not resolve this original identity.
		rows = append(rows, map[string]any{"status": "DONE", "amount": "50000", "payment_number": "foreign-" + vendor.id, "type": "refund"})
	}
	if accepted {
		for _, state := range []string{"DONE", "RETURNED"} {
			rows = append(rows, map[string]any{"transaction_id": vendor.id + ":" + state, "iban": "IR820540102680020817909002", "status": state, "amount": "25000", "wage": "0", "payment_number": vendor.id, "type": vendor.kind})
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"track_id": vendor.id, "has_more": false, "settlements": rows}})
}
func (vendor *outgoingDeathVendor) assertCalls(t *testing.T, posts, reads int) {
	t.Helper()
	vendor.mu.Lock()
	defer vendor.mu.Unlock()
	if vendor.posts != posts || vendor.reads != reads || len(vendor.problems) != 0 {
		t.Fatalf("vendor identity/call mismatch: posts=%d want=%d inquiries=%d want=%d problems=%v", vendor.posts, posts, vendor.reads, reads, vendor.problems)
	}
}

type outgoingDeathSnapshot struct {
	realm, state, external                                                 string
	actor, reserved, owner, lot, settled, returned, transfers, transferred int64
}

func readOutgoingDeathSnapshot(t *testing.T, s *Store, id, payment string) outgoingDeathSnapshot {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var snap outgoingDeathSnapshot
	if err := s.DB.QueryRow(ctx, `SELECT realm,actor_id,state,COALESCE(external_id,''),settled_rial,returned_rial FROM money_outgoing WHERE id=$1`, id).Scan(&snap.realm, &snap.actor, &snap.state, &snap.external, &snap.settled, &snap.returned); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, "outgoing:"+id).Scan(&snap.reserved); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, Account(snap.realm, snap.actor)).Scan(&snap.owner); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT available FROM money_lots WHERE payment_id=$1`, payment).Scan(&snap.lot); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*),COALESCE(sum(amount),0) FROM money_transfers WHERE reference=$1`, id).Scan(&snap.transfers, &snap.transferred); err != nil {
		t.Fatal(err)
	}
	var net int64
	if err := s.DB.QueryRow(ctx, `SELECT COALESCE(sum(balance),0) FROM money_accounts`).Scan(&net); err != nil || net != 0 {
		t.Fatalf("journal conservation failed: %d %v", net, err)
	}
	return snap
}
func assertOutgoingDeathReserved(t *testing.T, s *Store, id, payment string, before outgoingDeathSnapshot, state string) {
	t.Helper()
	after := readOutgoingDeathSnapshot(t, s, id, payment)
	if after.realm != before.realm || after.actor != before.actor || after.state != state || after.external != "" || after.reserved != before.reserved || after.owner != before.owner || after.lot != before.lot || after.settled != 0 || after.returned != 0 || after.transfers != before.transfers || after.transferred != before.transferred {
		t.Fatalf("uncertain outgoing changed funds/identity: before=%+v after=%+v", before, after)
	}
}
func assertOutgoingDeathSettled(t *testing.T, s *Store, id, payment string, before outgoingDeathSnapshot) {
	t.Helper()
	after := readOutgoingDeathSnapshot(t, s, id, payment)
	wantLot := before.lot
	if before.realm == "customer" {
		wantLot += 25000
	}
	if after.realm != before.realm || after.actor != before.actor || after.state != "partial" || after.reserved != 0 || after.owner != before.owner+25000 || after.lot != wantLot || after.settled != 25000 || after.returned != 25000 || after.transfers != 3 || after.transferred != 100000 {
		t.Fatalf("partial settlement/source return not exactly once: before=%+v after=%+v", before, after)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var correct int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_transfers WHERE (id=$1 AND debit=$3 AND credit='system:clearing' AND amount=25000) OR (id=$2 AND debit=$3 AND credit=$4 AND amount=25000)`, "settle:"+id, "release:"+id, "outgoing:"+id, Account(before.realm, before.actor)).Scan(&correct); err != nil || correct != 2 {
		t.Fatalf("immutable settlement/release rows changed: %d %v", correct, err)
	}
}

func assertOutgoingDeathLock(t *testing.T, s *Store, id string, available bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := s.DB.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	for {
		var acquired bool
		if err = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, "money-worker:outgoing:"+id).Scan(&acquired); err != nil {
			t.Fatal(err)
		}
		if acquired {
			if _, err = conn.Exec(ctx, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, "money-worker:outgoing:"+id); err != nil {
				t.Fatal(err)
			}
		}
		if acquired == available {
			return
		}
		if !available {
			t.Fatal("helper reached barrier without owning the original operation lock")
		}
		select {
		case <-ctx.Done():
			t.Fatal("dead process retained the original operation lock")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func outgoingDeathOtherActor(t *testing.T, s *Store, realm string) int64 {
	t.Helper()
	table := "customers"
	if realm == "provider" {
		table = "providers"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	nonce := identity.NewID("other")
	var actor int64
	if err := s.DB.QueryRow(ctx, `INSERT INTO `+table+`(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$3,'other fixture') RETURNING id`, nonce, []byte(nonce), []byte("encrypted-fixture")).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	return actor
}
func assertOutgoingDeathVisibility(t *testing.T, s *Store, id, realm string, actor, other int64) {
	t.Helper()
	opposite := "provider"
	if realm == "provider" {
		opposite = "customer"
	}
	for _, check := range []struct {
		realm string
		actor int64
		want  bool
	}{{realm, actor, true}, {realm, other, false}, {opposite, actor, false}} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		wallet, err := s.Wallet(ctx, check.realm, check.actor)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, out := range wallet.Outgoing {
			found = found || out.ID == id
		}
		foundEntry := false
		for _, entry := range wallet.Transactions {
			foundEntry = foundEntry || entry.Reference == id
		}
		if found != check.want || foundEntry != check.want {
			t.Fatalf("outgoing owner/realm visibility changed: realm=%s actor=%d outgoing=%v journal=%v", check.realm, check.actor, found, foundEntry)
		}
	}
}
