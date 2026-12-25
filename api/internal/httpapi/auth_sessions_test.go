package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestSessionManagementHTTPBothRealms(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL required")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	service, err := identity.New(db, bytes.Repeat([]byte{92}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	mux := http.NewServeMux()
	Auth{Service: service, Origin: "https://app.test"}.RegisterSessions(mux)
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			login := func(phone, realm string) identity.Session {
				c, err := service.Request(ctx, realm, phone, phone)
				if err != nil {
					t.Fatal(err)
				}
				s, err := service.Verify(ctx, realm, c.ID, "123456")
				if err != nil {
					t.Fatal(err)
				}
				if _, err = db.Exec(ctx, `UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE id=$1`, c.ID); err != nil {
					t.Fatal(err)
				}
				return s
			}
			phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
			a, b, c := login(phone, realm), login(phone, realm), login(phone, realm)
			otherRealm := "customer"
			if realm == "customer" {
				otherRealm = "provider"
			}
			cross := login(phone, otherRealm)
			foreign := login(fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000), realm)
			path := "/v1/" + realm + "/auth/sessions"
			req := func(method, suffix, body, origin, csrf, etag string, who identity.Session) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, path+suffix, strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				if suffix == "/revoke-others" {
					r.Header.Set("Idempotency-Key", "revoke-others-fixture")
				}
				if origin != "" {
					r.Header.Set("Origin", origin)
				}
				if csrf != "" {
					r.Header.Set("X-CSRF-Token", csrf)
				}
				if etag != "" {
					r.Header.Set("If-Match", etag)
				}
				if who.ID != "" {
					r.AddCookie(&http.Cookie{Name: who.Realm + "_session", Value: who.Access})
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, r)
				return rec
			}
			check := func(rec *httptest.ResponseRecorder, want int, code string) {
				t.Helper()
				if rec.Code != want {
					t.Fatalf("status=%d wanted=%d body=%s", rec.Code, want, rec.Body.String())
				}
				if rec.Header().Get("Cache-Control") != "no-store" {
					t.Fatal("missing no-store")
				}
				if code != "" {
					var e Error
					if json.Unmarshal(rec.Body.Bytes(), &e) != nil || e.Code != code {
						t.Fatal("unexpected code")
					}
				}
			}
			good := "https://app.test"
			check(req("GET", "", "", "", "", "", identity.Session{}), 401, "auth.session_expired")
			check(req("GET", "", "", "", "", "", cross), 401, "auth.session_expired")
			rec := req("GET", "", "", "", "", "", a)
			check(rec, 200, "")
			var page identity.SessionDevices
			if json.Unmarshal(rec.Body.Bytes(), &page) != nil || len(page.Items) != 3 {
				t.Fatal("bad list")
			}
			for _, secret := range []string{a.Access, a.Refresh, a.CSRF, b.Access, c.Refresh, cross.ID, foreign.ID, phone} {
				if strings.Contains(rec.Body.String(), secret) {
					t.Fatal("session list disclosed secret or other account")
				}
			}
			check(req("GET", "?before=bad", "", "", "", "", a), 400, "auth.invalid_session")
			check(req("GET", "?before="+b.ID+"&before="+c.ID, "", "", "", "", a), 400, "auth.invalid_session")
			check(req("GET", "?unexpected=x", "", "", "", "", a), 400, "auth.invalid_session")
			check(req("PATCH", "/"+b.ID, `{"name":"new"}`, "https://wrong.test", a.CSRF, `"1"`, a), 403, "request.origin")
			for _, header := range []http.Header{
				{"Origin": {good, "https://wrong.test"}, "Content-Type": {"application/json"}},
				{"Origin": {good}, "Sec-Fetch-Site": {"same-site"}, "Content-Type": {"application/json"}},
				{"Origin": {good}, "Sec-Fetch-Site": {"same-origin", "cross-site"}, "Content-Type": {"application/json"}},
			} {
				r := httptest.NewRequest("PATCH", path+"/"+b.ID, strings.NewReader(`{"name":"blocked"}`))
				r.Header = header.Clone()
				r.Header.Set("X-CSRF-Token", a.CSRF)
				r.Header.Set("If-Match", `"1"`)
				r.AddCookie(&http.Cookie{Name: realm + "_session", Value: a.Access})
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, r)
				check(rec, 403, "request.origin")
			}

			check(req("PATCH", "/"+b.ID, `{"name":"new"}`, good, "", `"1"`, a), 403, "auth.csrf")
			check(req("PATCH", "/"+b.ID, `{"name":"new"}`, good, a.CSRF, "", a), 428, "request.version_required")
			check(req("PATCH", "/"+b.ID, `{"name":"new","realm":"provider"}`, good, a.CSRF, `"1"`, a), 400, "request.invalid")
			check(req("PATCH", "/"+b.ID, `{}`, good, a.CSRF, `"1"`, a), 400, "auth.invalid_device_name")
			check(req("PATCH", "/"+cross.ID, `{"name":"new"}`, good, a.CSRF, `"1"`, a), 404, "auth.session_not_found")
			check(req("PATCH", "/"+foreign.ID, `{"name":"new"}`, good, a.CSRF, `"1"`, a), 404, "auth.session_not_found")
			rec = req("PATCH", "/"+b.ID, `{"name":"گوشی دوم"}`, good, a.CSRF, `"1"`, a)
			check(rec, 200, "")
			if rec.Header().Get("ETag") != `"2"` {
				t.Fatal("rename etag")
			}
			check(req("PATCH", "/"+b.ID, `{"name":"stale"}`, good, a.CSRF, `"1"`, a), 412, "auth.session_version_conflict")
			check(req("DELETE", "/"+a.ID, "", good, a.CSRF, "", a), 409, "auth.use_logout")
			check(req("DELETE", "/"+foreign.ID, "", good, a.CSRF, "", a), 404, "auth.session_not_found")
			check(req("DELETE", "/"+b.ID, `{}`, good, a.CSRF, "", a), 400, "auth.invalid_session")
			check(req("DELETE", "/"+b.ID, "", good, a.CSRF, "", a), 204, "")
			check(req("DELETE", "/"+b.ID, "", good, a.CSRF, "", a), 204, "")
			check(req("GET", "", "", "", "", "", b), 401, "auth.session_expired")
			check(req("GET", "", "", "", "", "", c), 200, "")
			check(req("POST", "/revoke-others", `null`, good, a.CSRF, "", a), 400, "auth.invalid_session")
			check(req("POST", "/revoke-others", `{"realm":"customer"}`, good, a.CSRF, "", a), 400, "request.invalid")
			for _, keys := range [][]string{nil, {"tiny"}, {"eight-long-key", "duplicate-key"}, {"joined,header-key"}} {
				r := httptest.NewRequest("POST", path+"/revoke-others", strings.NewReader(`{}`))
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Origin", good)
				r.Header.Set("X-CSRF-Token", a.CSRF)
				for _, key := range keys {
					r.Header.Add("Idempotency-Key", key)
				}
				r.AddCookie(&http.Cookie{Name: realm + "_session", Value: a.Access})
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, r)
				check(rec, 400, "command.invalid_key")
				check(req("GET", "", "", "", "", "", c), 200, "")
			}
			rec = req("POST", "/revoke-others", `{}`, good, a.CSRF, "", a)
			check(rec, 200, "")
			var result struct {
				Revoked int `json:"revoked_count"`
			}
			if json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.Revoked != 1 {
				t.Fatal("revoke-others count")
			}
			check(req("GET", "", "", "", "", "", c), 401, "auth.session_expired")
			check(req("GET", "", "", "", "", "", a), 200, "")
			check(req("GET", "", "", "", "", "", foreign), 200, "")
			later := login(phone, realm)
			repeated := req("POST", "/revoke-others", `{}`, good, a.CSRF, "", a)
			check(repeated, 200, "")
			if json.Unmarshal(repeated.Body.Bytes(), &result) != nil || result.Revoked != 1 {
				t.Fatal("HTTP replay did not return original count")
			}
			check(req("GET", "", "", "", "", "", later), 200, "")
			check(req("POST", "/revoke-others", `{}`, good, later.CSRF, "", later), 400, "command.invalid_key")
			check(req("GET", "", "", "", "", "", a), 200, "")

			if _, err = service.Authenticate(ctx, cross.Realm, cross.Access); err != nil {
				t.Fatal("opposite realm revoked")
			}
		})
	}
}
