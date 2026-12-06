package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func tenantQuoteFixture(t *testing.T) (context.Context, *pgxpool.Pool, *identity.Service) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	u, e := url.Parse(dsn)
	if e != nil || (u.Path != "/barbers_test" && u.Path != "/barbers_test_adminfinal" && u.Path != "/barbers_test_commerce") || (u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback()) {
		t.Fatal("audit requires loopback barbers_test")
	}
	t.Setenv("DB_POOL_MAX_CONNS", "16")
	cfg, e := databaseConfig(dsn, true)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	id, e := identity.New(db, bytes.Repeat([]byte{251}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	id.UseTestCode("123456")
	return ctx, db, id
}
func tenantQuoteLogin(t *testing.T, ctx context.Context, id *identity.Service, realm string) identity.Session {
	t.Helper()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	c, e := id.Request(ctx, realm, phone, identity.NewID("auditip"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := id.Verify(ctx, realm, c.ID, "123456")
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestTenantCheckoutRejectsMixedUsernameAndQuote(t *testing.T) {
	ctx, db, id := tenantQuoteFixture(t)
	ownerA, ownerB := tenantQuoteLogin(t, ctx, id, "provider"), tenantQuoteLogin(t, ctx, id, "provider")
	customer := tenantQuoteLogin(t, ctx, id, "customer")
	if e := id.Update(ctx, customer, "Audit synthetic customer", 1); e != nil {
		t.Fatal(e)
	}
	store := &shop.Store{DB: db, Identity: id}
	create := func(owner identity.Session) shop.Workspace {
		d := shop.Document{Name: "Audit synthetic shop", OwnerName: "Audit owner", Address: "Audit address", Neighborhood: "Audit district", Services: []shop.Service{{Name: "Synthetic service", Price: "1000000", Duration: 30, Deposit: 0}}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}
		for day := 0; day < 7; day++ {
			d.Week = append(d.Week, shop.Day{Day: day, Intervals: []shop.Interval{{Start: "08:00", End: "20:00"}}})
		}
		out, e := store.Save(ctx, owner.Principal, identity.NewID("auditkey"), 1, shop.Save{Document: d, Published: true})
		if e != nil {
			t.Fatal(e)
		}
		var w shop.Workspace
		if e = json.Unmarshal(out.Body, &w); e != nil {
			t.Fatal(e)
		}
		return w
	}
	a, b := create(ownerA), create(ownerB)
	now := time.Now()
	tenantProGrant(t, ctx, db, a.ID, now.Add(-time.Hour), now.Add(time.Hour))
	grantB := tenantProGrant(t, ctx, db, b.ID, now.Add(-time.Hour), now.Add(time.Hour))
	brand := "audit-" + b.Username[7:]
	if _, e := store.SetSubdomain(ctx, ownerB.Principal, identity.NewID("auditkey"), b.Version, &brand, true); e != nil {
		t.Fatal(e)
	}
	sites, e := publicsite.New("https://audit.test", "audit.test")
	if e != nil {
		t.Fatal(e)
	}
	auth := &httpapi.Auth{Service: id, Shop: store, Origin: sites.Origin, Secure: true, Sites: sites}
	h := httpapi.Budget(routes(func(context.Context) error { return nil }, t.TempDir(), auth), 64, 128)
	request := func(host, path string, body any, authenticated bool) *httptest.ResponseRecorder {
		raw, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		r := httptest.NewRequest("POST", "https://"+host+path, bytes.NewReader(raw)).WithContext(ctx)
		r.Header.Set("Origin", "https://"+host)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", identity.NewID("auditkey"))
		if authenticated {
			r.AddCookie(&http.Cookie{Name: "customer_session", Value: customer.Access})
			r.Header.Set("X-CSRF-Token", customer.CSRF)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	selection := shop.QuoteInput{ServiceIDs: []string{b.Document.Services[0].ID}, Date: time.Now().In(shop.Tehran).AddDate(0, 0, 1).Format("2006-01-02"), Start: "10:00"}
	quoted := request(brand+".audit.test", "/v1/public/businesses/"+b.Username+"/quote", selection, false)
	if quoted.Code != 200 {
		t.Fatalf("quote status%d", quoted.Code)
	}
	var quote shop.BookingQuote
	if e = json.Unmarshal(quoted.Body.Bytes(), &quote); e != nil {
		t.Fatal(e)
	}
	response := request(a.Username+".audit.test", "/v1/customer/bookings", shop.CheckoutInput{Username: a.Username, Quote: selection, QuoteToken: quote.Token}, true)
	if response.Code == 200 {
		var booking shop.CustomerBooking
		if e = json.Unmarshal(response.Body.Bytes(), &booking); e != nil {
			t.Fatal(e)
		}
		var actual string
		if e = db.QueryRow(ctx, `SELECT business_id FROM appointments WHERE id=$1 AND customer_id=$2`, booking.ID, customer.Principal).Scan(&actual); e != nil {
			t.Fatal(e)
		}
		t.Logf("AUDIT_TENANT_MISMATCH status=%d created_in_quote_business=%v host_business_was_quote_business=%v", response.Code, actual == b.ID, a.ID == b.ID)
	}
	if response.Code != 404 {
		t.Fatalf("tenant A accepted B quote: HTTP%d; expected404; credentials and private data omitted", response.Code)
	}
	var count int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE business_id=$1 AND customer_id=$2`, b.ID, customer.Principal).Scan(&count); e != nil {
		t.Fatal(e)
	}
	if count != 0 {
		t.Fatalf("foreign booking count%d", count)
	}

	// Verified active branding admits new bookings; after revocation existing
	// receipt recovery still works, but new intake uses the apex.
	host, endpoint := brand+".audit.test", "/v1/customer/bookings"
	created := request(host, endpoint, shop.CheckoutInput{Username: b.Username, Quote: selection, QuoteToken: quote.Token}, true)
	if created.Code != http.StatusOK {
		t.Fatalf("active brand failed to book: %d %s", created.Code, created.Body)
	}
	if _, e = db.Exec(ctx, `UPDATE subscription_grants SET state='revoked', reversal_reference=$2, reversal_reason='Tenant test revocation' WHERE id=$1`, grantB, identity.NewID("fixture_revocation")); e != nil {
		t.Fatal(e)
	}
	recovered := request(host, endpoint, shop.CheckoutInput{Username: b.Username, Quote: selection, QuoteToken: quote.Token}, true)
	if recovered.Code != http.StatusOK || recovered.Body.String() != created.Body.String() {
		t.Fatal("revocation blocked existing booking replay", recovered.Code, recovered.Body)
	}
	selection.Start = "11:00"
	apexQuote := request("audit.test", "/v1/public/businesses/"+b.Username+"/quote", selection, false)
	if apexQuote.Code != http.StatusOK {
		t.Fatalf("Basic apex quote not available: %d %s", apexQuote.Code, apexQuote.Body)
	}
	if e = json.Unmarshal(apexQuote.Body.Bytes(), &quote); e != nil {
		t.Fatal(e)
	}
	next := shop.CheckoutInput{Username: b.Username, Quote: selection, QuoteToken: quote.Token}
	lapsed := request(host, endpoint, next, true)
	if lapsed.Code != http.StatusNotFound {
		t.Fatalf("inactive branding did not deny fresh booking: %d %s", lapsed.Code, lapsed.Body)
	}
	apex := request("audit.test", endpoint, next, true)
	if apex.Code != http.StatusOK {
		t.Fatalf("fresh Basic booking unavailable at apex: %d %s", apex.Code, apex.Body)
	}
}
