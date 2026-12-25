package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"strings"
	"sync"
	"testing"
	"time"
	"vaghty.com/barbers/internal/postgres"
)

// Each new family goes through the actual OTP request/verify implementation.
// Age only the synthetic challenge timestamps to avoid waiting a real minute.
func nextFamily(t *testing.T, s *Service, realm, phone string) Session {
	t.Helper()
	if _, err := s.db.Exec(context.Background(), `UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE phone_key=$1`, s.keyed("phone", phone)); err != nil {
		t.Fatal(err)
	}
	return signIn(t, s, realm, phone)
}
func expectAlive(t *testing.T, s *Service, session Session) {
	t.Helper()
	if _, err := s.Authenticate(context.Background(), session.Realm, session.Access); err != nil {
		t.Fatal("unrelated session revoked", err)
	}
}
func expectDead(t *testing.T, s *Service, session Session) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.Authenticate(ctx, session.Realm, session.Access); !errors.Is(err, ErrSession) {
		t.Fatal("access survived", err)
	}
	if _, err := s.Refresh(ctx, session.Realm, session.Refresh, session.CSRF); !errors.Is(err, ErrSession) {
		t.Fatal("refresh survived", err)
	}
}
func TestManagedSessionRealmLifecycle(t *testing.T) {
	for _, realm := range []string{"customer", "provider"} {
		t.Run(realm, func(t *testing.T) {
			s, phone := setup(t)
			ctx := context.Background()
			a := signIn(t, s, realm, phone)
			b := nextFamily(t, s, realm, phone)
			c := nextFamily(t, s, realm, phone)
			opposite := "provider"
			if realm == "provider" {
				opposite = "customer"
			}
			d := nextFamily(t, s, opposite, phone)
			_, otherPhone := setup(t)
			foreign := signIn(t, s, realm, otherPhone)
			page, err := s.ListSessions(ctx, a, "")
			if err != nil || len(page.Items) != 3 || page.NextCursor != "" {
				t.Fatalf("own active list: %d %v", len(page.Items), err)
			}
			found := 0
			for _, item := range page.Items {
				if item.Current {
					found++
					if item.ID != a.ID {
						t.Fatal("wrong current")
					}
				}
				if item.LastAuthenticatedAt == nil || item.Version != 1 {
					t.Fatal("missing verified login metadata")
				}
			}
			if found != 1 {
				t.Fatal("current session not unique")
			}
			encoded, err := json.Marshal(page)
			if err != nil {
				t.Fatal(err)
			}
			for _, secret := range []string{a.Access, a.Refresh, a.CSRF, phone, foreign.ID, d.ID} {
				if strings.Contains(string(encoded), secret) {
					t.Fatal("unauthorized identity or secret included in list")
				}
			}
			for _, id := range []string{foreign.ID, d.ID, newID("ses")} {
				if err = s.RevokeSession(ctx, a, id, "test"); !errors.Is(err, ErrSessionMissing) {
					t.Fatal("foreign or absent target distinguished", err)
				}
			}
			if _, err = s.RenameSession(ctx, a, foreign.ID, "foreign", 1); !errors.Is(err, ErrSessionMissing) {
				t.Fatal("foreign rename", err)
			}
			if _, err = s.RenameSession(ctx, a, b.ID, "<script>", 1); !errors.Is(err, ErrSessionName) {
				t.Fatal("script-like name", err)
			}
			if _, err = s.RenameSession(ctx, a, b.ID, "evil\u202e", 1); !errors.Is(err, ErrSessionName) {
				t.Fatal("bidi override", err)
			}
			item, err := s.RenameSession(ctx, a, b.ID, "گوشیِ دوم\u200c", 1)
			if err != nil || item.Version != 2 || item.Name != "گوشیِ دوم\u200c" || item.Current {
				t.Fatal("owned rename", err)
			}
			if _, err = s.RenameSession(ctx, a, b.ID, "stale", 1); !errors.Is(err, ErrSessionVersion) {
				t.Fatal("stale rename accepted", err)
			}
			if _, err = s.RenameSession(ctx, a, b.ID, item.Name, 2); err != nil {
				t.Fatal("idempotent rename", err)
			}
			if err = s.RevokeSession(ctx, a, a.ID, "test"); !errors.Is(err, ErrCurrentSession) {
				t.Fatal("remote revoke of current", err)
			}
			if _, err = s.db.Exec(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,$2,$3,'mock','fixture',true),($4,$2,$5,'mock','fixture',true)`, newID("inst"), realm, b.ID, newID("inst"), c.ID); err != nil {
				t.Fatal(err)
			}
			if err = s.RevokeSession(ctx, a, b.ID, "test"); err != nil {
				t.Fatal(err)
			}
			if err = s.RevokeSession(ctx, a, b.ID, "repeat"); err != nil {
				t.Fatal("idempotent remote revoke", err)
			}
			expectDead(t, s, b)
			expectAlive(t, s, a)
			expectAlive(t, s, c)
			expectAlive(t, s, d)
			expectAlive(t, s, foreign)
			var count int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM notification_devices WHERE session_id=$1`, b.ID).Scan(&count); err != nil || count != 0 {
				t.Fatal("revoked binding retained", count, err)
			}
			// Stale OTP requirement must not be bypassed by a recent refresh.
			if _, err = s.db.Exec(ctx, `UPDATE auth_sessions SET created_at=clock_timestamp()-interval '11 minutes' WHERE id=$1`, a.ID); err != nil {
				t.Fatal(err)
			}
			a, err = s.Refresh(ctx, realm, a.Refresh, a.CSRF)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.RevokeOthers(ctx, a, "stale-command", "stale"); !errors.Is(err, ErrReauthenticate) {
				t.Fatal("refresh counted as OTP reauthentication", err)
			}
			expectAlive(t, s, c)
			// Genuine fresh OTP login creates fifth same-phone family (hourly cap 5).
			e := nextFamily(t, s, realm, phone)
			count, err = s.RevokeOthers(ctx, e, "fresh-command", "fresh")
			if err != nil || count != 2 {
				t.Fatal("revoke-others scope", count, err)
			}
			expectDead(t, s, a)
			expectDead(t, s, c)
			expectAlive(t, s, e)
			expectAlive(t, s, d)
			expectAlive(t, s, foreign)
			count, err = s.RevokeOthers(ctx, e, "fresh-command", "repeat")
			if err != nil || count != 2 {
				t.Fatal("repeated revoke others did not return original receipt", count, err)
			}
			count, err = s.RevokeOthers(ctx, e, "fresh-new-command", "new")
			if err != nil || count != 0 {
				t.Fatal("new explicit command no target", count, err)
			}
			table, col := "provider_notifications", "provider_id"
			if realm == "customer" {
				table, col = "customer_notifications", "customer_id"
			}
			var notices, audit int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE `+col+`=$1 AND kind IN ('security.session_revoked','security.revoke_others')`, e.Principal).Scan(&notices); err != nil || notices != 2 {
				t.Fatal("durable security notices", notices, err)
			}
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm=$1 AND actor_id=$2 AND action IN ('security.session_revoked','security.revoke_others')`, realm, fmt.Sprint(e.Principal)).Scan(&audit); err != nil || audit != 2 {
				t.Fatal("audit dedupe", audit, err)
			}
		})
	}
}

