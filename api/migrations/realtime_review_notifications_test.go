package migrations

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Uses the actual migration bytes in a transaction-local pre-062 schema.
// Synthetic users are the only recipients and the transaction is rolled back.
func TestRealtimeReviewAndCustomRequestRecipientsOnPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL requires TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	exec := func(statement string) {
		t.Helper()
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	exec(`
CREATE SCHEMA realtime_notifications_test;
SET LOCAL search_path TO realtime_notifications_test,public;
CREATE TABLE businesses (id text PRIMARY KEY, owner_id bigint NOT NULL, username text);
CREATE TABLE business_review_comments (id text PRIMARY KEY,business_id text,customer_id bigint,comment text,state text);
CREATE TABLE business_review_replies (id text PRIMARY KEY,comment_id text,parent_id text,customer_id bigint,provider_id bigint,comment text,state text);
CREATE TABLE booking_requests (id text PRIMARY KEY,kind text);
CREATE TABLE provider_notifications (provider_id bigint,kind text,title text,body text,href text,event_key text UNIQUE);
CREATE TABLE customer_notifications (customer_id bigint,kind text,title text,body text,href text,event_key text UNIQUE);
INSERT INTO businesses VALUES('business-a',1,'arad'),('business-b',2,'another');
INSERT INTO booking_requests VALUES('breq_sample','custom'),('breq_regular','fixed');
`)
	migration, err := files.ReadFile("062_realtime_review_notifications.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(string(migration))
	exec(`
INSERT INTO business_review_comments VALUES
 ('cmt_a','business-a',3,'private-test-marker','active'),
 ('cmt_b','business-b',4,'private-test-marker','active'),
 ('cmt_c','business-a',3,'','hidden');
INSERT INTO business_review_replies VALUES
 ('rpl_a','cmt_a',NULL,4,NULL,'private-test-marker','active'),
 ('rpl_b','cmt_a','rpl_a',NULL,1,'private-test-marker','active'),
 ('rpl_own','cmt_a','rpl_a',3,NULL,'private-test-marker','active'),
 ('rpl_hidden','cmt_c',NULL,4,NULL,'private-test-marker','active');
UPDATE business_review_comments SET comment='private-test-marker-updated' WHERE id='cmt_a';
INSERT INTO provider_notifications VALUES(1,'booking_request.requested','generic request','generic','/provider/calendar/?request=breq_sample','breq_sample:1');
INSERT INTO customer_notifications VALUES
 (3,'booking_request.offered','generic offer','generic','/booking/?request=breq_sample','breq_sample:2'),
 (3,'booking_request.offered','generic offer','generic','/booking/?request=breq_regular','breq_regular:2');
`)
	rows, err := tx.Query(ctx, `
SELECT 'provider' AS realm,provider_id,kind,href,event_key,title,body FROM provider_notifications
UNION ALL SELECT 'customer',customer_id,kind,href,event_key,title,body FROM customer_notifications
ORDER BY realm,event_key`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type noticeFact struct {
		Realm           string
		Actor           int64
		Kind, Href, Key string
	}
	var actual []noticeFact
	for rows.Next() {
		var n noticeFact
		var title, body string
		if err := rows.Scan(&n.Realm, &n.Actor, &n.Kind, &n.Href, &n.Key, &title, &body); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(title+body+n.Href, "private-test-marker") {
			t.Fatal("private comment content leaked into the inbox")
		}
		if n.Kind == "custom_booking_request.offered" && !strings.Contains(title, "اختصاصی") {
			t.Fatal("custom quote was not distinguished from regular request")
		}
		actual = append(actual, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rep := "/business/@arad?review=cmt_a"
	pro := "/provider/profile/?review="
	expected := []noticeFact{
		{"customer", 3, "booking_request.offered", "/booking/?request=breq_regular", "breq_regular:2"},
		{"customer", 3, "custom_booking_request.offered", "/booking/?request=breq_sample", "breq_sample:2"},
		{"customer", 3, "review.reply", rep, "review:reply:rpl_a:3"},
		{"customer", 3, "review.reply", rep, "review:reply:rpl_b:3"},
		{"customer", 4, "review.reply", rep, "review:reply:rpl_b:4"},
		{"customer", 4, "review.reply", rep, "review:reply:rpl_own:4"},
		{"provider", 1, "custom_booking_request.requested", "/provider/calendar/?request=breq_sample", "breq_sample:1"},
		{"provider", 1, "review.comment", pro + "cmt_a", "review:comment:cmt_a"},
		{"provider", 2, "review.comment", pro + "cmt_b", "review:comment:cmt_b"},
		{"provider", 1, "review.reply", pro + "cmt_a", "review:reply:rpl_a"},
		{"provider", 1, "review.reply", pro + "cmt_a", "review:reply:rpl_own"},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("incorrect notification recipient, type, or link\ngot:  %+v\nwant: %+v", actual, expected)
	}
}
