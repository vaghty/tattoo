// Package migrations applies immutable, ordered SQL in an explicit release task.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"sort"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var files embed.FS

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	// A session lock serializes release processes, not HTTP requests.
	if _, err = conn.Exec(ctx, "SELECT pg_advisory_lock(82417001)"); err != nil {
		return err
	}
	defer func() {
		if _, err := conn.Exec(context.Background(), "SELECT pg_advisory_unlock(82417001)"); err != nil {
			_ = conn.Conn().Close(context.Background())
		}
	}()
	if _, err = conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); err != nil {
		return err
	}
	entries, err := files.ReadDir(".")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		name := entry.Name()
		body, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(body))
		var previous string
		err = conn.QueryRow(ctx, "SELECT checksum FROM schema_migrations WHERE name=$1", name).Scan(&previous)
		if err == nil {
			if previous != checksum {
				return fmt.Errorf("migration %s was modified", name)
			}
			continue
		}
		if err != pgx.ErrNoRows {
			return err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(body)); err == nil {
			_, err = tx.Exec(ctx, "INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)", name, checksum)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migration %s failed: %w", name, err)
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Embedded migrations are immutable for this binary. Cache their digests,
// never the database result. Older replicas must tolerate newer migrations.
type manifest struct{ names, checksums []string }

var expectedSchema = sync.OnceValues(func() (manifest, error) {
	entries, err := files.ReadDir(".")
	if err != nil {
		return manifest{}, err
	}
	var expected manifest
	for _, entry := range entries {
		body, err := files.ReadFile(entry.Name())
		if err != nil {
			return manifest{}, err
		}
		expected.names = append(expected.names, entry.Name())
		expected.checksums = append(expected.checksums, fmt.Sprintf("%x", sha256.Sum256(body)))
	}
	return expected, nil
})

func Check(ctx context.Context, pool *pgxpool.Pool) error {
	return checkSchema(ctx, pool)
}

func checkSchema(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) error {
	expected, err := expectedSchema()
	if err != nil {
		return err
	}
	var present, matching bool
	// One statement gives every readiness probe a consistent schema snapshot.
	err = q.QueryRow(ctx, `SELECT bool_and(m.name IS NOT NULL),
 bool_and(m.checksum IS NOT DISTINCT FROM wanted.digest)
 FROM unnest($1::text[], $2::text[]) AS wanted(name,digest)
 LEFT JOIN schema_migrations m ON m.name=wanted.name`, expected.names, expected.checksums).Scan(&present, &matching)
	if err != nil || !present {
		return fmt.Errorf("schema not ready")
	}
	if !matching {
		return fmt.Errorf("schema version mismatch")
	}
	return nil
}
