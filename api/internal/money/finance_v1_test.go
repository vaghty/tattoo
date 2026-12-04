package money

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestProviderPurchasedFundsNeverBecomeIncome(t *testing.T) {
	s, _, provider, _ := fixture(t)
	ctx := context.Background()
	r, e := s.Purchase(ctx, "provider", provider, identity.NewID("key"), PurchaseInput{Amount: "100000"})
	p := decode[Payment](t, r, e)
	for range 2 {
		if e = s.Process(ctx, "payment", p.ID); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, SpendingAccount("provider", provider), 100000)
	w, e := s.Wallet(ctx, "provider", provider)
	if e != nil || w.Available != "0" || w.Spending != "100000" {
		t.Fatal(w, e)
	}
	s.SMSEnabled = true
	if _, e = s.BuySMS(ctx, provider, identity.NewID("key"), 3); e != nil {
		t.Fatal(e)
	}
	checkBalance(t, s, SpendingAccount("provider", provider), 70000)
	r, e = s.RefundWallet(ctx, "provider", provider, identity.NewID("key"), "70000")
	out := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, e)
	if len(out.Items) != 1 {
		t.Fatal(out)
	}
	s.Gateway.(*fakeGateway).outState = "failed"
	for range 2 {
		if e = s.Process(ctx, "outgoing", out.Items[0].ID); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, SpendingAccount("provider", provider), 70000)
	w, e = s.Wallet(ctx, "provider", provider)
	if e != nil || w.Available != "0" || w.Outgoing[0].Returned != "70000" {
		t.Fatal(w, e)
	}
	if _, e = s.RefundWallet(ctx, "customer", provider, identity.NewID("key"), "70000"); !errors.Is(e, ErrFunds) {
		t.Fatal("cross-realm funds", e)
	}
}
func TestUnknownTokenNeverResendsAndRecoveredTokenVerifies(t *testing.T) {
	s, c, _, _ := fixture(t)
	ctx := context.Background()
	sim := Simulator{DB: s.DB}
	s.Gateway = sim
	r, e := s.Purchase(ctx, "customer", c, identity.NewID("key"), PurchaseInput{Amount: "100000"})
	p := decode[Payment](t, r, e)
	_, e = s.DB.Exec(ctx, `INSERT INTO money_simulator(id,kind,amount,reference,fault) VALUES($1,'payment',100000,$2,'timeout_after_accept')`, p.ID, "sim:"+p.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Process(ctx, "payment", p.ID); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if e = s.Process(ctx, "payment", p.ID); e != nil {
		t.Fatal(e)
	}
	var calls int
	var state string
	if e = s.DB.QueryRow(ctx, `SELECT calls FROM money_simulator WHERE id=$1`, p.ID).Scan(&calls); e != nil || calls != 2 {
		t.Fatal(calls, e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, p.ID).Scan(&state); e != nil || state != "review" {
		t.Fatal(state, e)
	}
	if e = s.AttachToken(ctx, p.ID, "sim:"+p.ID, "test-operator", "recovered merchant token"); e != nil {
		t.Fatal(e)
	}
	if e = sim.Control(ctx, p.ID, "settled"); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e = s.Process(ctx, "payment", p.ID); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, Account("customer", c), 100000)
}
func TestTransferReplayMustMatchOriginal(t *testing.T) {
	s, _, _, _ := fixture(t)
	id := identity.NewID("transfer")
	ctx := context.Background()
	post := func(n int64) error {
		return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error { return Transfer(ctx, tx, id, "system:clearing", "system:sms", n, "test", id) })
	}
	if e := post(10); e != nil {
		t.Fatal(e)
	}
	if e := post(10); e != nil {
		t.Fatal(e)
	}
	if e := post(20); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
}
func TestJalaliBirthdayBoundaries(t *testing.T) {
	now := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		s  string
		ok bool
	}{{"1403/12/30", true}, {"1402/12/30", false}, {"1404/07/31", false}, {"1404/06/31", true}, {"1405/12/01", false}, {"1405/07/29", true}, {"1499/01/01", false}, {"1370/01/01", true}, {"1404/00/01", false}, {"1404/1/01", false}} {
		if got := ValidBirthday(tc.s, now); got != tc.ok {
			t.Errorf("%s: %t want %t", tc.s, got, tc.ok)
		}
	}
}
func TestStrictAmountsAndOverflow(t *testing.T) {
	for _, v := range []scalar{"+10", "10.", "1e3", "true", "null", "-1", "9223372036854775808"} {
		if _, e := exactRial(v); e == nil {
			t.Errorf("accepted %q", v)
		}
	}
	for _, v := range []scalar{"1.01", "922337203685477581", "-1"} {
		if _, e := tomanRial(v); e == nil {
			t.Errorf("accepted toman %q", v)
		}
	}
	n, e := tomanRial("100.100")
	if e != nil || n != 1001 {
		t.Fatal(n, e)
	}
	_, e = settlementResult([]settlementRow{{ID: "same", Amount: "1000", Status: "DONE"}, {ID: "same", Amount: "1000", Status: "DONE"}}, "id")
	if !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
}
func TestShahkarExplicitMismatchAndMissingKYCResult(t *testing.T) {
	v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/shahkar") {
			res := reply(`{"code":"UNMATCHED","data":{"status":"UNMATCHED"}}`)
			res.StatusCode = 400
			return res, nil
		}
		return reply(`{"data":{}}`), nil
	})}}
	ok, e := v.CheckIdentityStage(context.Background(), "id", "mobile", Identity{Mobile: "+989121234567"})
	if e != nil || ok {
		t.Fatal(ok, e)
	}
	_, e = v.CheckIdentityStage(context.Background(), "id", "identity", Identity{})
	if !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
