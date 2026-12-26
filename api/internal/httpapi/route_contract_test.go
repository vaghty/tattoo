package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
)

// Resolve patterns without running handlers or touching any external dependency.
// The admin subrouter is inspected behind the production host boundary.
func TestDeclaredOperationsResolve(t *testing.T) {
	public := &inventoryMux{ServeMux: http.NewServeMux()}
	Auth{Service: &identity.Service{}, Shop: &shop.Store{}, Money: &money.Store{}, Campaign: &campaign.Store{}, Media: &media.Store{}, SMSCallbacks: true}.Register(public)
	admin := &inventoryMux{ServeMux: http.NewServeMux()}
	(&Admin{}).registerRoutes(admin)
	seen := map[string]bool{}
	for _, path := range []string{"../../openapi.json", "../../../admin/docs/openapi.json"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var spec struct {
			Paths map[string]map[string]json.RawMessage
		}
		if err = json.Unmarshal(raw, &spec); err != nil {
			t.Fatal(err)
		}
		if len(spec.Paths) == 0 {
			t.Fatal("empty spec", path)
		}
		for pattern, ops := range spec.Paths {
			if pattern == "/v1/health" || pattern == "/v1/ready" {
				continue
			}
			mux := public
			if strings.HasPrefix(pattern, "/v1/admin/") {
				mux = admin
			}
			for method := range ops {
				switch method {
				case "get", "post", "delete", "patch", "put", "head", "options", "trace":
				default:
					continue
				}
				want := strings.ToUpper(method) + " " + pattern
				if seen[want] {
					t.Errorf("duplicate operation %s", want)
				}
				seen[want] = true
				_, got := mux.Handler(httptest.NewRequest(strings.ToUpper(method), pattern, nil))
				if got != want {
					t.Errorf("%s matched %q", want, got)
				}
			}
		}
	}
	for _, mux := range []*inventoryMux{public, admin} {
		for _, op := range mux.operations {
			if !seen[op] {
				t.Errorf("registered operation missing from OpenAPI: %s", op)
			}
		}
	}
	t.Logf("%d declared operations resolved outside health probes", len(seen))
}

func TestSubscriptionRouteBoundary(t *testing.T) {
	m := &money.Store{}
	m.RestrictToSubscriptions()
	mux := http.NewServeMux()
	Auth{Service: &identity.Service{}, Shop: &shop.Store{}, Money: m}.Register(mux)
	for operation, allowed := range map[string]bool{
		"POST /v1/customer/payments":                      false,
		"POST /v1/customer/bookings/{id}/fund":            false,
		"GET /v1/customer/wallet":                         false,
		"GET /v1/provider/wallet":                         false,
		"POST /v1/provider/subscription/purchase":         true,
		"POST /v1/provider/subscription/purchase-receipt": true,
		"GET /v1/provider/subscription/offers":            true,
		"GET /v1/customer/bookings":                       true,
		"POST /v1/customer/bookings/{id}/cancel":          true,
		"GET /v1/customer/notifications/stream":           true,
		"GET /v1/provider/notifications/stream":           true,
		"GET /v1/admin/system":                            false,
	} {
		method, path, _ := strings.Cut(operation, " ")
		_, got := mux.Handler(httptest.NewRequest(method, path, nil))
		if (allowed && got != operation) || (!allowed && got != "") {
			t.Errorf("%s: allowed=%t matched=%q", operation, allowed, got)
		}
	}
}

func TestPrivateBookingRoutesBelongToBooking(t *testing.T) {
	a := Auth{Shop: &shop.Store{}}
	booking, notifications := http.NewServeMux(), http.NewServeMux()
	a.RegisterBooking(booking)
	a.RegisterNotifications(notifications)
	for _, realm := range []string{"provider", "customer"} {
		for _, suffix := range []string{"details", "calendar.ics"} {
			path := "/v1/" + realm + "/bookings/{id}/" + suffix
			r := httptest.NewRequest("GET", path, nil)
			if _, pattern := booking.Handler(r); pattern != "GET "+path {
				t.Errorf("missing %s", path)
			}
			if _, pattern := notifications.Handler(r); pattern != "" {
				t.Errorf("unexpected registration %s", pattern)
			}
		}
	}
}

type inventoryMux struct {
	*http.ServeMux
	operations []string
}

