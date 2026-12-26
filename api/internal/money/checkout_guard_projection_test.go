package money

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// This disposable proof does NOT authorize a purchase or install a production
// writer. A fixed synthetic capability attempts an incomplete order; before
// 101 it is denied on the overbroad read, afterwards named financial evidence
// guards must still reject it and leave zero persisted orders.
func TestCheckoutGuardNarrowProjectionRestrictedPrototype(t *testing.T) {
	s, _, provider, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error { testfixture.InstallBefore(t, db, "101_"); return nil })
	ctx := t.Context()
	dynamicFixtureEnabled(t, s)
	cfg := s.DB.Config()
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("synthetic loopback required")
	}
	var schema, owner string
	if e := s.DB.QueryRow(ctx, `SELECT current_schema(),session_user`).Scan(&schema, &owner); e != nil || !strings.HasPrefix(schema, "money_lifecycle_") {
		t.Fatal("isolated schema", e)
	}
	capRole := "proof_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "proof_" + strings.ToLower(identity.NewID("login"))
	cap, reader := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec := func(q string) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	t.Cleanup(func() {
		c := context.Background()
		if _, e := s.DB.Exec(c, "DROP OWNED BY "+reader+";DROP ROLE "+reader+";DROP OWNED BY "+cap+";DROP ROLE "+cap); e != nil {
			t.Error(e)
		}
	})
	exec("GRANT USAGE ON SCHEMA " + ns + " TO " + cap + "," + reader)
	// Test-only explicitly own synthetic row and lock-only policies. No grant to
	// LOGIN except execution on fixed proof; no production role/policy changes.
	for _, q := range []string{
		"GRANT SELECT(id,account_kind),UPDATE(id) ON providers TO " + cap,
		"GRANT SELECT(id,owner_id),UPDATE(id) ON businesses TO " + cap,
		"GRANT SELECT(singleton,sales_enabled,policy_version,active_catalogue_version),UPDATE(singleton) ON subscription_controls TO " + cap,
		"GRANT SELECT(singleton,enabled),UPDATE(singleton) ON subscription_dynamic_admission TO " + cap,
		"GRANT SELECT(id,approved_gates,campaign_cohort_key,campaign_ends_at,campaign_id,campaign_starts_at) ON subscription_policy_versions TO " + cap,
		"GRANT SELECT(catalogue_version,offer_id,paid_months,plan,potential_first_purchase_bonus_months,price_rial) ON subscription_offers TO " + cap,
		"GRANT SELECT(id,business_id,provider_id,state,catalogue_version,payment_id,price_rial),INSERT(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) ON subscription_orders TO " + cap,
		"GRANT SELECT(business_id) ON subscription_first_sales TO " + cap,
		"GRANT SELECT(order_id,promotion_id) ON subscription_commercial_orders TO " + cap,
		"GRANT SELECT(order_id) ON subscription_promotion_reservations TO " + cap,
	} {
		exec(q)
	}
	predProvider := fmt.Sprintf("id=%d", provider)
	predBusiness := fmt.Sprintf("owner_id=%d", provider)
	for _, x := range []struct{ table, pred string }{{"providers", predProvider}, {"businesses", predBusiness}, {"subscription_controls", "singleton"}, {"subscription_dynamic_admission", "singleton"}} {
		exec("CREATE POLICY prototype_read ON " + x.table + " FOR SELECT TO " + cap + " USING(" + x.pred + ")")
		exec("CREATE POLICY prototype_lock ON " + x.table + " FOR UPDATE TO " + cap + " USING(" + x.pred + ") WITH CHECK(false)")
	}
	exec("CREATE POLICY prototype_orders_read ON subscription_commercial_orders FOR SELECT TO " + cap + " USING(false)")
	exec("CREATE POLICY prototype_reservation_read ON subscription_promotion_reservations FOR SELECT TO " + cap + " USING(false)")
	// Construct a test-only fixed function over the synthetic fixture's constants.
	// It always fails at an existing check, never serves a product endpoint.
	id := identity.NewID("order")
	var quotedBusiness, quotedOrder string
	if e := s.DB.QueryRow(ctx, `SELECT quote_literal($1::text),quote_literal($2::text)`, business, id).Scan(&quotedBusiness, &quotedOrder); e != nil {
		t.Fatal(e)
	}
	fn := fmt.Sprintf(`CREATE FUNCTION prototype_checkout_guard() RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path TO pg_catalog,%s,pg_temp AS $$ BEGIN
  PERFORM set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id','%d',true);
  INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version)
  VALUES(%s,%s,%d,'dynamic-pro-v1','pro-monthly-r1',jsonb_build_object('id','pro-monthly-r1','catalogue_version','dynamic-pro-v1','plan','pro','paid_months',1,'price_rial','9900000','potential_first_purchase_bonus_months',0),9900000,'pro-commerce-2026-12-03-v1');
  SET CONSTRAINTS subscription_dynamic_order_evidence IMMEDIATE;
  RETURN true;
 END $$`, ns, provider, quotedOrder, quotedBusiness, provider)
	exec(fn)
	exec("REVOKE ALL ON FUNCTION prototype_checkout_guard() FROM PUBLIC")
	exec("ALTER FUNCTION prototype_checkout_guard() OWNER TO " + cap)
	exec("GRANT EXECUTE ON FUNCTION prototype_checkout_guard() TO " + reader)
	// Drop the test-only function before role cleanup.
	t.Cleanup(func() {
		if _, e := s.DB.Exec(context.Background(), "DROP FUNCTION prototype_checkout_guard()"); e != nil {
			t.Error(e)
		}
	})
	cfg.ConnConfig.User = readerRole
	cfg.ConnConfig.Password = password
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	if _, e = pool.Exec(ctx, `SELECT * FROM subscription_controls`); e == nil {
		t.Fatal("reader direct access")
	}
	var result bool
	e = pool.QueryRow(ctx, `SELECT prototype_checkout_guard()`).Scan(&result)
	var pe *pgconn.PgError
	if !errors.As(e, &pe) || pe.Code != "42501" || !strings.Contains(pe.Message, "subscription_controls") {
		t.Fatalf("expected pre-refactor exact read denied: %v", e)
	}
	t.Log("before 101: original complete row read denied; no order admitted")
	if e = migrations.Apply(ctx, s.DB); e != nil {
		t.Fatal(e)
	}
	e = pool.QueryRow(ctx, `SELECT prototype_checkout_guard()`).Scan(&result)
	if !errors.As(e, &pe) || pe.Code != "23514" || !strings.Contains(pe.Message, "commercial evidence missing") {
		t.Fatalf("expected original deferred evidence rejection after narrow reads: %v", e)
	}
	t.Log("after 101: exact projection passes admission guard; existing deferred missing-link check rejects and rolls back")
	var n int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_orders WHERE id=$1`, id).Scan(&n); e != nil || n != 0 {
		t.Fatal("partial order", n, e)
	}
	var roleNow string
	if e = pool.QueryRow(ctx, `SELECT current_user`).Scan(&roleNow); e != nil || roleNow != readerRole {
		t.Fatal("role escape", roleNow, e)
	}
}
