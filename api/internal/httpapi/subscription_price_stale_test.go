package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vaghty.com/barbers/internal/subscription"
)

func TestDynamicSubscriptionPriceStaleHTTP(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/v1/provider/subscription/purchase", nil)
	w := httptest.NewRecorder()
	moneyFail(w, r, subscription.ErrCommercialQuoteStale)
	var response struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusConflict || response.Code != "subscription.price_stale" || response.Message == "" {
		t.Fatalf("unexpected stale quote response: %d %#v %v", w.Code, response, err)
	}
}