func TestStatementImportIsExactIdempotentAndDoesNotMint(t *testing.T) {
	s, _, _, _ := fixture(t)
	ctx := context.Background()
	business := identity.NewID("merchant")
	v := Vandar{Business: business, Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			t.Fatal("GET body")
		}
		if r.URL.Query().Get("start_after") != "" {
			return reply(`{"status":1,"has_more":false,"data":[]}`), nil
		}
		return reply(`{"status":1,"has_more":false,"data":[{"id":123,"amount":"100.1","wage":"0.1","status":1,"factorNumber":"unknown","payment_number":null,"mobile":"SENSITIVE"}]}`), nil
	})}}
	for _, refresh := range []bool{false, false, true, true} {
		if e := s.ImportStatement(ctx, v, refresh); e != nil {
			t.Fatal(e)
		}
	}
	var n, fee, count int64
	var evidence string
	if e := s.DB.QueryRow(ctx, `SELECT amount_rial,fee_rial FROM money_statement_items WHERE business=$1`, business).Scan(&n, &fee); e != nil || n != 1001 || fee != 1 {
		t.Fatal(n, fee, e)
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*),min(observation::text) FROM money_statement_evidence WHERE business=$1`, business).Scan(&count, &evidence); e != nil || count != 1 || strings.Contains(evidence, "SENSITIVE") {
		t.Fatal(count, evidence, e)
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_transfers WHERE reference='unknown'`).Scan(&count); e != nil || count != 0 {
		t.Fatal(count, e)
	}
}

type stagedGateway struct {
	Gateway
	calls           map[string]int
	identityFailure error
}

