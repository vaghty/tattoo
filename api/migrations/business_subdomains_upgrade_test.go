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

// This upgrade starts with existing usernames, not businesses seeded after all
// migrations. It tests the 063 backfill and its ownership boundary together.
func TestBusinessSubdomainsUpgradePreservesLegacyNamespace(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("migration fixture requires the isolated barbers_test database")
	}
	root, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	// Install shared extension objects through the release migrator before
	// constructing the old schema in its own search path.
	if err := Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("subdomain_upgrade_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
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
	old.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// Record exactly what was historically applied, including original times
	// and checksums, so an idempotent retry must preserve those markers.
	if _, err := pool.Exec(ctx, `CREATE TABLE schema_migrations (
		name text PRIMARY KEY, checksum text NOT NULL,
		applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); err != nil {
		t.Fatal(err)
	}
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() >= "063_" {
			continue
		}
		body, err := files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)",
				entry.Name(), fmt.Sprintf("%x", sha256.Sum256(body)))
			return err
		})
		if err != nil {
			t.Fatalf("historical install %s: %v", entry.Name(), err)
		}
	}
	// The old system accepted underscores for paths and some non-tenant
	// labels. These remain valid path aliases but do not become hostnames.
	_, err = pool.Exec(ctx, `
		INSERT INTO providers(public_id,phone_key,phone_cipher)
		VALUES ('owner-a',decode('01','hex'),decode('11','hex')),
		       ('owner-b',decode('02','hex'),decode('12','hex'));
		INSERT INTO businesses(id,owner_id,document,published,username)
		SELECT 'business-a',id,'{}',true,'legacy-shop' FROM providers WHERE public_id='owner-a';
		INSERT INTO businesses(id,owner_id,document,published,username)
		SELECT 'business-b',id,'{}',false,'other-shop' FROM providers WHERE public_id='owner-b';
		INSERT INTO business_usernames(username,business_id,created_at)
		VALUES ('historic-shop','business-a','2022-01-01T00:00:00Z'),
		       ('historic_shop','business-a','2022-01-02T00:00:00Z'),
		       ('api','business-a','2022-01-03T00:00:00Z');
	`)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := func(query string) string {
		t.Helper()
		var value string
		if err := pool.QueryRow(ctx, query).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	const applied = `SELECT jsonb_agg(to_jsonb(m) ORDER BY name)::text
		FROM schema_migrations m WHERE name < '063_'`
	const usernames = `SELECT jsonb_agg(to_jsonb(u) ORDER BY username)::text FROM business_usernames u`
	beforeApplied, beforeNames := snapshot(applied), snapshot(usernames)
	for i := 0; i < 2; i++ {
		if err := Apply(ctx, pool); err != nil {
			t.Fatalf("upgrade attempt %d: %v", i+1, err)
		}
		if err := Check(ctx, pool); err != nil {
			t.Fatalf("checksums after attempt %d: %v", i+1, err)
		}
		if snapshot(applied) != beforeApplied || snapshot(usernames) != beforeNames {
			t.Fatal("upgrade rewrote applied migrations or legacy path aliases")
		}
	}
	const namesAndOwners = `SELECT string_agg(label || ':' || business_id, ',' ORDER BY label) FROM business_hostnames`
	if got := snapshot(namesAndOwners); got != "historic-shop:business-a,legacy-shop:business-a,other-shop:business-b" {
		t.Fatalf("backfilled namespace: %s", got)
	}
	if got := snapshot(`SELECT count(*)::text FROM business_hostnames
		WHERE label='historic-shop' AND created_at='2022-01-01T00:00:00Z'`); got != "1" {
		t.Fatal("backfill did not preserve the historical claim time")
	}
	if got := snapshot(`SELECT coalesce(vaghty_hostname_owner('historic-shop'),'')`); got != "business-a" {
		t.Fatal("retained hostname no longer resolves to its original business")
	}
	if got := snapshot(`SELECT count(*)::text FROM business_subdomains`); got != "0" {
		t.Fatal("upgrade unexpectedly created an opt-in preference")
	}

	// A normal claim by another business must not move any backfilled label.
	_, err = pool.Exec(ctx, `INSERT INTO business_subdomains(business_id,subdomain,enabled)
		VALUES ('business-b','historic-shop',true)`)
	var duplicate *pgconn.PgError
	if !errors.As(err, &duplicate) || duplicate.Code != "23505" || duplicate.ConstraintName != "business_hostnames_pkey" {
		t.Fatalf("historical label claim returned %v, want hostname uniqueness violation", err)
	}
	if snapshot(namesAndOwners) != "historic-shop:business-a,legacy-shop:business-a,other-shop:business-b" ||
		snapshot(`SELECT count(*)::text FROM business_subdomains`) != "0" {
		t.Fatal("rejected claim was not atomic")
	}
}
