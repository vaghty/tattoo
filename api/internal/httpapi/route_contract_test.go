package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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
	public := http.NewServeMux()
	Auth{Service: &identity.Service{}, Shop: &shop.Store{}, Money: &money.Store{}, Campaign: &campaign.Store{}, Media: &media.Store{}, SMSCallbacks: true}.Register(public)
	admin := (&Admin{}).routes()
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
	t.Logf("%d declared operations resolved outside health probes", len(seen))
}

func TestSubscriptionRouteBoundary(t *testing.T) {
	m := &money.Store{}
	m.RestrictToSubscriptions()
	mux := http.NewServeMux()
	Auth{Service: &identity.Service{}, Shop: &shop.Store{}, Money: m}.Register(mux)
	for operation, allowed := range map[string]bool{
		"POST /v1/customer/payments":              false,
		"POST /v1/customer/bookings/{id}/fund":    false,
		"GET /v1/customer/wallet":                 false,
		"GET /v1/provider/wallet":                 false,
		"POST /v1/provider/subscription/purchase": true,
		"GET /v1/provider/subscription/offers":    true,
		"GET /v1/customer/bookings":               true,
		"POST /v1/customer/bookings/{id}/cancel":  true,
		"GET /v1/customer/notifications/stream":   true,
		"GET /v1/provider/notifications/stream":   true,
		"GET /v1/admin/system":                    false,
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
