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

func TestProviderCapabilitiesShadowDoesNotChangeAccess(t *testing.T) {
	f := newSecurityFixture(t)
	const path = "/v1/provider/capabilities?provider_id=999&business_id=foreign&business_type=tattoo&paid=true"
	call := func(realm, url string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil).WithContext(f.ctx)
		if realm != "" {
			req.AddCookie(&http.Cookie{Name: "provider_session", Value: f.sessions[realm].Access})
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, req)
		return w
	}
	for _, realm := range []string{"", "customer"} {
		if got := call(realm, path); got.Code != 401 {
			t.Fatalf("realm %q reached projection: %d", realm, got.Code)
		}
	}
	got := call("provider", path)
	var out map[string]any
	if e := json.Unmarshal(got.Body.Bytes(), &out); e != nil || got.Code != 200 ||
		got.Header().Get("Cache-Control") != "no-store" || out["mode"] != "observe" ||
		out["version"] != "scheduling-access-v1" || out["business_type"] != nil ||
		out["provider_state"] != "business_required" || len(out) != 4 {
		t.Fatalf("wrong or excessive projection: %d %s", got.Code, got.Body)
	}
	if got := call("provider", "/v1/provider/workspace"); got.Code != 200 {
		t.Fatalf("shadow must not deny current workspace: %d", got.Code)
	}
	f.assertNoEffects(t)
}
