package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/migrations"
)

type callbackVerificationGateway struct {
	money.Gateway
	entered chan struct{}
	finish  <-chan struct{}
	calls   atomic.Int32
}

func (g *callbackVerificationGateway) Verify(ctx context.Context, id, token string, amount int64) (money.Capture, error) {
	g.calls.Add(1)
	select {
	case g.entered <- struct{}{}:
	default:
	}
	select {
	case <-g.finish:
		return money.Capture{State: "paid", Reference: "synthetic-bank:" + id, Amount: amount}, nil
	case <-ctx.Done():
		return money.Capture{}, ctx.Err()
	}
}

func TestPaymentReturnWakesVerificationWithoutTrustingBrowserStatus(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	base, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	schema := pgx.Identifier{"http_payment_" + identity.NewID("schema")}.Sanitize()
	if _, err = base.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := base.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	config := base.Config()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	var provider int64
	nonce := identity.NewID("provider")
	if err = db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'fixture') RETURNING id`, nonce, []byte(nonce)).Scan(&provider); err != nil {
		t.Fatal(err)
	}
	id := identity.NewID("pay")
	if _, err = db.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,amount,state,token,next_attempt_at) VALUES($1,'provider',$2,'topup',100000,'ready','synthetic-token',clock_timestamp()+interval '1 hour')`, id, provider); err != nil {
		t.Fatal(err)
	}
	finish := make(chan struct{})
	gateway := &callbackVerificationGateway{entered: make(chan struct{}, 1), finish: finish}
	store := &money.Store{DB: db, Gateway: gateway, Origin: "https://merchant.test"}
	mux := http.NewServeMux()
	Auth{Money: store, Origin: store.Origin}.RegisterMoney(mux)
	claims, stopClaims := context.WithCancel(ctx)
	attempts, cancelAttempts := context.WithTimeout(ctx, 8*time.Second)
	done := make(chan struct{})
	var once sync.Once
	go func() { defer close(done); store.RunWorker(claims, attempts) }()
	defer func() { stopClaims(); once.Do(func() { close(finish) }); cancelAttempts(); <-done }()
	callback := func() *httptest.ResponseRecorder {
		request := httptest.NewRequest("GET", store.Origin+"/v1/payments/return?id="+id+"&payment_status=OK&token=attacker&realm=customer&return=https://evil.test", nil)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	started := time.Now()
	response := callback()
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/payment/?realm=provider&id="+id || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("callback continuation", response.Code, response.Header())
	}
	select {
	case <-gateway.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("callback did not promptly wake gateway verification")
	}
	var state string
	var balance int64
	if err = db.QueryRow(ctx, `SELECT state,COALESCE((SELECT balance FROM money_accounts WHERE id=$2),0) FROM money_payments WHERE id=$1`, id, money.SpendingAccount("provider", provider)).Scan(&state, &balance); err != nil || state != "ready" || balance != 0 {
		t.Fatal("browser callback credited before verification", state, balance, err)
	}
	once.Do(func() { close(finish) })
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for {
		payment, err := store.Payment(ctx, "provider", provider, id)
		if err != nil {
			t.Fatal(err)
		}
		if payment.State == "paid" {
			break
		}
		select {
		case <-deadline.C:
			t.Fatal("verified payment was not captured")
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Logf("callback verified and captured after %s", time.Since(started))
	for range 3 {
		if response := callback(); response.Code != http.StatusSeeOther {
			t.Fatal("duplicate callback", response.Code)
		}
	}
	if err := store.Process(ctx, "payment", id); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, money.SpendingAccount("provider", provider)).Scan(&balance); err != nil || balance != 100000 {
		t.Fatal("duplicate capture", balance, err)
	}
	if gateway.calls.Load() != 1 {
		t.Fatal("duplicate gateway verification", fmt.Sprint(gateway.calls.Load()))
	}
}

func TestRestrictedReturnCannotReopenLegacyCheckout(t *testing.T) {
	f := newSecurityFixture(t)
	provider := f.sessions["provider"].Principal
	id := identity.NewID("pay")
	if _, err := f.db.Exec(f.ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,amount,state,token,next_attempt_at) VALUES($1,'provider',$2,'topup',100000,'ready',$3,clock_timestamp()+interval '1 hour')`, id, provider, identity.NewID("token")); err != nil {
		t.Fatal(err)
	}
	gateway := &callbackVerificationGateway{}
	store := &money.Store{DB: f.db, Gateway: gateway, Origin: "https://merchant.test"}
	store.RestrictToSubscriptions()
	mux := http.NewServeMux()
	Auth{Money: store, Origin: store.Origin}.RegisterMoney(mux)
	for _, key := range []string{id, id, identity.NewID("missing")} {
		req := httptest.NewRequest("GET", "/v1/payments/return?id="+key+"&payment_status=OK&realm=provider", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound || w.Header().Get("Location") != "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("legacy return reopened checkout: %d %v", w.Code, w.Header())
		}
	}
	var unchanged bool
	if err := f.db.QueryRow(f.ctx, `SELECT state='ready' AND attempts=0 AND next_attempt_at>now() FROM money_payments WHERE id=$1`, id).Scan(&unchanged); err != nil || !unchanged || gateway.calls.Load() != 0 {
		t.Fatal("legacy payment changed", err)
	}
}
