package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/migrations"
)

const securityOrigin = "https://security-fixture.test"

type securityRoute struct{ method, path, realm string }

func securityContractPaths(t *testing.T) map[string]map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile("../../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	return contract.Paths
}

// Keep the security target list tied to the reviewed contract, rather than a
// hand-picked subset of convenient handlers. Auth-family routes use refresh/OTP
// credentials and belong to a separate test slice, not this access-cookie gate.
func securityPrivateRoutes(t *testing.T) []securityRoute {
	t.Helper()
	var routes []securityRoute
	mutations := 0
	for path, operations := range securityContractPaths(t) {
		for _, realm := range []string{"customer", "provider"} {
			prefix := "/v1/" + realm + "/"
			if !strings.HasPrefix(path, prefix) || strings.HasPrefix(path, prefix+"auth/") {
				continue
			}
			for method := range operations {
				switch method {
				case "get", "post", "patch", "delete", "put", "head", "options":
				default:
					continue
				}
				routes = append(routes, securityRoute{method: strings.ToUpper(method), path: path, realm: realm})
				if method != "get" && method != "head" && method != "options" {
					mutations++
				}
			}
		}
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].path == routes[j].path {
			return routes[i].method < routes[j].method
		}
		return routes[i].path < routes[j].path
	})
	// Independently scoped comments, discussions and appointment rating operations supplement general ratings.
	// The live-session tables exercise every route in the inventory.
	// Provider commercial quote GET and purchase-receipt POST are now covered too.
	if len(routes) != 164 || mutations != 91 {
		t.Fatalf("review security matrix and target counts after a contract change: %d private routes, %d mutations", len(routes), mutations)
	}
	return routes
}

func TestSecurityBoundaryPrivateRouteInventory(t *testing.T) {
	securityPrivateRoutes(t)
}

