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
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Actual authenticated HTTP cookie -> restricted provider quote LOGIN in an
// isolated schema. Auth uses the synthetic owner fixture; this is intentionally
// not proof of the complete production authentication/checkout role.
func TestCommercialProviderPreviewRestrictedHTTP(t *testing.T) {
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
	schema := "provider_preview_http_" + strings.ToLower(identity.NewID("s"))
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
	customer := login("customer", "+989120001112")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), provider.Principal)
	fixture := testfixture.ProviderQuoteReader(t, core)

	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal("fixture URL")
	}
	loginConfig := fixture.Pool.Config().ConnConfig
	u.User = url.UserPassword(loginConfig.User, loginConfig.Password)
	query := u.Query()
	query.Set("search_path", ns)
	u.RawQuery = query.Encode()
	file := filepath.Join(t.TempDir(), "provider-quote-url")
	if e = os.WriteFile(file, []byte(u.String()), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PROVIDER_QUOTE_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PROVIDER_QUOTE_DATABASE_URL_FILE", file)
	runtime, e := providerQuoteConfig(ctx, core)
	if e != nil || runtime == nil {
		t.Fatal("configured provider quote", e)
	}
	defer runtime.pool.Close()
	var ro, who string
	if e = runtime.pool.QueryRow(ctx, `SELECT current_setting('default_transaction_read_only'),current_user`).Scan(&ro, &who); e != nil || ro != "on" || who != fixture.ReaderRole {
		t.Fatal("actual restricted identity", e)
	}
	checks := readinessChecks{database: core.Ping, schema: func(ctx context.Context) error { return migrations.Check(ctx, core) }, cache: func(context.Context) error { return nil }, providerQuote: runtime.check}
	assertReady := func(want string) {
		t.Helper()
		got := checks.check(ctx)
		if got.Status != want || got.ProviderQuote != want {
			t.Fatal("provider quote readiness", got)
		}
	}
	assertReady("ready")
	finance := &money.Store{DB: core, CommercialProviderQuoteReader: runtime}
	mux := http.NewServeMux()
	httpapi.Auth{Service: service, Shop: &shop.Store{DB: core}, Money: finance, Origin: "https://fixture.test"}.RegisterSubscription(mux)
	request := func(access string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "https://fixture.test/v1/provider/subscription/quote?offer_id=pro-annual", nil)
		if access != "" {
			r.AddCookie(&http.Cookie{Name: "provider_session", Value: access})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache header")
		}
		return w
	}
	w := request(provider.Access)
	var out subscription.CommercialProviderPreview
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.State != "closed" || out.Offer != nil || out.SalesAvailable {
		t.Fatal("configured disabled marker", w.Code, out, e)
	}
	if w = request(customer.Access); w.Code != 401 {
		t.Fatal("opposite realm", w.Code)
	}
	exec(`UPDATE subscription_dynamic_public_catalogue SET visible=true; UPDATE subscription_commercial_offers SET state='active'`)
	w = request(provider.Access)
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.State != "quoted" || out.Offer == nil || out.Offer.PriceRial != 60000000 || out.Offer.OfferRevision != "pro-annual-r1" || out.SalesAvailable {
		t.Fatal("restricted HTTP quote", w.Code, out, e)
	}
	if strings.Contains(w.Body.String(), provider.ID) || strings.Contains(w.Body.String(), provider.Access) {
		t.Fatal("credential leak")
	}
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('runtime-promo','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at) VALUES('runtime-promo',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-runtime-promo-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-runtime-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='runtime-promo'`)
	w = request(provider.Access)
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Offer == nil || out.Offer.PriceRial != 3000000 || out.Offer.PromotionLabel != "تخفیف آزمایش" || out.SalesAvailable {
		t.Fatal("configured provider promo", w.Code, out, e)
	}

	exec("DROP POLICY commercial_provider_quote_read ON subscription_promotion_reservations")
	assertReady("unavailable")
	if w = request(provider.Access); w.Code != 503 || !strings.Contains(w.Body.String(), "subscription.quote_unavailable") {
		t.Fatal("lost complete visibility returned quote", w.Code, w.Body.String())
	}
	exec("CREATE POLICY commercial_provider_quote_read ON subscription_promotion_reservations FOR SELECT TO " + fixture.Cap + " USING(true)")
	if w = request(provider.Access); json.Unmarshal(w.Body.Bytes(), &out) != nil || w.Code != 200 || out.Offer == nil || out.Offer.PriceRial != 3000000 {
		t.Fatal("role recovery", w.Code)
	}
	assertReady("ready")
	// Exact column contract and reader execute-only scope are required, not just
	// successful authenticated SQL for one actor.
	for _, drift := range []struct{ add, remove string }{
		{"GRANT SELECT(name) ON subscription_commercial_revisions TO " + fixture.Reader, "REVOKE SELECT(name) ON subscription_commercial_revisions FROM " + fixture.Reader},
		{"GRANT SELECT(phone_cipher) ON providers TO " + fixture.Cap, "REVOKE SELECT(phone_cipher) ON providers FROM " + fixture.Cap},
		{"GRANT " + fixture.Cap + " TO " + fixture.Other, "REVOKE " + fixture.Cap + " FROM " + fixture.Other},
		{"CREATE POLICY fixture_restrictive_drift ON subscription_promotion_reservations AS RESTRICTIVE FOR SELECT TO " + fixture.Cap + " USING(false)", "DROP POLICY fixture_restrictive_drift ON subscription_promotion_reservations"},
		{"ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) SECURITY INVOKER", "ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) SECURITY DEFINER"},
		{"GRANT EXECUTE ON FUNCTION subscription_provider_quote_projection(text,bytea,text) TO PUBLIC", "REVOKE EXECUTE ON FUNCTION subscription_provider_quote_projection(text,bytea,text) FROM PUBLIC"},
	} {
		exec(drift.add)
		assertReady("unavailable")
		if w = request(provider.Access); w.Code != 503 {
			t.Fatal("drift false quote", w.Code)
		}
		exec(drift.remove)
		assertReady("ready")
		if w = request(provider.Access); w.Code != 200 {
			t.Fatal("restore failed", w.Code)
		}
	}
	var raw []byte
	if e = runtime.QueryRow(ctx, "SELECT 1").Scan(&raw); e == nil {
		t.Fatal("arbitrary query accepted")
	}
	if e = runtime.QueryRow(ctx, subscription.CommercialProviderProjectionSQL, provider.ID, []byte{1}, "pro-annual").Scan(&raw); e == nil {
		t.Fatal("invalid digest accepted")
	}
	// Wrong login/config never silently falls back to the core pool.
	if e = os.WriteFile(file, []byte(dsn), 0600); e != nil {
		t.Fatal(e)
	}
	if invalid, e := providerQuoteConfig(ctx, core); e == nil || invalid != nil {
		t.Fatal("core credential accepted")
	}

	exec("DELETE FROM subscription_dynamic_public_catalogue")
	assertReady("unavailable")
	if w = request(provider.Access); w.Code != 503 {
		t.Fatal("missing marker returned quote", w.Code)
	}
	exec("INSERT INTO subscription_dynamic_public_catalogue(singleton,visible) VALUES(true,true)")
	assertReady("ready")
	if w = request(provider.Access); w.Code != 200 {
		t.Fatal("restored marker", w.Code)
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='runtime-promo';
 INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at,ends_at) VALUES('pro-annual',2,'pro',12,65000000,'نسخه آینده',statement_timestamp()+interval '3 seconds',statement_timestamp()+interval '5 seconds');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-annual-r2','pro',12,65000000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-annual',2,'pro',12,65000000,'pro-annual-r2');
 UPDATE subscription_commercial_offers SET scheduled_revision=2,scheduled_starts_at=(SELECT starts_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2) WHERE id='pro-annual'`)
	w = request(provider.Access)
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Offer == nil || out.Offer.PriceRial != 60000000 || out.Offer.OfferRevision != "pro-annual-r1" {
		t.Fatal("future private quote leaked", w.Code, out, e)
	}
	exec(`SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT scheduled_starts_at FROM subscription_commercial_offers WHERE id='pro-annual')-clock_timestamp())+0.03))`)
	w = request(provider.Access)
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Offer == nil || out.Offer.PriceRial != 65000000 || out.Offer.OfferRevision != "pro-annual-r2" || out.SalesAvailable {
		t.Fatal("provider successor not effective", w.Code, out, e)
	}
	exec(`SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT ends_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2)-clock_timestamp())+0.03))`)
	w = request(provider.Access)
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.State != "unavailable" || out.Offer != nil {
		t.Fatal("provider predecessor resurrected", w.Code, out, e)
	}

	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, provider.ID)
	if w = request(provider.Access); w.Code != 401 {
		t.Fatal("revoked session", w.Code)
	}
	var gate bool
	if e = core.QueryRow(ctx, `SELECT enabled FROM subscription_dynamic_admission`).Scan(&gate); e != nil || gate {
		t.Fatal("admission changed", gate, e)
	}
}
