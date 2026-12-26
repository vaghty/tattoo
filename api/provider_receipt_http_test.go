package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Actual authenticated HTTP cookie -> restricted provider quote LOGIN in an
// isolated schema. Auth uses the synthetic owner fixture; this is intentionally
// not proof of the complete production authentication/checkout role.
func TestCommercialProviderReceiptConfiguredHTTP(t *testing.T) {
	ctx := t.Context()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable PostgreSQL required")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("isolated loopback DB required")
	}
	root, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(root.Close)
	schema := "provider_receipt_http_" + strings.ToLower(identity.NewID("s"))
	ns := pgx.Identifier{schema}.Sanitize()
	if _, e = root.Exec(ctx, "CREATE SCHEMA "+ns); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := root.Exec(context.Background(), "DROP SCHEMA "+ns+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	cfg.ConnConfig.RuntimeParams["search_path"] = ns
	core, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(core.Close)
	if e = migrations.Apply(ctx, core); e != nil {
		t.Fatal(e)
	}
	service, e := identity.New(core, bytes.Repeat([]byte{77}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	service.UseTestCode("123456")
	login := func(realm, phone string) identity.Session {
		t.Helper()
		challenge, e := service.Request(ctx, realm, phone, "127.0.0.2")
		if e != nil {
			t.Fatal(e)
		}
		session, e := service.Verify(ctx, realm, challenge.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return session
	}
	provider := login("provider", "+989120001111")
	other := login("provider", "+989120001112")
	customer := login("customer", "+989120001113")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), provider.Principal)
	exec(`UPDATE subscription_controls SET active_catalogue_version=$1,policy_version=$2,sales_enabled=true WHERE singleton`, subscription.ProCatalogueVersion, subscription.ProPolicyVersion)
	finance := &money.Store{DB: core, Origin: "https://fixture.test", ProSalesEnabled: true, PaymentsEnabled: true, Gateway: money.Simulator{DB: core}}
	in := money.SubscriptionCheckout{OfferID: "pro-1m-v1"}
	key := identity.NewID("checkout")
	receipt, e := finance.CheckoutSubscription(ctx, provider.Principal, key, in)
	if e != nil {
		t.Fatal("synthetic original checkout", e)
	}
	var original struct {
		OrderID   string `json:"order_id"`
		PaymentID string `json:"payment_id"`
	}
	if e = json.Unmarshal(receipt.Body, &original); e != nil || original.OrderID == "" || original.PaymentID == "" {
		t.Fatal("original receipt", e)
	}
	exec(`UPDATE subscription_controls SET sales_enabled=false WHERE singleton`)
	fixture := testfixture.ProviderReceiptReader(t, core)
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal("fixture URL")
	}
	loginConfig := fixture.Pool.Config().ConnConfig
	u.User = url.UserPassword(loginConfig.User, loginConfig.Password)
	query := u.Query()
	query.Set("search_path", ns)
	u.RawQuery = query.Encode()
	file := filepath.Join(t.TempDir(), "receipt-url")
	if e = os.WriteFile(file, []byte(u.String()), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PROVIDER_RECEIPT_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PROVIDER_RECEIPT_DATABASE_URL_FILE", file)
	runtime, e := providerReceiptConfig(ctx, core)
	if e != nil || runtime == nil {
		t.Fatal("configured receipt", e)
	}
	defer runtime.pool.Close()
	finance.CommercialProviderReceiptReader = runtime
	finance.RestrictToSubscriptions()
	mux := http.NewServeMux()
	httpapi.Auth{Service: service, Money: finance, Origin: "https://fixture.test"}.RegisterMoney(mux)
	call := func(session identity.Session, k, body, csrf string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "https://fixture.test/v1/provider/subscription/purchase-receipt", strings.NewReader(body))
		r.Header.Set("Origin", "https://fixture.test")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", k)
		r.Header.Set("X-CSRF-Token", csrf)
		r.AddCookie(&http.Cookie{Name: "provider_session", Value: session.Access})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache header")
		}
		return w
	}
	snap := func() string {
		t.Helper()
		var x string
		if e := core.QueryRow(ctx, `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(c) ORDER BY realm,actor_id,operation,logical_key) FROM command_results c),(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM subscription_orders o),(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM money_payments p),(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM jobs j),(SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM subscription_grants g))::text`).Scan(&x); e != nil {
			t.Fatal(e)
		}
		return x
	}
	before := snap()
	body := `{"offer_id":"pro-1m-v1"}`
	checks := readinessChecks{database: core.Ping, schema: func(ctx context.Context) error { return migrations.Check(ctx, core) }, cache: func(context.Context) error { return nil }, providerReceipt: runtime.check}
	assertReady := func(want string) {
		t.Helper()
		got := checks.check(ctx)
		if got.Status != want || got.ProviderReceipt != want {
			t.Fatal("receipt readiness", got)
		}
	}
	read := func(session identity.Session, k, b, state string) {
		t.Helper()
		w := call(session, k, b, session.CSRF)
		var out subscription.ProviderPurchaseReceipt
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.State != state {
			t.Fatal("receipt status", w.Code, out, e)
		}
		if state == "committed" && (out.OrderID != original.OrderID || out.PaymentID != original.PaymentID) {
			t.Fatal("wrong receipt", out)
		}
		if state != "committed" && (out.OrderID != "" || out.PaymentID != "") {
			t.Fatal("unexpected identifiers")
		}
	}
	assertReady("ready")
	read(provider, key, body, "committed")
	read(provider, key, `{"offer_id":"pro-3m-v1"}`, "key_reused")
	read(other, key, body, "missing")
	read(provider, identity.NewID("missing"), body, "missing")
	if w := call(provider, key, body, "wrong"); w.Code != 403 {
		t.Fatal("CSRF", w.Code)
	}
	if w := call(customer, key, body, customer.CSRF); w.Code != 401 {
		t.Fatal("realm", w.Code)
	}
	for _, d := range []struct{ add, remove string }{
		{"ALTER VIEW subscription_purchase_receipt_source SET (security_barrier=false)", "ALTER VIEW subscription_purchase_receipt_source SET (security_barrier=true)"},
		{"GRANT SELECT(request_hash) ON command_results TO " + fixture.Cap, "REVOKE SELECT(request_hash) ON command_results FROM " + fixture.Cap},
		{"GRANT SELECT(order_id) ON subscription_purchase_receipt_source TO " + fixture.Reader, "REVOKE SELECT(order_id) ON subscription_purchase_receipt_source FROM " + fixture.Reader},
		{"DROP POLICY commercial_provider_receipt_read ON subscription_captures", "CREATE POLICY commercial_provider_receipt_read ON subscription_captures FOR SELECT TO " + fixture.Cap + " USING(true)"},
	} {
		exec(d.add)
		assertReady("unavailable")
		if w := call(provider, key, body, provider.CSRF); w.Code != 503 {
			t.Fatal("drift false receipt", w.Code)
		}
		exec(d.remove)
		assertReady("ready")
		read(provider, key, body, "committed")
	}
	var viewBody string
	if e = core.QueryRow(ctx, `SELECT pg_catalog.pg_get_viewdef('subscription_purchase_receipt_source'::regclass,false)`).Scan(&viewBody); e != nil {
		t.Fatal(e)
	}
	originalView := "CREATE OR REPLACE VIEW subscription_purchase_receipt_source WITH (security_barrier=true) AS " + strings.TrimSuffix(strings.TrimSpace(viewBody), ";")
	exec(originalView + " AND false")
	assertReady("unavailable")
	if w := call(provider, key, body, provider.CSRF); w.Code != 503 {
		t.Fatal("view-definition drift returned receipt", w.Code)
	}
	exec(originalView)
	assertReady("ready")
	read(provider, key, body, "committed")
	finance.CommercialProviderReceiptReader = nil
	if w := call(provider, key, body, provider.CSRF); w.Code != 503 {
		t.Fatal("no reader fallback", w.Code)
	}
	finance.CommercialProviderReceiptReader = runtime
	var raw []byte
	if e = runtime.QueryRow(ctx, "SELECT 1").Scan(&raw); e == nil {
		t.Fatal("arbitrary query accepted")
	}

	if snap() != before {
		t.Fatal("receipt read modified command/payment/order/grant/jobs")
	}
	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, provider.ID)
	if w := call(provider, key, body, provider.CSRF); w.Code != 401 {
		t.Fatal("revocation", w.Code)
	}
}
