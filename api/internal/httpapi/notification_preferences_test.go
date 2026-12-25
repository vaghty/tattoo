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
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func preferenceHTTPFixture(t *testing.T) (*pgxpool.Pool, *identity.Service) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL required")
	}
	ctx := context.Background()
	base, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Close)
	schema := pgx.Identifier{"notification_pref_" + identity.NewID("s")}.Sanitize()
	if _, err = base.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, e := base.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	cfg := base.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	service, err := identity.New(db, bytes.Repeat([]byte{86}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	return db, service
}

func TestNotificationPreferencesHTTPAccountWideBothRealms(t *testing.T) {
	db, service := preferenceHTTPFixture(t)
	ctx := context.Background()
	login := func(realm, phone string) identity.Session {
		t.Helper()
		ch, e := service.Request(ctx, realm, phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		s, e := service.Verify(ctx, realm, ch.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(ctx, `UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE id=$1`, ch.ID); e != nil {
			t.Fatal(e)
		}
		return s
	}
	pa, pb := login("provider", "+989120000001"), login("provider", "+989120000001")
	ca, cb := login("customer", "+989120000001"), login("customer", "+989120000001")
	fp, fc := login("provider", "+989120000002"), login("customer", "+989120000002")
	if pa.Principal != ca.Principal || fp.Principal != fc.Principal {
		t.Fatal("fixture must exercise same numerical ID in different realms")
	}
	const origin = "https://preferences.test"
	mux := http.NewServeMux()
	Auth{Service: service, Origin: origin}.RegisterNotificationPreferences(mux)
	call := func(method, realm, suffix, body, etag string, who identity.Session, edit func(*http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/v1/"+realm+"/notification-preferences"+suffix, strings.NewReader(body))
		if who.ID != "" {
			r.AddCookie(&http.Cookie{Name: who.Realm + "_session", Value: who.Access})
		}
		if method == "PATCH" {
			r.Header.Set("Origin", origin)
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-CSRF-Token", who.CSRF)
			if etag != "" {
				r.Header.Set("If-Match", etag)
			}
		}
		if edit != nil {
			edit(r)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	inspect := func(t *testing.T, r *httptest.ResponseRecorder, status int, code, etag string) identity.NotificationPreferences {
		t.Helper()
		if r.Code != status || r.Header().Get("Cache-Control") != "no-store" || r.Header().Get("ETag") != etag {
			t.Fatalf("unexpected status/etag/no-store: %d / %q / %q; body=%s", r.Code, r.Header().Get("ETag"), r.Header().Get("Cache-Control"), r.Body.String())
		}
		if status != 200 {
			var e Error
			if json.Unmarshal(r.Body.Bytes(), &e) != nil || e.Code != code {
				t.Fatalf("expected %s: %s", code, r.Body.String())
			}
			return identity.NotificationPreferences{}
		}
		var out identity.NotificationPreferences
		var fields map[string]json.RawMessage
		if e := json.Unmarshal(r.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		if e := json.Unmarshal(r.Body.Bytes(), &fields); e != nil || len(fields) != 5 {
			t.Fatalf("response leaked/unexpected members: %d %v", len(fields), e)
		}
		if out.SchemaVersion != 1 || out.DispatchEnforced || out.QuietHours.Timezone != "Asia/Tehran" {
			t.Fatal("wrong public preference semantics", out)
		}
		for _, secret := range []string{pa.Access, pa.Refresh, pa.CSRF, pb.Access, ca.ID, fc.ID, "+989120000001", "principal_id"} {
			if strings.Contains(r.Body.String(), secret) {
				t.Fatal("private identifier/credential leaked")
			}
		}
		return out
	}
	countRows := func(t *testing.T) int {
		var n int
		if e := db.QueryRow(ctx, `SELECT count(*) FROM notification_preferences`).Scan(&n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	effects := func() [9]int {
		var counts [9]int
		e := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs),(SELECT count(*) FROM provider_notifications),(SELECT count(*) FROM customer_notifications),(SELECT count(*) FROM sms_notification_events),(SELECT count(*) FROM sms_notices),(SELECT count(*) FROM notification_devices),(SELECT count(*) FROM offer_customer_preferences),(SELECT count(*) FROM sms_permissions),(SELECT count(*) FROM money_payments)`).Scan(&counts[0], &counts[1], &counts[2], &counts[3], &counts[4], &counts[5], &counts[6], &counts[7], &counts[8])
		if e != nil {
			t.Fatal(e)
		}
		return counts
	}
	beforeEffects := effects()
	defaults := identity.NotificationPreferences{SchemaVersion: 1, Version: 1, Push: identity.NotificationPushPreferences{Appointments: true, Consultations: true, Reviews: true}, QuietHours: identity.NotificationQuietHours{Start: "22:00", End: "08:00", Timezone: "Asia/Tehran"}}
	cases := []struct {
		realm                string
		a, b, foreign, cross identity.Session
	}{{"provider", pa, pb, fp, ca}, {"customer", ca, cb, fc, pa}}
	for i, tc := range cases {
		t.Run(tc.realm, func(t *testing.T) {
			r, a, b, foreign, cross := tc.realm, tc.a, tc.b, tc.foreign, tc.cross
			inspect(t, call("GET", r, "", "", "", identity.Session{}, nil), 401, "auth.session_expired", "")
			inspect(t, call("GET", r, "", "", "", cross, nil), 401, "auth.session_expired", "")
			inspect(t, call("GET", r, "", "", "", cross, func(req *http.Request) { req.AddCookie(&http.Cookie{Name: r + "_session", Value: cross.Access}) }), 401, "auth.session_expired", "")
			inspect(t, call("GET", r, "?principal_id="+fmt.Sprint(foreign.Principal), "", "", a, nil), 400, "notification.invalid_preferences", "")
			for _, who := range []identity.Session{a, b, foreign} {
				if got := inspect(t, call("GET", r, "", "", "", who, nil), 200, "", `"1"`); got != defaults {
					t.Fatal("default mismatch", got)
				}
			}
			if countRows(t) != i {
				t.Fatal("GET materialized defaults")
			}
			body := `{"push":{"appointments":false}}`
			inspect(t, call("PATCH", r, "", body, "", a, nil), 428, "request.version_required", "")
			for _, etag := range []string{"*", `W/"1"`, "1", `"01"`, `"+1"`, `"0"`, `"9223372036854775808"`, `"1", "2"`} {
				inspect(t, call("PATCH", r, "", body, etag, a, nil), 400, "request.invalid_version", "")
			}
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Add("If-Match", `"1"`) }), 400, "request.invalid_version", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Del("Origin") }), 403, "request.origin", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Add("Origin", "https://else.test") }), 403, "request.origin", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Set("Sec-Fetch-Site", "same-site") }), 403, "request.origin", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Set("X-CSRF-Token", b.CSRF) }), 403, "auth.csrf", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Add("X-CSRF-Token", a.CSRF) }), 403, "auth.csrf", "")
			inspect(t, call("PATCH", r, "?customer_id=2", body, `"1"`, a, nil), 400, "notification.invalid_preferences", "")
			inspect(t, call("PATCH", r, "", body, `"1"`, a, func(req *http.Request) { req.Header.Set("Content-Type", "text/plain") }), 415, "request.content_type", "")
			inspect(t, call("PATCH", r, "", `{"push":{"appointments":false},"junk":"`+strings.Repeat("x", 70000)+`"}`, `"1"`, a, nil), 413, "request.too_large", "")
			for _, bad := range []string{
				`{}`, `null`, `[]`, `{"push":{}}`, `{"push":null}`, `{"push":{"appointments":null}}`, `{"push":{"Appointments":false}}`, `{"push":{"security":false}}`,
				`{"push":{"appointments":false,"appointments":true}}`, `{"push":{"appointments":false},"push":{"reviews":false}}`, `{"quiet_hours":{}}`, `{"quiet_hours":{"timezone":"UTC"}}`,
				`{"quiet_hours":{"enabled":null}}`, `{"quiet_hours":{"start":null}}`, `{"quiet_hours":{"enabled":true,"enabled":false}}`, `{"principal_id":2}`, `{"schema_version":2}`, `{"version":1}`, `{"dispatch_enforced":true}`, `{"sms":false}`, `{"in_app":false}`, `{"push":{"reviews":false}} {}`,
			} {
				inspect(t, call("PATCH", r, "", bad, `"1"`, a, nil), 400, "request.invalid", "")
			}
			for _, bad := range []string{`{"quiet_hours":{"start":"24:00"}}`, `{"quiet_hours":{"end":"08:60"}}`, `{"quiet_hours":{"start":"8:00"}}`, `{"quiet_hours":{"start":"۰۸:۰۰"}}`, `{"quiet_hours":{"start":"08:00"}}`, `{"quiet_hours":{"start":"08:00","end":"08:00","enabled":false}}`} {
				inspect(t, call("PATCH", r, "", bad, `"1"`, a, nil), 400, "notification.invalid_preferences", "")
			}
			if r == "customer" {
				inspect(t, call("PATCH", r, "", `{"push":{"subscriptions":true}}`, `"1"`, a, nil), 400, "notification.invalid_preferences", "")
			}
			if got := inspect(t, call("PATCH", r, "", `{"push":{"appointments":true}}`, `"1"`, a, nil), 200, "", `"1"`); got != defaults {
				t.Fatal("no-op materialized or altered defaults")
			}
			if countRows(t) != i {
				t.Fatal("invalid/no-op writes materialized defaults")
			}
			// First write races across two authenticated devices with the same version:
			// exactly one distinct mutation can advance to version 2.
			results := make(chan *httptest.ResponseRecorder, 2)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for c := range 2 {
				who, _body := a, body
				if c == 1 {
					who, _body = b, `{"push":{"reviews":false}}`
				}
				wg.Go(func() { <-start; results <- call("PATCH", r, "", _body, `"1"`, who, nil) })
			}
			close(start)
			wg.Wait()
			close(results)
			ok, stale := 0, 0
			for res := range results {
				if res.Code == 200 {
					inspect(t, res, 200, "", `"2"`)
					ok++
				} else {
					inspect(t, res, 412, "notification.preferences_version_conflict", "")
					stale++
				}
			}
			if ok != 1 || stale != 1 || countRows(t) != i+1 {
				t.Fatal("initial CAS failed", ok, stale)
			}
			v2 := inspect(t, call("GET", r, "", "", "", b, nil), 200, "", `"2"`)
			if v2.Push.Appointments == v2.Push.Reviews {
				t.Fatal("lost update or simultaneous writes", v2)
			}
			// Change a disjoint field using current version; untouched category stays.
			v3 := inspect(t, call("PATCH", r, "", `{"quiet_hours":{"enabled":true,"start":"23:30","end":"06:15"}}`, `"2"`, a, nil), 200, "", `"3"`)
			if v3.Push != v2.Push || !v3.QuietHours.Enabled || v3.QuietHours.Start != "23:30" || v3.QuietHours.End != "06:15" {
				t.Fatal("partial merge failed", v3)
			}
			inspect(t, call("PATCH", r, "", `{"push":{"digest":true}}`, `"2"`, b, nil), 412, "notification.preferences_version_conflict", "")
			same := inspect(t, call("PATCH", r, "", `{"quiet_hours":{"enabled":true}}`, `"3"`, b, nil), 200, "", `"3"`)
			if same != v3 {
				t.Fatal("no-op changed version")
			}
			if v := inspect(t, call("GET", r, "", "", "", foreign, nil), 200, "", `"1"`); v != defaults {
				t.Fatal("foreign preferences altered")
			}
			if v := inspect(t, call("GET", r, "", "", "", b, nil), 200, "", `"3"`); v != v3 {
				t.Fatal("account-wide read failed")
			}
			// Existing row CAS is also serialized, preserving the previous
			// categories and quiet hours even when two devices update it.
			results = make(chan *httptest.ResponseRecorder, 2)
			start = make(chan struct{})
			for c := range 2 {
				who, cb := a, `{"push":{"digest":true}}`
				if c == 1 {
					who, cb = b, `{"push":{"reminders":true}}`
				}
				wg.Go(func() { <-start; results <- call("PATCH", r, "", cb, `"3"`, who, nil) })
			}
			close(start)
			wg.Wait()
			close(results)
			ok, stale = 0, 0
			for res := range results {
				if res.Code == 200 {
					inspect(t, res, 200, "", `"4"`)
					ok++
				} else {
					inspect(t, res, 412, "notification.preferences_version_conflict", "")
					stale++
				}
			}
			v4 := inspect(t, call("GET", r, "", "", "", b, nil), 200, "", `"4"`)
			if ok != 1 || stale != 1 || v4.Push.Reminders == v4.Push.Digest || v4.QuietHours != v3.QuietHours ||
				v4.Push.Appointments != v3.Push.Appointments || v4.Push.Reviews != v3.Push.Reviews {
				t.Fatal("existing row CAS/partial update failure", v4)
			}
			// Actor's revocation must fail subsequent mutation; account preferences
			// remain visible to the other active family, including after logout.
			if _, e := db.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, a.ID); e != nil {
				t.Fatal(e)
			}
			inspect(t, call("PATCH", r, "", `{"push":{"digest":true}}`, `"4"`, a, nil), 401, "auth.session_expired", "")
			if v := inspect(t, call("GET", r, "", "", "", b, nil), 200, "", `"4"`); v != v4 {
				t.Fatal("revocation changed account preferences")
			}
		})
	}
	if effects() != beforeEffects {
		t.Fatal("preference writes changed delivery, SMS, consent or billing")
	}
	if countRows(t) != 2 {
		t.Fatal("unexpected preference row count")
	}
}
