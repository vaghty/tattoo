package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
)

func TestProviderBoundaryRejectsUnpaidOperations(t *testing.T) {
	f := newSecurityFixture(t)
	s := &money.Store{DB: f.db}
	s.RestrictToSubscriptions()
	a := Auth{Service: f.service, Money: s, Shop: &shop.Store{DB: f.db}}
	h := a.ProviderBoundary(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	check := func(method, path string, want int) {
		req := httptest.NewRequest(method, "/v1/"+path, nil).WithContext(f.ctx)
		req.AddCookie(&http.Cookie{Name: "provider_session", Value: f.sessions["provider"].Access})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if strings.HasPrefix(path, "provider/") && !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Errorf("cacheable provider response: %s %s", method, path)
		}
		if w.Code != want {
			t.Errorf("%s %s: %d", method, path, w.Code)
		}
	}
	check("GET", "provider/workspace", 403)
	if _, err := f.db.Exec(f.ctx, "INSERT INTO businesses(id,owner_id,document,business_type) VALUES($1,$2,'{}','tattoo')", f.profiles["provider"].ID, f.sessions["provider"].Principal); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"provider/workspace", "provider/media/secret", "provider/notifications/stream", "provider/home", "provider/calendar", "provider/payments/id/other", "provider/profile/extra"} {
		check("GET", path, 403)
	}
	check("POST", "provider/workspace", 403)
	check("PATCH", "provider/profile", 403)
	check("GET", "provider/notification-preferences", 403)
	check("PATCH", "provider/notification-preferences", 403)
	check("GET", "provider/subscription", 204)
	check("GET", "provider/payments/id", 204)
	check("POST", "provider/subscription/purchase", 204)
	check("GET", "customer/bookings", 204)
	// Pin the exceptions independently of recoveryEndpoint. A 204 here only
	// means the downstream handler is responsible for owner and CSRF checks.
	protected, forwarded := 0, 0
	for _, route := range securityPrivateRoutes(t) {
		if route.realm != "provider" {
			continue
		}
		path := strings.TrimPrefix(route.path, "/v1/")
		switch route.method + " " + path {
		case "GET provider/profile", "GET provider/capabilities", "GET provider/subscription", "GET provider/subscription/offers", "POST provider/enrollment", "POST provider/subscription/purchase", "GET provider/payments/{id}", "POST provider/payments/{id}/simulate":
			check(route.method, path, 204)
			forwarded++
		default:
			check(route.method, path, 403)
			protected++
		}
	}
	if protected != 99 || forwarded != 8 {
		t.Fatalf("review provider boundary: %d protected, %d forwarded", protected, forwarded)
	}
	check("HEAD", "provider/media/secret", 403)
	check("POST", "provider/subscription/offers", 403)
	check("GET", "provider/subscription/purchase", 403)
}
