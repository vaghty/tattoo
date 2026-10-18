package httpapi

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestPlanInterestHTTPRequiresExplicitProviderChoice(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	auth, err := identity.New(db, bytes.Repeat([]byte{91}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	auth.UseTestCode("123456")
	login := func(realm string) identity.Session {
		t.Helper()
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		challenge, e := auth.Request(ctx, realm, phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		session, e := auth.Verify(ctx, realm, challenge.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return session
	}
	owner, other, customer := login("provider"), login("provider"), login("customer")
	store := shop.Store{DB: db, Identity: auth}
	mux := http.NewServeMux()
	Auth{Service: auth, Shop: &store, Origin: "https://app.test"}.RegisterPlanInterest(mux)
	request := func(method, path, body string, session identity.Session, origin, csrf, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "provider_session", Value: session.Access})
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CSRF-Token", csrf)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Error("interest cached")
		}
		return w
	}
	for _, session := range []identity.Session{{}, customer} {
		if w := request("GET", "/v1/provider/plan-interest", "", session, "", "", ""); w.Code != 401 {
			t.Fatal("unauthorized read", w.Code)
		}
	}
	for _, test := range []struct {
		name, body, plan, origin, csrf, key string
		session                             identity.Session
		status                              int
	}{
		{"anonymous", `{"interested":true}`, "pro", "https://app.test", "", "valid-key", identity.Session{}, 401},
		{"customer", `{"interested":true}`, "pro", "https://app.test", customer.CSRF, "valid-key", customer, 401},
		{"wrong origin", `{"interested":true}`, "pro", "https://else.test", owner.CSRF, "valid-key", owner, 403},
		{"missing origin", `{"interested":true}`, "pro", "", owner.CSRF, "valid-key", owner, 403},
		{"wrong csrf", `{"interested":true}`, "pro", "https://app.test", "wrong", "valid-key", owner, 403},
		{"missing choice", `{}`, "pro", "https://app.test", owner.CSRF, "valid-key", owner, 400},
		{"null choice", `{"interested":null}`, "pro", "https://app.test", owner.CSRF, "valid-key", owner, 400},
		{"unknown field", `{"interested":true,"provider_id":1}`, "pro", "https://app.test", owner.CSRF, "valid-key", owner, 400},
		{"unknown plan", `{"interested":true}`, "free", "https://app.test", owner.CSRF, "valid-key", owner, 400},
		{"missing key", `{"interested":true}`, "pro", "https://app.test", owner.CSRF, "", owner, 400},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := request("PUT", "/v1/provider/plan-interest/"+test.plan, test.body, test.session, test.origin, test.csrf, test.key)
			if w.Code != test.status {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	var count int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM provider_plan_interest WHERE provider_id=$1`, owner.Principal).Scan(&count); err != nil || count != 0 {
		t.Fatal("denied mutation persisted", count, err)
	}
	w := request("PUT", "/v1/provider/plan-interest/pro", `{"interested":true}`, owner, "https://app.test", owner.CSRF, identity.NewID("key"))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"interested":true`) {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("GET", "/v1/provider/plan-interest", "", other, "", "", "")
	if w.Code != 200 || strings.Contains(w.Body.String(), `"interested":true`) {
		t.Fatal("interest leaked", w.Code, w.Body.String())
	}
	w = request("PUT", "/v1/provider/plan-interest/pro", `{"interested":false}`, owner, "https://app.test", owner.CSRF, identity.NewID("key"))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"interested":false`) {
		t.Fatal("withdrawal", w.Code, w.Body.String())
	}
}

func TestLegacyProfileViewDoesNotCollectWithoutConsent(t *testing.T) {
	// Nil storage proves that even a legacy frontend cannot create tracking data.
	mux := http.NewServeMux()
	Auth{Shop: &shop.Store{}, Origin: "https://app.test", Secure: true}.RegisterShop(mux)
	for _, hasCookie := range []bool{false, true} {
		r := httptest.NewRequest("POST", "/v1/public/business/example/view", nil)
		r.Header.Set("Origin", "https://app.test")
		if hasCookie {
			r.AddCookie(&http.Cookie{Name: "barbers_visitor", Value: "legacy"})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != 204 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code)
		}
		for _, c := range w.Result().Cookies() {
			if c.Name != "barbers_visitor" || c.MaxAge != -1 {
				t.Fatal("tracking cookie created", c)
			}
		}
		if hasCookie && len(w.Result().Cookies()) != 1 {
			t.Fatal("legacy identifier not expired")
		}
	}
}
