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

// Actual prior migrations and owned synthetic records, followed by the new
// additive migration. Existing rows, revisions, jobs, SMS and ledger data must
// not be rewritten. No outside service or real customer is involved.
func TestProviderRequestExpiryInboxUpgrade(t *testing.T) {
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
		t.Fatal("isolated loopback barbers_test required")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err = Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("request_expiry_upgrade_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, e := root.Exec(c, "DROP SCHEMA "+quoted+" CASCADE"); e != nil {
			t.Error(e)
		}
	}()
	old := cfg.Copy()
	old.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := pool.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	read := func(sql string, args ...any) string {
		t.Helper()
		var out string
		if e := pool.QueryRow(ctx, sql, args...).Scan(&out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	exec("CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())")
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() >= "088_" {
			break
		}
		body, e := files.ReadFile(entry.Name())
		if e != nil {
			t.Fatal(e)
		}
		if e = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, e := tx.Exec(ctx, string(body)); e != nil {
				return e
			}
			_, e := tx.Exec(ctx, "INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)", entry.Name(), fmt.Sprintf("%x", sha256.Sum256(body)))
			return e
		}); e != nil {
			t.Fatal(entry.Name(), e)
		}
	}
	exec(`INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES('expiry-owner-a',decode('91','hex'),decode('11','hex')),('expiry-owner-b',decode('92','hex'),decode('12','hex'));
INSERT INTO customers(public_id,phone_key,phone_cipher) VALUES('expiry-customer',decode('93','hex'),decode('13','hex'));
INSERT INTO businesses(id,owner_id,document,business_type) SELECT 'expiry-salon',id,'{}','salon' FROM providers WHERE public_id='expiry-owner-a';
INSERT INTO businesses(id,owner_id,document,business_type) SELECT 'expiry-tattoo',id,'{}','tattoo' FROM providers WHERE public_id='expiry-owner-b';`)
	insert := func(id, business, kind string) {
		t.Helper()
		exec(`INSERT INTO booking_requests(id,business_id,customer_id,requested_quote,expires_at,kind) SELECT $1,$2,id,'{}',clock_timestamp()-interval '10 minutes',$3 FROM customers WHERE public_id='expiry-customer'`, id, business, kind)
	}
	expire := func(id string, version int64) {
		t.Helper()
		exec(`UPDATE booking_requests SET state='expired',version=version+1 WHERE id=$1 AND version=$2 AND state IN ('requested','offered','payment_failed_retryable') AND expires_at<=clock_timestamp()`, id, version)
	}
	insert("breq_expiry_old", "expiry-salon", "fixed")
	expire("breq_expiry_old", 1)
	insert("breq_expiry_old_open", "expiry-tattoo", "custom")
	// Prior old expiry already gave the customer a notice but no provider one.
	if read(`SELECT count(*)::text FROM provider_notifications WHERE event_key='breq_expiry_old:2'`) != "0" || read(`SELECT count(*)::text FROM customer_notifications WHERE event_key='breq_expiry_old:2'`) != "1" {
		t.Fatal("wrong prior fixture")
	}
	// Preserve even an old manually queued provider expiry record verbatim;
	// admission of old remote work is an independent handler check.
	exec(`INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key) SELECT id,'booking_request.expired','historical','fixture','/','historic-provider-expiry' FROM providers WHERE public_id='expiry-owner-a'`)
	historical := `SELECT jsonb_build_array(
(SELECT jsonb_agg(to_jsonb(n) ORDER BY id) FROM provider_notifications n),
(SELECT jsonb_agg(to_jsonb(n) ORDER BY id) FROM customer_notifications n),
(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM booking_requests r),
(SELECT jsonb_agg(to_jsonb(h) ORDER BY request_id,version) FROM booking_request_history h),
(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM jobs j),
(SELECT jsonb_agg(to_jsonb(r) ORDER BY provider_id) FROM provider_notification_revisions r),
(SELECT jsonb_agg(to_jsonb(r) ORDER BY customer_id) FROM customer_notification_revisions r),
(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM sms_notification_events e),
(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM money_payments p))::text`
	before, checksums := read(historical), read(`SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'088_'`)
	for range 2 {
		if err = Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if err = Check(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if read(historical) != before || read(`SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'088_'`) != checksums {
			t.Fatal("upgrade rewrote history or old checksums")
		}
	}
	verify := func(id string, version int64, kind, owner string) {
		t.Helper()
		key := fmt.Sprintf("%s:%d", id, version)
		if got := read(`SELECT count(*)::text FROM provider_notifications n JOIN providers p ON p.id=n.provider_id WHERE n.event_key=$1 AND n.kind=$2 AND p.public_id=$3 AND n.href=$4 AND n.title<>'' AND n.body<>''`, key, kind, owner, "/provider/calendar/?request="+id); got != "1" {
			t.Fatalf("missing correctly routed provider expiry notice %s %s count=%s", key, kind, got)
		}
		if read(`SELECT count(*)::text FROM provider_notifications WHERE event_key=$1`, key) != "1" || read(`SELECT count(*)::text FROM customer_notifications WHERE event_key=$1 AND kind=$2`, key, kind) != "1" {
			t.Fatal("duplicate or customer notice changed", key)
		}
		if read(`SELECT count(*)::text FROM provider_notifications n JOIN jobs j ON j.dedupe_key='notification:push:provider:'||n.id WHERE n.event_key=$1`, key) != "0" {
			t.Fatal("new provider expiry queued remote", key)
		}
		if read(`SELECT count(*)::text FROM customer_notifications n JOIN jobs j ON j.dedupe_key='notification:push:customer:'||n.id WHERE n.event_key=$1 AND j.kind='notification.push'`, key) != "1" {
			t.Fatal("existing customer expiry queue changed", key)
		}
		if read(`SELECT count(*)::text FROM booking_request_history WHERE request_id=$1 AND version=$2 AND state='expired' AND actor='platform'`, id, version) != "1" {
			t.Fatal("expiry history not exactly once", key)
		}
	}
	// The old still-open request can expire after upgrade; no retroactive loop.
	expire("breq_expiry_old_open", 1)
	expire("breq_expiry_old_open", 1)
	verify("breq_expiry_old_open", 2, "custom_booking_request.expired", "expiry-owner-b")
	for _, tc := range []struct {
		id, business, kind, event, owner string
		offered                          bool
	}{
		{"breq_expiry_fixed", "expiry-salon", "fixed", "booking_request.expired", "expiry-owner-a", false},
		{"breq_expiry_custom_salon", "expiry-salon", "custom", "custom_booking_request.expired", "expiry-owner-a", true},
		{"breq_expiry_tattoo", "expiry-tattoo", "custom", "custom_booking_request.expired", "expiry-owner-b", true},
	} {
		t.Run(tc.id, func(t *testing.T) {
			insert(tc.id, tc.business, tc.kind)
			v := int64(1)
			if tc.offered {
				exec(`UPDATE booking_requests SET state='offered',version=version+1,revision=revision+1 WHERE id=$1`, tc.id)
				v++
			}
			// Rollback restores both inbox and history along with transition.
			tx, e := pool.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback(context.Background())
			if _, e = tx.Exec(ctx, `UPDATE booking_requests SET state='expired',version=version+1 WHERE id=$1 AND version=$2`, tc.id, v); e != nil {
				t.Fatal(e)
			}
			var n int
			if e = tx.QueryRow(ctx, `SELECT count(*) FROM provider_notifications WHERE event_key=$1`, fmt.Sprintf("%s:%d", tc.id, v+1)).Scan(&n); e != nil || n != 1 {
				t.Fatal("provider notice not atomic", n, e)
			}
			if e = tx.Rollback(ctx); e != nil {
				t.Fatal(e)
			}
			if read(`SELECT count(*)::text FROM provider_notifications WHERE event_key=$1`, fmt.Sprintf("%s:%d", tc.id, v+1)) != "0" {
				t.Fatal("rollback leaked provider notice")
			}
			expire(tc.id, v-1)
			expire(tc.id, v)
			expire(tc.id, v)
			verify(tc.id, v+1, tc.event, tc.owner)
		})
	}
	// All unrelated transition paths and legacy payment state remain intact.
	insert("breq_expiry_nonexpiry", "expiry-salon", "fixed")
	exec(`UPDATE booking_requests SET state='offered',version=version+1,revision=revision+1 WHERE id='breq_expiry_nonexpiry'`)
	exec(`UPDATE booking_requests SET state='declined',version=version+1 WHERE id='breq_expiry_nonexpiry'`)
	insert("breq_expiry_legacy_failure", "expiry-salon", "fixed")
	exec(`UPDATE booking_requests SET state='payment_failed_retryable',version=version+1 WHERE id='breq_expiry_legacy_failure'`)
	expire("breq_expiry_legacy_failure", 2)
	insert("breq_expiry_future", "expiry-salon", "fixed")
	exec(`UPDATE booking_requests SET expires_at=clock_timestamp()+interval '10 minutes' WHERE id='breq_expiry_future'`)
	expire("breq_expiry_future", 1)
	// Even a forced premature transition is not evidence for a new provider
	// notice. Do not repair or reinterpret the pre-existing customer trigger.
	insert("breq_expiry_early_force", "expiry-salon", "fixed")
	exec(`UPDATE booking_requests SET expires_at=clock_timestamp()+interval '10 minutes' WHERE id='breq_expiry_early_force'`)
	exec(`UPDATE booking_requests SET state='expired',version=version+1 WHERE id='breq_expiry_early_force'`)
	if read(`SELECT count(*)::text FROM provider_notifications WHERE event_key IN ('breq_expiry_nonexpiry:2','breq_expiry_nonexpiry:3','breq_expiry_legacy_failure:3','breq_expiry_future:2','breq_expiry_early_force:2')`) != "0" {
		t.Fatal("non-expiry/legacy/future notice unexpectedly added")
	}
	if read(`SELECT count(*)::text FROM customer_notifications WHERE event_key='breq_expiry_legacy_failure:3' AND kind='booking_request.expired'`) != "1" || read(`SELECT count(*)::text FROM jobs WHERE dedupe_key='booking:request:breq_expiry_legacy_failure:2'`) != "1" {
		t.Fatal("legacy expiry history/recovery changed")
	}
	if read(`SELECT count(*)::text FROM sms_notification_events`) != "0" || read(`SELECT count(*)::text FROM sms_notices`) != "0" || read(`SELECT count(*)::text FROM money_payments`) != "0" || read(`SELECT count(*)::text FROM appointments`) != "0" {
		t.Fatal("request expiry produced SMS, payment or appointment")
	}
}
