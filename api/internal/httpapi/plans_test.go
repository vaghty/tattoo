package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicPlansNeverAdvertiseActiveSalesOrPro(t *testing.T) {
	mux := http.NewServeMux()
	RegisterPlans(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans", nil))
	var result struct {
		Sales bool `json:"sales_enabled"`
		Terms []struct {
			Plan   string `json:"plan"`
			Months int    `json:"paid_months"`
			Price  string `json:"price_rial"`
		} `json:"terms"`
		Promotion struct {
			Status string `json:"status"`
		} `json:"promotion"`
		Pro struct {
			Purchasable bool `json:"purchasable"`
		} `json:"pro"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || result.Sales || result.Pro.Purchasable || result.Promotion.Status != "pending_policy" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unsafe catalogue response: %s", w.Body.String())
	}
	prices := map[int]string{1: "3300000", 3: "9900000", 6: "19800000", 12: "39600000"}
	if len(result.Terms) != len(prices) {
		t.Fatal("missing or unexpected terms")
	}
	for _, term := range result.Terms {
		if term.Plan != "basic" || prices[term.Months] != term.Price {
			t.Fatalf("unexpected term: %+v", term)
		}
		delete(prices, term.Months)
	}
	if len(prices) != 0 {
		t.Fatal("duplicate catalogue term")
	}
}
