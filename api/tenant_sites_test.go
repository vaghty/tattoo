package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func tenantProGrant(t *testing.T, ctx context.Context, db *pgxpool.Pool, businessID string, start, end time.Time) string {
	t.Helper()
	id := identity.NewID("grant")
	_, err := db.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_kind,source_reference,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by)
		VALUES($1,$2,'manual',$1,'admin-pro-grant-v1','active',$3,$4,$3,'Vaghty isolated tenant test','fixture:tenant')`, id, businessID, start, end)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func verifyTenantEntitlementRLS(t *testing.T, ctx context.Context, db *pgxpool.Pool, pro, basic string) {
	t.Helper()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	role := pgx.Identifier{identity.NewID("tenant_reader")}.Sanitize()
	for _, query := range []string{
		"CREATE ROLE " + role + " NOLOGIN",
		"GRANT SELECT ON businesses,subscription_grants,subscription_orders TO " + role,
		"SET LOCAL ROLE " + role,
	} {
		if _, err := tx.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	var showsPro, showsBasic bool
	if err := tx.QueryRow(ctx, `SELECT vaghty_pro_site_eligible($1),vaghty_pro_site_eligible($2)`, pro, basic).Scan(&showsPro, &showsBasic); err != nil || !showsPro || showsBasic {
		t.Fatalf("restricted role eligibility: pro %t basic %t: %v", showsPro, showsBasic, err)
	}
	var grants, businesses int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_grants WHERE business_id=$1),
		(SELECT count(*) FROM businesses WHERE id=$1)`, pro).Scan(&grants, &businesses); err != nil || grants != 0 || businesses != 0 {
		t.Fatalf("boolean check leaked its RLS context: %d grants %d businesses %v", grants, businesses, err)
	}
}