func (g *stagedGateway) CheckIdentityStage(_ context.Context, _ string, stage string, _ Identity) (bool, error) {
	g.calls[stage]++
	if stage == "identity" && g.calls[stage] == 1 && g.identityFailure != nil {
		return false, g.identityFailure
	}
	if stage == "iban" && g.calls[stage] == 1 {
		return false, &GatewayError{Status: 502, Cause: ErrUnavailable}
	}
	return true, nil
}
func TestKYCStageRetryKeepsSuccessfulEvidence(t *testing.T) {
	s, _, p, _ := fixture(t)
	ctx := context.Background()
	g := &stagedGateway{Gateway: s.Gateway, calls: map[string]int{}}
	s.Gateway = g
	raw, e := s.seal(Identity{Mobile: "+989121234567"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4) VALUES($1,$2,'0000')`, p, raw); e != nil {
		t.Fatal(e)
	}
	if e = s.Process(ctx, "kyc", fmt.Sprint(p)); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if e = s.Process(ctx, "kyc", fmt.Sprint(p)); e != nil {
		t.Fatal(e)
	}
	if g.calls["identity"] != 1 || g.calls["iban"] != 2 || g.calls["mobile"] != 1 {
		t.Fatal(g.calls)
	}
	var state string
	if e = s.DB.QueryRow(ctx, `SELECT state FROM money_kyc WHERE provider_id=$1`, p).Scan(&state); e != nil || state != "verified" {
		t.Fatal(state, e)
	}
}

func TestKYCStageKeepsOnlyAmbiguousRequestsForReview(t *testing.T) {
	tests := []struct {
		name        string
		failure     error
		wantState   string
		wantCode    string
		wantOutcome string
		wantError   bool
	}{
		{"not sent", errors.Join(errGatewayNotSent, ErrUnavailable), "pending", "identity.pending", "", true},
		{"unknown vendor response", ErrUnavailable, "review", "identity.unknown", "requesting", true},
		{"merchant forbidden", &GatewayError{Status: 403, Cause: ErrUnavailable}, "review", "identity.gateway_attention", "requesting", true},
		{"definitive mismatch", ErrIdentityMismatch, "rejected", "identity_mismatch", "mismatch", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, provider, _ := fixture(t)
			ctx := context.Background()
			g := &stagedGateway{Gateway: s.Gateway, calls: map[string]int{}, identityFailure: tt.failure}
			s.Gateway = g
			protected, err := s.seal(Identity{Mobile: "+989121234567"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.DB.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4) VALUES($1,$2,'0000')`, provider, protected); err != nil {
				t.Fatal(err)
			}
			if err := s.Process(ctx, "kyc", fmt.Sprint(provider)); (err != nil) != tt.wantError {
				t.Fatalf("unexpected worker error: %v", err)
			}
			var state, code, outcome string
			if err := s.DB.QueryRow(ctx, `SELECT state,error_code,coalesce(checks->>'identity','') FROM money_kyc WHERE provider_id=$1`, provider).Scan(&state, &code, &outcome); err != nil {
				t.Fatal(err)
			}
			if state != tt.wantState || code != tt.wantCode || outcome != tt.wantOutcome {
				t.Fatalf("unexpected outcome: %s %s %s", state, code, outcome)
			}
		})
	}
}

func TestRefundScanResumesOnePageWithoutLosingPrincipal(t *testing.T) {
	s, c, _, _ := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 100000)
	r, e := s.Refund(ctx, c, identity.NewID("key"), "100000")
	out := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, e).Items[0]
	if e = s.authorizeOutgoing(ctx, out.ID); e != nil {
		t.Fatal(e)
	}
	pages := []string{}
	v := Vandar{Business: "scan-fixture", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if r.URL.Query().Get("created_at_to") == "" {
			t.Fatal("unbounded history")
		}
		if page == "1" {
			return reply(`{"data":{"has_more":true,"settlements":[{"transaction_id":"foreign","payment_number":"other","type":"refund","amount":"50","status":"DONE"}]}}`), nil
		}
		return reply(fmt.Sprintf(`{"data":{"has_more":false,"settlements":[{"transaction_id":"one","payment_number":%q,"type":"refund","amount":"50000","status":"DONE"},{"transaction_id":"two","payment_number":%q,"type":"refund","amount":"50000","status":"RETURNED"}]}}`, out.ID, out.ID)), nil
	})}}
	s.Gateway = v
	if e = s.Process(ctx, "outgoing", out.ID); e != nil {
		t.Fatal(e)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 100000)
	// A new store models process restart; progress lives in PostgreSQL.
	restarted := &Store{DB: s.DB, Key: s.Key, Gateway: v}
	if e = restarted.Process(ctx, "outgoing", out.ID); e != nil {
		t.Fatal(e)
	}
	if fmt.Sprint(pages) != "[1 2]" {
		t.Fatal(pages)
	}
	checkBalance(t, s, Account("customer", c), 50000)
	checkBalance(t, s, "outgoing:"+out.ID, 0)
}
func TestPayoutInquiryRejectsMissingOrDuplicateChildren(t *testing.T) {
	for _, rows := range []string{`[{"amount":"50000","status":"DONE","iban":"IRfixture"}]`, `[{"transaction_id":1,"amount":"25000","status":"DONE","iban":"IRfixture"},{"transaction_id":1,"amount":"25000","status":"DONE","iban":"IRfixture"}]`} {
		v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			return reply(`{"data":{"track_id":"id","settlements":` + rows + `}}`), nil
		})}}
		if _, e := v.Inquiry(context.Background(), "id"); !errors.Is(e, ErrConflict) {
			t.Fatal(e)
		}
	}
}

