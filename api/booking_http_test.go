package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
)

// Provider cookies must never authorize customer checkout, even when the
// browser has a provider session and sends its CSRF token.
func TestBookingHTTPRequiresCustomerIdentity(t *testing.T) {
	service, err := identity.New(nil, bytes.Repeat([]byte{61}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	handler := routes(func(context.Context) error { return nil }, t.TempDir(), &httpapi.Auth{Service: service, Shop: &shop.Store{Identity: service}, Origin: "https://app.test"})
	for _, tc := range []struct{ method, path string }{{"POST", "/v1/customer/bookings"}, {"GET", "/v1/customer/bookings/apt_test"}, {"POST", "/v1/customer/bookings/apt_test/confirm"}} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
			req.Header.Set("Origin", "https://app.test")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-CSRF-Token", "provider-token")
			req.AddCookie(&http.Cookie{Name: "provider_session", Value: strings.Repeat("a", 64)})
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("provider-only browser got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
	req := httptest.NewRequest("POST", "/v1/customer/bookings", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://evil.test")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin checkout got %d", rec.Code)
	}
}

func TestCalendarHTTPRequiresProviderIdentity(t *testing.T) {
	service, err := identity.New(nil, bytes.Repeat([]byte{61}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	handler := routes(func(context.Context) error { return nil }, t.TempDir(), &httpapi.Auth{Service: service, Shop: &shop.Store{Identity: service}, Origin: "https://app.test"})
	for _, tc := range []struct{ method, path string }{{"GET", "/v1/provider/calendar/range?from=2026-10-03&to=2026-10-04"}, {"POST", "/v1/provider/appointments"}, {"PATCH", "/v1/provider/appointments/apt_test/time"}} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Origin", "https://app.test")
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "customer_session", Value: strings.Repeat("a", 64)})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("customer-only browser got %d for %s", rec.Code, tc.path)
		}
	}
}