func TestTenantSitesHostIdentityPublicationAndRecovery(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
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
	ident, err := identity.New(db, bytes.Repeat([]byte{51}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	ident.UseTestCode("123456")
	login := func(realm string) identity.Session {
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		challenge, e := ident.Request(ctx, realm, phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		session, e := ident.Verify(ctx, realm, challenge.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return session
	}
	ownerA, ownerB, customer := login("provider"), login("provider"), login("customer")
	type business struct{ id, name, booking, payment string }
	create := func(owner identity.Session, offset int) business {
		b := business{id: identity.NewID("biz"), booking: identity.NewID("apt"), payment: identity.NewID("pay")}
		if err = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{"name":"آرایشگاه نمونه","bio":"برای مشتری‌های خودمان","services":[],"week":[]}',true) RETURNING username`, b.id, owner.Principal).Scan(&b.name); err != nil {
			t.Fatal(err)
		}
		client := identity.NewID("cli")
		if _, err = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'private-client',$3,$3)`, client, b.id, []byte(client)); err != nil {
			t.Fatal(err)
		}
		quote, _ := json.Marshal(map[string]string{"business_id": b.id, "username": b.name})
		start := time.Now().Add(time.Duration(24+offset) * time.Hour)
		if _, err = db.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,payment_mode,checkout) VALUES($1,$2,$3,$4,'s','service',1000000,$5,$6,'confirmed','wallet',$7)`, b.booking, b.id, client, customer.Principal, start, start.Add(30*time.Minute), quote); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,return_host,return_business_id) VALUES($1,'customer',$2,'booking',$3,200000,$4,$5)`, b.payment, customer.Principal, b.booking, b.name+".vaghty.test", b.id); err != nil {
			t.Fatal(err)
		}
		return b
	}
	a, b := create(ownerA, 0), create(ownerB, 2)
	now := time.Now()
	grant := tenantProGrant(t, ctx, db, a.id, now.Add(-time.Hour), now.Add(time.Hour))
	tenantProGrant(t, ctx, db, b.id, now.Add(-2*time.Hour), now.Add(-time.Hour))
	tenantProGrant(t, ctx, db, b.id, now.Add(time.Hour), now.Add(2*time.Hour))
	verifyTenantEntitlementRLS(t, ctx, db, a.id, b.id)
	config, err := publicsite.New("https://vaghty.test", "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	for _, name := range []string{"", "business", "booking", "payment", "provider"} {
		if err = os.MkdirAll(filepath.Join(directory, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(directory, name, "index.html"), []byte(`<html><head><title>shell</title></head><body>exported-shell</body></html>`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	auth := &httpapi.Auth{Service: ident, Shop: &shop.Store{DB: db, Identity: ident}, Money: &money.Store{DB: db, Origin: config.Origin, PaymentsEnabled: true, RefundsEnabled: true}, Origin: config.Origin, Secure: true, Sites: config}
	profile, err := ident.Profile(ctx, customer)
	if err != nil {
		t.Fatal(err)
	}
	if err = ident.Update(ctx, customer, "Synthetic customer", profile.Version); err != nil {
		t.Fatal(err)
	}
	// These are ordinary pending requests owned by the same synthetic customer
	// at two distinct businesses, with no external delivery or payment.
	newRequest := func(handle string) string {
		t.Helper()
		result, err := auth.Shop.CreateCustomBookingRequest(ctx, customer.Principal, identity.NewID("key"), shop.CustomBookingRequestInput{
			Username: handle, Note: "Isolated fixture: custom service request",
		})
		if err != nil {
			t.Fatal(err)
		}
		var out shop.BookingRequestCommand
		if err := json.Unmarshal(result.Body, &out); err != nil || out.ID == "" {
			t.Fatalf("seed booking request: %v", err)
		}
		return out.ID
	}
	requestA, requestB := newRequest(a.name), newRequest(b.name)
	handler := routes(func(context.Context) error { return nil }, directory, auth)
	request := func(method, host, path, origin, body string, session *identity.Session) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://"+host+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if method == "PUT" || method == "PATCH" {
			version := `"2"`
			if method == "PATCH" {
				version = `"3"`
			}
			r.Header.Set("If-Match", version)
			r.Header.Set("Idempotency-Key", identity.NewID("tenant_key"))
		}
		if session != nil {
			r.AddCookie(&http.Cookie{Name: session.Realm + "_session", Value: session.Access})
			r.Header.Set("X-CSRF-Token", session.CSRF)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	host := a.name + ".vaghty.test"
	const apex = "vaghty.test"
	assertRequestRecovery := func(t *testing.T, host string) {
		t.Helper()
		// The HTML is always the generic tenant shell. Authentication and the
		// business/customer ownership checks apply to the API read, not the shell.
		path := "/booking/?request=" + requestA
		w := request("GET", host, path, "", "", nil)
		if w.Code != http.StatusOK || w.Header().Get("Location") != "" || w.Header().Get("Cache-Control") != "no-store" ||
			!strings.Contains(w.Body.String(), "exported-shell") || strings.Contains(w.Body.String(), requestA) {
			t.Errorf("request receipt missed generic no-store shell: status=%d redirect=%t", w.Code, w.Header().Get("Location") != "")
		}
		w = request("HEAD", host, path, "", "", nil)
		if w.Code != http.StatusOK || w.Header().Get("Location") != "" || w.Header().Get("Cache-Control") != "no-store" || w.Body.Len() != 0 {
			t.Errorf("HEAD receipt did not return shell headers without a body: status=%d body=%d", w.Code, w.Body.Len())
		}
		for _, method := range []string{"GET", "HEAD"} {
			w = request(method, host, "/booking?request="+requestA, "", "", nil)
			to, err := url.Parse(w.Header().Get("Location"))
			if w.Code != http.StatusMovedPermanently || err != nil || to.IsAbs() ||
				(to.Path != "booking/" && to.Path != "/booking/") || to.RawQuery != "request="+requestA {
				t.Errorf("%s bare booking path did not normalize locally with the receipt selector: status=%d", method, w.Code)
			}
		}
		api := "/v1/customer/booking-requests/"
		w = request("GET", host, api+requestA, "", "", &customer)
		var out shop.BookingRequest
		if err := json.Unmarshal(w.Body.Bytes(), &out); w.Code != http.StatusOK || err != nil || out.ID != requestA || out.Kind != "custom" {
			t.Errorf("request receipt no longer available to owner: status=%d decode=%v", w.Code, err)
		}
		w = request("GET", host, api+requestA, "", "", nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("request receipt API must require customer authentication: status=%d", w.Code)
		}
		w = request("GET", host, api+requestB, "", "", &customer)
		if w.Code != http.StatusNotFound {
			t.Errorf("request at another business must not be visible on this host: status=%d", w.Code)
		}
	}
	assertBookingRedirect := func(t *testing.T, routeHost, path, targetHost, expectedQuery string) {
		t.Helper()
		w := request("GET", routeHost, path, "", "", nil)
		to, err := url.Parse(w.Header().Get("Location"))
		if w.Code != http.StatusTemporaryRedirect || err != nil || to.Scheme != "https" || to.Host != targetHost ||
			to.Path != "/booking/" || to.RawQuery != expectedQuery || to.Fragment != "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("incorrect booking redirect from %q: status=%d location=%q parse=%v", routeHost, w.Code, w.Header().Get("Location"), err)
		}
	}
	for _, tc := range []struct {
		host, path string
		code       int
	}{
		{host, "/", 200}, {"vaghty.test", "/business/@" + a.name, 200},
		{"vaghty.test", "/business/@" + b.name, 200}, {"api.vaghty.test", "/v1/ready", 200},
		{"api.vaghty.test", "/", 404}, {b.name + ".vaghty.test", "/v1/public/businesses/" + b.name, 404},
		{host, "/provider/", 404}, {host, "/v1/provider/profile", 404},
		{host, "/v1/public/businesses/" + b.name, 404}, {host, "/v1/public/content?id=" + b.id, 404},
		{host, "/v1/public/business?id=" + b.id, 404}, {host, "/booking/?business=" + b.name, 404},
		{"unknown.vaghty.test", "/", 404}, {"www.vaghty.test", "/", 404}, {host + ".evil.test", "/", 404},
	} {
		t.Run(tc.host+tc.path, func(t *testing.T) {
			w := request("GET", tc.host, tc.path, "", "", nil)
			if w.Code != tc.code {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
		})
	}
	w := request("GET", host, "/", "", "", nil)
	if !strings.Contains(w.Body.String(), `href="https://`+host+`/"`) || !strings.Contains(w.Body.String(), `id="vaghty-site"`) || strings.Contains(w.Body.String(), "private-client") {
		t.Fatal("incorrect tenant shell", w.Body.String())
	}
	w = request("GET", "vaghty.test", "/booking/?business="+a.name+"&services=s&date=2026-10-18&start=10%3A00&return=https://evil.test", "", "", nil)
	if w.Code != 307 || !strings.HasPrefix(w.Header().Get("Location"), "https://"+host+"/booking/?") || strings.Contains(w.Header().Get("Location"), "evil") {
		t.Fatal("new journey redirect", w.Code, w.Header())
	}
	t.Run("canonical redirect preserves only the custom selector", func(t *testing.T) {
		assertBookingRedirect(t, apex, "/booking/?business="+a.name+"&custom=1&return=%2Faccount%2F", host,
			"business="+a.name+"&custom=1")
		assertBookingRedirect(t, apex, "/booking/?business="+a.name+"&request=&custom=1", host,
			"business="+a.name+"&custom=1")
		for _, query := range []string{"custom=0", "custom=", "custom=1&custom=1", "custom=1&custom=0"} {
			assertBookingRedirect(t, apex, "/booking/?business="+a.name+"&"+query, host, "business="+a.name)
		}
	})
	t.Run("receipt and ambiguous selectors are not rewritten as new intake", func(t *testing.T) {
		for _, query := range []string{
			"request=" + requestA, "request=list", "request=&request=", "request=" + requestA + "&request=" + requestB,
			"id=" + a.booking + "&request=" + requestA, "id=", "id=&id=" + a.booking,
			"realm=provider", "realm=customer&realm=customer",
		} {
			r := request("GET", apex, "/booking/?business="+a.name+"&"+query, "", "", nil)
			if r.Code != http.StatusOK || r.Header().Get("Location") != "" {
				t.Errorf("selector misclassified as public intake: status=%d redirect=%t", r.Code, r.Header().Get("Location") != "")
			}
		}
		r := request("GET", apex, "/booking/?business="+a.name+"&business="+b.name, "", "", nil)
		if r.Code != http.StatusOK || r.Header().Get("Location") != "" {
			t.Errorf("multiple business selectors must not be canonicalized: status=%d", r.Code)
		}
	})
	w = request("GET", "vaghty.test", "/booking/?business="+b.name+"&services=s", "", "", nil)
	if w.Code != 200 || w.Header().Get("Location") != "" {
		t.Fatal("Basic journey did not stay on apex", w.Code, w.Header())
	}
	for host, owner := range map[string]struct {
		who  identity.Session
		want string
	}{
		a.name: {ownerA, "https://" + host + "/"},
		b.name: {ownerB, "https://vaghty.test/business/@" + b.name},
	} {
		w = request("GET", "vaghty.test", "/v1/provider/workspace", "", "", &owner.who)
		var out shop.Workspace
		if err = json.Unmarshal(w.Body.Bytes(), &out); w.Code != 200 || err != nil || out.PublicURL != owner.want {
			t.Fatalf("wrong provider link %s: %d %s %v", host, w.Code, out.PublicURL, err)
		}
	}
	for _, origin := range []string{"https://" + b.name + ".vaghty.test", "https://vaghty.test", ""} {
		w = request("POST", host, "/v1/customer/auth/otp/request", origin, `{"phone":"09120000000"}`, nil)
		if w.Code != 403 {
			t.Fatalf("sibling/missing Origin accepted %s %d", origin, w.Code)
		}
	}
	// One customer owns both bookings: tenant scoping must still reject the other shop.
	for _, path := range []string{"/v1/customer/bookings/" + b.booking, "/v1/customer/bookings/" + b.booking + "/money", "/v1/customer/payments/" + b.payment, "/v1/customer/wallet", "/v1/customer/bookings"} {
		w = request("GET", host, path, "", "", &customer)
		if w.Code != 404 {
			t.Fatalf("foreign/global data %s %d %s", path, w.Code, w.Body.String())
		}
	}
	w = request("GET", host, "/v1/customer/bookings/"+a.booking+"/money", "", "", &customer)
	if w.Code != 200 || strings.Contains(w.Body.String(), b.payment) || !strings.Contains(w.Body.String(), a.payment) || strings.Contains(w.Body.String(), "transactions") {
		t.Fatal("booking money scope", w.Code, w.Body.String())
	}
	w = request("POST", host, "/v1/customer/bookings", "https://"+host, `{"username":"`+b.name+`","quote":{},"quote_token":"invalid"}`, &customer)
	if w.Code != 404 {
		t.Fatal("foreign checkout body", w.Code, w.Body.String())
	}
	newName := "new-" + a.name[7:]
	if _, err = auth.Shop.RenameUsername(ctx, ownerA.Principal, identity.NewID("key"), 1, newName); err != nil {
		t.Fatal(err)
	}
	w = request("GET", host, "/", "", "", nil)
	if w.Code != 307 || w.Header().Get("Location") != "https://"+newName+".vaghty.test/" {
		t.Fatal("old host lost canonical redirect", w.Code, w.Header())
	}
	if w = request("GET", host, "/booking/?id="+a.booking, "", "", nil); w.Code != 200 {
		t.Fatal("rename stranded old receipt", w.Code)
	}
	t.Run("retained username alias receipt", func(t *testing.T) {
		assertRequestRecovery(t, host)
		assertBookingRedirect(t, host, "/booking/?business="+a.name+"&custom=1", newName+"."+apex,
			"business="+newName+"&custom=1")
	})
	if _, err = db.Exec(ctx, `UPDATE subscription_grants SET state='revoked', reversal_reference=$2, reversal_reason='Tenant test revocation' WHERE id=$1`, grant, identity.NewID("fixture_revocation")); err != nil {
		t.Fatal(err)
	}
	w = request("GET", host, "/", "", "", nil)
	if w.Code != 307 || w.Header().Get("Location") != "https://vaghty.test/business/@"+newName {
		t.Fatal("lost brand should link to apex", w.Code, w.Header())
	}
	w = request("GET", host, "/booking/?business="+a.name+"&offer=offer_fixture&return=https://evil.test", "", "", nil)
	if w.Code != 307 || w.Header().Get("Location") != "https://vaghty.test/booking/?business="+newName+"&offer=offer_fixture" {
		t.Fatal("lapsed tenant incorrectly redirected booking", w.Code, w.Header())
	}
	for _, path := range []string{"/v1/public/businesses/" + newName, "/sitemap.xml"} {
		if w = request("GET", host, path, "", "", nil); w.Code != 404 {
			t.Fatal("lapsed tenant kept public path", path, w.Code)
		}
	}
	if w = request("GET", host, "/booking/?id="+a.booking, "", "", nil); w.Code != 200 {
		t.Fatal("revocation stranded receipt", w.Code)
	}
	t.Run("lapsed tenant receipt and public custom fallback", func(t *testing.T) {
		assertRequestRecovery(t, host)
		assertBookingRedirect(t, host, "/booking/?business="+a.name+"&custom=1&return=%2Faccount%2F", apex,
			"business="+newName+"&custom=1")
		assertBookingRedirect(t, host, "/booking/?business="+newName+"&request=", apex,
			"business="+newName)
	})
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, a.id); err != nil {
		t.Fatal(err)
	}
	if w = request("GET", host, "/", "", "", nil); w.Code != 404 {
		t.Fatal("unpublished profile visible", w.Code)
	}
	for _, path := range []string{"/booking/?id=" + a.booking, "/v1/customer/bookings/" + a.booking + "/money", "/v1/customer/payments/" + a.payment} {
		if w = request("GET", host, path, "", "", &customer); w.Code != 200 {
			t.Fatal("unpublish stranded recovery", path, w.Code, w.Body.String())
		}
	}
	t.Run("unpublished tenant receipt and closed intake", func(t *testing.T) {
		assertRequestRecovery(t, host)
		for _, query := range []string{"custom=1", "request="} {
			r := request("GET", host, "/booking/?business="+newName+"&"+query, "", "", nil)
			if r.Code != http.StatusNotFound || r.Header().Get("Location") != "" {
				t.Errorf("unpublished business retained public intake (%s): status=%d", query, r.Code)
			}
		}
	})
	w = request("GET", "vaghty.test", "/v1/payments/return?id="+a.payment+"&return=https://evil.test", "", "", nil)
	if w.Code != 303 || w.Header().Get("Location") != "https://"+host+"/payment/?realm=customer&id="+a.payment {
		t.Fatal("wrong continuation", w.Code, w.Header())
	}
	var state string
	if err = db.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, a.payment).Scan(&state); err != nil || state != "created" {
		t.Fatal("callback changed financial truth", state, err)
	}
	// Host-only cookie attributes are preserved for a fresh tenant login.
	challenge, e := ident.Request(ctx, "customer", fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000), identity.NewID("ip"))
	if e != nil {
		t.Fatal(e)
	}
	w = request("POST", host, "/v1/customer/auth/otp/verify", "https://"+host, `{"challenge_id":"`+challenge.ID+`","code":"123456"}`, nil)
	if w.Code != 200 {
		t.Fatal("tenant OTP", w.Code, w.Body.String())
	}
	for _, cookie := range w.Result().Cookies() {
		if cookie.Domain != "" || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Fatal("shared or insecure cookie", cookie.Name)
		}
	}
	// Pro may configure a label before the public profile is published.
	tenantProGrant(t, ctx, db, a.id, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	const endpoint = "/v1/provider/workspace/subdomain"
	custom := "brand-" + a.name[7:]
	customHost := custom + "." + apex
	legacy := newName + "." + apex
	query := endpoint + "/availability?name=" + custom
	check := request("GET", apex, query, "", "", &ownerA)
	if check.Code != 200 || !strings.Contains(check.Body.String(), `"available":true`) {
		t.Fatalf("eligible availability: %d %s", check.Code, check.Body)
	}
	body := `{"subdomain":"` + custom + `","enabled":true}`
	if w = request("PUT", apex, endpoint, "https://"+apex, body, &ownerB); w.Code != 403 {
		t.Fatalf("Basic could claim: %d %s", w.Code, w.Body)
	}
	w = request("PUT", apex, endpoint, "https://"+apex, body, &ownerA)
	// The initial fixture is v1, rename moved it to v2, and direct publication
	// fixture writes deliberately do not change the workspace version.
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"active":false`) {
		t.Fatalf("unpublished Pro claim: %d %s", w.Code, w.Body)
	}
	if w = request("GET", customHost, "/", "", "", nil); w.Code != 404 {
		t.Fatalf("unpublished host served: %d", w.Code)
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=true WHERE id=$1`, a.id); err != nil {
		t.Fatal(err)
	}
	if w = request("GET", customHost, "/", "", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `https://`+customHost+`/`) {
		t.Fatalf("custom canonical page: %d %s", w.Code, w.Body)
	}
	if w = request("GET", customHost, "/v1/public/businesses/"+b.name, "", "", nil); w.Code != 404 {
		t.Fatalf("tenant crossed business boundary: %d", w.Code)
	}
	if w = request("GET", customHost, "/v1/public/businesses/"+newName, "", "", nil); w.Code != 200 {
		t.Fatalf("custom host lost username-based API: %d %s", w.Code, w.Body)
	}
	if w = request("GET", legacy, "/", "", "", nil); w.Code != 307 || w.Header().Get("Location") != "https://"+customHost+"/" {
		t.Fatalf("legacy host not redirected: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w = request("GET", apex, "/booking/?business="+newName, "", "", nil); w.Code != 307 || !strings.HasPrefix(w.Header().Get("Location"), "https://"+customHost+"/booking/?") {
		t.Fatalf("apex booking redirect: %d %s", w.Code, w.Header().Get("Location"))
	}
	t.Run("old public username canonicalizes into current branded custom intake", func(t *testing.T) {
		assertBookingRedirect(t, apex, "/booking/?business="+a.name+"&custom=1&return=%2Faccount%2F", customHost,
			"business="+newName+"&custom=1")
		r := request("GET", customHost, "/booking/?business="+newName+"&custom=1", "", "", nil)
		if r.Code != http.StatusOK || r.Header().Get("Location") != "" || r.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("active branded custom intake did not stay on its verified host: status=%d", r.Code)
		}
	})
	if w = request("GET", customHost, "/sitemap.xml", "", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "https://"+customHost+"/") {
		t.Fatalf("custom sitemap: %d %s", w.Code, w.Body)
	}
	if w = request("GET", apex, endpoint, "", "", &ownerA); w.Code != 200 || !strings.Contains(w.Body.String(), `"active":true`) {
		t.Fatalf("current status: %d %s", w.Code, w.Body)
	}
	if w = request("PATCH", apex, endpoint, "https://"+apex, `{"enabled":false}`, &ownerA); w.Code != 200 {
		t.Fatalf("disable custom site: %d %s", w.Code, w.Body)
	}
	if w = request("GET", customHost, "/", "", "", nil); w.Code != 307 || w.Header().Get("Location") != "https://"+apex+"/business/@"+newName {
		t.Fatalf("disabled host not routed back to apex: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w = request("GET", customHost, "/v1/customer/bookings/"+a.booking+"/money", "", "", &customer); w.Code != 200 {
		t.Fatalf("disabled host stranded receipt: %d %s", w.Code, w.Body)
	}
	t.Run("disabled branded host still serves its owned request receipt", func(t *testing.T) {
		assertRequestRecovery(t, customHost)
	})
}