func (m *inventoryMux) Handle(pattern string, h http.Handler) {
	m.ServeMux.Handle(pattern, h)
	if pattern != "/v1/admin/" {
		m.operations = append(m.operations, pattern)
	}
}
func (m *inventoryMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, http.HandlerFunc(h))
}

// Run with -v to capture a deterministic manifest for each configuration.
// These record registrations only. Authorization is enforced by handlers.
func TestRouteProfiles(t *testing.T) {
	manifest, err := os.ReadFile("testdata/route_profiles.tsv")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n")[1:] {
		op, profiles, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("invalid route inventory row %q", line)
		}
		for _, name := range strings.Split(profiles, ",") {
			expected[name] = append(expected[name], op)
		}
	}
	if len(expected) != 4 {
		t.Fatalf("unexpected route profiles: %d", len(expected))
	}
	for _, profile := range []string{"scheduling", "subscriptions", "full", "admin"} {
		t.Run(profile, func(t *testing.T) {
			m := &inventoryMux{ServeMux: http.NewServeMux()}
			a := Auth{Service: &identity.Service{}, Shop: &shop.Store{}, Media: &media.Store{}}
			switch profile {
			case "admin":
				(&Admin{}).registerRoutes(m)
			case "scheduling":
				a.Shop.SchedulingOnly = true
			case "subscriptions":
				a.Money = &money.Store{}
				a.Money.RestrictToSubscriptions()
			case "full":
				a.Money = &money.Store{}
				a.Campaign = &campaign.Store{}
				a.SMSCallbacks = true
			}
			if profile != "admin" {
				a.Register(m)
			}
			slices.Sort(m.operations)
			if !slices.Equal(expected[profile], m.operations) {
				for _, op := range m.operations {
					if !slices.Contains(expected[profile], op) {
						t.Errorf("unexpected registration %s", op)
					}
				}
				for _, op := range expected[profile] {
					if !slices.Contains(m.operations, op) {
						t.Errorf("missing registration %s", op)
					}
				}
				t.Error("profile drift: review testdata/route_profiles.tsv")
			}
			if len(m.operations) == 0 {
				t.Fatal("empty registration set")
			}
			for _, op := range m.operations {
				t.Logf("route %s %s", profile, op)
				_, path, _ := strings.Cut(op, " ")
				if strings.HasPrefix(path, "/v1/admin/") != (profile == "admin") {
					t.Errorf("wrong realm: %s", op)
				}
				if profile == "subscriptions" || profile == "scheduling" {
					for _, prefix := range []string{"/v1/customer/wallet", "/v1/customer/payments", "/v1/provider/wallet"} {
						if path == prefix || strings.HasPrefix(path, prefix+"/") {
							t.Errorf("finance route in restricted profile: %s", op)
						}
					}
					if strings.HasSuffix(path, "/fund") {
						t.Errorf("funding enabled: %s", op)
					}
				}
			}
		})
	}
}

// No DB is configured. A handler must reject a missing session before any
// tenant read, even when a cookie for the opposite realm is present.
func TestPrivateRoutesRejectUnrelatedSession(t *testing.T) {
	const origin = "https://app.test"
	m := &inventoryMux{ServeMux: http.NewServeMux()}
	Auth{Origin: origin, Service: &identity.Service{}, Shop: &shop.Store{}, Money: &money.Store{}, Campaign: &campaign.Store{}, Media: &media.Store{}, SMSCallbacks: true}.Register(m)
	for _, op := range m.operations {
		method, path, _ := strings.Cut(op, " ")
		parts := strings.Split(path, "/")
		realm := parts[2]
		if (realm != "customer" && realm != "provider") || parts[3] == "auth" {
			continue
		}
		other := "customer"
		if realm == "customer" {
			other = "provider"
		}
		t.Run(op, func(t *testing.T) {
			for _, wrongRealm := range []bool{false, true} {
				r := httptest.NewRequest(method, path, strings.NewReader("{}"))
				r.Header.Set("Origin", origin)
				r.Header.Set("Content-Type", "application/json")
				if wrongRealm {
					r.AddCookie(&http.Cookie{Name: other + "_session", Value: strings.Repeat("a", 64)})
				}
				w := httptest.NewRecorder()
				m.ServeHTTP(w, r)
				if w.Code != http.StatusUnauthorized {
					t.Errorf("other realm=%t status=%d", wrongRealm, w.Code)
				}
			}
		})
	}
}
