package admin

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/reviews"
)

func TestReviewModerationWithRestrictedRoleAndFreshMFA(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	super, _, _ := staffLogin(t, s, sms, "super_admin")
	support, _, _ := staffLogin(t, s, sms, "support")
	role := "review_admin_" + strings.TrimPrefix(identity.NewID("r"), "r_")
	quoted := pgx.Identifier{role}.Sanitize()
	var schema string
	if e := s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, "CREATE ROLE "+quoted+" NOLOGIN NOSUPERUSER NOBYPASSRLS"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.DB.Exec(ctx, "DROP OWNED BY "+quoted); s.DB.Exec(ctx, "DROP ROLE "+quoted) })
	grants, e := os.ReadFile("testdata/production-grants.sql")
	if e != nil {
		t.Fatal(e)
	}
	sql := strings.ReplaceAll(strings.ReplaceAll(string(grants), "vaghty_admin_runtime", quoted), "SCHEMA public", "SCHEMA "+pgx.Identifier{schema}.Sanitize())
	if _, e = s.DB.Exec(ctx, sql); e != nil {
		t.Fatal(e)
	}
	cfg := s.DB.Config()
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { _, e := c.Exec(ctx, "SET ROLE "+quoted); return e }
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	restricted := *s
	restricted.DB = pool
	if _, e = restricted.ReviewBlocklist(ctx, support); !errors.Is(e, ErrDenied) {
		t.Fatal("support got blocklist", e)
	}
	phrase := "قانون آزمون " + strings.ToLower(strings.TrimPrefix(identity.NewID("x"), "x_"))
	rule := BlockRuleChange{Phrase: phrase, Enabled: true, Reason: "ارزیابی دسترسی محدود"}
	key := identity.NewID("cmd")
	if _, e = restricted.ReviewBlockRule(ctx, support, key, "test", 1, rule); !errors.Is(e, ErrDenied) {
		t.Fatal("support wrote rule", e)
	}
	if _, e = restricted.ReviewBlockRule(ctx, super, key, "test", 1, rule); e != nil {
		t.Fatal("restricted staff couldn't add rule", e)
	}
	re, e := restricted.ReviewBlocklist(ctx, super)
	if e != nil {
		t.Fatal("restricted staff couldn't read list", e)
	}
	var found BlockRule
	for _, item := range re.Items {
		if item.Phrase == phrase {
			found = item
		}
	}
	if found.Version != 2 || !found.Enabled {
		t.Fatal("missing rule", found)
	}
	var count int
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM review_blocklist`).Scan(&count); e != nil || count != 0 {
		t.Fatal("staff DB can read blocklist unscoped", count, e)
	}
	var n int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE action='reviews.blocklist.enable' AND resource_id=$1`, found.ID).Scan(&n); e != nil || n != 1 {
		t.Fatal("atomic audit", n, e)
	}

	id := identity.NewID("provider")
	var owner int64
	if e = s.DB.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'') RETURNING id`, id, []byte(id)).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	var handle string
	if e = s.DB.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true) RETURNING username`, identity.NewID("biz"), owner).Scan(&handle); e != nil {
		t.Fatal(e)
	}
	id = identity.NewID("customer")
	var customer int64
	if e = s.DB.QueryRow(ctx, `INSERT INTO customers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'') RETURNING id`, id, []byte(id)).Scan(&customer); e != nil {
		t.Fatal(e)
	}
	app := reviews.Store{DB: s.DB}
	if _, e = app.Change(ctx, handle, identity.NewID("cmd"), customer, 1, &reviews.Input{Rating: 5, Comment: phrase}); !errors.Is(e, reviews.ErrBlocked) {
		t.Fatal("active admin rule not globally enforced", e)
	}
	if _, e = restricted.ReviewBlockRule(ctx, super, identity.NewID("cmd"), "test", 1, BlockRuleChange{ID: found.ID, Reason: rule.Reason}); !errors.Is(e, ErrConflict) {
		t.Fatal("stale rule version", e)
	}
	if _, e = restricted.ReviewBlockRule(ctx, super, identity.NewID("cmd"), "test", 2, BlockRuleChange{ID: found.ID, Reason: rule.Reason}); e != nil {
		t.Fatal("toggle failed", e)
	}
	if _, e = app.Change(ctx, handle, identity.NewID("cmd"), customer, 1, &reviews.Input{Rating: 5, Comment: phrase}); e != nil {
		t.Fatal(e)
	}
	page, e := app.List(ctx, handle, 0, "")
	if e != nil || page.Count != 1 {
		t.Fatal(page, e)
	}
	review := page.Items[0]
	if e = pool.QueryRow(ctx, `SELECT version FROM business_reviews WHERE id=$1`, review.ID).Scan(&n); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("staff DB sees unscoped reviews", e)
	}
	if e = pool.QueryRow(ctx, `SELECT comment FROM business_reviews WHERE id=$1`, review.ID).Scan(&id); e == nil {
		t.Fatal("staff role granted private comment text")
	}
	action, e := restricted.ReviewForModeration(ctx, super, review.ID)
	if e != nil || action.Version != 2 || action.State != "active" {
		t.Fatal(action, e)
	}
	if _, e = restricted.HideReview(ctx, super, review.ID, identity.NewID("cmd"), "test", 2, rule.Reason); e != nil {
		t.Fatal(e)
	}
	page, e = app.List(ctx, handle, 0, "")
	if e != nil || page.Count != 0 {
		t.Fatal("whole star remains after full moderation", page, e)
	}
	if _, e = app.Change(ctx, handle, identity.NewID("cmd"), customer, 3, &reviews.Input{Rating: 5, Comment: "republish"}); !errors.Is(e, reviews.ErrConflict) {
		t.Fatal("admin moderation bypassed", e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, super.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = restricted.ReviewBlockRule(ctx, super, key, "test", 1, rule); !errors.Is(e, ErrFresh) {
		t.Fatal("cached write bypassed fresh MFA", e)
	}
}
