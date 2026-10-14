package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
)

func TestFinanceHTTPRealmAndOriginBoundaries(t *testing.T) {
	ident, e := identity.New(nil, bytes.Repeat([]byte{61}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	finance := &money.Store{}
	a := &httpapi.Auth{Service: ident, Money: finance, Campaign: &campaign.Store{Money: finance}, Origin: "https://app.test"}
	handler := routes(func(context.Context) error { return nil }, t.TempDir(), a)
	for _, tc := range []struct{ method, path, other string }{{"GET", "/v1/customer/wallet", "provider"}, {"POST", "/v1/customer/payments", "provider"}, {"POST", "/v1/customer/bookings/a/fund", "provider"}, {"POST", "/v1/customer/wallet/refunds", "provider"}, {"POST", "/v1/provider/kyc", "customer"}, {"POST", "/v1/provider/wallet/withdrawals", "customer"}, {"POST", "/v1/provider/campaigns/a/send", "customer"}, {"GET", "/v1/provider/campaigns/audience", "customer"}} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		r.Header.Set("Origin", "https://app.test")
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: tc.other + "_session", Value: strings.Repeat("a", 64)})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
		if tc.method == "POST" {
			r = httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
			r.Header.Set("Origin", "https://evil.test")
			w = httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != 403 {
				t.Fatalf("cross origin %s: %d", tc.path, w.Code)
			}
		}
	}
}
