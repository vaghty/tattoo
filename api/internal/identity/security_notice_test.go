package identity

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vaghty.com/barbers/internal/testfixture"
)

type loginNoticeSender struct {
	calls atomic.Int64
	fail  atomic.Bool
}

func (s *loginNoticeSender) Send(context.Context, string, string) error {
	s.calls.Add(1)
	if s.fail.Load() {
		return errors.New("synthetic transport failure")
	}
	return nil
}
func securityNoticeFixture(t *testing.T, ctx context.Context) (*Service, *loginNoticeSender, string) {
	t.Helper()
	db := testfixture.IsolatedPushQueue(t, ctx)
	sender := &loginNoticeSender{}
	svc, err := New(db, bytes.Repeat([]byte{77}, 32), sender)
	if err != nil {
		t.Fatal(err)
	}
	svc.UseTestCode("123456")
	return svc, sender, fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
}
func countSecurityNotices(t *testing.T, ctx context.Context, s *Service) (customer, provider int) {
	t.Helper()
	err := s.db.QueryRow(ctx, `SELECT (SELECT count(*) FROM customer_notifications WHERE kind='security.new_session'),(SELECT count(*) FROM provider_notifications WHERE kind='security.new_session')`).Scan(&customer, &provider)
	if err != nil {
		t.Fatal(err)
	}
	return
}
func checkSecurityNoticeCount(t *testing.T, ctx context.Context, s *Service, c, p int) {
	t.Helper()
	gotC, gotP := countSecurityNotices(t, ctx, s)
	if gotC != c || gotP != p {
		t.Fatalf("new-session inbox count customer=%d provider=%d; want %d/%d", gotC, gotP, c, p)
	}
	var jobs, smsEvents int
	if err := s.db.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs WHERE kind IN ('notification.push','notification.push.device')),(SELECT count(*) FROM sms_notification_events)`).Scan(&jobs, &smsEvents); err != nil || jobs != 0 || smsEvents != 0 {
		t.Fatal("new-session external work generated", jobs, smsEvents, err)
	}
}
func checkGenericNotice(t *testing.T, ctx context.Context, s *Service, a Session, phone string) {
	t.Helper()
	table, owner, href := "customer_notifications", "customer_id", "/account/"
	if a.Realm == "provider" {
		table, owner, href = "provider_notifications", "provider_id", "/provider/account/"
	}
	var id int64
	var title, body, path, eventKey string
	var unread bool
	err := s.db.QueryRow(ctx, `SELECT id,title,body,href,event_key,read_at IS NULL FROM `+table+` WHERE `+owner+`=$1 AND kind='security.new_session' AND event_key=$2`, a.Principal, "security:new-session:"+a.ID).Scan(&id, &title, &body, &path, &eventKey, &unread)
	if err != nil || id < 1 || title != "نشست تازه‌ای در حساب شما ایجاد شد" || body != "نشست‌های حساب خود را بررسی کنید." || path != href || eventKey != "security:new-session:"+a.ID || !unread {
		t.Fatal("generic owned notice missing or invalid", err)
	}
	// Session-family ID is internal dedupe only; no identifying metadata or
	// credentials in notice copy, body, or destination.
	visible := title + " " + body + " " + path
	for _, private := range []string{phone, "123456", a.ID, a.Access, a.Refresh, a.CSRF} {
		if private != "" && strings.Contains(visible, private) {
			t.Fatal("sensitive notice payload")
		}
	}
	var count int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE `+owner+`=$1 AND kind='security.new_session' AND event_key=$2`, a.Principal, eventKey).Scan(&count); err != nil || count != 1 {
		t.Fatal("duplicate account notice", count, err)
	}
}
func TestNewSessionNoticeFollowsCommittedOTP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, sender, phone := securityNoticeFixture(t, ctx)
	checkSecurityNoticeCount(t, ctx, s, 0, 0)
	c, err := s.Request(ctx, "customer", phone, "synthetic-ip")
	if err != nil {
		t.Fatal(err)
	}
	checkSecurityNoticeCount(t, ctx, s, 0, 0)
	if _, err = s.Verify(ctx, "provider", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("wrong realm OTP", err)
	}
	if _, err = s.Verify(ctx, "customer", c.ID, "654321"); !errors.Is(err, ErrCode) {
		t.Fatal("invalid OTP", err)
	}
	checkSecurityNoticeCount(t, ctx, s, 0, 0)
	a, err := s.Verify(ctx, "customer", c.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	checkSecurityNoticeCount(t, ctx, s, 1, 0)
	checkGenericNotice(t, ctx, s, a, phone)
	if _, err = s.Verify(ctx, "customer", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("consumed OTP replay", err)
	}
	fresh, err := s.Refresh(ctx, "customer", a.Refresh, a.CSRF)
	if err != nil || fresh.ID != a.ID {
		t.Fatal("refresh changed session family", err)
	}
	checkSecurityNoticeCount(t, ctx, s, 1, 0)
	// Genuine OTP through independent opposite realm even with the same phone.
	b := nextFamily(t, s, "provider", phone)
	checkSecurityNoticeCount(t, ctx, s, 1, 1)
	checkGenericNotice(t, ctx, s, b, phone)
	expectAlive(t, s, fresh)
	expectAlive(t, s, b)
	// A second family in the customer account gets precisely another notice.
	d := nextFamily(t, s, "customer", phone)
	checkSecurityNoticeCount(t, ctx, s, 2, 1)
	checkGenericNotice(t, ctx, s, d, phone)
	if d.ID == a.ID || d.Principal != a.Principal {
		t.Fatal("not a distinct same-account family")
	}
	if got := sender.calls.Load(); got != 3 {
		t.Fatal("notice or refresh caused an extra OTP/vendor send", got)
	}
}

