package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