func TestSecurityBoundaryBookingAndNotificationRouteCoverage(t *testing.T) {
	paths := securityContractPaths(t)
	routes := securityPrivateRoutes(t)
	selected := make(map[securityRoute]bool, len(routes))
	for _, route := range routes {
		selected[route] = true
	}
	// Auth.Register mounts these protected reads and notification mutations.
	// Participant reads authenticate before domain reads, and mutations also
	// validate the shared Origin and CSRF requirements.
	for _, reviewed := range []struct {
		securityRoute
		operationID string
	}{
		{securityRoute{"GET", "/v1/provider/appointments", "provider"}, "listProviderAppointments"},
		{securityRoute{"GET", "/v1/provider/subscription", "provider"}, "getProviderSubscription"},
		{securityRoute{"GET", "/v1/provider/capabilities", "provider"}, "observeProviderCapabilities"},
		{securityRoute{"GET", "/v1/provider/service-portfolios/{id}", "provider"}, "getProviderServicePortfolio"},
		{securityRoute{"PATCH", "/v1/provider/service-portfolios/{id}", "provider"}, "editProviderServicePortfolio"},
		{securityRoute{"GET", "/v1/customer/favorites", "customer"}, "listCustomerFavorites"},
		{securityRoute{"GET", "/v1/customer/favorites/{businessID}", "customer"}, "getCustomerFavorite"},
		{securityRoute{"PUT", "/v1/customer/favorites/{businessID}", "customer"}, "setCustomerFavorite"},
		{securityRoute{"GET", "/v1/customer/businesses/{username}/review", "customer"}, "getOwnBusinessReview"},
		{securityRoute{"PUT", "/v1/customer/businesses/{username}/review", "customer"}, "saveOwnBusinessReview"},
		{securityRoute{"DELETE", "/v1/customer/businesses/{username}/review", "customer"}, "withdrawOwnBusinessReview"},
		{securityRoute{"GET", "/v1/customer/businesses/{username}/comments/{id}/replies", "customer"}, "listCustomerReviewReplies"},
		{securityRoute{"POST", "/v1/customer/businesses/{username}/comments/{id}/replies", "customer"}, "createCustomerReviewReply"},
		{securityRoute{"PATCH", "/v1/customer/businesses/{username}/comments/{id}/replies/{reply}", "customer"}, "editCustomerReviewReply"},
		{securityRoute{"DELETE", "/v1/customer/businesses/{username}/comments/{id}/replies/{reply}", "customer"}, "deleteCustomerReviewReply"},
		{securityRoute{"GET", "/v1/provider/comments/{id}/replies", "provider"}, "listProviderReviewReplies"},
		{securityRoute{"POST", "/v1/provider/comments/{id}/replies", "provider"}, "createProviderReviewReply"},
		{securityRoute{"PATCH", "/v1/provider/comments/{id}/replies/{reply}", "provider"}, "editProviderReviewReply"},
		{securityRoute{"DELETE", "/v1/provider/comments/{id}/replies/{reply}", "provider"}, "deleteProviderReviewReply"},
		{securityRoute{"POST", "/v1/provider/comments/{id}/replies/{reply}/hide", "provider"}, "hideProviderReviewReply"},
		{securityRoute{"GET", "/v1/customer/businesses/{username}/comments", "customer"}, "listCustomerBusinessComments"},
		{securityRoute{"POST", "/v1/customer/businesses/{username}/comments", "customer"}, "createCustomerBusinessComment"},
		{securityRoute{"PATCH", "/v1/customer/businesses/{username}/comments/{id}", "customer"}, "editCustomerBusinessComment"},
		{securityRoute{"DELETE", "/v1/customer/businesses/{username}/comments/{id}", "customer"}, "deleteCustomerBusinessComment"},
		{securityRoute{"GET", "/v1/provider/comments", "provider"}, "listProviderBusinessComments"},
		{securityRoute{"POST", "/v1/provider/comments/{id}/hide", "provider"}, "hideProviderBusinessComment"},
		{securityRoute{"GET", "/v1/customer/bookings/{id}/rating", "customer"}, "getOwnBookingRating"},
		{securityRoute{"PUT", "/v1/customer/bookings/{id}/rating", "customer"}, "saveOwnBookingRating"},
		{securityRoute{"DELETE", "/v1/customer/bookings/{id}/rating", "customer"}, "deleteOwnBookingRating"},
		{securityRoute{"GET", "/v1/customer/bookings/{id}/details", "customer"}, "getCustomerPrivateBookingDetails"},
		{securityRoute{"GET", "/v1/provider/bookings/{id}/details", "provider"}, "getProviderPrivateBookingDetails"},
		{securityRoute{"GET", "/v1/customer/bookings/{id}/calendar.ics", "customer"}, "downloadCustomerBookingCalendar"},
		{securityRoute{"GET", "/v1/provider/bookings/{id}/calendar.ics", "provider"}, "downloadProviderBookingCalendar"},
		{securityRoute{"GET", "/v1/customer/booking-requests", "customer"}, "listCustomerBookingRequests"},
		{securityRoute{"GET", "/v1/customer/booking-requests/{id}", "customer"}, "getCustomerBookingRequest"},
		{securityRoute{"POST", "/v1/customer/booking-requests/{id}/respond", "customer"}, "respondCustomerBookingRequest"},
		{securityRoute{"GET", "/v1/provider/booking-requests", "provider"}, "listProviderBookingRequests"},
		{securityRoute{"GET", "/v1/provider/booking-requests/{id}", "provider"}, "getProviderBookingRequest"},
		{securityRoute{"POST", "/v1/provider/booking-requests/{id}/respond", "provider"}, "respondProviderBookingRequest"},
		{securityRoute{"POST", "/v1/customer/booking-requests", "customer"}, "createCustomerBookingRequest"},
		{securityRoute{"POST", "/v1/customer/booking-requests/custom", "customer"}, "createCustomerCustomBookingRequest"},
		{securityRoute{"GET", "/v1/customer/booking-requests/{id}/slots", "customer"}, "listCustomerCustomBookingRequestSlots"},
		{securityRoute{"GET", "/v1/customer/booking-requests/{id}/attachments/{file}", "customer"}, "getCustomerBookingRequestAttachment"},
		{securityRoute{"GET", "/v1/provider/booking-requests/{id}/attachments/{file}", "provider"}, "getProviderBookingRequestAttachment"},
		{securityRoute{"GET", "/v1/customer/notification-preferences", "customer"}, "getCustomerNotificationPreferences"},
		{securityRoute{"PATCH", "/v1/customer/notification-preferences", "customer"}, "patchCustomerNotificationPreferences"},
		{securityRoute{"GET", "/v1/provider/notification-preferences", "provider"}, "getProviderNotificationPreferences"},
		{securityRoute{"PATCH", "/v1/provider/notification-preferences", "provider"}, "patchProviderNotificationPreferences"},
		{securityRoute{"GET", "/v1/customer/notifications", "customer"}, "listCustomerNotifications"},
		{securityRoute{"GET", "/v1/customer/notifications/stream", "customer"}, "streamCustomerNotifications"},
		{securityRoute{"POST", "/v1/customer/notifications/read", "customer"}, "readCustomerNotifications"},
		{securityRoute{"POST", "/v1/customer/notifications/ack", "customer"}, "acknowledgeCustomerNotifications"},
		{securityRoute{"POST", "/v1/provider/notifications/ack", "provider"}, "acknowledgeProviderNotifications"},
		{securityRoute{"GET", "/v1/customer/notification-devices", "customer"}, "listCustomerNotificationDevices"},
		{securityRoute{"POST", "/v1/customer/notification-devices", "customer"}, "registerCustomerNotificationDevice"},
		{securityRoute{"DELETE", "/v1/customer/notification-devices", "customer"}, "deleteCustomerNotificationDevice"},
	} {
		t.Run(reviewed.method+" "+reviewed.path, func(t *testing.T) {
			if !selected[reviewed.securityRoute] {
				t.Fatal("reviewed operation is absent from the live-session security tables")
			}
			var operation struct {
				ID       string                `json:"operationId"`
				Security []map[string][]string `json:"security"`
			}
			if err := json.Unmarshal(paths[reviewed.path][strings.ToLower(reviewed.method)], &operation); err != nil {
				t.Fatal(err)
			}
			if operation.ID != reviewed.operationID || len(operation.Security) != 1 || len(operation.Security[0]) != 1 {
				t.Fatal("reviewed operation identity or security alternatives changed")
			}
			if scopes, ok := operation.Security[0][reviewed.realm+"Session"]; !ok || len(scopes) != 0 {
				t.Fatal("reviewed operation lost its independent realm session requirement")
			}
		})
	}
}

