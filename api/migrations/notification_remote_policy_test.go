package migrations

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Execute actual 001..081 migration bytes, seed synthetic legacy inbox and
// queued rows, then upgrade to the new migration and exercise both real inbox
// triggers. No historical data rewriting or external transport invocation.
func TestNotificationRemoteAdmissionUpgradesFutureRows(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.Database != "barbers_test" || cfg.ConnConfig.Host != "127.0.0.1" {
		t.Fatal("isolated loopback barbers_test database required")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	// Install shared extension in public as for the other migration fixtures.
	if err = Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("notification_remote_upgrade_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := root.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	old := cfg.Copy()
	old.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(statement string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	read := func(sql string, args ...any) string {
		t.Helper()
		var out string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	exec("CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())")
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() >= "082_" {
			break
		}
		body, err := files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)", entry.Name(), fmt.Sprintf("%x", sha256.Sum256(body)))
			return err
		})
		if err != nil {
			t.Fatal(entry.Name(), err)
		}
	}
	exec(`
INSERT INTO providers(public_id,phone_key,phone_cipher)
VALUES('fixture-owner',decode('91','hex'),decode('11','hex'));
INSERT INTO customers(public_id,phone_key,phone_cipher)
VALUES('fixture-customer',decode('92','hex'),decode('12','hex'));
INSERT INTO businesses(id,owner_id,document,business_type)
SELECT 'fixture-business',id,'{}','salon' FROM providers WHERE public_id='fixture-owner';
INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
SELECT id,'appointment.payment','historical','fixture','/booking/?realm=provider&id=apt_fixture','historic-payment'
FROM providers WHERE public_id='fixture-owner';
INSERT INTO customer_notifications(customer_id,kind,title,body,href,event_key)
SELECT id,'appointment.settlement_requested','historical','fixture','/booking/?realm=customer&id=apt_fixture','historic-request'
FROM customers WHERE public_id='fixture-customer';
`)
	historical := `SELECT jsonb_build_array(
(SELECT jsonb_agg(to_jsonb(n) ORDER BY id) FROM provider_notifications n),
(SELECT jsonb_agg(to_jsonb(n) ORDER BY id) FROM customer_notifications n),
(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM jobs j),
(SELECT jsonb_agg(to_jsonb(r) ORDER BY provider_id) FROM provider_notification_revisions r),
(SELECT jsonb_agg(to_jsonb(r) ORDER BY customer_id) FROM customer_notification_revisions r))::text`
	oldChecksums := `SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'082_'`
	before, checksums := read(historical), read(oldChecksums)
	if got := read(`SELECT count(*)::text FROM jobs WHERE kind='notification.push'`); got != "2" {
		t.Fatalf("pre-upgrade fixture must contain two historical push jobs, got %s", got)
	}
	for j := 0; j < 2; j++ {
		if err = Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if err = Check(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if got := read(historical); got != before || read(oldChecksums) != checksums {
			t.Fatal("legacy inbox, revision, queued jobs or migration history changed")
		}
	}

	// The independently reviewed 083 successor pins new parent work to schema
	// version 2. Compare the entire JSON object in either migration version,
	// never use subset matching or transfer a v1 receipt to v2.
	versionedParent := read("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name='083_notification_delivery_generation.sql')::text") == "true"

	// Test every currently suppressed kind, both realms; all inbox rows remain.
	denied := []string{"appointment.payment", "appointment.settlement_requested",
		"booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "system.test", "security.new_session"}
	allowed := []string{"appointment.confirmed", "appointment.cancelled", "appointment.rescheduled",
		"appointment.in_progress", "appointment.completed", "booking_request.requested", "booking_request.offered",
		"custom_booking_request.offered", "booking_request.declined", "booking_request.cancelled", "booking_request.expired", "custom_booking_request.expired",
		"review.comment", "review.reply", "security.session_revoked", "security.revoke_others", "fixture.extension"} // preserve nonfinancial extension compatibility; later catalog admits explicitly
	for _, realm := range []string{"provider", "customer"} {
		table, owner, principal := "provider_notifications", "provider_id", "fixture-owner"
		if realm == "customer" {
			table, owner, principal = "customer_notifications", "customer_id", "fixture-customer"
		}
		insert := "INSERT INTO " + table + "(" + owner + ",kind,title,body,href,event_key) SELECT id,$1,'safe','fixture','/',$2 FROM " + realm + "s WHERE public_id=$3 ON CONFLICT(event_key) DO NOTHING"
		check := func(kind string, allow bool) {
			t.Helper()
			key := "new:" + kind
			exec(insert, kind, key, principal)
			exec(insert, kind, key, principal) // producer's safe replay cannot duplicate a notice or job
			if got := read("SELECT count(*)::text FROM "+table+" WHERE event_key=$1 AND kind=$2", key, kind); got != "1" {
				t.Fatalf("%s %s: durable inbox not preserved, count=%s", realm, kind, got)
			}
			// Check the exact affected notification and queue key/realm/actor
			// with a bounded delay, not merely an aggregate queue count.
			payload := "jsonb_build_object('realm',$2::text,'notification_id',n.id,'actor_id',n." + owner
			if versionedParent {
				payload += ",'schema_version',2"
			}
			sql := "SELECT count(*)::text FROM " + table + " n JOIN jobs j ON j.dedupe_key='notification:push:'||$2||':'||n.id WHERE n.event_key=$1 AND j.kind='notification.push' AND j.payload=" + payload + ") AND j.available_at BETWEEN n.created_at+interval '19 seconds' AND n.created_at+interval '30 seconds'"
			want := "0"
			if allow {
				want = "1"
			}
			if got := read(sql, key, realm); got != want {
				t.Fatalf("%s %s: new push jobs=%s want=%s", realm, kind, got, want)
			}
			if !allow {
				if got := read("SELECT count(*)::text FROM "+table+" n JOIN jobs j ON j.dedupe_key='notification:push:'||$2||':'||n.id WHERE n.event_key=$1", key, realm); got != "0" {
					t.Fatalf("%s %s: denied kind still enqueued", realm, kind)
				}
			}
		}
		for _, kind := range denied {
			check(kind, false)
		}
		for _, kind := range allowed {
			// 088 adds an inbox-only provider expiry notice; preserve customer
			// expiry and all other original admission cases.
			allow := !(realm == "provider" && (kind == "booking_request.expired" || kind == "custom_booking_request.expired"))
			check(kind, allow)
		}
	}

	// Exercise 056 producer + 062 BEFORE insert relabelling on actual custom
	// request. Operational request/offer enqueue once; legacy failure remains
	// own customer's in-app history, schedules ordinary expiry but no FCM.
	exec(`INSERT INTO booking_requests(id,business_id,customer_id,requested_quote,expires_at,kind)
SELECT 'breq_fixture','fixture-business',id,'{}',clock_timestamp()+interval '1 hour','custom'
FROM customers WHERE public_id='fixture-customer';
UPDATE booking_requests SET state='offered',version=version+1,revision=revision+1 WHERE id='breq_fixture';
UPDATE booking_requests SET state='payment_failed_retryable',version=version+1 WHERE id='breq_fixture';`)
	if got := read(`SELECT count(*)::text FROM booking_request_history WHERE request_id='breq_fixture'`); got != "3" {
		t.Fatal("domain history was changed", got)
	}
	if got := read(`SELECT count(*)::text FROM customer_notifications WHERE event_key='breq_fixture:3' AND kind='custom_booking_request.payment_failed_retryable'`); got != "1" {
		t.Fatal("legacy custom request history disappeared", got)
	}
	if got := read(`SELECT count(*)::text FROM jobs WHERE dedupe_key='booking:request:breq_fixture:3' AND kind='booking.request_expire'`); got != "1" {
		t.Fatal("ordinary legacy recovery/expiry job suppressed", got)
	}
	if got := read(`SELECT count(*)::text FROM customer_notifications n JOIN jobs j ON j.dedupe_key='notification:push:customer:'||n.id WHERE n.event_key='breq_fixture:3'`); got != "0" {
		t.Fatal("custom payment failure queued after active before-insert label", got)
	}
	if got := read(`SELECT count(*)::text FROM provider_notifications n JOIN jobs j ON j.dedupe_key='notification:push:provider:'||n.id WHERE n.event_key='breq_fixture:1' AND n.kind='custom_booking_request.requested'`); got != "1" {
		t.Fatal("ordinary custom request push lost", got)
	}
	// A rolled-back real inbox INSERT never leaves a durable outbox row.
	queuedBefore := read("SELECT count(*)::text FROM jobs")
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
SELECT id,'review.comment','fixture','fixture','/','rolled-back' FROM providers WHERE public_id='fixture-owner'`); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := read("SELECT count(*)::text FROM jobs"); got != queuedBefore || read("SELECT count(*)::text FROM provider_notifications WHERE event_key='rolled-back'") != "0" {
		t.Fatal("rollback leaked notice or push job")
	}
	if got := read("SELECT notification_remote_kind_allowed(NULL)::text"); got != "false" {
		t.Fatal("null must fail closed", got)
	}
	if got := read(`SELECT count(*)::text FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname=current_schema() AND p.proname IN ('notification_remote_kind_allowed','notification_push_enqueue') AND NOT p.prosecdef`); got != "2" {
		t.Fatal("policy unexpectedly elevated privileges", got)
	}
}
