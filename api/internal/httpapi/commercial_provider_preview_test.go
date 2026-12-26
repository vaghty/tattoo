package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/subscription"
)

type providerProjectionFixture struct {
	t               *testing.T
	session, access string
	calls           int
	raw             []byte
	err             error
}

func (p *providerProjectionFixture) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	p.t.Helper()
	p.calls++
	if sql != `SELECT projection FROM subscription_provider_quote_projection($1,$2,$3)` || len(args) != 3 || args[0] != p.session || args[2] != "pro-annual" {
		p.t.Fatal("incorrect fixed query")
	}
	digest := sha256.Sum256([]byte(p.access))
	got, ok := args[1].([]byte)
	if !ok || string(got) != string(digest[:]) {
		p.t.Fatal("cookie was not converted to exact credential digest")
	}
	return p
}
func (p *providerProjectionFixture) Scan(dest ...any) error {
	if p.err != nil {
		return p.err
	}
	*(dest[0].(*[]byte)) = p.raw
	return nil
}
func TestCommercialProviderPreviewHTTPAdapter(t *testing.T) {
	f := newSecurityFixture(t)
	provider := f.sessions["provider"]
	customer := f.sessions["customer"]
	reader := &providerProjectionFixture{t: t, session: provider.ID, access: provider.Access, raw: []byte(`{"state":"quoted","as_of":"2026-12-26T12:00:00Z","offer":{"id":"pro-annual","revision":1,"base_variant":"pro-annual-r1","variant":"pro-annual-r1","epoch":"dynamic-pro-v1","plan":"pro","months":12,"base_rial":"60000000","payable_rial":"60000000","name":"پرو سالانه","description":"","recommended":true,"promotion_id":null,"promotion_revision":null,"promotion_kind":null,"promotion_discount_value":null,"promotion_label":null,"promotion_starts_at":null,"promotion_ends_at":null}}`)}
	finance := &money.Store{DB: f.db, CommercialProviderQuoteReader: reader}
	mux := http.NewServeMux()
	Auth{Service: f.service, Shop: &shop.Store{DB: f.db}, Money: finance, Origin: securityOrigin}.RegisterSubscription(mux)
	request := func(access, query string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, securityOrigin+"/v1/provider/subscription/quote?"+query, nil)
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
	for _, access := range []string{"", customer.Access} {
		if w := request(access, "offer_id=pro-annual"); w.Code != 401 || reader.calls != 0 {
			t.Fatal("foreign realm", w.Code, reader.calls)
		}
	}
	for _, q := range []string{"offer_id=pro-annual&provider_id=1", "offer_id=pro-annual&offer_id=pro-monthly", "offer_id=invalid%20id", "offer_id=pro-annual&provider_id=%", "offer_id=pro-annual&garbage=x;y", ""} {
		if w := request(provider.Access, q); w.Code != 400 || reader.calls != 0 {
			t.Fatal("caller selected invalid query", q, w.Code, reader.calls)
		}
	}
	w := request(provider.Access, "offer_id=pro-annual")
	var got subscription.CommercialProviderPreview
	if e := json.Unmarshal(w.Body.Bytes(), &got); e != nil || w.Code != 200 || got.Offer == nil || got.Offer.PriceRial != 60000000 || got.SalesAvailable || reader.calls != 1 {
		t.Fatal("authenticated adapter", w.Code, got, e)
	}
	if strings.Contains(w.Body.String(), provider.ID) || strings.Contains(w.Body.String(), provider.Access) {
		t.Fatal("credential leak")
	}
	reader.err = pgx.ErrNoRows
	if w = request(provider.Access, "offer_id=pro-annual"); w.Code != 503 || !strings.Contains(w.Body.String(), "subscription.quote_unavailable") {
		t.Fatal("no legacy fallback", w.Code, w.Body.String())
	}
	finance.CommercialProviderQuoteReader = nil
	if w = request(provider.Access, "offer_id=pro-annual"); w.Code != 503 {
		t.Fatal("unconfigured reader", w.Code)
	}
}
