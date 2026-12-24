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

// Exercise the additive migration on the exact 079 schema with known legacy
// records, not just a clean database. Legacy columns, old checksum markers and
// row projections must survive both upgrade and repeat apply.
func TestTattooManualExpandPreservesLegacyAppointments(t *testing.T) {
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
	schema := fmt.Sprintf("manual_tattoo_upgrade_%x", time.Now().UnixNano())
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
		if entry.Name() >= "080_" {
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
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)`, entry.Name(), fmt.Sprintf("%x", sha256.Sum256(body)))
			return err
		})
		if err != nil {
			t.Fatal(entry.Name(), err)
		}
	}
	if _, err = pool.Exec(ctx, `
	 INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES('manual-upgrade-owner',decode('91','hex'),decode('11','hex'));
	 INSERT INTO businesses(id,owner_id,document,business_type) SELECT 'manual-upgrade-business',id,'{}','salon' FROM providers WHERE public_id='manual-upgrade-owner';
	 INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES('manual-upgrade-client','manual-upgrade-business','fixture',decode('92','hex'),decode('12','hex'));
	 INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,services,payment_mode)
	 VALUES('manual-upgrade-appointment','manual-upgrade-business','manual-upgrade-client','service-legacy','legacy service',2500000,'2030-01-01T10:00Z','2030-01-01T10:30Z','[{"id":"service-legacy","name":"legacy service","duration_minutes":30}]','manual');`); err != nil {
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
	oldRows := `SELECT to_jsonb(a)::text FROM appointments a WHERE id='manual-upgrade-appointment'`
	oldChecksums := `SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name<'080_'`
	before, checksums := read(oldRows), read(oldChecksums)
	for i := 0; i < 2; i++ {
		if err = Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if err = Check(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if got := read(`SELECT (to_jsonb(a)-'appointment_kind')::text FROM appointments a WHERE id='manual-upgrade-appointment'`); got != before || read(oldChecksums) != checksums {
			t.Fatal("legacy row or migration history changed")
		}
		if got := read(`SELECT appointment_kind FROM appointments WHERE id='manual-upgrade-appointment'`); got != "" {
			t.Fatal("legacy discriminator rewritten", got)
		}
	}
	// Old binary-style INSERT and SELECT remain compatible with the expanded schema.
	if _, err = pool.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,services,payment_mode) VALUES('old-client-after-expand','manual-upgrade-business','manual-upgrade-client','service-legacy','legacy service',2500000,'2030-01-01T10:30Z','2030-01-01T11:00Z','[]','manual')`); err != nil {
		t.Fatal(err)
	}
	if got := read(`SELECT service_id FROM appointments WHERE id='old-client-after-expand'`); got != "service-legacy" {
		t.Fatal(got)
	}
}
