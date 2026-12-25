package admin

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
)

func loginPassword(t *testing.T, s *Service, username, password, secret string) Principal {
	t.Helper()
	ctx := context.Background()
	device := s.Device(Token(), "test")
	c, e := s.PasswordChallenge(ctx, username, password, "127.0.0.1", device)
	if e != nil {
		t.Fatal(e)
	}
	token, e := s.VerifyMFA(ctx, c.ID, testTOTP(secret, time.Now()), "127.0.0.1", device, "Manage isolated test accounts")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Authenticate(ctx, token, device)
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestManagementEnrollmentPasswordAndAgentIsolation(t *testing.T) {
	s := credentialsFixture(t)
	ctx := context.Background()
	in := initialCredentials()
	in.EnrollMFA = true
	in.Phone = "09120000001"
	if e := s.Bootstrap(ctx, in); e != nil {
		t.Fatal(e)
	}
	device := s.Device(Token(), "test")
	c, e := s.PasswordChallenge(ctx, in.Username, in.Password, "127.0.0.1", device)
	if e != nil {
		t.Fatal(e)
	}
	secret, e := s.Enrollment(ctx, c.ID, "127.0.0.1", device)
	if e != nil || secret != testSecret {
		t.Fatal("enrollment unavailable", e)
	}
	if other, _ := s.Enrollment(ctx, c.ID, "127.0.0.2", device); other != "" {
		t.Fatal("cross-IP enrollment")
	}
	token, e := s.VerifyMFA(ctx, c.ID, testTOTP(secret, time.Now()), "127.0.0.1", device, "Manage isolated accounts")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Authenticate(ctx, token, device)
	if e != nil {
		t.Fatal(e)
	}
	if other, _ := s.Enrollment(ctx, c.ID, "127.0.0.1", device); other != "" {
		t.Fatal("enrollment revealed after use")
	}
	agent := StaffInput{Name: "Agent One", Username: "agent.one", Phone: "09120000002", Password: fixturePassword, Active: true, Reason: "Create isolated agent"}
	res, e := s.SaveAgent(ctx, p, identity.NewID("cmd"), "req-test", agent)
	if e != nil {
		t.Fatal(e)
	}
	var created map[string]string
	json.Unmarshal(res.Body, &created)
	agent.ID = created["id"]
	var cipher []byte
	if e = s.DB.QueryRow(ctx, `SELECT totp_cipher FROM admin_staff WHERE id=$1`, agent.ID).Scan(&cipher); e != nil {
		t.Fatal(e)
	}
	asecret, _ := s.unprotect(cipher, "totp")
	ap := loginPassword(t, s, agent.Username, agent.Password, asecret)
	if _, e = s.Agents(ctx, ap, "test"); !errors.Is(e, ErrDenied) {
		t.Fatal("agent global list", e)
	}
	if _, e = s.SaveAgent(ctx, ap, identity.NewID("cmd"), "test", agent); !errors.Is(e, ErrDenied) {
		t.Fatal("agent create", e)
	}
	s.Finance = &money.Store{DB: s.DB}
	walletID, e := s.AgentFinanceActor(ctx, ap, false)
	if e != nil || walletID <= 0 {
		t.Fatal("agent wallet", walletID, e)
	}
	referralKey := identity.NewID("cmd")
	res, e = s.CreateAgentReferral(ctx, ap, referralKey, "test", " AGENT-Test ")
	if e != nil {
		t.Fatal("agent referral", e)
	}
	const checkoutURL = "https://vaghty.com/pricing/?ref=agent-test"
	var referral map[string]string
	if e = json.Unmarshal(res.Body, &referral); e != nil || referral["code"] != "agent-test" || referral["url"] != checkoutURL {
		t.Fatal("created referral does not point to Pro checkout", referral, e)
	}
	replay, err := s.CreateAgentReferral(ctx, ap, referralKey, "test", "agent-test")
	var replayed map[string]string
	if err != nil || replay.Status != res.Status || json.Unmarshal(replay.Body, &replayed) != nil || replayed["code"] != referral["code"] || replayed["url"] != referral["url"] {
		t.Fatal("idempotent normalized referral replay changed the receipt", replayed, err)
	}
	links, e := s.AgentReferrals(ctx, ap, "test")
	if e != nil || len(links) != 1 || links[0]["url"] != checkoutURL || links[0]["active"] != true {
		t.Fatal(links, e)
	}
	summary, e := s.AgentOverview(ctx, ap, "test")
	if e != nil || summary["assigned_businesses"] != int64(0) {
		t.Fatal(summary, e)
	}
	business := BusinessInput{Phone: "09120000003", Username: "isolated-shop", Reason: "Prepare provider workspace", Save: shop.Save{Document: shop.Document{Name: "Shop", OwnerName: "Owner", Services: []shop.Service{{Name: "Haircut", Price: "100000", Duration: 30}}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}}, AgentID: agent.ID}
	res, e = s.ManageBusiness(ctx, p, identity.NewID("cmd"), "test", business)
	if e != nil {
		t.Fatal(e)
	}
	var w shop.Workspace
	json.Unmarshal(res.Body, &w)
	if w.ID == "" || w.Document.Services[0].ID == "" {
		t.Fatal("workspace missing")
	}
	if _, e = s.ManageBusiness(ctx, p, identity.NewID("cmd"), "test", business); !errors.Is(e, ErrConflict) {
		t.Fatal("duplicate owner overwrite", e)
	}
	if _, e = s.BusinessWorkspace(ctx, ap, w.ID, "test"); !errors.Is(e, ErrDenied) {
		t.Fatal("agent business data", e)
	}
	// The same account key used by real OTP resolves the prepared provider.
	pk, _ := s.Identity.AccountPhoneKey(business.Phone)
	var owner int64
	var savedName string
	if e = s.DB.QueryRow(ctx, `SELECT p.id,p.name FROM providers p JOIN businesses b ON b.owner_id=p.id WHERE p.phone_key=$1 AND b.id=$2`, pk, w.ID).Scan(&owner, &savedName); e != nil || savedName != "Owner" {
		t.Fatal("provider continuity", e)
	}
	if e = s.ChangePassword(ctx, p, "wrong", fixturePassword+"new", "test"); !errors.Is(e, ErrCredentials) {
		t.Fatal(e)
	}
	if e = s.ChangePassword(ctx, p, fixturePassword, fixturePassword+"new", "test"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PasswordChallenge(ctx, in.Username, fixturePassword, "127.0.0.3", device); !errors.Is(e, ErrCredentials) {
		t.Fatal("old password accepted", e)
	}
	agent.Version = 1
	agent.Active = false
	agent.Password = ""
	if _, e = s.SaveAgent(ctx, p, identity.NewID("cmd"), "test", agent); e != nil {
		t.Fatal(e)
	}
	if _, e = s.AgentOverview(ctx, ap, "test"); !errors.Is(e, ErrSession) {
		t.Fatal("suspended agent", e)
	}
	if _, e = s.CreateAgentReferral(ctx, ap, referralKey, "test", "agent-test"); !errors.Is(e, ErrSession) {
		t.Fatal("suspended agent retrieved an old referral response", e)
	}
}
func TestProductionSourceRLSWithRestrictedRole(t *testing.T) {
	s := credentialsFixture(t)
	ctx := context.Background()
	if e := s.Bootstrap(ctx, initialCredentials()); e != nil {
		t.Fatal(e)
	}
	p := loginPassword(t, s, "founder", fixturePassword, testSecret)
	role := "admin_role_" + strings.TrimPrefix(identity.NewID("r"), "r_")
	quoted := pgx.Identifier{role}.Sanitize()
	var schema string
	s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema)
	qs := pgx.Identifier{schema}.Sanitize()
	if _, e := s.DB.Exec(ctx, "CREATE ROLE "+quoted+" NOLOGIN NOSUPERUSER NOBYPASSRLS"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.DB.Exec(ctx, "DROP OWNED BY "+quoted); s.DB.Exec(ctx, "DROP ROLE "+quoted) })

	grants, e := os.ReadFile("testdata/production-grants.sql")
	if e != nil {
		t.Fatal(e)
	}
	sql := strings.ReplaceAll(strings.ReplaceAll(string(grants), "vaghty_admin_runtime", quoted), "SCHEMA public", "SCHEMA "+qs)
	if _, e = s.DB.Exec(ctx, sql); e != nil {
		t.Fatal("production grants", e)
	}

	cfg := s.DB.Config()
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { _, e := c.Exec(ctx, "SET ROLE "+quoted); return e }
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	restricted := *s
	restricted.DB = pool
	var n int
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM businesses`).Scan(&n); e != nil || n != 0 {
		t.Fatal("unscoped access", n, e)
	}
	if _, e = restricted.SaveAgent(ctx, p, identity.NewID("cmd"), "test", StaffInput{Name: "نماینده آزمون", Username: "agent.test", Phone: "09350000001", Password: "Agent123!", Active: true, Reason: "ساخت نماینده آزمایشی"}); e != nil {
		t.Fatal("restricted-role agent creation", e)
	}
	in := BusinessInput{Phone: "09120000005", Reason: "RLS business creation", Save: shop.Save{Document: shop.Document{Name: "RLS shop", Services: []shop.Service{}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}}}
	if _, e = restricted.ManageBusiness(ctx, p, identity.NewID("cmd"), "test", in); e != nil {
		t.Fatal("restricted-role write", e)
	}
	var businessID string
	if err := s.DB.QueryRow(ctx, `SELECT id FROM businesses WHERE document->>'name'='RLS shop'`).Scan(&businessID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `INSERT INTO business_subdomains(business_id,subdomain,enabled) VALUES($1,'example-branded',true)`, businessID); err != nil {
		t.Fatal("seed custom subdomain", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(business_id) FROM business_subdomains`).Scan(&n); err != nil || n != 0 {
		t.Fatal("unscoped subdomain read", n, err)
	}
	var mutationOrHistory bool
	if err := pool.QueryRow(ctx, `SELECT has_table_privilege('business_hostnames','SELECT') OR has_any_column_privilege('business_subdomains','UPDATE')`).Scan(&mutationOrHistory); err != nil || mutationOrHistory {
		t.Fatal("admin role should not read history or update assignments", mutationOrHistory, err)
	}
	detail, err := restricted.UnsafeAllTenantsDetail(ctx, p, "businesses", businessID, "subdomain-detail-test")
	var shown struct {
		CustomSubdomain struct {
			Label   string `json:"label"`
			Enabled bool   `json:"enabled"`
		} `json:"custom_subdomain"`
	}
	if err != nil || json.Unmarshal(detail, &shown) != nil || shown.CustomSubdomain.Label != "example-branded" || !shown.CustomSubdomain.Enabled {
		t.Fatal("audited business detail should show the selected assignment", string(detail), err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE request_id='subdomain-detail-test' AND resource_id=$1 AND action='businesses.read'`, businessID).Scan(&n); err != nil || n != 1 {
		t.Fatal("custom subdomain detail must be audited", n, err)
	}
	var profileVersion int64
	if err := s.DB.QueryRow(ctx, `UPDATE businesses SET document=document||'{"future_public_metadata":{"gallery":[1,2]}}'::jsonb WHERE id=$1 RETURNING version`, businessID).Scan(&profileVersion); err != nil {
		t.Fatal(err)
	}
	name := "Corrected business name"
	correction := ProfileCorrection{Field: "name", Value: &name, Version: profileVersion, Reason: "Correct public display name"}
	correctionKey := identity.NewID("cmd")
	for range 2 {
		if _, err := restricted.CorrectProfile(ctx, p, businessID, correctionKey, "profile-test", correction); err != nil {
			t.Fatal("profile correction or replay", err)
		}
	}
	if _, err := restricted.CorrectProfile(ctx, p, businessID, identity.NewID("cmd"), "stale", correction); !errors.Is(err, ErrConflict) {
		t.Fatal("stale correction", err)
	}
	var preserved bool
	if err := s.DB.QueryRow(ctx, `SELECT document->>'name'=$2 AND document->'future_public_metadata'='{"gallery":[1,2]}'::jsonb AND version=$3 FROM businesses WHERE id=$1`, businessID, name, profileVersion+1).Scan(&preserved); err != nil || !preserved {
		t.Fatal("profile correction lost data or version", err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE request_id='profile-test' AND resource_id=$1 AND change_summary->>'field'='name'`, businessID).Scan(&n); err != nil || n != 1 {
		t.Fatal("expected one redacted audit", n, err)
	}
	grantKey := identity.NewID("cmd")
	grant := ProGrantInput{EndsAt: time.Now().UTC().AddDate(25, 0, 0), Reason: "Long-term founder grant"}
	for range 2 {
		if _, err := restricted.GrantPro(ctx, p, grantKey, businessID, "test", grant); err != nil {
			t.Fatal("restricted-role complimentary Pro", err)
		}
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND policy_version='admin-pro-grant-v1' AND source_order_id IS NULL AND recorded_by=$2`, businessID, p.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal("expected one complimentary grant on replay", n, err)
	}
	// Complimentary access is an audited entitlement, not a financial sale.
	// The unchanged constrained admin role must produce exactly one generic,
	// owner-only inbox notice and no external push job on replay.
	var ownerNoticeCount, allSubscriptionNotices, pushJobs, customerNotices int
	if err := s.DB.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM provider_notifications n JOIN businesses b ON b.owner_id=n.provider_id
  JOIN subscription_grants g ON g.business_id=b.id WHERE b.id=$1 AND g.policy_version='admin-pro-grant-v1'
  AND n.kind='subscription.activated' AND n.event_key='subscription:grant:'||g.id||':subscription.activated'
  AND n.title='دسترسی اشتراک ثبت شد' AND n.body='برای دیدن وضعیت و مدت دسترسی، بخش اشتراک را باز کنید.'
  AND n.href='/provider/subscription/'),
 (SELECT count(*) FROM provider_notifications WHERE kind LIKE 'subscription.%'),
 (SELECT count(*) FROM jobs j JOIN provider_notifications n ON j.dedupe_key='notification:push:provider:'||n.id WHERE n.kind LIKE 'subscription.%'),
 (SELECT count(*) FROM customer_notifications WHERE kind LIKE 'subscription.%')`, businessID).Scan(&ownerNoticeCount, &allSubscriptionNotices, &pushJobs, &customerNotices); err != nil || ownerNoticeCount != 1 || allSubscriptionNotices != 1 || pushJobs != 0 || customerNotices != 0 {
		t.Fatal("complimentary entitlement inbox scope", ownerNoticeCount, allSubscriptionNotices, pushJobs, customerNotices, err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='admin' AND actor_id=$1 AND action='business.pro.grant' AND resource_id=$2`, p.ID, businessID).Scan(&n); err != nil || n != 1 {
		t.Fatal("complimentary entitlement audit/replay", n, err)
	}
	history, err := restricted.GrantHistory(ctx, p, businessID, "", "history-test")
	if err != nil || len(history.Items) != 1 || history.Total != 1 || history.Next != "" {
		t.Fatal("restricted-role grant history", history, err)
	}
	other := p
	other.Role = "marketing_agent"
	if _, err := restricted.GrantPro(ctx, other, identity.NewID("cmd"), businessID, "test", grant); !errors.Is(err, ErrDenied) {
		t.Fatal("role isolation", err)
	}
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM businesses`).Scan(&n); e != nil || n != 0 {
		t.Fatal("pooled context leaked", n, e)
	}
	if _, e = restricted.Overview(ctx, p, "test"); e != nil {
		t.Fatal("restricted overview", e)
	}
	if _, e = restricted.ManagementStats(ctx, p, "test"); e != nil {
		t.Fatal("restricted statistics", e)
	}
	for _, resource := range []string{"businesses", "customers", "bookings", "cases", "staff", "audit", "notifications", "transactions", "outgoing", "activity"} {
		if _, e = restricted.UnsafeAllTenantsList(ctx, p, resource, Query{Limit: 20}, "test"); e != nil {
			t.Fatalf("restricted %s: %v", resource, e)
		}
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_staff SET active=false WHERE id=$1`, p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = restricted.Overview(ctx, p, "test"); !errors.Is(e, ErrSession) {
		t.Fatal(fmt.Sprint("revoked staff ", e))
	}
}

func testTOTP(secret string, now time.Time) string {
	key, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(now.Unix()/30))
	h := hmac.New(sha1.New, key)
	h.Write(b[:])
	hash := h.Sum(nil)
	o := hash[len(hash)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(hash[o:o+4])&0x7fffffff)%1000000)
}

func TestCorrectionReachesProviderAndPublicProfile(t *testing.T) {
	s, sms := fixture(t)
	p, _, _ := staffLogin(t, s, sms, "super_admin")
	ctx := context.Background()
	in := BusinessInput{Phone: fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000), Reason: "Create published shop fixture", Save: shop.Save{Published: true, Document: shop.Document{Name: "Published shop", OwnerName: "Owner", Address: "Street", Neighborhood: "District", Services: []shop.Service{{Name: "Service", Price: "100000", Duration: 30}}, Week: []shop.Day{{Day: 1, Intervals: []shop.Interval{{Start: "09:00", End: "18:00"}}}}}}}
	created, err := s.ManageBusiness(ctx, p, identity.NewID("cmd"), "fixture-create", in)
	if err != nil {
		t.Fatal(err)
	}
	var business shop.Workspace
	if err = json.Unmarshal(created.Body, &business); err != nil {
		t.Fatal(err)
	}
	name := "Corrected public name"
	input := ProfileCorrection{Field: "name", Value: &name, Version: business.Version, Reason: "Correct public name by request"}
	key := identity.NewID("cmd")
	if _, err = s.CorrectProfile(ctx, p, business.ID, key, "fixture-correct", input); err != nil {
		t.Fatal(err)
	}
	store := shop.Store{DB: s.DB, Identity: s.Identity}
	pub, err := store.PublicUsername(ctx, business.Username)
	if err != nil || pub.Document.Name != name || len(pub.Document.Services) != 1 {
		t.Fatal("public profile readback", err)
	}
	var owner int64
	if err = s.DB.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1`, business.ID).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	provider, err := store.Get(ctx, owner)
	if err != nil || provider.Document.Name != name || provider.Version != business.Version+1 || !provider.Published {
		t.Fatal("provider profile readback", err)
	}
	if _, err = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, p.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CorrectProfile(ctx, p, business.ID, key, "expired-replay", input); !errors.Is(err, ErrFresh) {
		t.Fatal("expired MFA replay", err)
	}
}
