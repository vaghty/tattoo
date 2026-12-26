package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
)

type adminTestSMS struct{ code string }

func (s *adminTestSMS) Send(_ context.Context, _ string, code string) error {
	s.code = code
	return nil
}

const adminTestSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func adminTestTOTP(at time.Time) string {
	key, _ := base32.StdEncoding.DecodeString(adminTestSecret)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(at.Unix()/30))
	h := hmac.New(sha1.New, key)
	h.Write(b[:])
	hash := h.Sum(nil)
	o := hash[len(hash)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(hash[o:o+4])&0x7fffffff)%1000000)
}
func TestAdminHTTPRealmNetworkMFAAndAuditBoundaries(t *testing.T) {
	f := newSecurityFixture(t)
	sms := &adminTestSMS{}
	id, e := identity.New(f.db, bytes.Repeat([]byte{101}, 32), sms)
	if e != nil {
		t.Fatal(e)
	}
	service, e := staff.New(f.db, bytes.Repeat([]byte{102}, 32), id, sms, staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	_, allow, _ := net.ParseCIDR("127.0.0.0/8")
	_, proxy, _ := net.ParseCIDR("10.0.0.0/8")
	a := &Admin{Service: service, Origin: "https://admin.example.test", Secure: true, Networks: []*net.IPNet{allow}, TrustedProxy: proxy}
	mux := http.NewServeMux()
	a.Register(mux)
	handler := Middleware(mux)
	peerSuffix := time.Now().UnixNano() % 65535
	peer := fmt.Sprintf("127.42.%d.%d:51000", peerSuffix/256, peerSuffix%256)
	request := func(method, path string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, a.Origin+"/v1/admin"+path, bytes.NewReader(raw))
		r.RemoteAddr = peer
		r.Header.Set("Origin", a.Origin)
		r.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			if k == "Remote-Addr" {
				r.RemoteAddr = v
			} else {
				r.Header.Set(k, v)
			}
		}
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/session", "/overview", "/businesses", "/customers", "/bookings", "/cases", "/audit", "/staff", "/notifications", "/transactions", "/outgoing", "/policies", "/search?q=test", "/subscriptions/overview", "/subscriptions/promotions"} {
		w := request("GET", path, nil, nil, nil)
		if w.Code != 401 {
			t.Fatalf("unauthenticated %s: %d %s", path, w.Code, w.Body.String())
		}
		w = request("GET", path, nil, []*http.Cookie{{Name: "provider_session", Value: f.sessions["provider"].Access}, {Name: a.tokenName(), Value: f.sessions["provider"].Access}, {Name: a.deviceName(), Value: staff.Token()}}, nil)
		if w.Code != 401 {
			t.Fatalf("opposite realm %s: %d", path, w.Code)
		}
	}
	for _, headers := range []map[string]string{{"Remote-Addr": "203.0.113.10:4000", "X-Forwarded-For": "127.0.0.1"}, {"Remote-Addr": "10.0.0.1:4000", "X-Forwarded-For": "127.0.0.1,203.0.113.1"}, {"Origin": "https://evil.test"}, {"Sec-Fetch-Site": "cross-site"}} {
		w := request("POST", "/auth/otp/request", map[string]string{"phone": "09123456789"}, nil, headers)
		if w.Code != 403 {
			t.Fatal("network/origin boundary", w.Code)
		}
	}
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	if _, e = service.Provision(f.ctx, "پشتیبان آزمون", phone, "support", adminTestSecret, adminTestTOTP(time.Now().Add(-30*time.Second)), "test-host", "Approved isolated enrollment"); e != nil {
		t.Fatal(e)
	}
	w := request("POST", "/auth/otp/request", map[string]string{"phone": phone}, nil, nil)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var challenge staff.Challenge
	if e = json.Unmarshal(w.Body.Bytes(), &challenge); e != nil {
		t.Fatal(e)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("device cookie security")
	}
	w = request("POST", "/auth/totp/verify", map[string]string{"challenge_id": challenge.ID, "code": adminTestTOTP(time.Now()), "purpose": "Investigate fixture booking"}, cookies, nil)
	if w.Code != 400 {
		t.Fatal("MFA without phone OTP", w.Code)
	}
	w = request("POST", "/auth/otp/verify", map[string]string{"challenge_id": challenge.ID, "code": sms.code}, cookies, nil)
	if w.Code != 200 || len(w.Result().Cookies()) != 0 {
		t.Fatal("phone OTP must not mint admin session", w.Code)
	}
	w = request("POST", "/auth/totp/verify", map[string]string{"challenge_id": challenge.ID, "code": adminTestTOTP(time.Now()), "purpose": "Investigate fixture booking"}, cookies, nil)
	if w.Code != 200 {
		t.Fatal("MFA login", w.Code, w.Body.String())
	}
	cookies = append(cookies, w.Result().Cookies()...)
	var p staff.Principal
	if e = json.Unmarshal(w.Body.Bytes(), &p); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(w.Body.String(), "token_hash") || strings.Contains(w.Body.String(), "totp_cipher") {
		t.Fatal("session secret disclosed")
	}
	for _, path := range []string{"/businesses", "/customers", "/bookings", "/cases", "/notifications", "/overview", "/policies", "/search?q=test"} {
		w = request("GET", path, nil, cookies, nil)
		if w.Code != 200 {
			t.Fatalf("authorized %s: %d %s", path, w.Code, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private response cache")
		}
	}
	for _, path := range []string{"/audit", "/staff", "/transactions", "/outgoing"} {
		w = request("GET", path, nil, cookies, nil)
		if w.Code != 403 {
			t.Fatal("backend permission", path, w.Code)
		}
	}
	w = request("POST", "/cases", map[string]string{"title": "پروندهٔ آزمون", "category": "booking", "priority": "normal", "entity_type": "none", "entity_id": "", "reason": "نیازمند پیگیری مستند است"}, cookies, map[string]string{"Idempotency-Key": "fixture-command-key"})
	if w.Code != 403 {
		t.Fatal("missing CSRF accepted", w.Code)
	}
	w = request("POST", "/cases", map[string]string{"title": "پروندهٔ آزمون", "category": "booking", "priority": "normal", "entity_type": "none", "entity_id": "", "reason": "نیازمند پیگیری مستند است"}, cookies, map[string]string{"Idempotency-Key": "fixture-command-key", "X-CSRF-Token": p.CSRF})
	if w.Code != 200 {
		t.Fatal("case create", w.Code, w.Body.String())
	}
	var auditCount int
	if e = f.db.QueryRow(f.ctx, `SELECT count(*) FROM audit_entries WHERE realm='admin' AND actor_id=$1 AND action='http.GET'`, p.ID).Scan(&auditCount); e != nil || auditCount < 10 {
		t.Fatal("request outcome auditing", auditCount, e)
	}
	// A marketing-agent session cannot enter the observability realm.
	if _, e = f.db.Exec(f.ctx, `UPDATE admin_staff SET role='marketing_agent' WHERE id=$1`, p.ID); e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{"/monitoring/overview", "/businesses/example/subscriptions"} {
		w = request("GET", path, nil, cookies, nil)
		if w.Code != 403 {
			t.Fatalf("agent %s status = %d", path, w.Code)
		}
	}
	w = request("PATCH", "/businesses/example/profile", map[string]any{}, cookies, map[string]string{"X-CSRF-Token": p.CSRF})
	if w.Code != 403 {
		t.Fatalf("agent correction status = %d", w.Code)
	}
	// Synthetic staff-realm role transition: exercise actual protected commerce
	// HTTP handlers without any external SMS, payment, or production role change.
	for _, path := range []string{"/subscriptions/overview", "/subscriptions/promotions"} {
		if w = request("GET", path, nil, cookies, nil); w.Code != 403 {
			t.Fatal("agent commerce access", path, w.Code)
		}
	}
	service.Finance = &money.Store{DB: f.db}
	if _, e = f.db.Exec(f.ctx, `UPDATE admin_staff SET role='super_admin' WHERE id=$1`, p.ID); e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{"/subscriptions/overview", "/subscriptions/promotions"} {
		if w = request("GET", path, nil, cookies, nil); w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("super admin commerce read", path, w.Code, w.Body.String())
		}
	}
	offer := staff.CommercialOfferInput{ID: "http-" + strings.ToLower(identity.NewID("pro")), Action: "draft", Reason: "Verified isolated HTTP fixture", Draft: &staff.CommercialDraftInput{PaidMonths: 3, PriceRial: 22000000, Name: "پرو سه ماهه", StartsAt: time.Now().UTC().Add(-time.Hour)}}
	headers := map[string]string{"Idempotency-Key": identity.NewID("cmd")}
	if w = request("POST", "/subscriptions/offers/change", offer, cookies, headers); w.Code != 403 {
		t.Fatal("missing CSRF", w.Code)
	}
	headers["X-CSRF-Token"] = p.CSRF
	if w = request("POST", "/subscriptions/offers/change", offer, cookies, headers); w.Code != 200 {
		t.Fatal("draft", w.Code, w.Body.String())
	}
	var first any
	if e = json.Unmarshal(w.Body.Bytes(), &first); e != nil {
		t.Fatal(e)
	}
	if w = request("POST", "/subscriptions/offers/change", offer, cookies, headers); w.Code != 200 {
		t.Fatal("replay", w.Code, w.Body.String())
	}
	var replay any
	if e = json.Unmarshal(w.Body.Bytes(), &replay); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(first, replay) {
		t.Fatal("replay changed response")
	}
	publish := staff.CommercialOfferInput{ID: offer.ID, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: offer.Reason}
	headers["Idempotency-Key"] = identity.NewID("cmd")
	if w = request("POST", "/subscriptions/offers/change", publish, cookies, headers); w.Code != 428 {
		t.Fatal("omitted version", w.Code)
	}
	headers["If-Match"] = "\"2\""
	if w = request("POST", "/subscriptions/offers/change", publish, cookies, headers); w.Code != 409 {
		t.Fatal("mismatched version", w.Code)
	}
	headers["If-Match"] = "\"1\""
	if w = request("POST", "/subscriptions/offers/change", publish, cookies, headers); w.Code != 200 {
		t.Fatal("publish", w.Code, w.Body.String())
	}
	promo := staff.CommercialPromotionInput{ID: strings.ToLower(identity.NewID("promo")), OfferID: offer.ID, OfferRevision: 1, Action: "draft", Reason: offer.Reason, Draft: &staff.CommercialPromotionDraft{Kind: "fixed_price", AmountRial: 15000000, Audience: "all", Label: "آزمایش", StartsAt: time.Now().UTC().Add(time.Hour), EndsAt: time.Now().UTC().Add(2 * time.Hour)}}
	delete(headers, "If-Match")
	headers["Idempotency-Key"] = identity.NewID("cmd")
	if w = request("POST", "/subscriptions/promotions/change", promo, cookies, headers); w.Code != 200 {
		t.Fatal("promo draft", w.Code, w.Body.String())
	}
	promo.Action = "publish"
	promo.Version = 1
	promo.Revision = 1
	promo.Confirmed = true
	promo.Draft = nil
	headers["Idempotency-Key"] = identity.NewID("cmd")
	headers["If-Match"] = "\"1\""
	if w = request("POST", "/subscriptions/promotions/change", promo, cookies, headers); w.Code != 200 {
		t.Fatal("promo publish", w.Code, w.Body.String())
	}
	preview := map[string]any{"paid_months": 12, "base_price_rial": "60000000", "promotion_kind": "fixed_price", "amount_rial": "3000000", "basis_points": 0}
	if w = request("POST", "/subscriptions/economics-preview", preview, nil, nil); w.Code != 401 {
		t.Fatal("anonymous estimate", w.Code)
	}
	if w = request("POST", "/subscriptions/economics-preview", preview, cookies, nil); w.Code != 403 {
		t.Fatal("estimate missing CSRF", w.Code)
	}
	if w = request("POST", "/subscriptions/economics-preview", preview, cookies, map[string]string{"X-CSRF-Token": p.CSRF}); w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `"sale_price_rial":"3000000"`) || !strings.Contains(w.Body.String(), `"commission_rial":"2700000"`) || !strings.Contains(w.Body.String(), `"gateway_cost_rial":null`) {
		t.Fatal("estimate", w.Code, w.Body.String())
	}
	preview["gateway_cost_rial"] = "0"
	if w = request("POST", "/subscriptions/economics-preview", preview, cookies, map[string]string{"X-CSRF-Token": p.CSRF}); w.Code != 400 {
		t.Fatal("client expense injection", w.Code)
	}

	if _, e = f.db.Exec(context.Background(), `UPDATE subscription_dynamic_admission SET enabled=true`); e != nil {
		t.Fatal(e)
	}
	var gateVersion int64
	if e = f.db.QueryRow(context.Background(), `SELECT version FROM subscription_dynamic_admission WHERE singleton`).Scan(&gateVersion); e != nil {
		t.Fatal(e)
	}
	pause := staff.CommercialSalesPauseInput{Action: "pause", Version: gateVersion, Confirmed: true, Reason: "Verified fixture emergency pause"}
	pauseKey := identity.NewID("cmd")
	ph := map[string]string{"X-CSRF-Token": p.CSRF, "Idempotency-Key": pauseKey}
	if w = request("POST", "/subscriptions/sales/pause", pause, cookies, nil); w.Code != 403 {
		t.Fatal("pause CSRF", w.Code)
	}
	if w = request("POST", "/subscriptions/sales/pause", pause, cookies, ph); w.Code != 428 {
		t.Fatal("pause missing version", w.Code)
	}
	ph["If-Match"] = fmt.Sprintf("\"%d\"", gateVersion)
	if w = request("POST", "/subscriptions/sales/pause", pause, cookies, ph); w.Code != 200 || !strings.Contains(w.Body.String(), `"dynamic_admission":false`) {
		t.Fatal("pause", w.Code, w.Body.String())
	}
	if w = request("POST", "/subscriptions/command-status", map[string]string{"operation": "sales", "key": pauseKey}, cookies, map[string]string{"X-CSRF-Token": p.CSRF}); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"committed"`) {
		t.Fatal("pause receipt", w.Code, w.Body.String())
	}

	for _, path := range []string{"/subscriptions/offers/" + offer.ID + "/history", "/subscriptions/promotions/" + promo.ID + "/history", "/subscriptions/metrics"} {
		if w = request("GET", path, nil, cookies, nil); w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("commercial read", path, w.Code, w.Body.String())
		}
		if w = request("GET", path, nil, nil, nil); w.Code != 401 {
			t.Fatal("anonymous commercial read", path, w.Code)
		}
	}
	if w = request("GET", "/subscriptions/offers/"+offer.ID+"/history?cursor=01", nil, cookies, nil); w.Code != 400 {
		t.Fatal("invalid history cursor", w.Code)
	}
	if w = request("GET", "/subscriptions/metrics", nil, cookies, nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"gross_captured_rial":null`) {
		t.Fatal("unproved revenue", w.Code, w.Body.String())
	}
	receipt := staff.CommercialCommandStatusInput{Operation: "promotion", Key: headers["Idempotency-Key"]}
	if w = request("POST", "/subscriptions/command-status", receipt, cookies, nil); w.Code != 403 {
		t.Fatal("receipt missing CSRF", w.Code)
	}
	if w = request("POST", "/subscriptions/command-status", receipt, cookies, map[string]string{"X-CSRF-Token": p.CSRF}); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"committed"`) || strings.Contains(w.Body.String(), promo.ID) {
		t.Fatal("receipt status", w.Code, w.Body.String())
	}
	// The transport projection intentionally omits SessionID. Age the one
	// synthetic staff session using its public staff ID and assert one row.
	if tag, err := f.db.Exec(f.ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '2 minutes' WHERE staff_id=$1 AND revoked_at IS NULL`, p.ID); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("fixture age", tag, err)
	}

	if w = request("POST", "/subscriptions/promotions/change", promo, cookies, headers); w.Code != 403 || !strings.Contains(w.Body.String(), "admin.fresh_auth_required") {
		t.Fatal("stale MFA replay", w.Code, w.Body.String())
	}
	var admission bool
	if e = f.db.QueryRow(f.ctx, `SELECT enabled FROM subscription_dynamic_admission WHERE singleton`).Scan(&admission); e != nil || admission {
		t.Fatal("dynamic admission changed", admission, e)
	}
	// Account revocation is observed by the very next request, without Redis.
	if _, e = f.db.Exec(f.ctx, `UPDATE admin_staff SET active=false WHERE id=$1`, p.ID); e != nil {
		t.Fatal(e)
	}
	w = request("GET", "/businesses", nil, cookies, nil)
	if w.Code != 401 {
		t.Fatal("revocation", w.Code)
	}
}

