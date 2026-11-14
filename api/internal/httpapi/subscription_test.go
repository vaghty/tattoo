package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubscriptionReadDoesNotCreateAccessOrExposeAnotherOwner(t *testing.T) {
	f := newSecurityFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/provider/subscription?provider_id=999&business_id=foreign", nil).WithContext(f.ctx)
	req.AddCookie(&http.Cookie{Name: "provider_session", Value: f.sessions["provider"].Access})
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, req)
	var body struct {
		Status          string            `json:"status"`
		CheckoutEnabled bool              `json:"checkout_enabled"`
		Effective       bool              `json:"effective"`
		Orders          []json.RawMessage `json:"orders"`
		Grants          []json.RawMessage `json:"grants"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || body.Status != "no_business" || body.Effective || body.CheckoutEnabled || len(body.Orders) != 0 || len(body.Grants) != 0 {
		t.Fatalf("unexpected owner status: %d %s", w.Code, w.Body.String())
	}
	f.assertNoEffects(t)
}
