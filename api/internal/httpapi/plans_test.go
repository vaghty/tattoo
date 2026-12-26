package httpapi

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"vaghty.com/barbers/internal/money"

	"vaghty.com/barbers/internal/subscription"
)

func TestPublicPlansShowAvailableProTermsWithSalesClosedWithoutGateway(t *testing.T) {
	mux := http.NewServeMux()
	RegisterPlans(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans", nil))
	var got struct {
		Version      string `json:"catalogue_version"`
		SalesEnabled bool   `json:"sales_enabled"`
		Terms        []struct {
			ID     string            `json:"id"`
			Plan   subscription.Plan `json:"plan"`
			Months int               `json:"paid_months"`
			Price  string            `json:"price_rial"`
		} `json:"terms"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	expected := subscription.ProCatalogue()
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || got.SalesEnabled ||
		got.Version != subscription.ProCatalogueVersion || len(got.Terms) != 6 {
		t.Fatalf("unexpected public plans: %d %s", w.Code, w.Body.String())
	}
	for i, term := range got.Terms {
		offer := expected[i]
		if term.ID != offer.ID || term.Plan != offer.Plan || term.Months != offer.PaidMonths || term.Price != offer.PriceRial.String() {
			t.Fatalf("unexpected term: %+v", term)
		}
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans/referral?code=broken!&code=duplicate", nil))
	if w.Code != http.StatusOK || w.Body.String() != "{\"valid\":false}\n" {
		t.Fatalf("invalid referral: %d %s", w.Code, w.Body.String())
	}
}

type publicProjectionFixture struct {
	visible bool
	raw     []byte
	err     error
}

func (p publicProjectionFixture) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row { return p }
func (p publicProjectionFixture) Scan(dest ...any) error {
	if p.err != nil {
		return p.err
	}
	*(dest[0].(*bool)) = p.visible
	*(dest[1].(*[]byte)) = []byte(`{"as_of":"2026-12-26T12:00:00Z","next_known_change_at":null,"rows":` + string(p.raw) + `}`)
	return nil
}

func TestCommercialPublicProjectionHTTPAdapter(t *testing.T) {
	terms := []byte(`[
 {"id":"basic-free","revision":1,"variant":"basic-free-r1","plan":"basic","months":0,"base_rial":"0","payable_rial":"0","name":"پایه","description":"","recommended":false,"promotion_label":"","promotion_ends_at":null},
 {"id":"pro-monthly","revision":1,"variant":"pro-monthly-r1","plan":"pro","months":1,"base_rial":"9900000","payable_rial":"9900000","name":"پرو ماهانه","description":"","recommended":false,"promotion_label":"","promotion_ends_at":null},
 {"id":"pro-annual","revision":1,"variant":"pro-annual-r1","plan":"pro","months":12,"base_rial":"60000000","payable_rial":"60000000","name":"پرو سالانه","description":"","recommended":true,"promotion_label":"","promotion_ends_at":null}]`)
	request := func(p publicProjectionFixture) *httptest.ResponseRecorder {
		t.Helper()
		mux := http.NewServeMux()
		RegisterPlans(mux, &money.Store{CommercialPublicCatalogueReader: p})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans", nil))
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache header")
		}
		return w
	}
	w := request(publicProjectionFixture{raw: []byte("[]")})
	if w.Code != 200 || !strings.Contains(w.Body.String(), subscription.ProCatalogueVersion) {
		t.Fatal("marker false legacy", w.Code, w.Body.String())
	}
	w = request(publicProjectionFixture{visible: true, raw: terms})
	var c subscription.CommercialPublicCatalogue
	if e := json.Unmarshal(w.Body.Bytes(), &c); e != nil || w.Code != 200 || c.CatalogueVersion != subscription.DynamicCatalogueVersion || c.SalesEnabled || len(c.Terms) != 3 || c.Terms[2].MonthlyEquivalentRial != 5000000 || c.Terms[2].DiscountPercent != 49 || c.Terms[2].SavingsRial != 58800000 {
		t.Fatal("dynamic read", c, w.Code, e)
	}
	for _, x := range []publicProjectionFixture{{visible: true, raw: []byte(strings.Replace(string(terms), `"payable_rial":"9900000"`, `"payable_rial":"7900000"`, 1))}, {err: pgx.ErrNoRows}, {visible: true, raw: []byte("[]")}, {visible: false, raw: terms}, {visible: true, raw: []byte("null")}, {visible: true, raw: []byte("[{}]")}, {visible: true, raw: []byte(`[{"private":"sentinel"}]`)}} {
		w = request(x)
		if w.Code != 503 || !strings.Contains(w.Body.String(), "subscription.catalogue_unavailable") || strings.Contains(w.Body.String(), subscription.ProCatalogueVersion) {
			t.Fatal("misleading fallback", w.Code, w.Body.String())
		}
	}
}
