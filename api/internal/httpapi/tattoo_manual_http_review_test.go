package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/migrations"
)

// Independently exercise exact typed JSON over the registered provider route,
// real auth/CSRF/entitlement gates and a disposable PostgreSQL backend. The
// payment adapter is entirely synthetic; no vendor operation is performed.
func TestTattooManualHTTPReview(t *testing.T) {
	// Isolate sales controls and fixture identities from other package tests.
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if (cfg.ConnConfig.Database != "barbers_test" && cfg.ConnConfig.Database != "vaghty_test") || (cfg.ConnConfig.Host != "127.0.0.1" && cfg.ConnConfig.Host != "localhost") {
		t.Fatal("isolated loopback test database required")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(root.Close)
	if err = migrations.Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := identity.NewID("tattoo_http")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := root.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err = root.Exec(ctx, "CREATE TABLE "+quoted+".schema_migrations (LIKE public.schema_migrations INCLUDING ALL)"); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("search_path", quoted+",public")
	q.Set("application_name", schema)
	parsed.RawQuery = q.Encode()
	t.Setenv("TEST_DATABASE_URL", parsed.String())
	f := newSecurityFixture(t)
	ctx = f.ctx
	s := &shop.Store{DB: f.db, Identity: f.service, SchedulingOnly: true}
	sim := money.Simulator{DB: f.db}
	finance := &money.Store{DB: f.db, Gateway: sim, Origin: securityOrigin, PaymentsEnabled: true, ProSalesEnabled: true}
	finance.RestrictToSubscriptions()
	a := Auth{Service: f.service, Shop: s, Money: finance, Origin: securityOrigin, Secure: true}
	mux := http.NewServeMux()
	a.Register(mux)
	handler := Middleware(a.ProviderBoundary(mux))
	owner := f.sessions["provider"]
	doc := shop.Document{Name: "Fixture studio", OwnerName: "Fixture owner", Address: "Fixture street", Neighborhood: "Fixture neighborhood", Services: []shop.Service{}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}
	for day := 0; day < 7; day++ {
		doc.Week = append(doc.Week, shop.Day{Day: day, Intervals: []shop.Interval{{Start: "00:00", End: "23:55"}}})
	}
	provision := func(who identity.Session) (shop.Workspace, string) {
		t.Helper()
		r, err := s.Save(ctx, who.Principal, "fixture-setup", 1, shop.Save{Document: doc})
		var w shop.Workspace
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(r.Body, &w); err != nil {
			t.Fatal(err)
		}
		if _, err = f.db.Exec(ctx, `UPDATE businesses SET business_type='tattoo' WHERE id=$1`, w.ID); err != nil {
			t.Fatal(err)
		}
		r, err = s.SaveClient(ctx, who.Principal, "fixture-contact", shop.Client{Name: "Fixture client", Phone: "09121112233"})
		if err != nil {
			t.Fatal(err)
		}
		var c map[string]string
		if err = json.Unmarshal(r.Body, &c); err != nil {
			t.Fatal(err)
		}
		return w, c["id"]
	}
	w, clientID := provision(owner)
	if _, err := f.db.Exec(ctx, `UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version=$1,policy_version=$2 WHERE singleton`, subscription.ProCatalogueVersion, subscription.ProPolicyVersion); err != nil {
		t.Fatal(err)
	}
	paid := func(who identity.Session) {
		t.Helper()
		r, err := finance.PurchaseSubscription(ctx, who.Principal, "fixture-order", "pro-1m-v1")
		if err != nil {
			t.Fatal(err)
		}
		var order struct {
			ID string `json:"payment_id"`
		}
		if err = json.Unmarshal(r.Body, &order); err != nil {
			t.Fatal(err)
		}
		if err = finance.Process(ctx, "payment", order.ID); err != nil {
			t.Fatal(err)
		}
		if err = sim.Control(ctx, order.ID, "settled"); err != nil {
			t.Fatal(err)
		}
		if err = finance.Process(ctx, "payment", order.ID); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().In(shop.Tehran)
	date := now.AddDate(0, 0, 1).Format("2006-01-02")
	body := fmt.Sprintf(`{"kind":"tattoo_manual","date":%q,"start":"10:00","duration_minutes":45,"client_id":%q}`, date, clientID)
	request := func(method, path, raw, key string, who *identity.Session, origin, csrf string, version int64) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(raw)).WithContext(ctx)
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("X-CSRF-Token", csrf)
		if who != nil {
			req.AddCookie(&http.Cookie{Name: who.Realm + "_session", Value: who.Access})
		}
		if version > 0 {
			req.Header.Set("If-Match", fmt.Sprintf(`"%d"`, version))
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	const endpoint = "/v1/provider/appointments"
	call := func(raw, key string, who *identity.Session, origin, csrf string) *httptest.ResponseRecorder {
		return request("POST", endpoint, raw, key, who, origin, csrf, 0)
	}
	need := func(res *httptest.ResponseRecorder, status int) {
		t.Helper()
		if res.Code != status {
			t.Fatalf("want status %d got %d: %s", status, res.Code, res.Body.String())
		}
	}
	need(call(body, "unpaid-manual", &owner, securityOrigin, owner.CSRF), 403)
	paid(owner)
	customer := f.sessions["customer"]
	need(call(body, "no-session", nil, securityOrigin, ""), 401)
	need(call(body, "other-realm", &customer, securityOrigin, customer.CSRF), 401)
	need(call(body, "wrong-origin", &owner, "https://foreign.invalid", owner.CSRF), 403)
	need(call(body, "wrong-csrf", &owner, securityOrigin, "invalid"), 403)
	need(call(strings.Replace(body, `"kind":"tattoo_manual"`, `"kind":"tattoo_manual","service_id":"fake"`, 1), "fake-service", &owner, securityOrigin, owner.CSRF), 400)
	need(call(strings.Replace(body, `"duration_minutes":45`, `"duration_minutes":46`, 1), "off-grid", &owner, securityOrigin, owner.CSRF), 400)
	need(call(strings.Replace(body, `"duration_minutes":45`, `"duration_minutes":45,"payment_mode":"wallet"`, 1), "payment-field", &owner, securityOrigin, owner.CSRF), 400)
	first := call(body, "real-typed-command", &owner, securityOrigin, owner.CSRF)
	need(first, 200)
	var ap shop.Appointment
	if err := json.Unmarshal(first.Body.Bytes(), &ap); err != nil || ap.Kind != "tattoo_manual" || ap.ServiceID != "" || ap.Price != "" || ap.PaymentMode != "none" || ap.CustomerBooking || ap.Online != "0" || ap.Offline != "0" || ap.Version != 1 {
		t.Fatal(ap, err)
	}
	same := call(body, "real-typed-command", &owner, securityOrigin, owner.CSRF)
	need(same, 200)
	var replay shop.Appointment
	if err := json.Unmarshal(same.Body.Bytes(), &replay); err != nil || replay.ID != ap.ID {
		t.Fatal(replay, err)
	}
	need(call(strings.Replace(body, `"duration_minutes":45`, `"duration_minutes":50`, 1), "real-typed-command", &owner, securityOrigin, owner.CSRF), 400)
	need(call(body, "overlap-command", &owner, securityOrigin, owner.CSRF), 409)
	phone := ownershipPhone()
	challenge, err := f.service.Request(ctx, "provider", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	other, err := f.service.Verify(ctx, "provider", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = provision(other)
	paid(other)
	need(call(body, "foreign-contact", &other, securityOrigin, other.CSRF), 404)
	foreign := request("GET", endpoint, "", "", &other, securityOrigin, other.CSRF, 0)
	need(foreign, 200)
	if strings.Contains(foreign.Body.String(), ap.ID) {
		t.Fatal("foreign appointment leaked")
	}
	need(request("PATCH", endpoint+"/"+ap.ID+"/time", fmt.Sprintf(`{"date":%q,"start":"11:00"}`, date), "foreign-move", &other, securityOrigin, other.CSRF, 1), 412)
	need(request("POST", endpoint+"/"+ap.ID+"/cash", `{"amount_rial":"1000000"}`, "disabled-cash", &owner, securityOrigin, owner.CSRF, 0), 404)
	futureMove := fmt.Sprintf(`{"date":%q,"start":"11:00"}`, date)
	need(request("PATCH", endpoint+"/"+ap.ID+"/time", futureMove, "typed-future-move", &owner, securityOrigin, owner.CSRF, 1), 200)
	need(request("PATCH", endpoint+"/"+ap.ID+"/time", futureMove, "typed-future-move", &owner, securityOrigin, owner.CSRF, 1), 200)
	// Move preserving duration onto today's future local five-minute slot, then
	// exercise progress on same civil day (existing observed-operation policy).
	// At the last 50 minutes of the local day simply create the lifecycle fixture
	// on a separate run; no backdating or disabled database constraint.
	now = time.Now().In(shop.Tehran)
	m := ((now.Hour()*60+now.Minute())/5 + 2) * 5
	if m+45 < 23*60+55 {
		today := now.Format("2006-01-02")
		start := fmt.Sprintf("%02d:%02d", m/60, m%60)
		need(request("PATCH", endpoint+"/"+ap.ID+"/time", fmt.Sprintf(`{"date":%q,"start":%q}`, today, start), "typed-move", &owner, securityOrigin, owner.CSRF, 2), 200)
		need(request("PATCH", endpoint+"/"+ap.ID, `{"status":"in_progress","collected_rial":"0"}`, "typed-progress", &owner, securityOrigin, owner.CSRF, 3), 200)
		need(request("PATCH", endpoint+"/"+ap.ID, `{"status":"completed","collected_rial":"1"}`, "deny-collected", &owner, securityOrigin, owner.CSRF, 4), 400)
		need(request("PATCH", endpoint+"/"+ap.ID, `{"status":"completed","collected_rial":"0"}`, "typed-complete", &owner, securityOrigin, owner.CSRF, 4), 200)
	} else {
		t.Log("same-civil-day lifecycle not exercised at late local hour")
	}
	var count, charge int
	if err = f.db.QueryRow(ctx, `SELECT (SELECT count(*) FROM appointments WHERE business_id=$1),(SELECT count(*) FROM money_payments WHERE purpose<>'subscription')`, w.ID).Scan(&count, &charge); err != nil || count != 1 || charge != 0 {
		t.Fatal(count, charge, err)
	}
	// No synthetic trigger: the existing paid-grant update holds its ordinary
	// owner advisory lock. HTTP boundary may see the last committed paid state,
	// but cached lifecycle replay must serialize and recheck in the command.
	revoke, err := f.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer revoke.Rollback(context.Background())
	if _, err = revoke.Exec(ctx, `UPDATE subscription_grants SET state='revoked', reversal_reference='http-review-reversal', reversal_reason='synthetic revoke' WHERE business_id=$1 AND source_kind='paid' AND state='active'`, w.ID); err != nil {
		t.Fatal(err)
	}
	results := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		results <- request("PATCH", endpoint+"/"+ap.ID+"/time", futureMove, "typed-future-move", &owner, securityOrigin, owner.CSRF, 1)
	}()
	waiting := false
	for !waiting {
		select {
		case result := <-results:
			t.Fatalf("HTTP cached replay escaped pending revocation: status=%d", result.Code)
		default:
		}
		if err = f.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE application_name=$1 AND wait_event_type='Lock' AND query LIKE 'SELECT pg_advisory_xact_lock(hashtextextended%')`, schema).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if !waiting {
			select {
			case <-ctx.Done():
				t.Fatal("HTTP replay failed to serialize", ctx.Err())
			case <-time.After(15 * time.Millisecond):
			}
		}
	}
	if err = revoke.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	denied := <-results
	need(denied, 409)
	var domainError Error
	if err = json.Unmarshal(denied.Body.Bytes(), &domainError); err != nil || domainError.Code != "booking.unavailable" {
		t.Fatal(domainError.Code, err)
	}
	need(call(body, "real-typed-command", &owner, securityOrigin, owner.CSRF), 403)
	need(request("PATCH", endpoint+"/"+ap.ID+"/time", futureMove, "typed-future-move", &owner, securityOrigin, owner.CSRF, 1), 403)
}
