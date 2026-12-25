package shop

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
)

func TestCoreOrdinaryLoginBaseline(t *testing.T) {
	u, e := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if e != nil || u.Hostname() != "127.0.0.1" || u.Path != "/barbers_test" {
		t.Fatal("isolated loopback barbers_test required")
	}
	ctx := t.Context()
	isolateEnrollment(t)
	s, _ := fixture(t)
	assertEnrollmentSchema(t, s)
	s.SchedulingOnly = true
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	ch, e := s.Identity.Request(ctx, "provider", phone, phone)
	if e != nil {
		t.Fatal(e)
	}
	ses, e := s.Identity.Verify(ctx, "provider", ch.ID, "123456")
	if e != nil {
		t.Fatal(e)
	}
	d := document()
	d.Services = nil
	r, e := s.Save(ctx, ses.Principal, "ordinary-fixture-draft", 1, Save{Document: d})
	w := decode[Workspace](t, r, e)
	if _, e = s.DB.Exec(ctx, "UPDATE businesses SET business_type='tattoo' WHERE id=$1", w.ID); e != nil {
		t.Fatal(e)
	}
	settleManualFixtureTerm(t, s, ses.Principal)
	c := client(t, s, ses.Principal)
	date := time.Now().In(Tehran).AddDate(0, 0, 2).Format("2006-01-02")
	in := Book{Kind: tattooManualKind, Date: date, Start: "09:00", Duration: 45, ClientID: c.ID}
	r, e = s.Book(ctx, ses.Principal, "bootstrap-positive", in)
	if e != nil {
		t.Fatal("fixture positive Book", e)
	}
	var a Appointment
	if e = json.Unmarshal(r.Body, &a); e != nil || a.ID == "" {
		t.Fatal("fixture appointment", e)
	}
	in.Start = "10:00"
	var p identity.NotificationPreferencesPatch
	if e = json.Unmarshal([]byte("{\"push\":{\"reviews\":false}}"), &p); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Identity.PatchNotificationPreferences(ctx, ses, p, 1); e != nil {
		t.Fatal(e)
	}
	var schema string
	if e = s.DB.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); e != nil {
		t.Fatal(e)
	}
	qr := pgx.Identifier{fmt.Sprintf("core_fixture_%x", time.Now().UnixNano())}.Sanitize()
	role := strings.Trim(qr, "\"")
	qs := pgx.Identifier{schema}.Sanitize()
	var secret [16]byte
	if _, e = rand.Read(secret[:]); e != nil {
		t.Fatal(e)
	}
	pw := hex.EncodeToString(secret[:])
	exec := func(q string) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE ROLE " + qr + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION CONNECTION LIMIT 4 PASSWORD '" + pw + "'")
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, e := s.DB.Exec(c, "DROP OWNED BY "+qr); e != nil {
			t.Error(e)
		}
		if _, e := s.DB.Exec(c, "DROP ROLE "+qr); e != nil {
			t.Error(e)
		}
	})
	exec("GRANT USAGE ON SCHEMA " + qs + " TO " + qr)
	grant := func(priv string, names ...string) {
		for _, n := range names {
			exec("GRANT " + priv + " ON " + pgx.Identifier{schema, n}.Sanitize() + " TO " + qr)
		}
	}
	grant("SELECT(id,realm,customer_id,provider_id,expires_at,access_hash,revoked_at,access_expires_at)", "auth_sessions")
	grant("SELECT(id,public_id,name,phone_cipher,version)", "providers")
	grant("SELECT", "businesses", "appointments", "shop_clients", "command_results", "subscription_grants", "subscription_orders", "subscription_captures", "notification_preferences")
	grant("UPDATE(version)", "businesses")
	grant("INSERT,UPDATE", "appointments", "command_results", "notification_preferences")
	grant("UPDATE(revoked_at)", "auth_sessions")
	cfg := s.DB.Config()
	cfg.ConnConfig.User = role
	cfg.ConnConfig.Password = pw
	cfg.AfterConnect = nil
	cfg.MinConns = 0
	cfg.MaxConns = 1
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(pool.Close)
	var cu, su string
	var super, bypass, owner, ins, force, enabled bool
	if e = pool.QueryRow(ctx, "SELECT current_user::text,session_user::text,rolsuper,rolbypassrls FROM pg_roles WHERE rolname=current_user").Scan(&cu, &su, &super, &bypass); e != nil || cu != role || su != role || super || bypass {
		t.Fatal("ordinary LOGIN identity/flags", super, bypass, e)
	}
	for _, table := range []string{"businesses", "providers", "customers", "appointments", "shop_events", "sms_notices", "sms_notification_events", "money_payments", "money_outgoing"} {
		if e = pool.QueryRow(ctx, "SELECT c.relowner=current_user::regrole,c.relrowsecurity,c.relforcerowsecurity,has_table_privilege(current_user,c.oid,'INSERT') FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname=$2", schema, table).Scan(&owner, &enabled, &force, &ins); e != nil || owner || !enabled || !force || (table == "appointments" && !ins) {
			t.Fatal(table, owner, enabled, force, ins, e)
		}
		t.Logf("RLS %s nonowner=%t enabled=%t force=%t ACL_insert=%t", table, !owner, enabled, force, ins)
	}
	var memberships int
	if e = pool.QueryRow(ctx, "SELECT count(*) FROM pg_auth_members WHERE member=current_user::regrole").Scan(&memberships); e != nil || memberships != 0 {
		t.Fatal("role memberships", memberships, e)
	}
	runtimeIdentity, e := identity.New(pool, bytes.Repeat([]byte{41}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	runtime := s
	runtime.DB = pool
	runtime.Identity = runtimeIdentity
	auth, e := runtimeIdentity.Authenticate(ctx, "provider", ses.Access)
	if e != nil || auth.Principal != ses.Principal || auth.ID != ses.ID {
		t.Fatal("actual role auth", e)
	}
	t.Log("actual ordinary login authenticated existing synthetic provider")
	if _, e = runtimeIdentity.Profile(ctx, auth); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("expected unscoped own profile no rows", e)
	}
	if got, e := runtime.Get(ctx, auth.Principal); e != nil || got.ID != "" {
		t.Fatal("expected unscoped own workspace hidden", e)
	}
	t.Log("baseline own profile/workspace hidden despite real auth")
	if got, e := (subscription.Store{DB: pool}).ObserveCapabilities(ctx, auth.Principal); e != nil || string(got.ProviderState) != "allowed" {
		t.Fatal("existing bounded paid entitlement observation", e)
	}
	if got, e := runtimeIdentity.NotificationPreferences(ctx, auth); e != nil || got.Version != 2 || got.Push.Reviews || got.DispatchEnforced {
		t.Fatal("existing bounded own preferences positive", e)
	}
	var n int
	if e = pool.QueryRow(ctx, "SELECT count(*) FROM notification_preferences").Scan(&n); e != nil || n != 0 {
		t.Fatal("context leak into reused connection", n, e)
	}
	snap := func() [8]int {
		t.Helper()
		var x [8]int
		e := s.DB.QueryRow(ctx, "SELECT (SELECT count(*) FROM appointments),(SELECT count(*) FROM command_results),(SELECT count(*) FROM shop_events),(SELECT count(*) FROM sms_notification_events),(SELECT count(*) FROM provider_notifications),(SELECT count(*) FROM customer_notifications),(SELECT count(*) FROM jobs),(SELECT count(*) FROM money_payments)").Scan(&x[0], &x[1], &x[2], &x[3], &x[4], &x[5], &x[6], &x[7])
		if e != nil {
			t.Fatal(e)
		}
		return x
	}
	before := snap()
	_, e = runtime.Book(ctx, auth.Principal, "ordinary-negative", in)
	var pe *pgconn.PgError
	if !errors.As(e, &pe) || pe.Code != "42501" || !strings.Contains(pe.Message, "row-level security policy for table \"appointments\"") {
		t.Fatal("expected appointments RLS denial, not ACL/invalid fixture", e)
	}
	if after := snap(); after != before {
		t.Fatal("denied command mutated durable rows", before, after)
	}
	var realm, principal, pr, po string
	if e = pool.QueryRow(ctx, "SELECT COALESCE(current_setting('vaghty.realm',true),''),COALESCE(current_setting('vaghty.provider_id',true),''),COALESCE(current_setting('vaghty.notification_preference_realm',true),''),COALESCE(current_setting('vaghty.notification_preference_owner',true),'')").Scan(&realm, &principal, &pr, &po); e != nil || realm != "" || principal != "" || pr != "" || po != "" {
		t.Fatal("transaction-local cleanup", e)
	}
	t.Log("BASELINE actual ordinary LOGIN typed Book denied appointments 42501 despite INSERT ACL; bootstrap same path valid; no durable side effects; no pool-context leak. This PASS proves blocker, not conformance.")
}
