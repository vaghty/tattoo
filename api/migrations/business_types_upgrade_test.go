package migrations

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// This fixture migrates existing rows and verifies they do not get guessed types
// or have their publication, old service document, or version rewritten.
func TestBusinessTypesExpandOnLegacyWorkspace(t *testing.T) {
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
	if cfg.ConnConfig.Database != "barbers_test" || (cfg.ConnConfig.Host != "127.0.0.1" && cfg.ConnConfig.Host != "localhost") {
		t.Fatal("requires the isolated loopback barbers_test database")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("business_types_upgrade_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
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
	old.ConnConfig.RuntimeParams["search_path"] = name + ",public"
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
		if entry.Name() >= "074_" {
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
			t.Fatalf("historical install %s: %v", entry.Name(), err)
		}
	}
	_, err = pool.Exec(ctx, `
  INSERT INTO providers(public_id,phone_key,phone_cipher)
  VALUES ('types-owner-a',decode('91','hex'),decode('11','hex')),
         ('types-owner-b',decode('92','hex'),decode('12','hex')),
         ('types-owner-c',decode('93','hex'),decode('13','hex'));
  INSERT INTO businesses(id,owner_id,document,published,version,username)
  SELECT 'types-legacy',id,'{"services":[{"id":"s1","price_rial":"0","approval_required":true}]}',true,4,'legacy-biz'
  FROM providers WHERE public_id='types-owner-a';
 `)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func(query string) string {
		t.Helper()
		var x string
		if err := pool.QueryRow(ctx, query).Scan(&x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	const oldShape = `SELECT jsonb_build_array(id,document,published,version,username)::text FROM businesses WHERE id='types-legacy'`
	const history = `SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text FROM schema_migrations m WHERE name < '074_'`
	before, applied := snapshot(oldShape), snapshot(history)
	for i := 0; i < 2; i++ {
		if err := Apply(ctx, pool); err != nil {
			t.Fatalf("migration pass %d: %v", i+1, err)
		}
		if err := Check(ctx, pool); err != nil {
			t.Fatal(err)
		}
		if snapshot(oldShape) != before || snapshot(history) != applied {
			t.Fatal("expansion modified a legacy business or old migration marker")
		}
		if got := snapshot(`SELECT jsonb_build_array(business_type,custom_requests_enabled)::text FROM businesses WHERE id='types-legacy'`); got != "[null, false]" {
			t.Fatalf("legacy classification = %s", got)
		}
	}
	_, err = pool.Exec(ctx, `
  INSERT INTO businesses(id,owner_id,document,business_type,custom_requests_enabled)
  SELECT 'types-salon',id,'{}','salon',true FROM providers WHERE public_id='types-owner-b';
  INSERT INTO businesses(id,owner_id,document,business_type)
  SELECT 'types-tattoo',id,'{}','tattoo' FROM providers WHERE public_id='types-owner-c';
 `)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE businesses SET business_type='salon' WHERE id='types-tattoo'`,
		`UPDATE businesses SET business_type=NULL WHERE id='types-tattoo'`,
		`UPDATE businesses SET business_type='spa' WHERE id='types-legacy'`,
		`UPDATE businesses SET business_type='' WHERE id='types-legacy'`,
		`UPDATE businesses SET custom_requests_enabled=true WHERE id='types-legacy'`,
		`UPDATE businesses SET custom_requests_enabled=true WHERE id='types-tattoo'`,
	} {
		_, err := pool.Exec(ctx, q)
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "23514" {
			t.Fatalf("expected check violation for %q, got %v", q, err)
		}
	}
}
