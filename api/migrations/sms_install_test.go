package migrations

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

func TestSMSFreshInstallAndUpgradeReplay(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ConnConfig.Database != "barbers_test" && cfg.ConnConfig.Database != "barbers_test_adminfinal" && cfg.ConnConfig.Database != "barbers_test_commerce" {
		t.Fatal("SMS migration test requires isolated barbers_test database")
	}
	root, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	// Install shared extensions in public using the normal migration lock first.
	if e = Apply(ctx, root); e != nil {
		t.Fatal(e)
	}
	name := fmt.Sprintf("sms_install_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{name}.Sanitize()
	if _, e = root.Exec(ctx, "CREATE SCHEMA "+quoted); e != nil {
		t.Fatal(e)
	}
	defer func() {
		cleanup, x := context.WithTimeout(context.Background(), 5*time.Second)
		defer x()
		if _, e := root.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); e != nil {
			t.Error(e)
		}
	}()
	fresh := cfg.Copy()
	fresh.ConnConfig.RuntimeParams["search_path"] = name + ",public"
	pool, e := pgxpool.NewWithConfig(ctx, fresh)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	// A local empty marker prevents public's already-applied marker from masking
	// a fresh install when the schema's search path includes extension functions.
	if _, e = pool.Exec(ctx, `CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); e != nil {
		t.Fatal(e)
	}
	if e = Apply(ctx, pool); e != nil {
		t.Fatal(e)
	}
	if e = Check(ctx, pool); e != nil {
		t.Fatal(e)
	}
	if e = Apply(ctx, pool); e != nil {
		t.Fatal("upgrade replay changed applied migration", e)
	}
	var namespace, id int64
	if e = pool.QueryRow(ctx, `SELECT namespace FROM sms_installation`).Scan(&namespace); e != nil {
		t.Fatal(e)
	}
	if e = pool.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('sms_recipients','id'))`).Scan(&id); e != nil || id <= namespace*4294967296 || id > namespace*4294967296+4294967295 {
		t.Fatal("local IDs outside installation namespace", id, e)
	}
	var controls int
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM sms_controls`).Scan(&controls); e != nil || controls != 1 {
		t.Fatal(controls, e)
	}
}
