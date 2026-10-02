package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestAuthHTTPFlow(t *testing.T) {
	u := os.Getenv("TEST_DATABASE_URL")
	if u == "" {
		t.Skip("real Postgres needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, u)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	service, e := identity.New(db, bytes.Repeat([]byte{11}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	service.UseTestCode("123456")
	handler := routes(func(context.Context) error { return nil }, t.TempDir(), &httpapi.Auth{Service: service, Origin: "https://app.test", Secure: true})
	cookies := map[string]*http.Cookie{}
	call := func(method, path, body, origin, csrf string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.RemoteAddr = "192.0.2.12:4567"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CSRF-Token", csrf)
		r.Header.Set("If-Match", "\"1\"")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	body := fmt.Sprintf(`{"phone":%q}`, phone)
	if w := call("POST", "/v1/customer/auth/otp/request", body, "https://evil.test", ""); w.Code != 403 {
		t.Fatal("origin", w.Code)
	}
	w := call("POST", "/v1/customer/auth/otp/request", body, "https://app.test", "")
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var challenge identity.Challenge
	if e = json.Unmarshal(w.Body.Bytes(), &challenge); e != nil {
		t.Fatal(e)
	}
	w = call("POST", "/v1/customer/auth/otp/verify", fmt.Sprintf(`{"challenge_id":%q,"code":"۱۲۳۴۵۶"}`, challenge.ID), "https://app.test", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var profile identity.Profile
	if e = json.Unmarshal(w.Body.Bytes(), &profile); e != nil {
		t.Fatal(e)
	}
	for _, c := range w.Result().Cookies() {
		cookies[c.Name] = c
		if !c.Secure || c.SameSite != http.SameSiteLaxMode {
			t.Fatal("insecure cookie")
		}
		if c.Name != "customer_csrf" && !c.HttpOnly {
			t.Fatal("credential readable")
		}
	}
	if w = call("GET", "/v1/customer/profile", "", "", ""); w.Code != 200 {
		t.Fatal("reload", w.Code)
	}
	cookies["provider_session"] = &http.Cookie{Name: "provider_session", Value: cookies["customer_session"].Value}
	if w = call("GET", "/v1/provider/profile", "", "", ""); w.Code != 401 {
		t.Fatal("wrong realm", w.Code)
	}
	if w = call("PATCH", "/v1/customer/profile", `{"name":"owner"}`, "https://app.test", ""); w.Code != 403 {
		t.Fatal("csrf", w.Code)
	}
	if w = call("PATCH", "/v1/customer/profile", `{"name":"owner","phone":"+989111111111"}`, "https://app.test", profile.CSRF); w.Code != 400 {
		t.Fatal("phone mutable", w.Code)
	}
	if w = call("PATCH", "/v1/customer/profile", `{"name":"owner"}`, "https://app.test", profile.CSRF); w.Code != 200 {
		t.Fatal("save", w.Code)
	}
	if w = call("PATCH", "/v1/customer/profile", `{"name":"stale"}`, "https://app.test", profile.CSRF); w.Code != 412 {
		t.Fatal("version", w.Code)
	}
	if w = call("POST", "/v1/customer/auth/logout", `{}`, "https://app.test", profile.CSRF); w.Code != 204 {
		t.Fatal("logout", w.Code)
	}
	if w = call("GET", "/v1/customer/profile", "", "", ""); w.Code != 401 {
		t.Fatal("revocation", w.Code)
	}
}
func TestTestSMSRejectedOutsideIsolatedRuntime(t *testing.T) {
	t.Setenv("DEV_ALLOW_NETWORK", "")
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_ORIGIN", "https://app.test")
	t.Setenv("AUTH_KEY_B64", "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=")
	t.Setenv("SMS_PROVIDER", "test")
	if _, err := authConfig(nil); err == nil {
		t.Fatal("test SMS in production")
	}
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_ORIGIN", "http://127.0.0.1:18080")
	t.Setenv("ADDR", "0.0.0.0:18080")
	t.Setenv("DATABASE_URL", "postgres://test/test")
	if _, err := authConfig(nil); err == nil {
		t.Fatal("test mode externally bound")
	}
}

func TestNetworkFixtureRequiresExplicitIsolatedConfiguration(t *testing.T) {
	t.Setenv("AUTH_KEY_B64", "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=")
	t.Setenv("SMS_PROVIDER", "test")
	t.Setenv("ADDR", "0.0.0.0:18082")
	t.Setenv("APP_ORIGIN", "http://192.168.1.20:3000")
	t.Setenv("TRUSTED_PROXY_CIDR", "")
	for _, tc := range []struct {
		name, environment, optIn, database string
		allowed                            bool
	}{
		{"LAN fixture", "test", "1", "barbers_test", true},
		{"no opt in", "test", "", "barbers_test", false},
		{"production", "production", "1", "barbers_test", false},
		{"development", "development", "1", "barbers_test", false},
		{"wrong database", "test", "1", "vaghty", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.environment)
			t.Setenv("DEV_ALLOW_NETWORK", tc.optIn)
			t.Setenv("DATABASE_URL", "postgres://dev@127.0.0.1/"+tc.database)
			_, err := authConfig(nil)
			if (err == nil) != tc.allowed {
				t.Fatalf("allowed=%v, error=%v", tc.allowed, err)
			}
		})
	}
}