func TestNewSessionNoticeRollbackLeavesNoAccessOrNotice(t *testing.T) {
	for _, realm := range []string{"customer", "provider"} {
		t.Run(realm, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			s, sender, phone := securityNoticeFixture(t, ctx)
			table := "customer_notifications"
			principalTable := "customers"
			if realm == "provider" {
				table = "provider_notifications"
				principalTable = "providers"
			}
			c, err := s.Request(ctx, realm, phone, "synthetic-ip")
			if err != nil {
				t.Fatal(err)
			}
			// A deferred trigger rejects the transaction at COMMIT after the new
			// session, refresh token and inbox insert. This private fixture intentionally
			// exercises the actual transaction rollback, not a pre-verification mock.
			if _, err = s.db.Exec(ctx, `CREATE FUNCTION reject_new_session_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture commit rollback'; END $$;
    CREATE CONSTRAINT TRIGGER reject_new_session_fixture AFTER INSERT ON `+table+` DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.kind='security.new_session') EXECUTE FUNCTION reject_new_session_fixture()`); err != nil {
				t.Fatal(err)
			}
			failed, err := s.Verify(ctx, realm, c.ID, "123456")
			if err == nil {
				t.Fatal("deferred rollback did not reject OTP commit")
			}
			if failed.Access != "" || failed.Refresh != "" || failed.ID != "" {
				t.Fatal("failed commit returned credentials")
			}
			var consumed bool
			var principals, sessions, refreshes int
			if err = s.db.QueryRow(ctx, `SELECT consumed,(SELECT count(*) FROM `+principalTable+`),(SELECT count(*) FROM auth_sessions),(SELECT count(*) FROM auth_refresh_tokens) FROM otp_challenges WHERE id=$1`, c.ID).Scan(&consumed, &principals, &sessions, &refreshes); err != nil || consumed || principals != 0 || sessions != 0 || refreshes != 0 {
				t.Fatal("failed OTP transaction not atomic", consumed, principals, sessions, refreshes, err)
			}
			checkSecurityNoticeCount(t, ctx, s, 0, 0)
			if _, err = s.db.Exec(ctx, `DROP TRIGGER reject_new_session_fixture ON `+table+`; DROP FUNCTION reject_new_session_fixture()`); err != nil {
				t.Fatal(err)
			}
			a, err := s.Verify(ctx, realm, c.ID, "123456")
			if err != nil {
				t.Fatal("same genuine unconsumed OTP retry", err)
			}
			if realm == "customer" {
				checkSecurityNoticeCount(t, ctx, s, 1, 0)
			} else {
				checkSecurityNoticeCount(t, ctx, s, 0, 1)
			}
			checkGenericNotice(t, ctx, s, a, phone)
			expectAlive(t, s, a)
			if got := sender.calls.Load(); got != 1 {
				t.Fatal("notice or retry initiated extra send", got)
			}
		})
	}
}

func TestNewSessionNoticeUnsentExpiredAndConcurrentVerification(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, sender, phone := securityNoticeFixture(t, ctx)
	sender.fail.Store(true)
	c, err := s.Request(ctx, "customer", phone, "synthetic-ip")
	if !errors.Is(err, ErrSMS) {
		t.Fatal("fake transport failure", err)
	}
	if _, err = s.Verify(ctx, "customer", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("unsent OTP accepted", err)
	}
	checkSecurityNoticeCount(t, ctx, s, 0, 0)
	sender.fail.Store(false)
	if _, err = s.db.Exec(ctx, `UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE id=$1`, c.ID); err != nil {
		t.Fatal(err)
	}
	c, err = s.Request(ctx, "customer", phone, "synthetic-ip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, `UPDATE otp_challenges SET expires_at=clock_timestamp()-interval '1 second',created_at=clock_timestamp()-interval '61 seconds' WHERE id=$1`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Verify(ctx, "customer", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("expired OTP accepted", err)
	}
	checkSecurityNoticeCount(t, ctx, s, 0, 0)
	c, err = s.Request(ctx, "customer", phone, "synthetic-ip")
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		session Session
		err     error
	}
	out := make(chan result, 2)
	start := make(chan struct{})
	var group sync.WaitGroup
	group.Add(2)
	for range 2 {
		go func() {
			defer group.Done()
			<-start
			a, e := s.Verify(ctx, "customer", c.ID, "123456")
			out <- result{a, e}
		}()
	}
	close(start)
	group.Wait()
	close(out)
	successes := 0
	for got := range out {
		if got.err == nil {
			successes++
			checkGenericNotice(t, ctx, s, got.session, phone)
		} else if !errors.Is(got.err, ErrCode) {
			t.Fatal("concurrent OTP unexpected error", got.err)
		}
	}
	if successes != 1 {
		t.Fatal("concurrent OTP did not create exactly one family", successes)
	}
	checkSecurityNoticeCount(t, ctx, s, 1, 0)
	if got := sender.calls.Load(); got != 3 {
		t.Fatal("new security notice caused additional send", got)
	}
}
