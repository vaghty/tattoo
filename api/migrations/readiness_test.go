package migrations

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestReadinessRechecksDatabaseHistory(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires isolated PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	expected, err := expectedSchema()
	if err != nil || len(expected.names) == 0 {
		t.Fatal("missing embedded migration manifest", err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := conn.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	assert := func(want string) {
		t.Helper()
		err := checkSchema(ctx, conn)
		if (err == nil && want != "") || (err != nil && err.Error() != want) {
			t.Fatalf("want %q got %v", want, err)
		}
	}
	exec("CREATE TEMP TABLE schema_migrations(name text PRIMARY KEY, checksum text NOT NULL)")
	assert("schema not ready")
	exec("INSERT INTO pg_temp.schema_migrations SELECT * FROM unnest($1::text[], $2::text[])", expected.names, expected.checksums)
	assert("")
	exec("INSERT INTO pg_temp.schema_migrations VALUES ('future.sql','future')")
	assert("")
	exec("UPDATE pg_temp.schema_migrations SET checksum='changed' WHERE name=$1", expected.names[0])
	assert("schema version mismatch")
	exec("DELETE FROM pg_temp.schema_migrations WHERE name=$1", expected.names[0])
	assert("schema not ready")
}
