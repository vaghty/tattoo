package identity

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Wait for an ordinary synthetic expiry using PostgreSQL time, while the
// caller's actual SQL is known to be waiting on a fixture-held lock.
func waitDBClock(t *testing.T, ctx context.Context, tx pgx.Tx, query, id string) {
	t.Helper()
	for {
		var expired bool
		if err := tx.QueryRow(ctx, query, id).Scan(&expired); err != nil {
			t.Fatal(err)
		}
		if expired {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("database clock boundary not observed")
		case <-time.After(5 * time.Millisecond):
		}
	}
}
func awaitExpiryError(t *testing.T, ctx context.Context, ch <-chan error, want error) {
	t.Helper()
	select {
	case err := <-ch:
		if !errors.Is(err, want) {
			t.Fatalf("expiry admission err=%v want=%v", err, want)
		}
	case <-ctx.Done():
		t.Fatal("expiry race did not finish")
	}
}
func TestManagedSessionTargetAndActorExpiryAfterLock(t *testing.T) {
	for _, test := range []string{"target-revoke", "target-rename", "actor-rename", "actor-revoke"} {
		t.Run(test, func(t *testing.T) {
			s, phone := setup(t)
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			a := signIn(t, s, "provider", phone)
			b := nextFamily(t, s, "provider", phone)
			expiry := b.ID
			if test == "actor-rename" || test == "actor-revoke" {
				expiry = a.ID
			}
			if _, err := s.db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, expiry); err != nil {
				t.Fatal(err)
			}
			hold, err := s.db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer hold.Rollback(context.Background())
			if _, err = hold.Exec(ctx, `SELECT id FROM auth_sessions WHERE id=$1 FOR UPDATE`, b.ID); err != nil {
				t.Fatal(err)
			}
			result := make(chan error, 1)
			rename := test == "target-rename" || test == "actor-rename"
			if rename {
				go func() { _, e := s.RenameSession(ctx, a, b.ID, "new name", 1); result <- e }()
				waitRealLock(t, ctx, hold, "SELECT device_name,metadata_version,revoked_at IS NULL")
			} else {
				go func() { result <- s.RevokeSession(ctx, a, b.ID, "expiry-probe") }()
				waitRealLock(t, ctx, hold, "SELECT revoked_at,expires_at<=clock_timestamp()")
			}
			waitDBClock(t, ctx, hold, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, expiry)
			if err = hold.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if test == "target-revoke" {
				select {
				case e := <-result:
					if e != nil {
						t.Fatal("expired owned revoke must be no-op", e)
					}
				case <-ctx.Done():
					t.Fatal("target revoke timed out")
				}
			} else if test == "target-rename" {
				awaitExpiryError(t, ctx, result, ErrSessionMissing)
			} else {
				awaitExpiryError(t, ctx, result, ErrSession)
			}
			var clean bool
			if err = s.db.QueryRow(ctx, `SELECT revoked_at IS NULL AND device_name='' AND metadata_version=1 FROM auth_sessions WHERE id=$1`, b.ID).Scan(&clean); err != nil || !clean {
				t.Fatal("late target mutation committed", err)
			}
			var audit int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='provider' AND actor_id=$1 AND action='security.session_revoked'`, fmt.Sprint(a.Principal)).Scan(&audit); err != nil || audit != 0 {
				t.Fatal("late revoke audit committed", audit, err)
			}
		})
	}
}

func TestManagedSessionBulkExpiryAndRecentOTPAfterRosterLock(t *testing.T) {
	for _, otpExpired := range []bool{false, true} {
		t.Run(fmt.Sprint(otpExpired), func(t *testing.T) {
			s, phone := setup(t)
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			a := signIn(t, s, "customer", phone)
			b := nextFamily(t, s, "customer", phone)
			query := `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`
			id := b.ID
			if otpExpired {
				if _, err := s.db.Exec(ctx, `UPDATE auth_sessions SET created_at=clock_timestamp()-interval '9 minutes 58 seconds' WHERE id=$1`, a.ID); err != nil {
					t.Fatal(err)
				}
				query = `SELECT created_at<=clock_timestamp()-interval '10 minutes' FROM auth_sessions WHERE id=$1`
				id = a.ID
			} else if _, err := s.db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, b.ID); err != nil {
				t.Fatal(err)
			}
			hold, err := s.db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer hold.Rollback(context.Background())
			if _, err = hold.Exec(ctx, `SELECT id FROM auth_sessions WHERE id=$1 FOR UPDATE`, b.ID); err != nil {
				t.Fatal(err)
			}
			type result struct {
				n   int
				err error
			}
			out := make(chan result, 1)
			go func() { n, e := s.RevokeOthers(ctx, a, "late-clock-roster", "expiry"); out <- result{n, e} }()
			waitRealLock(t, ctx, hold, "COALESCE(array_agg(id ORDER BY id)")
			waitDBClock(t, ctx, hold, query, id)
			if err = hold.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			var got result
			select {
			case got = <-out:
			case <-ctx.Done():
				t.Fatal("bulk timeout")
			}
			if otpExpired {
				if !errors.Is(got.err, ErrReauthenticate) {
					t.Fatal("stale OTP crossed lock", got.err)
				}
			} else if got.err != nil || got.n != 0 {
				t.Fatal("expired target included in bulk", got.n, got.err)
			}
			var clean bool
			if err = s.db.QueryRow(ctx, `SELECT revoked_at IS NULL FROM auth_sessions WHERE id=$1`, b.ID).Scan(&clean); err != nil || !clean {
				t.Fatal("bulk late mutation", err)
			}
			var audit, receipt int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='customer' AND actor_id=$1 AND action='security.revoke_others'`, fmt.Sprint(a.Principal)).Scan(&audit); err != nil || audit != 0 {
				t.Fatal("late bulk audit", audit, err)
			}
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE realm='customer' AND actor_id=$1 AND operation='auth.sessions.revoke_others'`, fmt.Sprint(a.Principal)).Scan(&receipt); err != nil {
				t.Fatal(err)
			}
			want := 1
			if otpExpired {
				want = 0
			}
			if receipt != want {
				t.Fatal("bulk receipt boundary", receipt, want)
			}
		})
	}
}

func TestManagedSessionRefreshExpiryAfterLock(t *testing.T) {
	s, phone := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	a := signIn(t, s, "provider", phone)
	if _, err := s.db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, a.ID); err != nil {
		t.Fatal(err)
	}
	hold, err := s.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(context.Background())
	if _, err = hold.Exec(ctx, `SELECT id FROM auth_sessions WHERE id=$1 FOR UPDATE`, a.ID); err != nil {
		t.Fatal(err)
	}
	out := make(chan error, 1)
	go func() { _, e := s.Refresh(ctx, a.Realm, a.Refresh, a.CSRF); out <- e }()
	waitRealLock(t, ctx, hold, "FOR UPDATE OF s,t")
	waitDBClock(t, ctx, hold, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, a.ID)
	if err = hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	awaitExpiryError(t, ctx, out, ErrSession)
	var count int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM auth_refresh_tokens WHERE session_id=$1`, a.ID).Scan(&count); err != nil || count != 1 {
		t.Fatal("expired refresh minted credential", count, err)
	}
}
func TestManagedSessionOTPExpiryAfterChallengeLock(t *testing.T) {
	s, phone := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	c, err := s.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, `UPDATE otp_challenges SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, c.ID); err != nil {
		t.Fatal(err)
	}
	hold, err := s.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(context.Background())
	if _, err = hold.Exec(ctx, `SELECT id FROM otp_challenges WHERE id=$1 FOR UPDATE`, c.ID); err != nil {
		t.Fatal(err)
	}
	out := make(chan error, 1)
	go func() { _, e := s.Verify(ctx, "customer", c.ID, "123456"); out <- e }()
	waitRealLock(t, ctx, hold, "WHERE id=$1 AND realm=$2 FOR UPDATE")
	waitDBClock(t, ctx, hold, `SELECT expires_at<=clock_timestamp() FROM otp_challenges WHERE id=$1`, c.ID)
	if err = hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	awaitExpiryError(t, ctx, out, ErrCode)
	var count int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM customers WHERE phone_key=$1`, s.keyed("phone", phone)).Scan(&count); err != nil || count != 0 {
		t.Fatal("expired OTP created principal", count, err)
	}
}
