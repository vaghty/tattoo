package identity

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/migrations"
)

type fixtureSMS struct{ fail bool }

func (s fixtureSMS) Send(context.Context, string, string) error {
	if s.fail {
		return errors.New("vendor-secret-must-not-leak")
	}
	return nil
}
func setup(t *testing.T) (*Service, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real Postgres needs TEST_DATABASE_URL")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	s, err := New(db, bytes.Repeat([]byte{31}, 32), fixtureSMS{})
	if err != nil {
		t.Fatal(err)
	}
	s.UseTestCode("123456")
	return s, fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
}
func signIn(t *testing.T, s *Service, realm, phone string) Session {
	t.Helper()
	ctx := context.Background()
	c, err := s.Request(ctx, realm, phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.Verify(ctx, realm, c.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	return session
}
func TestPhoneNormalization(t *testing.T) {
	for _, p := range []string{"۰۹۱۲۳۴۵۶۷۸۹", "٠٩١٢٣٤٥٦٧٨٩", "00989123456789", "+989123456789", "0912 345-6789"} {
		got, err := Phone(p)
		if err != nil || got != "+989123456789" {
			t.Fatal(p, got, err)
		}
	}
	for _, p := range []string{"", "+11234567890", "+98912<script>", "091234567890", "091234\n56789"} {
		if _, err := Phone(p); err == nil {
			t.Fatal("accepted", p)
		}
	}
}
func TestProtectedOTPExpiryAttemptsAndReplay(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	c, err := s.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	var encrypted, hash []byte
	if err = s.db.QueryRow(ctx, "SELECT phone_cipher,code_hash FROM otp_challenges WHERE id=$1", c.ID).Scan(&encrypted, &hash); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, []byte(phone)) || bytes.Equal(hash, []byte("123456")) {
		t.Fatal("plaintext secret persisted")
	}
	if _, err = s.Verify(ctx, "provider", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("wrong realm OTP accepted", err)
	}
	for range 5 {
		if _, err = s.Verify(ctx, "customer", c.ID, "000000"); !errors.Is(err, ErrCode) {
			t.Fatal(err)
		}
	}
	if _, err = s.Verify(ctx, "customer", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("attempt limit bypassed")
	}
	_, err = s.db.Exec(ctx, "UPDATE otp_challenges SET attempts=0,expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Verify(ctx, "customer", c.ID, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("expired OTP accepted")
	}
}
func TestConcurrentVerifyOneSessionAndPersistentPrincipal(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	c, err := s.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := s.Verify(ctx, "customer", c.ID, "123456"); results <- err }()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, ErrCode) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatal("OTP produced multiple sessions")
	}
	var count int
	if err = s.db.QueryRow(ctx, "SELECT count(*) FROM customers WHERE phone_key=$1", s.keyed("phone", phone)).Scan(&count); err != nil || count != 1 {
		t.Fatal("principal creation", count, err)
	}
}
func TestSessionIsolationRotationAndLogout(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	session := signIn(t, s, "customer", phone)
	if _, err := s.Authenticate(ctx, "provider", session.Access); !errors.Is(err, ErrSession) {
		t.Fatal("realm leak", err)
	}
	reloaded, err := New(s.db, s.key, fixtureSMS{})
	if err != nil {
		t.Fatal(err)
	}
	current, err := reloaded.Authenticate(ctx, "customer", session.Access)
	if err != nil {
		t.Fatal("restart lost session", err)
	}
	p, err := s.Profile(ctx, current)
	if err != nil || p.Phone != phone || !strings.HasPrefix(p.ID, "cus_") {
		t.Fatal("profile", err)
	}
	if err = s.Update(ctx, current, "نام مشتری", p.Version); err != nil {
		t.Fatal(err)
	}
	if err = s.Update(ctx, current, "stale", p.Version); !errors.Is(err, ErrStale) {
		t.Fatal("lost update allowed")
	}
	if _, err = s.Refresh(ctx, "customer", session.Refresh, "bad"); !errors.Is(err, ErrCSRF) {
		t.Fatal("CSRF bypass")
	}
	fresh, err := s.Refresh(ctx, "customer", session.Refresh, session.CSRF)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(ctx, "customer", session.Access); !errors.Is(err, ErrSession) {
		t.Fatal("old access survived rotation")
	}
	if _, err = s.Refresh(ctx, "customer", session.Refresh, session.CSRF); !errors.Is(err, ErrRotation) {
		t.Fatal("concurrent refresh not rejected")
	}
	if err = s.Logout(ctx, "customer", fresh.Refresh, fresh.CSRF); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(ctx, "customer", fresh.Access); !errors.Is(err, ErrSession) {
		t.Fatal("logout did not revoke")
	}
	if _, err = s.Refresh(ctx, "customer", fresh.Refresh, fresh.CSRF); !errors.Is(err, ErrSession) {
		t.Fatal("revoked session refreshed")
	}
}
func TestRefreshReuseRevokesFamily(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	old := signIn(t, s, "provider", phone)
	fresh, err := s.Refresh(ctx, "provider", old.Refresh, old.CSRF)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, "UPDATE auth_refresh_tokens SET used_at=clock_timestamp()-interval '11 seconds' WHERE token_hash=$1", digest(old.Refresh)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Refresh(ctx, "provider", old.Refresh, old.CSRF); !errors.Is(err, ErrSession) {
		t.Fatal("reused refresh accepted")
	}
	if _, err = s.Authenticate(ctx, "provider", fresh.Access); !errors.Is(err, ErrSession) {
		t.Fatal("reuse did not revoke family")
	}
}
func TestRateLimitAndSMSFailure(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	s.sms = fixtureSMS{fail: true}
	if _, err := s.Request(ctx, "customer", phone, phone); !errors.Is(err, ErrSMS) {
		t.Fatal("vendor error leaked", err)
	}
	if _, err := s.Request(ctx, "provider", phone, phone); !errors.Is(err, ErrRate) {
		t.Fatal("cross-realm send bypass", err)
	}
	var id string
	if err := s.db.QueryRow(ctx, "SELECT id FROM otp_challenges WHERE phone_key=$1 ORDER BY created_at DESC LIMIT 1", s.keyed("phone", phone)).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Verify(ctx, "customer", id, "123456"); !errors.Is(err, ErrCode) {
		t.Fatal("SMS failure logged user in")
	}
}
func TestPerIPLimitAndConcurrentSends(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	ip := "test-ip-" + phone
	for i := range 20 {
		p := fmt.Sprintf("+989%09d", (time.Now().UnixNano()+int64(i))%1000000000)
		if _, err := s.Request(ctx, "customer", p, ip); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, err := s.Request(ctx, "customer", phone, ip); !errors.Is(err, ErrRate) {
		t.Fatal("IP cap bypass", err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { _, err := s.Request(ctx, "customer", phone, phone); results <- err }()
	}
	success := 0
	for range 2 {
		err := <-results
		if err == nil {
			success++
		} else if !errors.Is(err, ErrRate) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatal("concurrent cooldown bypass")
	}
}

func TestPhoneHourlyLimitAndExpiredAccess(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	for i := range 5 {
		if _, err := s.Request(ctx, "customer", phone, fmt.Sprintf("ip-%s-%d", phone, i)); err != nil {
			t.Fatal(i, err)
		}
		if _, err := s.db.Exec(ctx, "UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE phone_key=$1", s.keyed("phone", phone)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Request(ctx, "provider", phone, "different-ip"); !errors.Is(err, ErrRate) {
		t.Fatal("phone hourly limit bypassed", err)
	}
	s2, phone2 := setup(t)
	session := signIn(t, s2, "customer", phone2)
	if _, err := s2.db.Exec(ctx, "UPDATE auth_sessions SET access_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s2.Authenticate(ctx, "customer", session.Access); !errors.Is(err, ErrSession) {
		t.Fatal("expired access accepted")
	}
	if _, err := s2.Refresh(ctx, "customer", session.Refresh, session.CSRF); err != nil {
		t.Fatal("valid refresh failed", err)
	}
}
