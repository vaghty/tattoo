package money

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"sync"
	"testing"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/migrations"
)

type fakeGateway struct {
	mu       sync.Mutex
	amounts  map[string]int64
	outgoing map[string]int64
	outState string
	failSend bool
	calls    int
}

func (f *fakeGateway) Request(_ context.Context, id string, n int64, _ string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.amounts[id] = n
	return id, nil
}
func (f *fakeGateway) Verify(_ context.Context, id, token string, n int64) (Capture, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.amounts[token] != n {
		return Capture{}, ErrConflict
	}
	return Capture{State: "paid", Amount: n, Reference: "bank:" + token}, nil
}
func (f *fakeGateway) CheckIdentity(context.Context, string, Identity) (bool, error) {
	return true, nil
}
func (f *fakeGateway) Payout(_ context.Context, id string, n int64, _ Identity) (ExternalResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.outgoing[id] = n
	if f.failSend {
		return ExternalResult{}, ErrUnavailable
	}
	return ExternalResult{State: "pending", Reference: id}, nil
}
func (f *fakeGateway) Refund(_ context.Context, id, _ string, n int64) (ExternalResult, error) {
	return f.Payout(context.Background(), id, n, Identity{})
}
func (f *fakeGateway) Inquiry(_ context.Context, id string) (ExternalResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(id) > 7 && id[:7] == "refund:" {
		id = id[7:]
	}
	n := f.outgoing[id]
	if n == 0 {
		return ExternalResult{}, ErrUnavailable
	}
	state := f.outState
	if state == "" {
		state = "settled"
	}
	r := ExternalResult{State: state, Reference: id, Settled: n}
	if state == "failed" {
		r.Settled = 0
		r.Returned = n
	}
	if state == "partial" {
		r.Settled = n / 2
		r.Returned = n / 2
	}
	return r, nil
}
func fixture(t *testing.T) (*Store, int64, int64, string) {
	t.Helper()
	return fixtureWithSchema(t, migrations.Apply)
}

