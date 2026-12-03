package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

type originRecorder struct {
	domains []string
}

func (r *originRecorder) Send(context.Context, string, string) error {
	r.domains = append(r.domains, "")
	return nil
}

func (r *originRecorder) SendForOrigin(_ context.Context, _, _, origin string) error {
	r.domains = append(r.domains, origin)
	return nil
}

func TestOTPDomainUsesValidatedApexAndTenantOrigin(t *testing.T) {
	ctx, db, seedIdentity := tenantQuoteFixture(t)
	owner := tenantQuoteLogin(t, ctx, seedIdentity, "provider")
	id := identity.NewID("biz")
	var tenant string
	if err := db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published)
 VALUES($1,$2,'{"name":"OTP fixture","services":[],"week":[]}',true) RETURNING username`, id, owner.Principal).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	tenantProGrant(t, ctx, db, id, now.Add(-time.Hour), now.Add(time.Hour))
	const apex = "https://domain.fixture.test"
	config, err := publicsite.New(apex, "domain.fixture.test")
	if err != nil {
		t.Fatal(err)
	}
	recorder := &originRecorder{}
	service, err := identity.New(db, bytes.Repeat([]byte{26}, 32), recorder)
	if err != nil {
		t.Fatal(err)
	}
	handlers := routes(func(context.Context) error { return nil }, t.TempDir(), &httpapi.Auth{
		Origin: apex, Sites: config, Service: service, Shop: &shop.Store{DB: db, Identity: service}, Secure: true,
	})
	tenantOrigin := config.TenantOrigin(tenant)
	for _, tc := range []struct {
		name, url, origin, realm, secFetch, expected string
		status                                       int
	}{
		{"apex", apex, apex, "provider", "same-origin", apex, 201},
		{"tenant", tenantOrigin, tenantOrigin, "customer", "same-origin", tenantOrigin, 201},
		{"api alias uses apex", "https://api.domain.fixture.test", apex, "customer", "same-site", apex, 201},
		{"foreign origin", apex, "https://outside.test", "provider", "cross-site", "", 403},
		{"cross-site cannot spoof apex", apex, apex, "provider", "cross-site", "", 403},
		{"cross-tenant cannot use apex", tenantOrigin, apex, "customer", "same-site", "", 403},
		{"foreign host", "https://outside.test", apex, "customer", "same-origin", "", 404},
		{"unregistered tenant", "https://not-enrolled.domain.fixture.test", "https://not-enrolled.domain.fixture.test", "customer", "same-origin", "", 404},
		{"provider forbidden on tenant", tenantOrigin, tenantOrigin, "provider", "same-origin", "", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := len(recorder.domains)
			phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
			req := httptest.NewRequest(http.MethodPost, tc.url+"/v1/"+tc.realm+"/auth/otp/request", strings.NewReader(fmt.Sprintf(`{"phone":%q}`, phone))).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Sec-Fetch-Site", tc.secFetch)
			req.Header.Set("X-Forwarded-Host", "outside.test")
			req.Header.Set("Forwarded", `proto=http;host=outside.test`)
			w := httptest.NewRecorder()
			handlers.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.expected == "" && len(recorder.domains) != before {
				t.Fatal("blocked request invoked SMS")
			}
			if tc.expected != "" && (len(recorder.domains) != before+1 || recorder.domains[before] != tc.expected) {
				t.Fatalf("wrong outbound origin: %v", recorder.domains[before:])
			}
		})
	}
}
