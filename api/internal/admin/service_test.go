package admin

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/migrations"
)

type captureSMS struct {
	mu    sync.Mutex
	codes map[string]string
}

func (c *captureSMS) Send(_ context.Context, phone, code string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.codes[phone] = code
	return nil
}
func (c *captureSMS) code(phone string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.codes[phone]
}
func fixture(t *testing.T) (*Service, *captureSMS) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL requires TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	db, e := pgxpool.New(context.Background(), dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if e = migrations.Apply(context.Background(), db); e != nil {
		t.Fatal(e)
	}
	sms := &captureSMS{codes: map[string]string{}}
	id, e := identity.New(db, bytes.Repeat([]byte{91}, 32), sms)
	if e != nil {
		t.Fatal(e)
	}
	s, e := New(db, bytes.Repeat([]byte{92}, 32), id, sms, Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	return s, sms
}

const testSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func codeAt(now time.Time) string {
	key, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(testSecret)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(now.Unix()/30))
	h := hmac.New(sha1.New, key)
	h.Write(b[:])
	hash := h.Sum(nil)
	o := hash[len(hash)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(hash[o:o+4])&0x7fffffff)%1000000)
}
func staffLogin(t *testing.T, s *Service, sms *captureSMS, role string) (Principal, string, string) {
	t.Helper()
	ctx := context.Background()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	if _, e := s.Provision(ctx, "کارمند آزمون", phone, role, testSecret, codeAt(time.Now().Add(-30*time.Second)), "test-host", "Approved isolated test enrollment"); e != nil {
		t.Fatal(e)
	}
	device := s.Device(Token(), "fixture browser")
	c, e := s.RequestOTP(ctx, phone, phone, device)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), phone, device, "Investigate test appointment"); !errors.Is(e, ErrCode) {
		t.Fatal("MFA without phone proof", e)
	}
	if e = s.VerifyOTP(ctx, c.ID, sms.code(phone), phone, device); e != nil {
		t.Fatal(e)
	}
	token, e := s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), phone, device, "Investigate test appointment")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Authenticate(ctx, token, device)
	if e != nil {
		t.Fatal(e)
	}
	return p, token, device
}
func TestRFC6238AndInvariantPermissions(t *testing.T) {
	if got := totpStep(testSecret, "287082", time.Unix(59, 0)); got != 1 {
		t.Fatalf("RFC vector step %d", got)
	}
	for _, bad := range []string{"", "12345", "abcdef", "1234567"} {
		if totpStep(testSecret, bad, time.Unix(59, 0)) != -1 {
			t.Fatal("bad code accepted")
		}
	}
	for role := range roles {
		for _, right := range []string{"ledger.edit", "money.refund", "bookings.force_confirm", "customers.reveal", "policies.write", "staff.grant"} {
			if Allowed(role, right) {
				t.Fatal("invariant permission exists", role, right)
			}
		}
	}
	if Allowed("unknown", "bookings.read") || Allowed("finance", "customers.read") || Allowed("growth", "cases.read") {
		t.Fatal("default permission boundary")
	}
	s := &Service{key: bytes.Repeat([]byte{1}, 32)}
	encrypted, e := s.protect(testSecret, "totp")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.unprotect(encrypted, "phone"); e == nil {
		t.Fatal("ciphertext purpose confusion")
	}
}
func TestStaffRealmDeviceReplayExpiryAndRevocation(t *testing.T) {
	s, sms := fixture(t)
	p, token, device := staffLogin(t, s, sms, "support")
	ctx := context.Background()
	if _, e := s.Authenticate(ctx, token, s.Device(Token(), "other device")); !errors.Is(e, ErrSession) {
		t.Fatal("device binding", e)
	}
	if e := s.StepUp(ctx, p, codeAt(time.Now())); !errors.Is(e, ErrCode) {
		t.Fatal("TOTP replay", e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, p.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE admin_sessions SET last_seen_at=clock_timestamp()-interval '6 minutes' WHERE id=$1`, p.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Authenticate(ctx, token, device); !errors.Is(e, ErrSession) {
		t.Fatal("idle expiration", e)
	}
	_, e := s.DB.Exec(ctx, `UPDATE admin_sessions SET last_seen_at=clock_timestamp(),expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, p.SessionID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, token, device); !errors.Is(e, ErrSession) {
		t.Fatal("absolute expiration", e)
	}
	p, token, device = staffLogin(t, s, sms, "support")
	if _, e = s.DB.Exec(ctx, `UPDATE admin_staff SET active=false WHERE id=$1`, p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, token, device); !errors.Is(e, ErrSession) {
		t.Fatal("staff revocation", e)
	}
}
func TestOTPUnknownAccountRateAndAttemptLimits(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	device := s.Device(Token(), "browser")
	c, e := s.RequestOTP(ctx, phone, phone, device)
	if e != nil {
		t.Fatal(e)
	}
	if sms.code(phone) != "" {
		t.Fatal("unknown account SMS")
	}
	if _, e = s.RequestOTP(ctx, phone, phone, device); !errors.Is(e, ErrRate) {
		t.Fatal("cooldown", e)
	}
	if e = s.VerifyOTP(ctx, c.ID, "123456", phone, device); !errors.Is(e, ErrCode) {
		t.Fatal("unknown staff OTP", e)
	}
	known := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	if _, e = s.Provision(ctx, "تلاش محدود", known, "support", testSecret, codeAt(time.Now().Add(-30*time.Second)), "test-host", "Approved test account"); e != nil {
		t.Fatal(e)
	}
	c, e = s.RequestOTP(ctx, known, known, device)
	if e != nil {
		t.Fatal(e)
	}
	wrong := "000000"
	if sms.code(known) == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		if e = s.VerifyOTP(ctx, c.ID, wrong, known, device); !errors.Is(e, ErrCode) {
			t.Fatal(e)
		}
	}
	if e = s.VerifyOTP(ctx, c.ID, sms.code(known), known, device); !errors.Is(e, ErrCode) {
		t.Fatal("attempt limit bypass", e)
	}
}
func TestAuditedRealBusinessBookingReadsAndPrivateCRMExclusion(t *testing.T) {
	s, sms := fixture(t)
	p, _, device := staffLogin(t, s, sms, "support")
	ctx := context.Background()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	s.Identity.UseTestCode("123456")
	c, e := s.Identity.Request(ctx, "provider", phone, phone)
	if e != nil {
		t.Fatal(e)
	}
	provider, e := s.Identity.Verify(ctx, "provider", c.ID, "123456")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, provider.Access, device); !errors.Is(e, ErrSession) {
		t.Fatal("provider token promoted to admin", e)
	}
	store := shop.Store{DB: s.DB, Identity: s.Identity}
	doc := shop.Document{Name: "کسب‌وکار واقعی آزمون", OwnerName: "مالک آزمون", Address: "نشانی آزمون", Neighborhood: "محله آزمون", Services: []shop.Service{{Name: "کوتاهی", Price: "2500000", Duration: 30, Deposit: 0}}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}
	for i := 0; i < 7; i++ {
		doc.Week = append(doc.Week, shop.Day{Day: i, Intervals: []shop.Interval{{Start: "09:00", End: "20:00"}}})
	}
	res, e := store.Save(ctx, provider.Principal, identity.NewID("key"), 1, shop.Save{Document: doc, Published: true})
	if e != nil {
		t.Fatal(e)
	}
	var ws shop.Workspace
	if e = json.Unmarshal(res.Body, &ws); e != nil {
		t.Fatal(e)
	}
	res, e = store.SaveClient(ctx, provider.Principal, identity.NewID("key"), shop.Client{Name: "private-client-sentinel", Phone: phone})
	if e != nil {
		t.Fatal(e)
	}
	var client struct {
		ID string `json:"id"`
	}
	if e = json.Unmarshal(res.Body, &client); e != nil {
		t.Fatal(e)
	}
	res, e = store.Book(ctx, provider.Principal, identity.NewID("key"), shop.Book{ClientID: client.ID, ServiceID: ws.Document.Services[0].ID, Date: time.Now().In(shop.Tehran).AddDate(0, 0, 2).Format("2006-01-02"), Start: "10:00"})
	if e != nil {
		t.Fatal(e)
	}
	var booking struct {
		ID string `json:"id"`
	}
	if e = json.Unmarshal(res.Body, &booking); e != nil {
		t.Fatal(e)
	}
	list, e := s.UnsafeAllTenantsList(ctx, p, "businesses", Query{Search: ws.ID, Limit: 1}, "test-business-read")
	if e != nil || len(list.Items) != 1 {
		t.Fatal("business list", e, len(list.Items))
	}
	for _, resource := range []string{"businesses", "customers", "bookings", "cases", "notifications"} {
		if _, e = s.UnsafeAllTenantsList(ctx, p, resource, Query{Limit: 1}, "test-list-"+resource); e != nil {
			t.Fatal(resource, e)
		}
	}
	data, e := s.UnsafeAllTenantsDetail(ctx, p, "bookings", booking.ID, "test-booking-read")
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(data), phone) || strings.Contains(string(data), "private-client-sentinel") || strings.Contains(string(data), "quote_token") {
		t.Fatal("private data leaked")
	}
	if !strings.Contains(string(data), "2500000") {
		t.Fatal("original booking value absent")
	}
	if _, e = s.UnsafeAllTenantsList(ctx, p, "transactions", Query{}, "denied"); !errors.Is(e, ErrDenied) {
		t.Fatal("support finance boundary", e)
	}
	var count int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='admin' AND request_id='test-booking-read' AND actor_id=$1`, p.ID).Scan(&count); e != nil || count != 1 {
		t.Fatal("read audit", e, count)
	}
	if _, e = s.DB.Exec(ctx, `DELETE FROM audit_entries WHERE request_id='test-booking-read'`); e == nil {
		t.Fatal("audit deleted")
	}
}
func TestCasesPersistenceVersionIdempotencyAndFreshRevoke(t *testing.T) {
	s, sms := fixture(t)
	p, _, _ := staffLogin(t, s, sms, "support")
	other, _, _ := staffLogin(t, s, sms, "support")
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	ctx := context.Background()
	key := identity.NewID("key")
	in := CreateCase{Title: "پیگیری نوبت", Category: "booking", Priority: "urgent", EntityType: "none", Reason: "مشکل واقعی نیازمند بررسی است"}
	r, e := s.CreateCase(ctx, p, key, "case-create", in)
	if e != nil {
		t.Fatal(e)
	}
	var item struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if e = json.Unmarshal(r.Body, &item); e != nil {
		t.Fatal(e)
	}
	same, e := s.CreateCase(ctx, p, key, "case-replay", in)
	var originalBody, replayBody any
	_ = json.Unmarshal(r.Body, &originalBody)
	_ = json.Unmarshal(same.Body, &replayBody)
	if e != nil || !reflect.DeepEqual(originalBody, replayBody) {
		t.Fatal("case replay", e)
	}
	action := CaseAction{Action: "resolve", Reason: "شرح بررسی و نتیجهٔ قابل اثبات ثبت شد"}
	if _, e = s.CaseAction(ctx, other, item.ID, identity.NewID("key"), "other", 1, action); !errors.Is(e, ErrDenied) {
		t.Fatal("owner boundary", e)
	}
	ak := identity.NewID("key")
	if _, e = s.CaseAction(ctx, p, item.ID, ak, "resolve", 1, action); e != nil {
		t.Fatal(e)
	}
	if _, e = s.CaseAction(ctx, p, item.ID, ak, "resolve-replay", 1, action); e != nil {
		t.Fatal("duplicate submit", e)
	}
	if _, e = s.CaseAction(ctx, p, item.ID, identity.NewID("key"), "stale", 1, action); !errors.Is(e, ErrConflict) {
		t.Fatal("stale version", e)
	}
	if _, e = s.CaseAction(ctx, p, item.ID, identity.NewID("key"), "reopen", 2, CaseAction{Action: "reopen", Reason: "شواهد جدیدی نیازمند بررسی است"}); e != nil {
		t.Fatal(e)
	}
	detail, e := s.UnsafeAllTenantsDetail(ctx, p, "cases", item.ID, "read-case")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(detail), "reopen") || !strings.Contains(string(detail), "resolve") {
		t.Fatal("missing persistent history")
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_case_events SET reason='tampered' WHERE case_id=$1`, item.ID); e == nil {
		t.Fatal("case evidence mutable")
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, boss.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Revoke(ctx, boss, p.ID, identity.NewID("key"), "Approved access termination", "revoke"); !errors.Is(e, ErrFresh) {
		t.Fatal("freshness boundary", e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp() WHERE id=$1`, boss.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Revoke(ctx, boss, p.ID, identity.NewID("key"), "Approved access termination", "revoke"); e != nil {
		t.Fatal(e)
	}
	for _, resource := range []string{"audit", "staff", "transactions", "outgoing"} {
		if _, e = s.UnsafeAllTenantsList(ctx, boss, resource, Query{Limit: 1}, "boss-list-"+resource); e != nil {
			t.Fatal(resource, e)
		}
	}
	if _, e = s.UnsafeAllTenantsDetail(ctx, p, "cases", item.ID, "revoked-read"); !errors.Is(e, ErrSession) {
		t.Fatal("revoked service access", e)
	}
}

func TestCaseFunctionScopeAndTransitionEvidence(t *testing.T) {
	s, sms := fixture(t)
	support, _, _ := staffLogin(t, s, sms, "support")
	finance, _, _ := staffLogin(t, s, sms, "finance")
	trust, _, _ := staffLogin(t, s, sms, "trust")
	ctx := context.Background()
	in := CreateCase{Title: "بررسی پرداخت آزمون", Category: "payment", Priority: "high", EntityType: "none", Reason: "شواهد واقعی برای بررسی مالی ثبت شد"}
	r, err := s.CreateCase(ctx, finance, identity.NewID("key"), "finance-case", in)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(r.Body, &c); err != nil {
		t.Fatal(err)
	}
	for _, p := range []Principal{support, trust} {
		list, e := s.UnsafeAllTenantsList(ctx, p, "cases", Query{Search: c.ID}, "case-scope-list")
		if e != nil || len(list.Items) != 0 {
			t.Fatal("unrelated case visible", p.Role, e)
		}
		if _, e = s.UnsafeAllTenantsDetail(ctx, p, "cases", c.ID, "case-scope-detail"); !errors.Is(e, ErrMissing) {
			t.Fatal("unrelated case detail", p.Role, e)
		}
	}
	if _, err = s.CaseAction(ctx, finance, c.ID, identity.NewID("key"), "case-transition", 1, CaseAction{Action: "resolve", Reason: "استعلام ثبت‌شده بررسی و نتیجه مستند شد"}); err != nil {
		t.Fatal(err)
	}
	var from, to, owner string
	if err = s.DB.QueryRow(ctx, `SELECT transition->>'previous_status',transition->>'new_status',transition->>'new_owner' FROM admin_case_events WHERE case_id=$1 AND action='resolve'`, c.ID).Scan(&from, &to, &owner); err != nil || from != "open" || to != "resolved" || owner != finance.ID {
		t.Fatal("transition evidence", err, from, to)
	}
}

func TestBackgroundReadsDoNotSlideIdleOrAbsoluteExpiry(t *testing.T) {
	s, sms := fixture(t)
	p, token, device := staffLogin(t, s, sms, "support")
	ctx := context.Background()
	var before, after time.Time
	if e := s.DB.QueryRow(ctx, `UPDATE admin_sessions SET last_seen_at=clock_timestamp()-interval '4 minutes' WHERE id=$1 RETURNING last_seen_at`, p.SessionID).Scan(&before); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Authenticate(ctx, token, device); e != nil {
		t.Fatal(e)
	}
	if e := s.DB.QueryRow(ctx, `SELECT last_seen_at FROM admin_sessions WHERE id=$1`, p.SessionID).Scan(&after); e != nil || !before.Equal(after) {
		t.Fatal("background read prolonged idle timeout", e)
	}
	if e := s.Activity(ctx, p); e != nil {
		t.Fatal(e)
	}
	var expires time.Time
	if e := s.DB.QueryRow(ctx, `SELECT last_seen_at,expires_at FROM admin_sessions WHERE id=$1`, p.SessionID).Scan(&after, &expires); e != nil || !after.After(before) || !expires.Equal(p.ExpiresAt) {
		t.Fatal("interaction altered absolute expiry", e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE admin_sessions SET last_seen_at=clock_timestamp()-interval '6 minutes' WHERE id=$1`, p.SessionID); e != nil {
		t.Fatal(e)
	}
	if e := s.Activity(ctx, p); !errors.Is(e, ErrSession) {
		t.Fatal("heartbeat revived expired session", e)
	}
}
