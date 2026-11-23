package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPublicPlansShowTwoLaunchTermsWithSalesClosed(t *testing.T) {
	mux := http.NewServeMux()
	RegisterPlans(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans", nil))
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"catalogue_version": "basic-pro-2026-11-21-v1",
		"sales_enabled":     false,
		"terms": []any{
			map[string]any{"id": "basic-free", "plan": "basic", "paid_months": float64(0), "price_rial": "0"},
			map[string]any{"id": "pro-monthly-v1", "plan": "pro", "paid_months": float64(1), "price_rial": "9900000"},
		},
	}
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected public plans: status=%d body=%s", w.Code, w.Body.String())
	}
}
