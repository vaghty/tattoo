package migrations

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run the exact upgrade SQL against a pre-059 replica in a transaction-local
// schema. This verifies backfill states without changing shared fixture tables.
func TestDiscussionBackfillPreservesVisibilityOnPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL requires TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	tx, e := db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(ctx)
	_, e = tx.Exec(ctx, `
CREATE SCHEMA discussion_backfill_test;
SET LOCAL search_path TO discussion_backfill_test,public;
CREATE TABLE businesses (id text PRIMARY KEY);
CREATE TABLE customers (id bigint PRIMARY KEY);
CREATE TABLE providers (id bigint PRIMARY KEY);
CREATE TABLE business_reviews (id text PRIMARY KEY,business_id text,customer_id bigint,comment text,comment_hidden bool,state text,
  created_at timestamptz NOT NULL DEFAULT '2025-01-01', updated_at timestamptz NOT NULL DEFAULT '2025-02-01');
CREATE FUNCTION reject_review_audit_change() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'immutable';END $$;
INSERT INTO businesses VALUES('b');
INSERT INTO customers VALUES(1),(2),(3),(4),(5);
INSERT INTO business_reviews(id,business_id,customer_id,comment,comment_hidden,state) VALUES
 ('rev_01aa','b',1,'visible',false,'active'),
 ('rev_02bb','b',2,'provider-hidden',true,'active'),
 ('rev_03cc','b',3,'staff-hidden',false,'admin_hidden'),
 ('rev_04dd','b',4,'withdrawn',false,'withdrawn'),
 ('rev_05ee','b',5,'',false,'active');`)
	if e != nil {
		t.Fatal(e)
	}
	sql, e := files.ReadFile("059_review_threads.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(ctx, string(sql)); e != nil {
		t.Fatal(e)
	}
	rows, e := tx.Query(ctx, `SELECT c.id,c.state,c.comment,c.legacy_review_id,r.comment,c.created_at=r.created_at,c.updated_at=r.updated_at
  FROM business_review_comments c JOIN business_reviews r ON r.id=c.legacy_review_id ORDER BY c.id`)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	expected := [][5]string{{"cmt_01aa", "active", "visible", "rev_01aa", "visible"}, {"cmt_02bb", "hidden", "", "rev_02bb", "provider-hidden"},
		{"cmt_03cc", "hidden", "", "rev_03cc", "staff-hidden"}, {"cmt_04dd", "deleted", "", "rev_04dd", "withdrawn"}}
	i := 0
	for rows.Next() {
		var actual [5]string
		var sameCreated, sameUpdated bool
		if e := rows.Scan(&actual[0], &actual[1], &actual[2], &actual[3], &actual[4], &sameCreated, &sameUpdated); e != nil {
			t.Fatal(e)
		}
		if i >= len(expected) || actual != expected[i] || !sameCreated || !sameUpdated {
			t.Fatal(i, actual, sameCreated, sameUpdated)
		}
		i++
	}
	if e := rows.Err(); e != nil || i != len(expected) {
		t.Fatal(i, e)
	}
}