func TestManagedSessionPaginationAndCurrentLogout(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	a := signIn(t, s, "customer", phone)
	// Test pagination SQL at a boundary; synthetic DB seed for additional family
	// rows (actual OTP flows are separately verified above, no claimed delivery).
	for range 31 {
		if _, err := s.db.Exec(ctx, `INSERT INTO auth_sessions(id,realm,customer_id,access_hash) VALUES($1,'customer',$2,$3)`, newID("ses"), a.Principal, digest(token())); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.ListSessions(ctx, a, "")
	if err != nil || len(p.Items) != 30 || p.NextCursor == "" {
		t.Fatal("page 1", len(p.Items), err)
	}
	q, err := s.ListSessions(ctx, a, p.NextCursor)
	if err != nil || len(q.Items) != 2 || q.NextCursor != "" {
		t.Fatal("page 2", len(q.Items), err)
	}
	ids := map[string]bool{}
	for _, x := range append(p.Items, q.Items...) {
		if ids[x.ID] {
			t.Fatal("duplicate page item")
		}
		ids[x.ID] = true
	}
	if _, err = s.ListSessions(ctx, a, "bad"); !errors.Is(err, ErrSessionInput) {
		t.Fatal("bad cursor", err)
	}
	if _, err = s.db.Exec(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,'customer',$2,'mock','fixture',true)`, newID("inst"), a.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Logout(ctx, a.Realm, a.Refresh, a.CSRF); err != nil {
		t.Fatal(err)
	}
	expectDead(t, s, a)
	var count int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM notification_devices WHERE session_id=$1`, a.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("logout binding cleanup", count, err)
	}
	if _, err = s.ListSessions(ctx, a, ""); !errors.Is(err, ErrSession) {
		t.Fatal("stale caller list", err)
	}
}