type securitySMS struct{ calls atomic.Int32 }

func (s *securitySMS) Send(context.Context, string, string) error { s.calls.Add(1); return nil }

// No transport or live credential is available, even if a failed boundary were
// to reach a vendor-facing branch. Any such call is separately observable.
type securityGateway struct{ calls atomic.Int32 }

func (g *securityGateway) Request(context.Context, string, int64, string) (string, error) {
	g.calls.Add(1)
	return "", money.ErrUnavailable
}
func (g *securityGateway) Verify(context.Context, string, string, int64) (money.Capture, error) {
	g.calls.Add(1)
	return money.Capture{}, money.ErrUnavailable
}
func (g *securityGateway) CheckIdentity(context.Context, string, money.Identity) (bool, error) {
	g.calls.Add(1)
	return false, money.ErrUnavailable
}
func (g *securityGateway) Payout(context.Context, string, int64, money.Identity) (money.ExternalResult, error) {
	g.calls.Add(1)
	return money.ExternalResult{}, money.ErrUnavailable
}
func (g *securityGateway) Refund(context.Context, string, string, int64) (money.ExternalResult, error) {
	g.calls.Add(1)
	return money.ExternalResult{}, money.ErrUnavailable
}
func (g *securityGateway) Inquiry(context.Context, string) (money.ExternalResult, error) {
	g.calls.Add(1)
	return money.ExternalResult{}, money.ErrUnavailable
}

type securityCampaignSender struct{ calls atomic.Int32 }

func (s *securityCampaignSender) Send(context.Context, int64, string, string) (campaign.Delivery, error) {
	s.calls.Add(1)
	return campaign.Delivery{}, money.ErrUnavailable
}
func (s *securityCampaignSender) Status(context.Context, int64, int64) (campaign.Delivery, error) {
	s.calls.Add(1)
	return campaign.Delivery{}, money.ErrUnavailable
}

