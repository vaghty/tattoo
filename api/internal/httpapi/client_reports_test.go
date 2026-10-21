package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestClientReportsHTTPRealSessionsAndBoundaries(t *testing.T) {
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
	auth, err := identity.New(db, bytes.Repeat([]byte{74}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	auth.UseTestCode("123456")
	login := func(realm string) identity.Session {
		t.Helper()
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		c, e := auth.Request(ctx, realm, phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		s, e := auth.Verify(ctx, realm, c.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	owner, other, customer := login("provider"), login("provider"), login("customer")
	business, id := identity.NewID("biz"), identity.NewID("cli")
	pk, encrypted, err := auth.ProtectContact("09121234567")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"name":"private report test"}')`, business, owner.Principal); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'private contact',$3,$4)`, id, business, pk, encrypted); err != nil {
		t.Fatal(err)
	}
	store := shop.Store{DB: db, Identity: auth}
	mux := http.NewServeMux()
	Auth{Service: auth, Shop: &store, Origin: "https://app.test"}.RegisterClientReports(mux)
	request := func(method, path, body string, session identity.Session, origin, csrf, version, key string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if session.Access != "" {
			r.AddCookie(&http.Cookie{Name: "provider_session", Value: session.Access})
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CSRF-Token", csrf)
		r.Header.Set("If-Match", version)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Error("private response cached")
		}
		return w
	}
	base := "/v1/provider/clients/" + id
	for _, path := range []string{base, base + "/appointments", "/v1/provider/reports?from=2026-10-01&to=2026-10-02"} {
		if w := request("GET", path, "", owner, "", "", "", ""); w.Code != 200 {
			t.Fatal("own read", path, w.Code, w.Body.String())
		}
		for _, session := range []identity.Session{{}, customer} {
			if w := request("GET", path, "", session, "", "", "", ""); w.Code != 401 {
				t.Fatal("wrong realm read", path, w.Code)
			}
		}
		if w := request("GET", path, "", other, "", "", "", ""); w.Code != 404 {
			t.Fatal("cross-owner read", path, w.Code, w.Body.String())
		}
	}
	body := `{"private_note":"یادداشت ویژهٔ محرمانه"}`
	for _, test := range []struct {
		name                        string
		session                     identity.Session
		origin, csrf, version, body string
		status                      int
	}{
		{"foreign owner", other, "https://app.test", other.CSRF, `"1"`, body, 404},
		{"customer", customer, "https://app.test", customer.CSRF, `"1"`, body, 401},
		{"no session", identity.Session{}, "https://app.test", "", `"1"`, body, 401},
		{"wrong origin", owner, "https://evil.test", owner.CSRF, `"1"`, body, 403},
		{"no origin", owner, "", owner.CSRF, `"1"`, body, 403},
		{"wrong csrf", owner, "https://app.test", "wrong", `"1"`, body, 403},
		{"missing version", owner, "https://app.test", owner.CSRF, "", body, 428},
		{"unknown field", owner, "https://app.test", owner.CSRF, `"1"`, `{"private_note":"x","business_id":"bad"}`, 400},
		{"missing note", owner, "https://app.test", owner.CSRF, `"1"`, `{}`, 400},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := request("PATCH", base+"/note", test.body, test.session, test.origin, test.csrf, test.version, identity.NewID("key"))
			if w.Code != test.status {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	var version int
	var eventCount int
	if err = db.QueryRow(ctx, `SELECT note_version FROM shop_clients WHERE id=$1`, id).Scan(&version); err != nil || version != 1 {
		t.Fatal("denied mutation changed note", version, err)
	}
	if err = db.QueryRow(ctx, `SELECT count(*) FROM shop_events WHERE business_id=$1`, business).Scan(&eventCount); err != nil || eventCount != 0 {
		t.Fatal("denied mutation created event", eventCount, err)
	}
	key := identity.NewID("key")
	w := request("PATCH", base+"/note", body, owner, "https://app.test", owner.CSRF, `"1"`, key)
	if w.Code != 200 || strings.Contains(w.Body.String(), "محرمانه") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = request("PATCH", base+"/note", body, owner, "https://app.test", owner.CSRF, `"1"`, key); w.Code != 200 {
		t.Fatal("exact retry", w.Code)
	}
	if w = request("PATCH", base+"/note", `{"private_note":"changed"}`, owner, "https://app.test", owner.CSRF, `"1"`, identity.NewID("key")); w.Code != 412 {
		t.Fatal("stale version", w.Code)
	}
	w = request("GET", base, "", owner, "", "", "", "")
	var detail shop.ClientDetail
	if err = json.Unmarshal(w.Body.Bytes(), &detail); err != nil || detail.PrivateNote != "یادداشت ویژهٔ محرمانه" || detail.NoteVersion != 2 {
		t.Fatal(detail, err)
	}
	for _, path := range []string{"/v1/provider/reports?from=2026-01-01&from=2026-02-01&to=2026-03-01", "/v1/provider/reports?from=2026-01-01&to=2027-01-02", base + "/appointments?cursor=a&cursor=b"} {
		if w = request("GET", path, "", owner, "", "", "", ""); w.Code != 400 {
			t.Fatal(path, w.Code)
		}
	}
	contactBody := `{"name":"نام مخصوص دفتر","phone":"09121234567","profile":{"email":"client@example.test","description":"private details"}}`
	importBody := `{"contacts":[{"name":"مخاطب واردشده","phone":"09127654321","profile":{"description":"from contacts"}}]}`
	for _, action := range []struct{ method, path, body string }{
		{"PATCH", base + "/contact", contactBody},
		{"POST", "/v1/provider/clients/import", importBody},
	} {
		for _, test := range []struct {
			session      identity.Session
			origin, csrf string
			status       int
		}{
			{identity.Session{}, "https://app.test", "", 401},
			{customer, "https://app.test", customer.CSRF, 401},
			{owner, "https://evil.test", owner.CSRF, 403},
			{owner, "https://app.test", "wrong", 403},
		} {
			w = request(action.method, action.path, action.body, test.session, test.origin, test.csrf, `"1"`, identity.NewID("key"))
			if w.Code != test.status {
				t.Fatal("contact boundary", action.path, w.Code, w.Body.String())
			}
		}
	}
	if w = request("PATCH", base+"/contact", contactBody, other, "https://app.test", other.CSRF, `"1"`, identity.NewID("key")); w.Code != 404 {
		t.Fatal("foreign profile edit", w.Code)
	}
	if w = request("PATCH", base+"/contact", `{"name":"x","phone":"09121234567"}`, owner, "https://app.test", owner.CSRF, `"1"`, identity.NewID("key")); w.Code != 400 {
		t.Fatal("missing profile must not clear details", w.Code)
	}
	if w = request("POST", "/v1/provider/clients/import", `{"contacts":[],"business_id":"foreign"}`, owner, "https://app.test", owner.CSRF, "", identity.NewID("key")); w.Code != 400 {
		t.Fatal("tenant input accepted", w.Code)
	}
	if w = request("POST", "/v1/provider/clients/import", `{"contacts":[{"name":"`+strings.Repeat("x", 66000)+`","phone":"09121234567"}]}`, owner, "https://app.test", owner.CSRF, "", identity.NewID("key")); w.Code != 413 {
		t.Fatal("oversized import", w.Code)
	}
	for _, action := range []struct{ method, path, body string }{{"PATCH", base + "/contact", contactBody}, {"POST", "/v1/provider/clients/import", importBody}} {
		key := identity.NewID("key")
		w = request(action.method, action.path, action.body, owner, "https://app.test", owner.CSRF, `"1"`, key)
		if w.Code != 200 {
			t.Fatal("contact action", action.path, w.Code, w.Body.String())
		}
		var first any
		if err = json.Unmarshal(w.Body.Bytes(), &first); err != nil {
			t.Fatal(err)
		}
		w = request(action.method, action.path, action.body, owner, "https://app.test", owner.CSRF, `"1"`, key)
		var replay any
		if err = json.Unmarshal(w.Body.Bytes(), &replay); err != nil {
			t.Fatal(err)
		}
		if w.Code != 200 || !reflect.DeepEqual(replay, first) {
			t.Fatal("HTTP command replay", w.Code, w.Body.String())
		}
	}
}
