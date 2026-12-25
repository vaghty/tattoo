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

func TestAuthSessionDeviceExpandPreservesLegacy(t *testing.T) {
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
	if (cfg.ConnConfig.Database != "barbers_test" && cfg.ConnConfig.Database != "vaghty_test") || (cfg.ConnConfig.Host != "127.0.0.1" && cfg.ConnConfig.Host != "localhost") {
		t.Fatal("isolated loopback test database required")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err = Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("auth_device_upgrade_%x", time.Now().UnixNano())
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
	if _, err = pool.Exec(ctx, `CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); err != nil {
		t.Fatal(err)
	}
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() >= "081_" {
			break
		}
		raw, err := files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(raw)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)`, entry.Name(), fmt.Sprintf("%x", sha256.Sum256(raw)))
			return err
		})
		if err != nil {
			t.Fatal(entry.Name(), err)
		}
	}
	// Deliberately duplicate legacy endpoint across provider/customer; migration
	// must not choose an arbitrary owner, delete records or forge old activity.
	if _, err = pool.Exec(ctx, `
   INSERT INTO customers(public_id,phone_key,phone_cipher) VALUES('legacy-customer',decode('91','hex'),decode('11','hex'));
   INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES('legacy-provider',decode('92','hex'),decode('12','hex'));
   INSERT INTO auth_sessions(id,realm,customer_id,access_hash) SELECT 'legacy-customer-ses','customer',id,decode('11','hex') FROM customers;
   INSERT INTO auth_sessions(id,realm,provider_id,access_hash) SELECT 'legacy-provider-ses','provider',id,decode('12','hex') FROM providers;
   INSERT INTO notification_devices(installation_id,realm,session_id,transport,token) VALUES
    ('legacy-install','customer','legacy-customer-ses','fcm','synthetic-shared-token'),
    ('legacy-install','provider','legacy-provider-ses','fcm','synthetic-shared-token');`); err != nil {
		t.Fatal(err)
	}
	read := func(sql string) string {
		t.Helper()
		var out string
		if err := pool.QueryRow(ctx, sql).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	checksums := read(`SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'081_'`)
	before := read(`SELECT jsonb_agg(to_jsonb(a) ORDER BY id)::text FROM auth_sessions a`)
	devices := read(`SELECT jsonb_agg(to_jsonb(d) ORDER BY realm,installation_id)::text FROM notification_devices d`)
	for i := 0; i < 2; i++ {
		if err = Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if err = Check(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if checksums != read(`SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'081_'`) {
			t.Fatal("prior migration markers changed")
		}
		if before != read(`SELECT jsonb_agg(to_jsonb(a)-'device_name'-'metadata_version'-'last_authenticated_at'-'revoked_reason' ORDER BY id)::text FROM auth_sessions a`) {
			t.Fatal("legacy auth session changed")
		}
		if devices != read(`SELECT jsonb_agg(to_jsonb(d)-'generation'-'binding_verified'-'token_fingerprint' ORDER BY realm,installation_id)::text FROM notification_devices d`) {
			t.Fatal("legacy device row changed")
		}
		if read(`SELECT count(*)::text FROM auth_sessions WHERE last_authenticated_at IS NULL`) != "2" || read(`SELECT count(*)::text FROM notification_devices WHERE NOT binding_verified AND token_fingerprint IS NOT NULL`) != "2" {
			t.Fatal("legacy observations fabricated")
		}
		if read(`SELECT count(DISTINCT generation)::text FROM notification_devices`) != "2" {
			t.Fatal("generation missing")
		}
	}
}