type securityFixture struct {
	service  *identity.Service
	ctx      context.Context
	db       *pgxpool.Pool
	handler  http.Handler
	sessions map[string]identity.Session
	profiles map[string]identity.Profile
	sms      *securitySMS
	gateway  *securityGateway
	campaign *securityCampaignSender
}

func newSecurityFixture(t *testing.T) *securityFixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); db.Close() })
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	f := &securityFixture{ctx: ctx, db: db, sessions: map[string]identity.Session{}, profiles: map[string]identity.Profile{}, sms: &securitySMS{}, gateway: &securityGateway{}, campaign: &securityCampaignSender{}}
	service, err := identity.New(db, bytes.Repeat([]byte{95}, 32), f.sms)
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	f.service = service
	for _, realm := range []string{"customer", "provider"} {
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		challenge, err := service.Request(ctx, realm, phone, phone)
		if err != nil {
			t.Fatal(err)
		}
		session, err := service.Verify(ctx, realm, challenge.ID, "123456")
		if err != nil {
			t.Fatal(err)
		}
		f.sessions[realm] = session
		profile, err := service.Profile(ctx, session)
		if err != nil {
			t.Fatal(err)
		}
		f.profiles[realm] = profile
	}
	finance := &money.Store{DB: db, Gateway: f.gateway, Origin: securityOrigin, Key: bytes.Repeat([]byte{96}, 32), PaymentsEnabled: true, RefundsEnabled: true, PayoutsEnabled: true, KYCEnabled: true, SMSEnabled: true}
	mux := http.NewServeMux()
	Auth{Service: service, Shop: &shop.Store{DB: db, Identity: service, RealPayments: true}, Media: &media.Store{DB: db}, Money: finance, Campaign: &campaign.Store{Money: finance, Identity: service, Sender: f.campaign, Enabled: true}, Origin: securityOrigin, Secure: true}.Register(mux)
	f.handler = Middleware(mux)
	// Genuine success controls establish that the access credentials are live and
	// correctly scoped; later 401/403 cases must not pass through expired fixtures.
	for realm, session := range f.sessions {
		req := httptest.NewRequest("GET", "/v1/"+realm+"/profile", nil).WithContext(ctx)
		req.AddCookie(&http.Cookie{Name: realm + "_session", Value: session.Access})
		response := httptest.NewRecorder()
		f.handler.ServeHTTP(response, req)
		var profile identity.Profile
		if err := json.Unmarshal(response.Body.Bytes(), &profile); err != nil || response.Code != 200 || profile.ID != f.profiles[realm].ID || profile.Realm != realm {
			t.Fatalf("valid %s access credential failed its own profile control: status=%d decode=%v", realm, response.Code, err)
		}
	}
	return f
}

func (f *securityFixture) assertNoEffects(t *testing.T) {
	t.Helper()
	var commands int
	err := f.db.QueryRow(f.ctx, `SELECT count(*) FROM command_results WHERE (realm='customer' AND actor_id=$1) OR (realm='provider' AND actor_id=$2)`, fmt.Sprint(f.sessions["customer"].Principal), fmt.Sprint(f.sessions["provider"].Principal)).Scan(&commands)
	if err != nil || commands != 0 {
		t.Fatalf("rejected boundary reached a domain command: count=%d err=%v", commands, err)
	}
	for _, realm := range []string{"customer", "provider"} {
		// Fixed table allowlist, never a request-provided SQL identifier.
		table := "customers"
		if realm == "provider" {
			table = "providers"
		}
		var version int64
		if err := f.db.QueryRow(f.ctx, "SELECT version FROM "+table+" WHERE id=$1", f.sessions[realm].Principal).Scan(&version); err != nil || version != f.profiles[realm].Version {
			t.Fatalf("rejected boundary changed %s profile: version=%d err=%v", realm, version, err)
		}
	}
	if f.sms.calls.Load() != 2 || f.gateway.calls.Load() != 0 || f.campaign.calls.Load() != 0 {
		t.Fatal("rejected boundary reached a vendor adapter", f.sms.calls.Load(), f.gateway.calls.Load(), f.campaign.calls.Load())
	}
}