func TestAdminTrustedProxyAuthority(t *testing.T) {
	_, proxy, _ := net.ParseCIDR("127.0.0.1/32")
	a := &Admin{TrustedProxy: proxy}
	r := httptest.NewRequest("GET", "http://127.0.0.1:18082/v1/admin/session", nil)
	r.RemoteAddr = "127.0.0.1:51000"
	r.Header.Set("X-Forwarded-Host", "localhost:3001")
	if !a.hostAllowed(r, "localhost:3001") {
		t.Fatal("trusted Next proxy authority rejected")
	}
	r.RemoteAddr = "203.0.113.1:51000"
	if a.hostAllowed(r, "localhost:3001") {
		t.Fatal("untrusted proxy authority accepted")
	}
	r.RemoteAddr = "127.0.0.1:51000"
	r.Header.Set("X-Forwarded-Host", "localhost:3001, evil.test")
	if a.hostAllowed(r, "localhost:3001") {
		t.Fatal("ambiguous authority accepted")
	}
}

func TestAdminAuditResponseFailsClosed(t *testing.T) {
	f := newSecurityFixture(t)
	sms := &adminTestSMS{}
	id, err := identity.New(f.db, bytes.Repeat([]byte{104}, 32), sms)
	if err != nil {
		t.Fatal(err)
	}
	service, err := staff.New(f.db, bytes.Repeat([]byte{105}, 32), id, sms, staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	_, network, _ := net.ParseCIDR("127.0.0.1/32")
	a := &Admin{Service: service, Origin: "https://admin.example.test", Secure: true, Networks: []*net.IPNet{network}}
	f.db.Close()
	h := a.boundary(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "must_not_escape", Value: "fixture-private"})
		JSON(w, 200, map[string]string{"value": "private-sentinel"})
	}))
	r := httptest.NewRequest("GET", a.Origin+"/v1/admin/session", nil)
	r.RemoteAddr = "127.0.0.1:51000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 503 || strings.Contains(w.Body.String(), "private-sentinel") || len(w.Result().Cookies()) != 0 {
		t.Fatal("audit failure leaked response", w.Code)
	}
}
