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
	"time"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Actual authenticated HTTP cookie -> restricted payment-status LOGIN in an
// isolated schema. Auth uses the synthetic owner fixture; this is intentionally
// not proof of the complete production authentication/checkout role.
func TestCommercialProviderPaymentStatusConfiguredHTTP(t *testing.T) {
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
	schema := "provider_payment_status_http_" + strings.ToLower(identity.NewID("s"))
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
	fixture := testfixture.ProviderPaymentStatusReader(t, core)
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal("fixture URL")
	}
	loginConfig := fixture.Pool.Config().ConnConfig
	u.User = url.UserPassword(loginConfig.User, loginConfig.Password)
	query := u.Query()
	query.Set("search_path", ns)
	u.RawQuery = query.Encode()
	file := filepath.Join(t.TempDir(), "status-url")
	if e = os.WriteFile(file, []byte(u.String()), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL_FILE", file)
	runtime, e := providerPaymentStatusConfig(ctx, core)
	if e != nil || runtime == nil {
		t.Fatal("configured receipt", e)
	}
	defer runtime.pool.Close()
	finance.CommercialProviderPaymentStatusReader = runtime
	finance.RestrictToSubscriptions()
	mux := http.NewServeMux()
	httpapi.Auth{Service: service, Money: finance, Origin: "https://fixture.test"}.RegisterMoney(mux)
	call := func(session identity.Session, id string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "https://fixture.test/v1/provider/payments/"+id, nil)
		r.Header.Set("Origin", "https://fixture.test")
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
		if e := core.QueryRow(ctx, `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(c) ORDER BY realm,actor_id,operation,logical_key) FROM command_results c),(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM subscription_orders o),(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM money_payments p),(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM jobs j),(SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM subscription_grants g),(SELECT jsonb_agg(to_jsonb(c) ORDER BY order_id) FROM subscription_captures c))::text`).Scan(&x); e != nil {
			t.Fatal(e)
		}
		return x
	}
	check := readinessChecks{database: core.Ping, schema: func(ctx context.Context) error { return migrations.Check(ctx, core) }, cache: func(context.Context) error { return nil }, providerPaymentStatus: runtime.check}
	ready := func(want string) {
		t.Helper()
		got := check.check(ctx)
		if got.Status != want || got.ProviderPaymentStatus != want {
			t.Fatal("status readiness", got)
		}
	}
	read := func(session identity.Session, id, order, amount, state string, simulated bool) money.Payment {
		t.Helper()
		before := snap()
		w := call(session, id)
		var p money.Payment
		if e := json.Unmarshal(w.Body.Bytes(), &p); e != nil || w.Code != 200 || p.ID != id || p.SubscriptionOrderID != order || p.State != state || p.Amount != amount || p.Purpose != "subscription" || p.BookingID != "" || p.Simulated != simulated || p.CreatedAt.IsZero() || strings.Contains(w.Body.String(), `"ready_token"`) || strings.Contains(w.Body.String(), `"token"`) {
			t.Fatal("payment status", w.Code, p.ID, p.State, e)
		}
		if snap() != before {
			t.Fatal("status read changed financial state")
		}
		return p
	}
	ready("ready")
	read(provider, original.PaymentID, original.OrderID, "9900000", "created", false)
	if w := call(other, original.PaymentID); w.Code != 404 {
		t.Fatal("foreign", w.Code)
	}
	if w := call(customer, original.PaymentID); w.Code != 401 {
		t.Fatal("realm", w.Code)
	}
	if w := call(provider, identity.NewID("missing")); w.Code != 404 {
		t.Fatal("missing", w.Code)
	}
	// Synthetic worker steps create fixture evidence; status observation itself is read-only.
	if e := finance.Process(ctx, "payment", original.PaymentID); e != nil {
		t.Fatal(e)
	}
	if p := read(provider, original.PaymentID, original.OrderID, "9900000", "ready", true); p.Redirect != "" {
		t.Fatal("simulated redirect")
	}
	// Check existing fixed-origin redirect shape without a gateway call or navigation.
	simulator := finance.Gateway
	finance.Gateway = nil
	p := read(provider, original.PaymentID, original.OrderID, "9900000", "ready", false)
	var token string
	if e := core.QueryRow(ctx, `SELECT token FROM money_payments WHERE id=$1`, original.PaymentID).Scan(&token); e != nil {
		t.Fatal(e)
	}
	if p.Redirect != "https://ipg.vandar.io/v4/"+url.PathEscape(token) {
		t.Fatal("redirect origin/binding")
	}
	finance.Gateway = simulator
	// The configured read capability must not be used by the simulate route.
	r := httptest.NewRequest(http.MethodPost, "https://fixture.test/v1/provider/payments/"+original.PaymentID+"/simulate", strings.NewReader(`{"state":"settled"}`))
	r.Header.Set("Origin", "https://fixture.test")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-CSRF-Token", provider.CSRF)
	r.AddCookie(&http.Cookie{Name: "provider_session", Value: provider.Access})
	before := snap()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 404 || snap() != before {
		t.Fatal("configured simulation not denied", w.Code)
	}
	if e := simulator.(money.Simulator).Control(ctx, original.PaymentID, "settled"); e != nil {
		t.Fatal(e)
	}
	if e := finance.Process(ctx, "payment", original.PaymentID); e != nil {
		t.Fatal(e)
	}
	if p := read(provider, original.PaymentID, original.OrderID, "9900000", "paid", false); p.Redirect != "" {
		t.Fatal("paid token leaked")
	}
	// Second provider dynamic promotional purchase in disposable owner fixture.
	exec(`INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), other.Principal)
	exec(`UPDATE subscription_dynamic_admission SET enabled=true WHERE singleton;
 UPDATE subscription_controls SET active_catalogue_version='dynamic-pro-v1',policy_version='pro-commerce-2026-12-03-v1',sales_enabled=true WHERE singleton;
 UPDATE subscription_commercial_offers SET state='active' WHERE state='inactive';
 INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('status-promo','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES
 ('status-promo',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-status-promo-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-status-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='status-promo'`)
	d, e := finance.CheckoutSubscription(ctx, other.Principal, identity.NewID("checkout"), money.SubscriptionCheckout{OfferID: "pro-annual", OfferRevision: "promo-status-promo-r1", ExpectedPriceRial: "3000000"})
	if e != nil {
		t.Fatal("dynamic fixture", e)
	}
	var dyn struct {
		OrderID   string `json:"order_id"`
		PaymentID string `json:"payment_id"`
	}
	if e = json.Unmarshal(d.Body, &dyn); e != nil {
		t.Fatal(e)
	}
	exec(`UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton;UPDATE subscription_controls SET sales_enabled=false WHERE singleton`)
	read(other, dyn.PaymentID, dyn.OrderID, "3000000", "created", false)
	if w := call(provider, dyn.PaymentID); w.Code != 404 {
		t.Fatal("foreign dynamic", w.Code)
	}
	if e := finance.Process(ctx, "payment", dyn.PaymentID); e != nil {
		t.Fatal(e)
	}
	read(other, dyn.PaymentID, dyn.OrderID, "3000000", "ready", true)
	if e := simulator.(money.Simulator).Control(ctx, dyn.PaymentID, "failed"); e != nil {
		t.Fatal(e)
	}
	if e := finance.Process(ctx, "payment", dyn.PaymentID); e != nil {
		t.Fatal(e)
	}
	read(other, dyn.PaymentID, dyn.OrderID, "3000000", "failed", false)
	// Owner-only synthetic terminal evidence contradictions must fail closed;
	// these never change real data and are restored before the no-write checks.
	exec(`UPDATE money_payments SET error_code='test.contradiction' WHERE id=$1`, original.PaymentID)
	if w := call(provider, original.PaymentID); w.Code != 404 {
		t.Fatal("contradictory paid", w.Code)
	}
	exec(`UPDATE money_payments SET error_code='' WHERE id=$1`, original.PaymentID)
	read(provider, original.PaymentID, original.OrderID, "9900000", "paid", false)
	exec(`UPDATE money_payments SET error_code='test.contradiction' WHERE id=$1`, dyn.PaymentID)
	if w := call(other, dyn.PaymentID); w.Code != 404 {
		t.Fatal("contradictory failed", w.Code)
	}
	exec(`UPDATE money_payments SET error_code='gateway.failed' WHERE id=$1`, dyn.PaymentID)
	read(other, dyn.PaymentID, dyn.OrderID, "3000000", "failed", false)

	for _, d := range []struct{ add, remove string }{
		{"GRANT SELECT(token) ON money_payments TO " + fixture.Reader, "REVOKE SELECT(token) ON money_payments FROM " + fixture.Reader},
		{"GRANT SELECT(request_hash) ON command_results TO " + fixture.Cap, "REVOKE SELECT(request_hash) ON command_results FROM " + fixture.Cap},
		{"DROP POLICY commercial_provider_payment_status_read ON subscription_captures", "CREATE POLICY commercial_provider_payment_status_read ON subscription_captures FOR SELECT TO " + fixture.Cap + " USING(true)"},
	} {
		before := snap()
		exec(d.add)
		ready("unavailable")
		if w := call(provider, original.PaymentID); w.Code != 503 {
			t.Fatal("drift fallback", w.Code)
		}
		exec(d.remove)
		ready("ready")
		if snap() != before {
			t.Fatal("drift read modified data")
		}
	}
	var raw []byte
	if e = runtime.QueryRow(ctx, "SELECT 1").Scan(&raw); e == nil {
		t.Fatal("arbitrary query accepted")
	}
	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, provider.ID)
	if w := call(provider, original.PaymentID); w.Code != 401 {
		t.Fatal("revocation", w.Code)
	}
	exec(`UPDATE auth_sessions SET access_expires_at=$1 WHERE id=$2`, time.Now().UTC().Add(-time.Hour), other.ID)
	if w := call(other, dyn.PaymentID); w.Code != 401 {
		t.Fatal("expiry", w.Code)
	}
}
