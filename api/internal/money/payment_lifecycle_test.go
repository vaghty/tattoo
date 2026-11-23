package money

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

// Worker timing tests own a fresh schema so unrelated fixture backlogs cannot
// change their scheduling or be processed by this test's synthetic gateway.
func paymentLifecycleFixture(t *testing.T) (*Store, int64, int64, string) {
	t.Helper()
	return isolatedPaymentFixture(t, migrations.Apply)
}

func isolatedPaymentFixture(t *testing.T, install func(context.Context, *pgxpool.Pool) error) (*Store, int64, int64, string) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	base, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Close)
	schemaName := "money_lifecycle_" + identity.NewID("schema")
	schema := pgx.Identifier{schemaName}.Sanitize()
	if _, err = base.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := base.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Host == "" {
		t.Fatal("isolated lifecycle fixture requires a PostgreSQL URL")
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	t.Setenv("TEST_DATABASE_URL", parsed.String())
	s, customer, provider, business := fixtureWithSchema(t, install)
	var actualSchema string
	if err = s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&actualSchema); err != nil || actualSchema != schemaName {
		t.Fatalf("lifecycle fixture did not select its isolated schema: %v", err)
	}
	return s, customer, provider, business
}

func TestWorkerIssuesFreshPaymentPromptlyAfterCommit(t *testing.T) {
	s, customer, _, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	finish := make(chan struct{})
	gateway := &admittedRequestGateway{Gateway: s.Gateway, entered: make(chan context.Context, 1), requestIDs: make(chan string, 1), finish: finish}
	s.Gateway = gateway
	claims, stopClaims := context.WithCancel(ctx)
	attempts, cancelAttempts := context.WithTimeout(ctx, 8*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); s.RunWorker(claims, attempts) }()
	var once sync.Once
	t.Cleanup(func() {
		stopClaims()
		once.Do(func() { close(finish) })
		cancelAttempts()
		<-done
	})
	request, cancelRequest := context.WithCancel(ctx)
	start := time.Now()
	result, err := s.Purchase(request, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
	payment := decode[Payment](t, result, err)
	// Closing the HTTP request after commit must not cancel its worker attempt.
	cancelRequest()
	select {
	case admitted := <-gateway.entered:
		if admitted.Err() != nil {
			t.Fatal("request cancellation reached worker")
		}
		if admittedID := <-gateway.requestIDs; admittedID != payment.ID {
			t.Fatal("worker admitted another payment instead of the committed invoice")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("fresh committed payment waited for the old age/tick delay")
	}
	var state string
	if err := s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, payment.ID).Scan(&state); err != nil || state != "requesting" {
		t.Fatal("request was not committed before external I/O", state, err)
	}
	once.Do(func() { close(finish) })
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for {
		current, err := s.Payment(ctx, "customer", customer, payment.ID)
		if err != nil {
			t.Fatal(err)
		}
		if current.State == "ready" {
			if !strings.HasPrefix(current.Redirect, "https://ipg.vandar.io/v4/") {
				t.Fatal("unexpected gateway URL", current.Redirect)
			}
			t.Logf("fresh payment ready after %s", time.Since(start))
			break
		}
		select {
		case <-deadline.C:
			t.Fatal("worker did not persist the issued token")
		case <-time.After(10 * time.Millisecond):
		}
	}
	stopClaims()
	<-done
	if gateway.calls.Load() != 1 {
		t.Fatal("issued duplicate tokens", gateway.calls.Load())
	}
	checkBalance(t, s, Account("customer", customer), 0)
}

func TestRefundDefiniteDeclineReleasesReservationExactlyOnce(t *testing.T) {
	s, customer, _, _ := fixture(t)
	payment := topup(t, s, customer, 100000)
	ctx := context.Background()
	result, err := s.Refund(ctx, customer, identity.NewID("key"), "50000")
	outgoing := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, result, err).Items[0]
	calls := 0
	s.Gateway = Vandar{Business: "fixture", RefundAmountUnit: "rial", Client: &http.Client{Transport: transport(func(request *http.Request) (*http.Response, error) {
		calls++
		if !strings.HasSuffix(request.URL.Path, "/transaction/bank:"+payment.ID+"/refund") {
			t.Fatal("changed original refund source", request.URL.Path)
		}
		response := reply(`{"code":"not_enough_resource"}`)
		response.StatusCode = http.StatusUnprocessableEntity
		return response, nil
	})}}
	for range 2 {
		if err := s.Process(ctx, "outgoing", outgoing.ID); err != nil {
			t.Fatal(err)
		}
	}
	checkBalance(t, s, Account("customer", customer), 100000)
	checkBalance(t, s, "outgoing:"+outgoing.ID, 0)
	var state string
	var available, returned int64
	if err := s.DB.QueryRow(ctx, `SELECT o.state,o.returned_rial,l.available FROM money_outgoing o JOIN money_lots l ON l.payment_id=o.payment_id WHERE o.id=$1`, outgoing.ID).Scan(&state, &returned, &available); err != nil {
		t.Fatal(err)
	}
	if state != "failed" || returned != 50000 || available != 100000 || calls != 1 {
		t.Fatalf("decline recovery mismatch: state=%s returned=%d available=%d calls=%d", state, returned, available, calls)
	}
}