// Start actual refresh and remote revoke concurrently. Both legal commit orders
// converge on revoked access/refresh with no unrelated family invalidation.
func TestManagedSessionRefreshRevokeRace(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	a := signIn(t, s, "provider", phone)
	for _, iteration := range []int{1, 2, 3} {
		b := nextFamily(t, s, "provider", phone)
		var fresh Session
		var refreshErr, revokeErr error
		start := make(chan struct{})
		var group sync.WaitGroup
		group.Add(2)
		go func() { defer group.Done(); <-start; fresh, refreshErr = s.Refresh(ctx, b.Realm, b.Refresh, b.CSRF) }()
		go func() { defer group.Done(); <-start; revokeErr = s.RevokeSession(ctx, a, b.ID, fmt.Sprint(iteration)) }()
		close(start)
		group.Wait()
		if revokeErr != nil {
			t.Fatal("revoke race", revokeErr)
		}
		if refreshErr != nil && !errors.Is(refreshErr, ErrSession) {
			t.Fatal("refresh race", refreshErr)
		}
		if refreshErr == nil {
			expectDead(t, s, fresh)
		}
		expectDead(t, s, b)
		expectAlive(t, s, a)
	}
}

func TestManagedSessionMetadataValidation(t *testing.T) {
	for _, name := range []string{"گوشی دوم", "همراه\u200cمن", "Browser 2"} {
		if !validDeviceName(name) {
			t.Fatal("valid name denied")
		}
	}
	for _, name := range []string{"", "<img>", "bad\nname", "bidi\u202e", strings.Repeat("ک", 65), string([]byte{0xff})} {
		if validDeviceName(name) {
			t.Fatal("invalid name accepted")
		}
	}
	if !validSessionID(newID("ses")) || validSessionID("ses_"+strings.Repeat("I", 26)) || validSessionID("ses_"+strings.Repeat("Z", 26)) {
		t.Fatal("id validator")
	}
}

