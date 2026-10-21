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

func TestAppliedSubmissionMigrationIsImmutable(t *testing.T) {
	body, err := files.ReadFile("018_money_submission_control.sql")
	if err != nil {
		t.Fatal(err)
	}
	const applied = "890bf48a9e646920667911e6be6166017dcbc744d41b33f5ad2aaf3deb2f1cd4"
	if got := fmt.Sprintf("%x", sha256.Sum256(body)); got != applied {
		t.Fatalf("applied018 changed: got %s; add a new migration", got)
	}
}

func TestSubmissionControlUpgradePreservesPriorSchemaChecksumsAndRows(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := fmt.Sprintf("submission_upgrade_%x", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err = pool.Exec(ctx, `CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); err != nil {
		t.Fatal(err)
	}
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	prior := map[string]string{}
	for _, entry := range entries {
		if entry.Name() >= "018_" {
			continue
		}
		body, err := files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(body))
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, string(body)); err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)`, entry.Name(), checksum)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			t.Fatalf("prior migration %s: %v", entry.Name(), err)
		}
		if err = tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		prior[entry.Name()] = checksum
	}
	if _, err = pool.Exec(ctx, `INSERT INTO money_outgoing(id,realm,actor_id,kind,amount,state,external_id) VALUES('legacy-outgoing','customer',1,'refund',50000,'pending','legacy-reference')`); err != nil {
		t.Fatal(err)
	}
	var before, after string
	if err = pool.QueryRow(ctx, `SELECT (to_jsonb(o)-'attempts'-'next_attempt_at')::text FROM money_outgoing o WHERE id='legacy-outgoing'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err = Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err = Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for name, want := range prior {
		var got string
		if err = pool.QueryRow(ctx, `SELECT checksum FROM schema_migrations WHERE name=$1`, name).Scan(&got); err != nil || got != want {
			t.Fatalf("changed prior checksum %s: %s %v", name, got, err)
		}
	}
	if err = pool.QueryRow(ctx, `SELECT (to_jsonb(o)-'attempts'-'next_attempt_at')::text FROM money_outgoing o WHERE id='legacy-outgoing'`).Scan(&after); err != nil || after != before {
		t.Fatalf("upgrade changed legacy outgoing: %s -> %s %v", before, after, err)
	}
	var frozen bool
	var version int64
	if err = pool.QueryRow(ctx, `SELECT frozen,version FROM money_submission_control WHERE singleton`).Scan(&frozen, &version); err != nil || frozen || version != 0 {
		t.Fatalf("bad compatible initial control: %t %d %v", frozen, version, err)
	}
	if err = Apply(ctx, pool); err != nil {
		t.Fatalf("upgrade not repeatable: %v", err)
	}
}