func assertSecurityFailure(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var failure Error
	if err := json.Unmarshal(response.Body.Bytes(), &failure); err != nil || response.Code != status || failure.Code != code {
		t.Fatalf("wrong boundary/status: got %d code=%q decode=%v, want %d %s", response.Code, failure.Code, err, status, code)
	}
	if response.Header().Get("Cache-Control") != "no-store" || failure.RequestID == "" || failure.RequestID != response.Header().Get("X-Request-ID") {
		t.Fatal("rejection is cacheable or lost server correlation")
	}
}

func TestSecurityBoundaryValidOppositeRealmTokensDenied(t *testing.T) {
	routes := securityPrivateRoutes(t)
	f := newSecurityFixture(t)
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			otherRealm := "provider"
			if route.realm == "provider" {
				otherRealm = "customer"
			}
			other := f.sessions[otherRealm]
			path := strings.NewReplacer("{id}", "resource_not_owned", "{businessID}", "resource_not_owned", "{plan}", "pro").Replace(route.path)
			req := httptest.NewRequest(route.method, path, strings.NewReader(`{}`)).WithContext(f.ctx)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", securityOrigin)
			req.Header.Set("X-CSRF-Token", other.CSRF)
			req.Header.Set("If-Match", `"1"`)
			req.Header.Set("Idempotency-Key", identity.NewID("key"))
			// Renaming a live token must not turn it into the requested realm's
			// identity, even when the other correctly named cookie is also present.
			req.AddCookie(&http.Cookie{Name: route.realm + "_session", Value: other.Access})
			req.AddCookie(&http.Cookie{Name: otherRealm + "_session", Value: other.Access})
			response := httptest.NewRecorder()
			f.handler.ServeHTTP(response, req)
			assertSecurityFailure(t, response, http.StatusUnauthorized, "auth.session_expired")
		})
	}
	f.assertNoEffects(t)
}

func TestSecurityBoundaryValidSessionsEnforceMutationCSRFAndOrigin(t *testing.T) {
	routes := securityPrivateRoutes(t)
	f := newSecurityFixture(t)
	for _, route := range routes {
		if route.method == "GET" || route.method == "HEAD" || route.method == "OPTIONS" {
			continue
		}
		own := f.sessions[route.realm]
		otherRealm := "provider"
		if route.realm == "provider" {
			otherRealm = "customer"
		}
		for _, test := range []struct{ name, csrf, origin, site, code string }{
			{"missing_csrf", "", securityOrigin, "same-origin", "auth.csrf"},
			{"other_session_csrf", f.sessions[otherRealm].CSRF, securityOrigin, "same-origin", "auth.csrf"},
			{"missing_origin", own.CSRF, "", "same-origin", "request.origin"},
			{"wrong_origin", own.CSRF, "https://untrusted.example", "same-origin", "request.origin"},
			{"cross_site_with_exact_origin", own.CSRF, securityOrigin, "cross-site", "request.origin"},
		} {
			t.Run(route.method+" "+route.path+"/"+test.name, func(t *testing.T) {
				path := strings.NewReplacer("{id}", "resource_not_owned", "{businessID}", "resource_not_owned", "{plan}", "pro").Replace(route.path)
				// Deliberately invalid domain payload: the security gate must reject
				// before decoding. A later 400/404 is not an authorization pass.
				req := httptest.NewRequest(route.method, path, strings.NewReader(`{"boundary_probe":true}`)).WithContext(f.ctx)
				req.Header.Set("Content-Type", "application/json")
				if test.origin != "" {
					req.Header.Set("Origin", test.origin)
				}
				req.Header.Set("Sec-Fetch-Site", test.site)
				if test.csrf != "" {
					req.Header.Set("X-CSRF-Token", test.csrf)
				}
				req.Header.Set("If-Match", `"1"`)
				req.Header.Set("Idempotency-Key", identity.NewID("key"))
				req.AddCookie(&http.Cookie{Name: route.realm + "_session", Value: own.Access})
				response := httptest.NewRecorder()
				f.handler.ServeHTTP(response, req)
				assertSecurityFailure(t, response, http.StatusForbidden, test.code)
			})
		}
	}
	f.assertNoEffects(t)
}