// waitRealLock checks actual PostgreSQL lock wait observation, not an assumed
// sleep. The fixture blocker uses a table lock after the first real command has
// taken its family row lock. That makes both commit orders reproducible.
func waitRealLock(t *testing.T, ctx context.Context, tx pgx.Tx, fragment string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := tx.Exec(ctx, `SELECT pg_stat_clear_snapshot()`); err != nil {
			t.Fatal(err)
		}
		var waiting bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND strpos(query,$1)>0)`, fragment).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("actual lock not observed")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestManagedSessionOrderedRefreshRevoke(t *testing.T) {
	for _, refreshFirst := range []bool{true, false} {
		t.Run(fmt.Sprint(refreshFirst), func(t *testing.T) {
			s, phone := setup(t)
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			a := signIn(t, s, "provider", phone)
			b := nextFamily(t, s, "provider", phone)
			tx, err := s.db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.Background())
			// SHARE permits SELECT FOR UPDATE but blocks the later write statement.
			table := "notification_devices"
			if refreshFirst {
				table = "auth_refresh_tokens"
			}
			if _, err = tx.Exec(ctx, `LOCK TABLE `+table+` IN SHARE MODE`); err != nil {
				t.Fatal(err)
			}
			type result struct {
				session Session
				err     error
			}
			refresh := make(chan result, 1)
			revoke := make(chan error, 1)
			refreshJob := func() { f, e := s.Refresh(ctx, b.Realm, b.Refresh, b.CSRF); refresh <- result{f, e} }
			revokeJob := func() { revoke <- s.RevokeSession(ctx, a, b.ID, "ordered") }
			if refreshFirst {
				go refreshJob()
				waitRealLock(t, ctx, tx, "UPDATE auth_refresh_tokens SET used_at")
				go revokeJob()
				waitRealLock(t, ctx, tx, "SELECT revoked_at,expires_at<=clock_timestamp()")
			} else {
				go revokeJob()
				waitRealLock(t, ctx, tx, "DELETE FROM notification_devices WHERE realm")
				go refreshJob()
				waitRealLock(t, ctx, tx, "FOR UPDATE OF s,t")
			}
			if err = tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			var rr result
			select {
			case rr = <-refresh:
			case <-ctx.Done():
				t.Fatal("refresh timed out")
			}
			select {
			case err = <-revoke:
			case <-ctx.Done():
				t.Fatal("revocation timed out")
			}
			if err != nil {
				t.Fatal(err)
			}
			if refreshFirst {
				if rr.err != nil {
					t.Fatal("refresh-first order", rr.err)
				}
				expectDead(t, s, rr.session)
			} else if !errors.Is(rr.err, ErrSession) {
				t.Fatal("revoke-first order", rr.err)
			}
			expectDead(t, s, b)
			expectAlive(t, s, a)
		})
	}
}

func TestRevokeOthersAmbiguousReplayDoesNotRevokeLaterLogin(t *testing.T) {
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			s, phone := setup(t)
			ctx := context.Background()
			a := signIn(t, s, realm, phone)
			b := nextFamily(t, s, realm, phone)
			key := "same-logical-command"
			count, err := s.RevokeOthers(ctx, a, key, "first-request")
			if err != nil || count != 1 {
				t.Fatalf("first revoke count=%d err=%v", count, err)
			}
			expectDead(t, s, b)
			later := nextFamily(t, s, realm, phone)
			count, err = s.RevokeOthers(ctx, a, key, "retry-different-request-id")
			if err != nil || count != 1 {
				t.Fatalf("repeat revoke count=%d err=%v", count, err)
			}
			expectAlive(t, s, later)
			// Same account + different current family may not reinterpret the command.
			if _, err = s.RevokeOthers(ctx, later, key, "wrong-family"); !errors.Is(err, postgres.ErrKeyReused) {
				t.Fatal("command key reinterpreted in new family", err)
			}
			expectAlive(t, s, a)
			expectAlive(t, s, later)
			// Opposite realm and foreign account have independent command namespaces.
			opposite := "customer"
			if realm == "customer" {
				opposite = "provider"
			}
			cross := nextFamily(t, s, opposite, phone)
			count, err = s.RevokeOthers(ctx, cross, key, "opposite-realm")
			if err != nil || count != 0 {
				t.Fatal("realm receipt leaked", err, count)
			}
			_, otherPhone := setup(t)
			foreign := signIn(t, s, realm, otherPhone)
			count, err = s.RevokeOthers(ctx, foreign, key, "foreign")
			if err != nil || count != 0 {
				t.Fatal("foreign receipt leaked", err, count)
			}
			// Recent OTP is required on a new command, but completed receipt is read
			// only and cannot mutate after the current OTP freshness window.
			if _, err = s.db.Exec(ctx, `UPDATE auth_sessions SET created_at=clock_timestamp()-interval '11 minutes' WHERE id=$1`, a.ID); err != nil {
				t.Fatal(err)
			}
			count, err = s.RevokeOthers(ctx, a, key, "cached-stale-otp")
			if err != nil || count != 1 {
				t.Fatal("safe completed receipt unavailable", count, err)
			}
			if _, err = s.RevokeOthers(ctx, a, "new-explicit-command", "stale-otp"); !errors.Is(err, ErrReauthenticate) {
				t.Fatal("new stale-OTP command accepted", err)
			}
			expectAlive(t, s, later)
			// Receipt/audit persisted once; do not rely on in-memory retry dedupe.
			var receipts, audit int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE realm=$1 AND actor_id=$2 AND operation='auth.sessions.revoke_others' AND state='complete'`, realm, fmt.Sprint(a.Principal)).Scan(&receipts); err != nil || receipts != 1 {
				t.Fatal("unexpected durable receipt count", receipts, err)
			}
			if err = s.db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm=$1 AND actor_id=$2 AND action='security.revoke_others'`, realm, fmt.Sprint(a.Principal)).Scan(&audit); err != nil || audit != 1 {
				t.Fatal("duplicate revoke side effect", audit, err)
			}
			if err = s.Logout(ctx, a.Realm, a.Refresh, a.CSRF); err != nil {
				t.Fatal(err)
			}
			if _, err = s.RevokeOthers(ctx, a, key, "revoked-caller"); !errors.Is(err, ErrSession) {
				t.Fatal("revoked caller received cached private result", err)
			}
			expectAlive(t, s, later)
			expectAlive(t, s, cross)
			expectAlive(t, s, foreign)
		})
	}
}

func TestRevokeOthersConcurrentSameCommandUsesSingleReceipt(t *testing.T) {
	s, phone := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	a := signIn(t, s, "provider", phone)
	b := nextFamily(t, s, "provider", phone)
	c := nextFamily(t, s, "provider", phone)
	// Barrier holds an actual downstream table write; first command takes the
	// account and current-family locks then waits at its revocation statement.
	tx, err := s.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, `LOCK TABLE notification_devices IN SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	type result struct {
		n   int
		err error
	}
	first, second := make(chan result, 1), make(chan result, 1)
	key := "concurrent-replay-key"
	go func() { n, e := s.RevokeOthers(ctx, a, key, "first"); first <- result{n, e} }()
	waitRealLock(t, ctx, tx, "WITH revoked AS")
	go func() { n, e := s.RevokeOthers(ctx, a, key, "second"); second <- result{n, e} }()
	waitRealLock(t, ctx, tx, "pg_advisory_xact_lock")
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []chan result{first, second} {
		select {
		case got := <-ch:
			if got.err != nil || got.n != 2 {
				t.Fatal("concurrent retry receipt", got.n, got.err)
			}
		case <-ctx.Done():
			t.Fatal("command timed out")
		}
	}
	expectDead(t, s, b)
	expectDead(t, s, c)
	expectAlive(t, s, a)
	var audits, receipts int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE realm='provider' AND actor_id=$1 AND action='security.revoke_others'`, fmt.Sprint(a.Principal)).Scan(&audits); err != nil || audits != 1 {
		t.Fatal("duplicate concurrent audit", audits, err)
	}
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE realm='provider' AND actor_id=$1 AND operation='auth.sessions.revoke_others'`, fmt.Sprint(a.Principal)).Scan(&receipts); err != nil || receipts != 1 {
		t.Fatal("duplicate concurrent ledger", receipts, err)
	}
	later := nextFamily(t, s, "provider", phone)
	n, err := s.RevokeOthers(ctx, a, key, "after-new-login")
	if err != nil || n != 2 {
		t.Fatal("cached original count after later sign-in", n, err)
	}
	expectAlive(t, s, later)
}
