package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

func preferencePatch(t *testing.T, raw string) NotificationPreferencesPatch {
	t.Helper()
	var p NotificationPreferencesPatch
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNotificationPreferenceTehranQuietHoursBoundaries(t *testing.T) {
	loc, e := time.LoadLocation(notificationPreferenceTimeZone)
	if e != nil {
		t.Fatal(e)
	}
	for _, test := range []struct {
		name, start, end     string
		enabled              bool
		hour, minute, second int
		want                 bool
	}{
		{"before", "22:00", "08:00", true, 21, 59, 59, false},
		{"start-inclusive", "22:00", "08:00", true, 22, 0, 0, true},
		{"midnight", "22:00", "08:00", true, 0, 0, 0, true},
		{"before-end", "22:00", "08:00", true, 7, 59, 59, true},
		{"end-exclusive", "22:00", "08:00", true, 8, 0, 0, false},
		{"day-start", "09:15", "11:30", true, 9, 15, 0, true},
		{"day-end", "09:15", "11:30", true, 11, 30, 0, false},
		{"disabled", "22:00", "08:00", false, 23, 0, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := NotificationQuietHours{Enabled: test.enabled, Start: test.start, End: test.end, Timezone: notificationPreferenceTimeZone}
			// Evaluate on UTC instants to catch incorrect host-local interpretation.
			at := time.Date(2026, time.December, 25, test.hour, test.minute, test.second, 0, loc).UTC()
			got, e := q.Contains(at)
			if e != nil || got != test.want {
				t.Fatalf("quiet-hours=%t want=%t %v", got, test.want, e)
			}
		})
	}
	for _, clock := range []string{"24:00", "00:60", "9:00", "-1:00", " 08:00", "08:00 ", "۰۸:۰۰", "08.00", "08:00:00", ""} {
		if _, e := notificationClockMinute(clock); !errors.Is(e, ErrNotificationPreferences) {
			t.Fatalf("clock %q accepted", clock)
		}
	}
	for _, q := range []NotificationQuietHours{{Start: "08:00", End: "08:00", Timezone: notificationPreferenceTimeZone}, {Start: "08:00", End: "09:00", Timezone: "UTC"}} {
		if _, e := q.Contains(time.Now()); !errors.Is(e, ErrNotificationPreferences) {
			t.Fatal("invalid setting accepted")
		}
	}
}

func TestNotificationPreferenceActiveSessionFencing(t *testing.T) {
	s, phone := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	a := signIn(t, s, "provider", phone)
	b := nextFamily(t, s, "provider", phone)
	foreign := nextFamily(t, s, "customer", phone)
	forged := a
	forged.Realm = foreign.Realm
	forged.Principal = foreign.Principal
	if _, e := s.NotificationPreferences(ctx, forged); !errors.Is(e, ErrSession) {
		t.Fatal("realm/session swap accepted", e)
	}
	forged = a
	forged.Principal = a.Principal + 1
	if _, e := s.PatchNotificationPreferences(ctx, forged, preferencePatch(t, `{"push":{"reviews":false}}`), 1); !errors.Is(e, ErrSession) {
		t.Fatal("owner/session swap accepted", e)
	}
	want, e := s.PatchNotificationPreferences(ctx, a, preferencePatch(t, `{"push":{"reviews":false}}`), 1)
	if e != nil || want.Version != 2 {
		t.Fatal("initial write", e)
	}
	if _, e = s.db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, b.ID); e != nil {
		t.Fatal(e)
	}
	hold, e := s.db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer hold.Rollback(context.Background())
	if _, e = hold.Exec(ctx, `SELECT principal_id FROM notification_preferences WHERE realm=$1 AND principal_id=$2 FOR UPDATE`, a.Realm, a.Principal); e != nil {
		t.Fatal(e)
	}
	ch := make(chan error, 1)
	patch := preferencePatch(t, `{"push":{"digest":true}}`)
	go func() { _, e := s.PatchNotificationPreferences(ctx, b, patch, 2); ch <- e }()
	waitRealLock(t, ctx, hold, "FROM notification_preferences WHERE realm=$1")
	waitDBClock(t, ctx, hold, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, b.ID)
	if e = hold.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	awaitExpiryError(t, ctx, ch, ErrSession)
	if got, e := s.NotificationPreferences(ctx, a); e != nil || got != want {
		t.Fatal("expired-after-wait mutation committed", got, e)
	}
	// No-op with stale version is still a conflict and cannot reset the row.
	if _, e = s.PatchNotificationPreferences(ctx, a, preferencePatch(t, `{"push":{"reviews":false}}`), 1); !errors.Is(e, ErrNotificationPreferenceVersion) {
		t.Fatal("stale no-op accepted", e)
	}
}

