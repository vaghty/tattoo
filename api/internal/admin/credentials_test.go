package admin

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

const fixturePassword = "Isolated-fixture-password-9382"

func initialCredentials() BootstrapCredentials {
	return BootstrapCredentials{Username: "founder", Password: fixturePassword, Name: "مالک آزمون", TOTPSecret: testSecret, Operator: "test-host", Reason: "Approved isolated staff enrollment"}
}

func credentialsFixture(t *testing.T) *Service {
	t.Helper()
	base, _ := fixture(t)
	ctx := context.Background()
	schema := "admin_test_" + identity.NewID("s")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, e := base.DB.Exec(ctx, "CREATE SCHEMA "+quoted); e != nil {
		t.Fatal(e)
	}
	cfg := base.DB.Config()
	// Never fall back to shared test tables or their migration/bootstrap marker.
	cfg.ConnConfig.RuntimeParams["search_path"] = quoted
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		db.Close()
		if _, e := base.DB.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	var actual string
	if e = db.QueryRow(ctx, `SELECT current_schema()`).Scan(&actual); e != nil || actual != schema {
		t.Fatalf("isolated schema selection: %v", e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	sender := &captureSMS{codes: map[string]string{}}
	id, e := identity.New(db, bytes.Repeat([]byte{91}, 32), sender)
	if e != nil {
		t.Fatal(e)
	}
	s, e := New(db, bytes.Repeat([]byte{92}, 32), id, sender, base.Settings)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestStaffPasswordHashingAndBounds(t *testing.T) {
	a, e := passwordHash(fixturePassword)
	if e != nil {
		t.Fatal(e)
	}
	b, e := passwordHash(fixturePassword)
	if e != nil {
		t.Fatal(e)
	}
	if a == b || strings.Contains(a, fixturePassword) || !passwordMatches(fixturePassword, a) || passwordMatches(fixturePassword+"x", a) {
		t.Fatal("salt/password boundary")
	}
	for _, bad := range []string{"short", strings.Repeat("x", 257)} {
		if _, e := passwordHash(bad); !errors.Is(e, ErrInvalid) {
			t.Fatal("password bounds")
		}
	}
	for _, bad := range []string{"", strings.Replace(a, "m=19456", "m=999999999", 1), passwordParameters + base64.RawStdEncoding.EncodeToString(make([]byte, 16)) + "$bad"} {
		if passwordMatches(fixturePassword, bad) {
			t.Fatal("malformed hash accepted")
		}
	}
}

func TestStaffBootstrapPasswordMFAAndNeverResetOrRevive(t *testing.T) {
	s := credentialsFixture(t)
	ctx := context.Background()
	in := initialCredentials()
	if e := s.Bootstrap(ctx, in); e != nil {
		t.Fatal(e)
	}
	var id, hash string
	var cipher []byte
	if e := s.DB.QueryRow(ctx, `SELECT u.id,c.password_hash,u.totp_cipher FROM admin_staff u JOIN admin_credentials c ON c.staff_id=u.id`).Scan(&id, &hash, &cipher); e != nil {
		t.Fatal(e)
	}
	if hash == in.Password || bytes.Contains(cipher, []byte(in.TOTPSecret)) {
		t.Fatal("plaintext credential stored")
	}
	device := s.Device(Token(), "isolated browser")
	c, e := s.PasswordChallenge(ctx, "FOUNDER", in.Password, "127.0.0.1", device)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, c.ID, device); !errors.Is(e, ErrSession) {
		t.Fatal("password challenge became a session", e)
	}
	if e = s.VerifyOTP(ctx, c.ID, "123456", "127.0.0.1", device); !errors.Is(e, ErrCode) {
		t.Fatal("password challenge verified as SMS", e)
	}
	if _, e = s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), "127.0.0.2", device, "Investigate initial workspace"); !errors.Is(e, ErrCode) {
		t.Fatal("IP binding", e)
	}
	token, e := s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), "127.0.0.1", device, "Investigate initial workspace")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Authenticate(ctx, token, device)
	if e != nil || p.ID != id || p.Role != "super_admin" {
		t.Fatal("session", e)
	}
	if _, e = s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), "127.0.0.1", device, "Investigate initial workspace"); !errors.Is(e, ErrCode) {
		t.Fatal("MFA challenge replay", e)
	}
	changed := in
	changed.Password = "Replacement-must-not-apply-4873"
	changed.TOTPSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	if e = s.Bootstrap(ctx, changed); e != nil {
		t.Fatal(e)
	}
	var still string
	if e = s.DB.QueryRow(ctx, `SELECT password_hash FROM admin_credentials WHERE staff_id=$1`, id).Scan(&still); e != nil || still != hash {
		t.Fatal("bootstrap reset a credential", e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_staff SET active=false WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if e = s.Bootstrap(ctx, in); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, token, device); !errors.Is(e, ErrSession) {
		t.Fatal("disabled session revived", e)
	}
	if _, e = s.PasswordChallenge(ctx, in.Username, in.Password, "127.0.0.1", device); !errors.Is(e, ErrCredentials) {
		t.Fatal("disabled account logged in", e)
	}
	var n int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='admin' AND action='staff.bootstrap'`).Scan(&n); e != nil || n != 1 {
		t.Fatal("bootstrap evidence", e, n)
	}
}

func TestStaffPasswordAttemptsCommitAndThrottleUnknownUsers(t *testing.T) {
	s := credentialsFixture(t)
	ctx := context.Background()
	device := s.Device(Token(), "isolated browser")
	for i := 0; i < 5; i++ {
		if _, e := s.PasswordChallenge(ctx, "unknown", fixturePassword, "127.0.0.1", device); !errors.Is(e, ErrCredentials) {
			t.Fatal(i, e)
		}
	}
	if _, e := s.PasswordChallenge(ctx, "unknown", fixturePassword, "127.0.0.1", device); !errors.Is(e, ErrRate) {
		t.Fatal("rate attempts rolled back", e)
	}
	if e := s.Bootstrap(ctx, initialCredentials()); e != nil {
		t.Fatal(e)
	}
	c, e := s.PasswordChallenge(ctx, "founder", fixturePassword, "127.0.0.1", device)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_staff SET active=false`); e != nil {
		t.Fatal(e)
	}
	if _, e = s.VerifyMFA(ctx, c.ID, codeAt(time.Now()), "127.0.0.1", device, "Investigate initial workspace"); !errors.Is(e, ErrCode) {
		t.Fatal("deactivation between factors", e)
	}
}
