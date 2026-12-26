package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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
	finance := &money.Store{DB: core, CommercialProviderQuoteReader: fixture.Pool}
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
	exec("DROP POLICY commercial_provider_quote_read ON subscription_promotion_reservations")
	if w = request(provider.Access); w.Code != 503 || !strings.Contains(w.Body.String(), "subscription.quote_unavailable") {
		t.Fatal("lost complete visibility returned quote", w.Code, w.Body.String())
	}
	exec("CREATE POLICY commercial_provider_quote_read ON subscription_promotion_reservations FOR SELECT TO " + fixture.Cap + " USING(true)")
	if w = request(provider.Access); w.Code != 200 {
		t.Fatal("role recovery", w.Code)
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