func TestNotificationPreferenceRestrictedRoleRLSAndLocalContext(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	a := signIn(t, s, "provider", phone)
	c := nextFamily(t, s, "customer", phone)
	_, otherPhone := setup(t)
	other := signIn(t, s, "provider", otherPhone)
	for _, who := range []Session{a, c, other} {
		if _, e := s.PatchNotificationPreferences(ctx, who, preferencePatch(t, `{"push":{"appointments":false}}`), 1); e != nil {
			t.Fatal(e)
		}
	}
	// Isolated fixture role: grant only the narrow relation/lock capabilities
	// needed for this specific test; not a proposed production grant script.
	role := pgx.Identifier{newID("prefrole")}.Sanitize()
	var schema string
	if e := s.db.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); e != nil {
		t.Fatal(e)
	}
	if _, e := s.db.Exec(ctx, "CREATE ROLE "+role+" NOLOGIN NOSUPERUSER NOBYPASSRLS"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := s.db.Exec(context.Background(), "DROP OWNED BY "+role+"; DROP ROLE "+role); e != nil {
			t.Error(e)
		}
	})
	if _, e := s.db.Exec(ctx, "GRANT USAGE ON SCHEMA "+pgx.Identifier{schema}.Sanitize()+" TO "+role+"; GRANT SELECT,INSERT,UPDATE,DELETE ON notification_preferences TO "+role+"; GRANT SELECT,UPDATE ON auth_sessions TO "+role); e != nil {
		t.Fatal(e)
	}
	cfg := s.db.Config()
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { _, e := c.Exec(ctx, "SET ROLE "+role); return e }
	cfg.MaxConns = 1
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	restricted := *s
	restricted.db = pool
	var super, bypass bool
	if e = pool.QueryRow(ctx, `SELECT rolsuper,rolbypassrls FROM pg_roles WHERE rolname=current_user`).Scan(&super, &bypass); e != nil || super || bypass {
		t.Fatal("fixture role is not restricted", super, bypass, e)
	}
	var n int
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM notification_preferences`).Scan(&n); e != nil || n != 0 {
		t.Fatal("unscoped read", n, e)
	}
	if got, e := restricted.NotificationPreferences(ctx, a); e != nil || got.Version != 2 || got.Push.Appointments {
		t.Fatal("valid owner unavailable", got, e)
	}
	if got, e := restricted.PatchNotificationPreferences(ctx, a, preferencePatch(t, `{"push":{"subscriptions":true}}`), 2); e != nil || got.Version != 3 || !got.Push.Subscriptions {
		t.Fatal("provider preference unavailable under RLS", got, e)
	}
	if e = postgres.InTx(ctx, pool, func(tx pgx.Tx) error {
		if e := LockActiveSession(ctx, tx, a); e != nil {
			return e
		}
		// Use the very same existing restricted fixture role/grants to
		// challenge the delivery read. No new role or policy is introduced.
		got, ready, e := TryNotificationPreferencesForDelivery(ctx, tx, a)
		if e != nil || !ready || got.Version != 3 || got.Push.Appointments || !got.Push.Subscriptions || got.DispatchEnforced {
			return fmt.Errorf("restricted delivery preference read: %+v %t %v", got, ready, e)
		}
		forged := a
		forged.Realm, forged.Principal = c.Realm, c.Principal
		if got, ready, e = TryNotificationPreferencesForDelivery(ctx, tx, forged); !errors.Is(e, ErrSession) || ready || got != (NotificationPreferences{}) {
			return fmt.Errorf("wrong realm/session delivery read admitted: %+v %t %v", got, ready, e)
		}
		var realm string
		var owner int64
		if e := tx.QueryRow(ctx, `SELECT realm,principal_id FROM notification_preferences`).Scan(&realm, &owner); e != nil || realm != "provider" || owner != a.Principal {
			return fmt.Errorf("wrong realm/owner exposed: %s %d", realm, owner)
		}
		tag, e := tx.Exec(ctx, `UPDATE notification_preferences SET version=version+1,push_digest=true WHERE realm='provider' AND principal_id=$1`, other.Principal)
		if e != nil || tag.RowsAffected() != 0 {
			return fmt.Errorf("foreign update admitted: %v %v", tag, e)
		}
		tag, e = tx.Exec(ctx, `DELETE FROM notification_preferences WHERE realm='provider' AND principal_id=$1`, a.Principal)
		if e != nil || tag.RowsAffected() != 0 {
			return fmt.Errorf("version-reset delete admitted: %v %v", tag, e)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM notification_preferences`).Scan(&n); e != nil || n != 0 {
		t.Fatal("context leaked on reused connection", n, e)
	}
	for _, who := range []Session{c, other} {
		if got, e := s.NotificationPreferences(ctx, who); e != nil || got.Version != 2 || got.Push.Subscriptions || got.Push.Digest {
			t.Fatal("foreign preference changed", got, e)
		}
	}
}