func fixtureWithSchema(t *testing.T, install func(context.Context, *pgxpool.Pool) error) (*Store, int64, int64, string) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, e := pgxpool.New(context.Background(), dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if e = install(context.Background(), db); e != nil {
		t.Fatal(e)
	}
	s := &Store{DB: db, Gateway: &fakeGateway{amounts: map[string]int64{}, outgoing: map[string]int64{}}, Key: bytes.Repeat([]byte{5}, 32), Origin: "https://example.test", PaymentsEnabled: true, RefundsEnabled: true, PayoutsEnabled: true, KYCEnabled: true, SMSEnabled: true}
	customer, provider := int64(0), int64(0)
	for _, realm := range []string{"customers", "providers"} {
		var id int64
		nonce := identity.NewID("person")
		if e = db.QueryRow(context.Background(), `INSERT INTO `+realm+`(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$3,'test') RETURNING id`, nonce, []byte(nonce), []byte("encrypted-fixture")).Scan(&id); e != nil {
			t.Fatal(e)
		}
		if realm == "customers" {
			customer = id
		} else {
			provider = id
		}
	}
	business := identity.NewID("biz")
	if _, e = db.Exec(context.Background(), `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{"name":"آرایشگاه"}',true)`, business, provider); e != nil {
		t.Fatal(e)
	}
	return s, customer, provider, business
}
func decode[T any](t *testing.T, r postgres.Result, e error) T {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
	var v T
	if e = json.Unmarshal(r.Body, &v); e != nil {
		t.Fatal(e)
	}
	return v
}
func topup(t *testing.T, s *Store, customer, n int64) Payment {
	t.Helper()
	r, e := s.Purchase(context.Background(), "customer", customer, identity.NewID("key"), PurchaseInput{Amount: fmt.Sprint(n)})
	p := decode[Payment](t, r, e)
	for i := 0; i < 2; i++ {
		if e = s.Process(context.Background(), "payment", p.ID); e != nil {
			t.Fatal(e)
		}
	}
	return p
}
func booking(t *testing.T, s *Store, customer int64, business string) string {
	t.Helper()
	ctx := context.Background()
	client := identity.NewID("cli")
	id := identity.NewID("apt")
	_, e := s.DB.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'test',$3,$3)`, client, business, []byte(client))
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DB.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,hold_expires_at,payment_mode,payment_status,checkout) VALUES($1,$2,$3,$4,'s','test',1000000,clock_timestamp()+interval '1 day',clock_timestamp()+interval '1 day 30 minutes','held',clock_timestamp()+interval '5 minutes','wallet','pending','{"prepayment_rial":"200000"}')`, id, business, client, customer)
	if e != nil {
		t.Fatal(e)
	}
	return id
}
func checkBalance(t *testing.T, s *Store, account string, want int64) {
	t.Helper()
	var n int64
	e := s.DB.QueryRow(context.Background(), `SELECT COALESCE((SELECT balance FROM money_accounts WHERE id=$1),0)`, account).Scan(&n)
	if e != nil || n != want {
		t.Fatalf("%s: got %d want %d (%v)", account, n, want, e)
	}
}
func TestCaptureOnceCancellationAndOriginalSourceRefund(t *testing.T) {
	s, c, _, biz := fixture(t)
	p := topup(t, s, c, 500000)
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := s.Process(ctx, "payment", p.ID); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	checkBalance(t, s, Account("customer", c), 500000)
	id := booking(t, s, c, biz)
	r, e := s.Fund(ctx, c, identity.NewID("key"), id, FundInput{Wallet: "200000", Topup: "0"})
	f := decode[Funding](t, r, e)
	if f.State != "confirmed" {
		t.Fatal(f)
	}
	checkBalance(t, s, Account("customer", c), 300000)
	checkBalance(t, s, "booking:"+id, 200000)
	if _, e = s.Cancel(ctx, c, identity.NewID("key"), id); e != nil {
		t.Fatal(e)
	}
	checkBalance(t, s, Account("customer", c), 500000)
	r, e = s.Refund(ctx, c, identity.NewID("key"), "500000")
	out := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, r, e)
	if len(out.Items) != 1 {
		t.Fatal(out)
	}
	checkBalance(t, s, Account("customer", c), 0)
	for i := 0; i < 3; i++ {
		if e = s.Process(ctx, "outgoing", out.Items[0].ID); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, "outgoing:"+out.Items[0].ID, 0)
	var source string
	if e = s.DB.QueryRow(ctx, `SELECT payment_id FROM money_outgoing WHERE id=$1`, out.Items[0].ID).Scan(&source); e != nil || source != p.ID {
		t.Fatal(source, e)
	}
}
func TestLateCaptureCreditsWalletWithoutBooking(t *testing.T) {
	s, c, _, biz := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 100000)
	id := booking(t, s, c, biz)
	r, e := s.Fund(ctx, c, identity.NewID("key"), id, FundInput{Wallet: "100000", Topup: "300000"})
	f := decode[Funding](t, r, e)
	if e = s.Process(ctx, "payment", f.PaymentID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE appointments SET hold_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if e = s.Process(ctx, "payment", f.PaymentID); e != nil {
		t.Fatal(e)
	}
	checkBalance(t, s, Account("customer", c), 400000)
	checkBalance(t, s, "booking:"+id, 0)
	var state string
	if e = s.DB.QueryRow(ctx, `SELECT status FROM appointments WHERE id=$1`, id).Scan(&state); e != nil || state != "cancelled" {
		t.Fatal(state, e)
	}
}
func TestConcurrentRefundCannotOverspend(t *testing.T) {
	s, c, _, _ := fixture(t)
	topup(t, s, c, 100000)
	ctx := context.Background()
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := s.Refund(ctx, c, identity.NewID("key"), "100000")
			if e == nil {
				mu.Lock()
				success++
				mu.Unlock()
			} else if e != ErrFunds {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if success != 1 {
		t.Fatal(success)
	}
	checkBalance(t, s, Account("customer", c), 0)
}
func TestCompletionWithdrawalTimeoutAndPartialReturn(t *testing.T) {
	s, c, p, biz := fixture(t)
	ctx := context.Background()
	topup(t, s, c, 200000)
	id := booking(t, s, c, biz)
	if _, e := s.Fund(ctx, c, identity.NewID("key"), id, FundInput{Wallet: "200000", Topup: "0"}); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE appointments SET status='completed',completed_at=clock_timestamp() WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	checkBalance(t, s, Account("provider", p), 200000)
	protected, e := s.seal(Identity{IBAN: "IR820540102680020817909002"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4,state) VALUES($1,$2,'9002','verified')`, p, protected); e != nil {
		t.Fatal(e)
	}
	f := s.Gateway.(*fakeGateway)
	f.failSend = true
	f.outState = "partial"
	r, e := s.Withdraw(ctx, p, identity.NewID("key"), "200000")
	o := decode[Outgoing](t, r, e)
	if e = s.Process(ctx, "outgoing", o.ID); e == nil {
		t.Fatal("expected uncertain submission")
	}
	if e = s.Process(ctx, "outgoing", o.ID); e != nil {
		t.Fatal(e)
	}
	if f.calls != 1 {
		t.Fatal("duplicate payout", f.calls)
	}
	checkBalance(t, s, Account("provider", p), 100000)
	checkBalance(t, s, "outgoing:"+o.ID, 0)
}
func TestLedgerImmutableAndBalanced(t *testing.T) {
	s, c, _, _ := fixture(t)
	p := topup(t, s, c, 100000)
	if _, e := s.DB.Exec(context.Background(), `UPDATE money_transfers SET amount=1 WHERE id=$1`, "capture:"+p.ID); e == nil {
		t.Fatal("journal editable")
	}
	var n int64
	if e := s.DB.QueryRow(context.Background(), `SELECT COALESCE(sum(balance),0) FROM money_accounts`).Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
}
func TestRealmIsolationAndStaleBank(t *testing.T) {
	s, c, p, _ := fixture(t)
	pay := topup(t, s, c, 100000)
	if _, e := s.Payment(context.Background(), "provider", p, pay.ID); e != ErrMissing {
		t.Fatal(e)
	}
	if _, e := s.Withdraw(context.Background(), p, identity.NewID("key"), "50000"); e != ErrKYC {
		t.Fatal(e)
	}
	if e := s.Fresh(context.Background(), "missing"); e != ErrFresh {
		t.Fatal(e)
	}
}
func TestValidations(t *testing.T) {
	for _, v := range []string{"-10", "1.5", "10000000001", "11"} {
		if _, e := Amount(v); e == nil {
			t.Fatal(v)
		}
	}
	if NationalCode("1111111111") || NationalCode("123") || IBAN("IR000000000000000000000000") {
		t.Fatal("invalid identity accepted")
	}
	if !IBAN("IR820540102680020817909002") {
		t.Fatal("valid IBAN rejected")
	}
}
func TestFundingRejectsUnauthorisedCustomer(t *testing.T) {
	s, c, _, biz := fixture(t)
	id := booking(t, s, c, biz)
	_, e := s.Fund(context.Background(), c+999999, identity.NewID("key"), id, FundInput{Wallet: "0", Topup: "200000"})
	if e != ErrMissing {
		t.Fatal(e)
	}
}
func TestCreditPurchaseOnlyAfterVerification(t *testing.T) {
	s, _, p, _ := fixture(t)
	ctx := context.Background()
	r, e := s.Purchase(ctx, "provider", p, identity.NewID("key"), PurchaseInput{Quantity: 37})
	payment := decode[Payment](t, r, e)
	if payment.Amount != "370000" {
		t.Fatal(payment)
	}
	var credit int64
	if e = s.DB.QueryRow(ctx, `SELECT COALESCE((SELECT available FROM sms_balances WHERE provider_id=$1),0)`, p).Scan(&credit); e != nil || credit != 0 {
		t.Fatal(credit, e)
	}
	for i := 0; i < 3; i++ {
		if e = s.Process(ctx, "payment", payment.ID); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.DB.QueryRow(ctx, `SELECT available FROM sms_balances WHERE provider_id=$1`, p).Scan(&credit); e != nil || credit != 37 {
		t.Fatal(credit, e)
	}
}