func TestCaptureRecoversLostOneShotVerificationResponse(t *testing.T) {
	s, customer, _, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	result, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
	payment := decode[Payment](t, result, err)
	accepted := false
	requests, transactions, verifies := 0, 0, 0
	s.Gateway = Vandar{Client: &http.Client{Transport: transport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/api/v4/send":
			requests++
			return reply(`{"status":1,"token":"synthetic-token"}`), nil
		case "/api/v4/transaction":
			transactions++
			code := 1
			if accepted {
				code = 2
			}
			return reply(fmt.Sprintf(`{"status":1,"code":%d,"amount":"100000.00","factorNumber":%q,"transId":"synthetic-bank","wage":"500","shaparakWage":"1000"}`, code, payment.ID)), nil
		case "/api/v4/verify":
			verifies++
			accepted = true
			return nil, errors.New("synthetic connection loss after remote verification")
		default:
			t.Fatal("unexpected vendor request", request.URL.Path)
			return nil, ErrUnavailable
		}
	})}}
	if err = s.Process(ctx, "payment", payment.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Process(ctx, "payment", payment.ID); !errors.Is(err, ErrUnavailable) {
		t.Fatal("lost response must remain uncertain", err)
	}
	checkBalance(t, s, Account("customer", customer), 0)
	for range 2 {
		if err = s.Process(ctx, "payment", payment.ID); err != nil {
			t.Fatal(err)
		}
	}
	checkBalance(t, s, Account("customer", customer), 100000)
	var fee int64
	if err = s.DB.QueryRow(ctx, `SELECT amount FROM money_transfers WHERE id=$1`, "fee:"+payment.ID).Scan(&fee); err != nil || fee != 1500 {
		t.Fatal("fee was not posted once", fee, err)
	}
	if requests != 1 || transactions != 2 || verifies != 1 {
		t.Fatalf("duplicate issuance/one-shot verification: request=%d transaction=%d verify=%d", requests, transactions, verifies)
	}
	var state string
	if err = s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, payment.ID).Scan(&state); err != nil || state != "paid" {
		t.Fatal(state, err)
	}
}

func TestWorkerAutomaticallyRecoversReviewedPaymentWithPayerFees(t *testing.T) {
	s, customer, _, business := paymentLifecycleFixture(t)
	ctx := context.Background()
	bookingID := booking(t, s, customer, business)
	result, err := s.Fund(ctx, customer, identity.NewID("key"), bookingID, FundInput{Wallet: "0", Topup: "200000"})
	funding := decode[Funding](t, result, err)
	_, err = s.DB.Exec(ctx, `UPDATE money_payments SET token='synthetic-token',state='review',error_code='external.mismatch',updated_at=clock_timestamp()-interval '1 minute' WHERE id=$1`, funding.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	visible, err := s.Payment(ctx, "customer", customer, funding.PaymentID)
	if err != nil || visible.State != "verifying" {
		t.Fatal("customer must keep polling without staff approval", visible.State, err)
	}
	work, err := s.pendingWork(ctx)
	if err != nil || len(work) != 1 || work[0].id != funding.PaymentID {
		t.Fatal(work, err)
	}
	calls := 0
	s.Gateway = Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/v4/transaction" && r.URL.Path != "/api/v4/verify" {
			t.Fatal("must not request another payable token", r.URL.Path)
		}
		calls++
		return reply(fmt.Sprintf(`{"status":1,"code":1,"amount":"218500","realAmount":202000,"wage":"16500","shaparakWage":0,"factorNumber":%q,"transId":"synthetic-bank"}`, funding.PaymentID)), nil
	})}}
	for range 2 {
		if err = s.Process(ctx, "payment", funding.PaymentID); err != nil {
			t.Fatal(err)
		}
	}
	var state, status, paymentStatus string
	if err = s.DB.QueryRow(ctx, `SELECT p.state,a.status,a.payment_status FROM money_payments p JOIN appointments a ON a.id=p.booking_id WHERE p.id=$1`, funding.PaymentID).Scan(&state, &status, &paymentStatus); err != nil || state != "paid" || status != "confirmed" || paymentStatus != "paid" {
		t.Fatal(state, status, paymentStatus, err)
	}
	checkBalance(t, s, "system:gateway_suspense", 2000)
	checkBalance(t, s, "system:expenses", 0)
	if calls != 2 {
		t.Fatal("duplicate gateway verification", calls)
	}
}