func TestNotificationPreferenceMigrationUpgradeAndDatabaseConstraints(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL required")
	}
	ctx := context.Background()
	base, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(base.Close)
	schema := pgx.Identifier{newID("prefupgrade")}.Sanitize()
	if _, e = base.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := base.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	cfg := base.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	prior := testfixture.InstallBefore(t, db, "086_")
	s, e := New(db, bytes.Repeat([]byte{86}, 32), fixtureSMS{})
	if e != nil {
		t.Fatal(e)
	}
	s.UseTestCode("123456")
	a := signIn(t, s, "provider", "+989120000019")
	c := nextFamily(t, s, "customer", "+989120000019")
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	for name, want := range prior {
		var got string
		if e = db.QueryRow(ctx, `SELECT checksum FROM schema_migrations WHERE name=$1`, name).Scan(&got); e != nil || got != want {
			t.Fatal("historical migration checksum changed", name, e)
		}
	}
	for _, who := range []Session{a, c} {
		if got, e := s.NotificationPreferences(ctx, who); e != nil || got != defaultNotificationPreferences() {
			t.Fatal("upgrade backfilled preference", got, e)
		}
		if got, e := s.PatchNotificationPreferences(ctx, who, preferencePatch(t, `{"push":{"reviews":false}}`), 1); e != nil || got.Version != 2 {
			t.Fatal("upgrade write unavailable", e)
		}
	}
	var n int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM notification_preferences`).Scan(&n); e != nil || n != 2 {
		t.Fatal("unexpected persisted rows", n, e)
	}
	for _, sql := range []string{
		`UPDATE notification_preferences SET version=version+2 WHERE realm=$1 AND principal_id=$2`,
		`UPDATE notification_preferences SET version=version+1,quiet_start_minute=-1 WHERE realm=$1 AND principal_id=$2`,
		`UPDATE notification_preferences SET version=version+1,quiet_end_minute=1440 WHERE realm=$1 AND principal_id=$2`,
		`UPDATE notification_preferences SET version=version+1,quiet_start_minute=quiet_end_minute WHERE realm=$1 AND principal_id=$2`,
		`UPDATE notification_preferences SET version=version+1,push_subscriptions=true WHERE realm=$1 AND principal_id=$2`,
		`UPDATE notification_preferences SET version=version+1,realm='provider' WHERE realm=$1 AND principal_id=$2`,
	} {
		_, e = db.Exec(ctx, sql, c.Realm, c.Principal)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "23514" {
			t.Fatal("database constraint not enforced", e)
		}
	}
	if got, e := s.NotificationPreferences(ctx, c); e != nil || got.Version != 2 || got.Push.Reviews || got.Push.Subscriptions || got.QuietHours.Start != "22:00" || got.QuietHours.End != "08:00" {
		t.Fatal("invalid write changed preferences", got, e)
	}
}
