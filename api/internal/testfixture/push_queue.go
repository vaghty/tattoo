package testfixture

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/migrations"
)

// IsolatedPushQueue is for actual queue integration tests that need to claim
// fixed production job kinds. A package suite may leave unrelated jobs in
// public.jobs. Use an independently migrated private namespace instead of
// mutating earlier packages' jobs or adding a test-only claim predicate.
func IsolatedPushQueue(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("isolated PostgreSQL required")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("disposable loopback barbers_test database required")
	}
	rootCfg := cfg.Copy()
	rootCfg.ConnConfig.RuntimeParams["search_path"] = "public"
	root, err := pgxpool.NewWithConfig(ctx, rootCfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(root.Close)
	// Ensure the shared extension is installed in public, as existing private
	// upgrade fixtures do; any already-applied public migrations are unchanged.
	if err = migrations.Apply(ctx, root); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("push_queue_fixture_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := root.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error("private fixture cleanup", err)
		}
	})
	// Deliberately preseed due unrelated-kind collisions in public. Verify that
	// the real unfiltered Claim in each private test never consumes or changes
	// these owned sentinels. Remove only exact rows created by this helper.
	for _, kind := range []string{"notification.push", "notification.push.device"} {
		key := schema + "-" + kind
		var id int64
		if err = root.QueryRow(ctx, `INSERT INTO public.jobs(kind,dedupe_key,payload,available_at) VALUES($1,$2,'{}','epoch') RETURNING id`, kind, key).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var state string
			var attempts int
			var available time.Time
			err := root.QueryRow(cleanup, `SELECT state,attempts,available_at FROM public.jobs WHERE id=$1 AND dedupe_key=$2`, id, key).Scan(&state, &attempts, &available)
			if err != nil || state != "queued" || attempts != 0 || !available.Equal(time.Unix(0, 0)) {
				t.Error("private queue altered unrelated sentinel", kind, state, attempts, err)
			}
			if _, err = root.Exec(cleanup, `DELETE FROM public.jobs WHERE id=$1 AND dedupe_key=$2`, id, key); err != nil {
				t.Error("owned sentinel cleanup", err)
			}
		})
	}
	privateCfg := cfg.Copy()
	privateCfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, privateCfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// CREATE IF NOT EXISTS in Apply must not resolve public.schema_migrations.
	if _, err = pool.Exec(ctx, "CREATE TABLE "+quoted+".schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())"); err != nil {
		t.Fatal(err)
	}
	if err = migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err = migrations.Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var installed string
	if err = pool.QueryRow(ctx, `SELECT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.oid=to_regclass('jobs')`).Scan(&installed); err != nil || installed != schema {
		t.Fatal("private jobs namespace not selected", installed, err)
	}
	return pool
}
