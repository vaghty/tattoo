package main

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
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	staff "vaghty.com/barbers/internal/admin"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Configured restricted finance aggregate with actual synthetic staff authentication.
// The owner fixture is not production admin-role or checkout certification.
func TestCommercialFinanceMetricsConfiguredHTTP(t *testing.T) {
	ctx := t.Context()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable PostgreSQL required")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("isolated loopback DB required")
	}
	root, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(root.Close)
	schema := "finance_metrics_http_" + strings.ToLower(identity.NewID("s"))
	ns := pgx.Identifier{schema}.Sanitize()
	if _, e = root.Exec(ctx, "CREATE SCHEMA "+ns); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := root.Exec(context.Background(), "DROP SCHEMA "+ns+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	cfg.ConnConfig.RuntimeParams["search_path"] = ns
	core, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(core.Close)
	if e = migrations.Apply(ctx, core); e != nil {
		t.Fatal(e)
	}
	service, e := identity.New(core, bytes.Repeat([]byte{77}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	service.UseTestCode("123456")
	login := func(realm, phone string) identity.Session {
		t.Helper()
		challenge, e := service.Request(ctx, realm, phone, "127.0.0.2")
		if e != nil {
			t.Fatal(e)
		}
		session, e := service.Verify(ctx, realm, challenge.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return session
	}
	provider := login("provider", "+989120001111")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), provider.Principal)
	exec(`UPDATE subscription_dynamic_admission SET enabled=true; UPDATE subscription_commercial_offers SET state='active' WHERE state='inactive'`)
	exec(`UPDATE subscription_controls SET active_catalogue_version=$1,policy_version=$2,sales_enabled=true`, subscription.DynamicCatalogueVersion, subscription.ProPolicyVersion)
	fake := money.Simulator{DB: core}
	finance := &money.Store{DB: core, Origin: "https://fixture.test", ProSalesEnabled: true, PaymentsEnabled: true, Gateway: fake}
	result, e := finance.CheckoutSubscription(ctx, provider.Principal, identity.NewID("checkout"), money.SubscriptionCheckout{OfferID: "pro-monthly", OfferRevision: "pro-monthly-r1", ExpectedPriceRial: "9900000"})
	if e != nil {
		t.Fatal(e)
	}
	var receipt struct {
		PaymentID string `json:"payment_id"`
	}
	if e = json.Unmarshal(result.Body, &receipt); e != nil || receipt.PaymentID == "" {
		t.Fatal(e)
	}
	if e = finance.Process(ctx, "payment", receipt.PaymentID); e != nil {
		t.Fatal(e)
	}
	if e = fake.Control(ctx, receipt.PaymentID, "settled"); e != nil {
		t.Fatal(e)
	}
	if e = finance.Process(ctx, "payment", receipt.PaymentID); e != nil {
		t.Fatal(e)
	}
	exec(`UPDATE subscription_dynamic_admission SET enabled=false`)
	sender := &financeMetricsSMS{}
	adminService, e := staff.New(core, bytes.Repeat([]byte{92}, 32), service, sender, staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	loginAdmin := func(phone, role string) (staff.Principal, string, string) {
		t.Helper()
		if _, e := adminService.Provision(ctx, "Synthetic staff", phone, role, financeTestSecret, financeTestTOTP(time.Now().Add(-30*time.Second)), "test-host", "Approved isolated enrollment"); e != nil {
			t.Fatal(e)
		}
		cookie := staff.Token()
		device := adminService.Device(cookie, "")
		c, e := adminService.RequestOTP(ctx, phone, phone, device)
		if e != nil {
			t.Fatal(e)
		}
		if e = adminService.VerifyOTP(ctx, c.ID, sender.code, phone, device); e != nil {
			t.Fatal(e)
		}
		token, e := adminService.VerifyMFA(ctx, c.ID, financeTestTOTP(time.Now()), phone, device, "Synthetic financial reporting")
		if e != nil {
			t.Fatal(e)
		}
		p, e := adminService.Authenticate(ctx, token, device)
		if e != nil {
			t.Fatal(e)
		}
		return p, token, cookie
	}
	boss, token, device := loginAdmin("+989120001121", "super_admin")
	_, lowToken, lowDevice := loginAdmin("+989120001122", "growth")
	fixture := testfixture.FinanceMetricsReader(t, core)
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal(e)
	}
	loginConfig := fixture.Pool.Config().ConnConfig
	u.User = url.UserPassword(loginConfig.User, loginConfig.Password)
	query := u.Query()
	query.Set("search_path", ns)
	u.RawQuery = query.Encode()
	file := filepath.Join(t.TempDir(), "finance-metrics-url")
	if e = os.WriteFile(file, []byte(u.String()), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_FINANCE_METRICS_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_FINANCE_METRICS_DATABASE_URL_FILE", file)
	runtime, e := financeMetricsConfig(ctx, core)
	if e != nil || runtime == nil {
		t.Fatal("configured finance metrics", e)
	}
	defer runtime.pool.Close()
	adminService.CommercialFinanceMetricsReader = runtime
	_, allow, _ := net.ParseCIDR("127.0.0.0/8")
	handler := &httpapi.Admin{Service: adminService, Origin: "https://admin.fixture.test", Secure: true, Networks: []*net.IPNet{allow}}
	mux := http.NewServeMux()
	handler.Register(mux)
	call := func(token, device string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "https://admin.fixture.test/v1/admin/subscriptions/metrics", nil)
		r.RemoteAddr = "127.0.0.1:50000"
		r.Header.Set("Origin", "https://admin.fixture.test")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "__Secure-vaghty_admin", Value: token})
			r.AddCookie(&http.Cookie{Name: "__Secure-vaghty_admin_device", Value: device})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	metrics := func(want string) {
		t.Helper()
		w := call(token, device)
		var out staff.CommercialMetrics
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.FinancialEvidenceStatus != want {
			t.Fatal("metrics status", w.Code, out, e)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private cache")
		}
		if want == "partial_verified" {
			if out.SuccessfulSales == nil || *out.SuccessfulSales != 1 || out.ActiveSubscribers == nil || *out.ActiveSubscribers != 1 || out.GrossCapturedRial == nil || *out.GrossCapturedRial != "9900000" || out.DiscountsRial == nil || *out.DiscountsRial != "0" || out.RefundsRial != nil || out.NetCollectedRial != nil || out.FinancialAsOf == nil || len(out.ByOffer) != 1 || out.ByOffer[0].OfferID != "pro-monthly" {
				t.Fatal("financial evidence", out)
			}
		} else if out.SuccessfulSales != nil || out.GrossCapturedRial != nil {
			t.Fatal("false zero", out)
		}
	}
	if w := call("", ""); w.Code != 401 {
		t.Fatal("missing session", w.Code)
	}
	if w := call(lowToken, lowDevice); w.Code != 403 {
		t.Fatal("wrong role", w.Code)
	}
	if w := call(token, staff.Token()); w.Code != 401 {
		t.Fatal("wrong device", w.Code)
	}
	metrics("partial_verified")
	for _, drift := range []struct{ add, remove string }{
		{"ALTER VIEW subscription_capture_journal_source SET (security_barrier=false)", "ALTER VIEW subscription_capture_journal_source SET (security_barrier=true)"},
		{"GRANT SELECT(amount) ON money_transfers TO " + fixture.Cap, "REVOKE SELECT(amount) ON money_transfers FROM " + fixture.Cap},
		{"DROP POLICY commercial_finance_metrics_read ON subscription_captures", "CREATE POLICY commercial_finance_metrics_read ON subscription_captures FOR SELECT TO " + fixture.Cap + " USING(true)"},
	} {
		exec(drift.add)
		if runtime.check(ctx) == nil {
			t.Fatal("drift false ready")
		}
		metrics("unavailable")
		exec(drift.remove)
		if e = runtime.check(ctx); e != nil {
			t.Fatal(e)
		}
		metrics("partial_verified")
	}
	var viewBody string
	if e = core.QueryRow(ctx, `SELECT pg_catalog.pg_get_viewdef('subscription_capture_journal_source'::regclass,false)`).Scan(&viewBody); e != nil {
		t.Fatal(e)
	}
	originalView := "CREATE OR REPLACE VIEW subscription_capture_journal_source WITH (security_barrier=true) AS " + strings.TrimSuffix(strings.TrimSpace(viewBody), ";")
	exec(originalView + " AND false")
	if runtime.check(ctx) == nil {
		t.Fatal("definition drift false ready")
	}
	metrics("unavailable")
	exec(originalView)
	if e = runtime.check(ctx); e != nil {
		t.Fatal(e)
	}
	metrics("partial_verified")

	exec(`UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, boss.SessionID)
	if w := call(token, device); w.Code != 401 {
		t.Fatal("revocation", w.Code)
	}
}

type financeMetricsSMS struct{ code string }

func (s *financeMetricsSMS) Send(_ context.Context, _ string, code string) error {
	s.code = code
	return nil
}

const financeTestSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func financeTestTOTP(at time.Time) string {
	key, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(financeTestSecret)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(at.Unix()/30))
	h := hmac.New(sha1.New, key)
	h.Write(b[:])
	sum := h.Sum(nil)
	o := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[o:o+4])&0x7fffffff)%1000000)
}
