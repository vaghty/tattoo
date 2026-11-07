package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

func TestAdminPasswordHTTPRequiresMFADeviceNetworkAndAudit(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL requires TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	ctx := context.Background()
	root, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	schema := pgx.Identifier{"http_admin_" + identity.NewID("schema")}.Sanitize()
	if _, e = root.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if _, e := root.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); e != nil {
			t.Error(e)
		}
	}()
	cfg := root.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	sms := &adminTestSMS{}
	id, e := identity.New(db, bytes.Repeat([]byte{75}, 32), sms)
	if e != nil {
		t.Fatal(e)
	}
	service, e := staff.New(db, bytes.Repeat([]byte{76}, 32), id, sms, staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	const password = "Isolated-fixture-password-9382"
	if e = service.Bootstrap(ctx, staff.BootstrapCredentials{Username: "initial_admin", Password: password, Name: "Fixture owner", TOTPSecret: adminTestSecret, Operator: "test-host", Reason: "Approved isolated enrollment"}); e != nil {
		t.Fatal(e)
	}
	_, cidr, _ := net.ParseCIDR("127.0.0.0/8")
	a := &Admin{Service: service, Origin: "https://admin.fixture.test", Secure: true, Networks: []*net.IPNet{cidr}}
	mux := http.NewServeMux()
	a.Register(mux)
	handler := Middleware(mux)
	request := func(path string, in any, cookies []*http.Cookie, origin string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(in)
		r := httptest.NewRequest("POST", a.Origin+"/v1/admin"+path, bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:43000"
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("User-Agent", "fixture browser")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	wrong := request("/auth/password/verify", map[string]string{"username": "initial_admin", "password": "wrong"}, nil, a.Origin)
	unknown := request("/auth/password/verify", map[string]string{"username": "unknown_admin", "password": "wrong"}, nil, a.Origin)
	if wrong.Code != 401 || unknown.Code != 401 {
		t.Fatal("invalid credentials boundary")
	}
	if strings.Contains(wrong.Body.String(), password) {
		t.Fatal("password disclosed")
	}
	forbidden := request("/auth/password/verify", map[string]string{"username": "initial_admin", "password": password}, nil, "https://evil.test")
	if forbidden.Code != 403 {
		t.Fatal("origin", forbidden.Code)
	}
	w := request("/auth/password/verify", map[string]string{"username": "initial_admin", "password": password}, nil, a.Origin)
	if w.Code != 201 {
		t.Fatal("password challenge", w.Code, w.Body.String())
	}
	var challenge staff.Challenge
	if json.Unmarshal(w.Body.Bytes(), &challenge) != nil {
		t.Fatal("challenge")
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != a.deviceName() || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("password minted access or weak device cookie")
	}
	if sms.code != "" {
		t.Fatal("password login sent SMS")
	}
	proof := map[string]string{"challenge_id": challenge.ID, "code": adminTestTOTP(time.Now()), "purpose": "Investigate fixture operation"}
	if w = request("/auth/totp/verify", proof, nil, a.Origin); w.Code != 400 {
		t.Fatal("device binding", w.Code)
	}
	w = request("/auth/totp/verify", proof, cookies, a.Origin)
	if w.Code != 200 {
		t.Fatal("MFA", w.Code, w.Body.String())
	}
	cookies = append(cookies, w.Result().Cookies()...)
	r := httptest.NewRequest("GET", a.Origin+"/v1/admin/businesses", nil)
	r.RemoteAddr = "127.0.0.1:43000"
	r.Header.Set("User-Agent", "fixture browser")
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("authorized investigation", w.Code, w.Body.String())
	}
	var n int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='admin' AND action='http.POST'`).Scan(&n); e != nil || n < 5 {
		t.Fatal("login audit", e, n)
	}
}