func TestCancelQueuedRefundRestoresLotsAndCannotCancelSubmitted(t *testing.T) {
	s, c, _, _ := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 100000)
	create := func() Outgoing {
		r, e := s.Refund(ctx, c, identity.NewID("key"), "50000")
		return decode[struct {
			Items []Outgoing `json:"items"`
		}](t, r, e).Items[0]
	}
	out := create()
	key := identity.NewID("key")
	for range 2 {
		if _, e := s.CancelOutgoing(ctx, "customer", c, key, out.ID); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, Account("customer", c), 100000)
	out = create()
	if e := s.authorizeOutgoing(ctx, out.ID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.CancelOutgoing(ctx, "customer", c, identity.NewID("key"), out.ID); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 50000)
}
func TestConcurrentRefundBurstCannotOverspend(t *testing.T) {
	s, c, _, _ := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 100000)
	results := make(chan error, 24)
	for range 24 {
		go func() { _, e := s.Refund(ctx, c, identity.NewID("key"), "10000"); results <- e }()
	}
	succeeded := 0
	for range 24 {
		e := <-results
		if e == nil {
			succeeded++
		} else if !errors.Is(e, ErrFunds) {
			t.Fatal(e)
		}
	}
	if succeeded != 10 {
		t.Fatal(succeeded)
	}
	checkBalance(t, s, Account("customer", c), 0)
	var reserved int64
	if e := s.DB.QueryRow(ctx, `SELECT sum(amount) FROM money_outgoing WHERE realm='customer' AND actor_id=$1`, c).Scan(&reserved); e != nil || reserved != 100000 {
		t.Fatal(reserved, e)
	}
}
func TestMerchantQuotaSharedAcrossStores(t *testing.T) {
	s, _, _, _ := fixture(t)
	other := &Store{DB: s.DB}
	scope := identity.NewID("quota")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	done := make(chan error, 6)
	for i := range 6 {
		store := s
		if i%2 == 1 {
			store = other
		}
		go func() { done <- store.GatewayQuota(scope)(ctx, "POST") }()
	}
	for range 6 {
		if e := <-done; e != nil {
			t.Fatal(e)
		}
	}
	if time.Since(start) < 590*time.Millisecond {
		t.Fatal("merchant quota was not shared")
	}
}

func TestAuditedReviewRecheckNeverResubmits(t *testing.T) {
	s, c, _, _ := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 100000)
	r, e := s.Refund(ctx, c, identity.NewID("key"), "100000")
	out := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, e).Items[0]
	if e = s.Process(ctx, "outgoing", out.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE money_outgoing SET state='review' WHERE id=$1`, out.ID); e != nil {
		t.Fatal(e)
	}
	if e = s.Reconcile(ctx, "outgoing", out.ID, "test-operator", "review original vendor evidence"); e != nil {
		t.Fatal(e)
	}
	if s.Gateway.(*fakeGateway).calls != 1 {
		t.Fatal("review created replacement payout")
	}
	checkBalance(t, s, "outgoing:"+out.ID, 0)
	var audits int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE resource_id=$1 AND action='money.reconcile.outgoing'`, out.ID).Scan(&audits); e != nil || audits != 1 {
		t.Fatal(audits, e)
	}
}
