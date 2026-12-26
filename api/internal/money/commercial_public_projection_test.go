package money

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
)

// This test provisions roles only inside the disposable loopback test database.
// The real migration does not issue runtime grants or activate the public flag.
func TestCommercialPublicProjectionRestrictedLogin(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	cfg, e := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("disposable loopback test DB required")
	}
	var schema, owner string
	if e = s.DB.QueryRow(ctx, `SELECT current_schema(),session_user`).Scan(&schema, &owner); e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(schema, "money_lifecycle_") {
		t.Fatal("fixture schema required")
	}
	capRole := "cp_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "cp_" + strings.ToLower(identity.NewID("reader"))
	otherRole := "cp_" + strings.ToLower(identity.NewID("other"))
	cap, reader, other := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize(), pgx.Identifier{otherRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	exec("CREATE ROLE " + other + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	tables := []string{"subscription_dynamic_public_catalogue", "subscription_commercial_offers", "subscription_commercial_publications", "subscription_commercial_revisions", "subscription_commercial_promotion_publications", "subscription_commercial_promotion_revisions"}
	defer func() {
		c := context.Background()
		for _, table := range tables {
			if _, e := s.DB.Exec(c, "DROP POLICY IF EXISTS commercial_public_projection_read ON "+table); e != nil {
				t.Error(e)
			}
		}
		if _, e := s.DB.Exec(c, "ALTER FUNCTION subscription_public_catalogue_projection() SECURITY INVOKER; ALTER FUNCTION subscription_public_catalogue_projection() OWNER TO "+pgx.Identifier{owner}.Sanitize()); e != nil {
			t.Error(e)
		}
		for _, role := range []string{reader, other, cap} {
			if _, e := s.DB.Exec(c, "DROP OWNED BY "+role+"; DROP ROLE "+role); e != nil {
				t.Error(e)
			}
		}
	}()
	exec("GRANT USAGE ON SCHEMA " + ns + " TO " + cap + "," + reader)
	grants := []string{
		"GRANT SELECT(singleton,visible) ON subscription_dynamic_public_catalogue TO " + cap,
		"GRANT SELECT(id,current_revision,state,scheduled_revision,scheduled_starts_at) ON subscription_commercial_offers TO " + cap,
		"GRANT SELECT(offer_id,revision,variant_id) ON subscription_commercial_publications TO " + cap,
		"GRANT SELECT(offer_id,revision,plan,paid_months,base_price_rial,name,description,recommended,display_priority,starts_at,ends_at) ON subscription_commercial_revisions TO " + cap,
		"GRANT SELECT(promotion_id,revision,offer_id,offer_revision,state,variant_id,payable_rial,starts_at,ends_at) ON subscription_commercial_promotion_publications TO " + cap,
		"GRANT SELECT(promotion_id,revision,label,ends_at,starts_at,eligibility,total_limit,per_account_limit) ON subscription_commercial_promotion_revisions TO " + cap,
	}
	for _, g := range grants {
		exec(g)
	}
	predicates := []string{
		"singleton",
		"state='active'",
		"EXISTS(SELECT 1 FROM subscription_commercial_offers o WHERE o.id=subscription_commercial_publications.offer_id AND (CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END)=subscription_commercial_publications.revision AND o.state='active')",
		"starts_at<=statement_timestamp() AND (ends_at IS NULL OR statement_timestamp()<ends_at) AND EXISTS(SELECT 1 FROM subscription_commercial_publications p WHERE p.offer_id=subscription_commercial_revisions.offer_id AND p.revision=subscription_commercial_revisions.revision)",
		"state='published' AND starts_at<=statement_timestamp() AND statement_timestamp()<ends_at AND EXISTS(SELECT 1 FROM subscription_commercial_offers o WHERE o.id=subscription_commercial_promotion_publications.offer_id AND (CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END)=subscription_commercial_promotion_publications.offer_revision AND o.state='active')",
		"eligibility='all' AND total_limit IS NULL AND per_account_limit IS NULL AND starts_at<=statement_timestamp() AND statement_timestamp()<ends_at AND EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications p WHERE p.promotion_id=subscription_commercial_promotion_revisions.promotion_id AND p.revision=subscription_commercial_promotion_revisions.revision)",
	}
	for i, table := range tables {
		exec("CREATE POLICY commercial_public_projection_read ON " + table + " FOR SELECT TO " + cap + " USING(" + predicates[i] + ")")
	}
	// No CREATE grant to the capability. Fixture owner transfers only this fixed
	// function, which is not the owner of any table, and enables definer mode.
	exec("ALTER FUNCTION subscription_public_catalogue_projection() OWNER TO " + cap)
	exec("ALTER FUNCTION subscription_public_catalogue_projection() SECURITY DEFINER")
	exec("GRANT EXECUTE ON FUNCTION subscription_public_catalogue_projection() TO " + reader)
	cfg.ConnConfig.User, cfg.ConnConfig.Password = readerRole, password
	cfg.MaxConns = 1
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	var login string
	var super, bypass, member, create, otherExec, capLogin, capOwner, capCreate bool
	if e = pool.QueryRow(ctx, `SELECT current_user,rolsuper,rolbypassrls,pg_has_role(current_user,$1,'MEMBER'),has_schema_privilege(current_user,$2,'CREATE'),has_function_privilege($3,$4,'EXECUTE'),(SELECT rolcanlogin FROM pg_roles WHERE rolname=$1),pg_has_role($1,(SELECT relowner FROM pg_class WHERE oid='subscription_commercial_offers'::regclass),'MEMBER'),has_schema_privilege($1,$2,'CREATE') FROM pg_roles WHERE rolname=current_user`, capRole, schema, otherRole, ns+".subscription_public_catalogue_projection()").Scan(&login, &super, &bypass, &member, &create, &otherExec, &capLogin, &capOwner, &capCreate); e != nil || login != readerRole || super || bypass || member || create || otherExec || capLogin || capOwner || capCreate {
		t.Fatal("role boundary", login, super, bypass, member, create, otherExec, capLogin, capOwner, capCreate, e)
	}
	var policyText []byte
	if e = pool.QueryRow(ctx, `SELECT jsonb_agg(jsonb_build_object('table',c.relname,'policy',p.polname,'expr',pg_get_expr(p.polqual,p.polrelid),'cmd',p.polcmd) ORDER BY c.relname,p.polname) FROM pg_policy p JOIN pg_class c ON c.oid=p.polrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname=ANY($2) AND p.polcmd IN('r','*')`, schema, tables).Scan(&policyText); e != nil {
		t.Fatal(e)
	}
	t.Log("synthetic policy canonical expressions", string(policyText))
	if e = subscription.VerifyCommercialPublicReader(ctx, pool, schema); e != nil {
		t.Fatal("valid dedicated capability rejected", e)
	}
	deny := func(label string) {
		t.Helper()
		if e := subscription.VerifyCommercialPublicReader(ctx, pool, schema); !errors.Is(e, subscription.ErrCommercialPublicCapability) {
			t.Fatal(label, e)
		}
	}
	if e = subscription.VerifyCommercialPublicReader(ctx, s.DB, schema); !errors.Is(e, subscription.ErrCommercialPublicCapability) {
		t.Fatal("owner accepted", e)
	}
	if e = subscription.VerifyCommercialPublicReader(ctx, pool, "wrong_schema"); !errors.Is(e, subscription.ErrCommercialPublicCapability) {
		t.Fatal("wrong schema accepted", e)
	}
	exec("GRANT SELECT(name) ON subscription_commercial_revisions TO " + reader)
	deny("reader forbidden column")
	exec("REVOKE SELECT(name) ON subscription_commercial_revisions FROM " + reader)
	exec("GRANT SELECT(version) ON subscription_commercial_offers TO " + cap)
	deny("cap forbidden column")
	exec("REVOKE SELECT(version) ON subscription_commercial_offers FROM " + cap)
	exec("GRANT EXECUTE ON FUNCTION subscription_public_catalogue_projection() TO PUBLIC")
	deny("public execute")
	exec("REVOKE EXECUTE ON FUNCTION subscription_public_catalogue_projection() FROM PUBLIC")
	exec("ALTER FUNCTION subscription_public_catalogue_projection() SECURITY INVOKER")
	deny("invoker")
	exec("ALTER FUNCTION subscription_public_catalogue_projection() SECURITY DEFINER")
	exec("GRANT " + other + " TO " + reader)
	deny("role membership")
	exec("REVOKE " + other + " FROM " + reader)
	exec("GRANT " + cap + " TO " + other)
	deny("inbound capability membership")
	exec("REVOKE " + cap + " FROM " + other)

	exec("ALTER TABLE subscription_commercial_revisions NO FORCE ROW LEVEL SECURITY")
	deny("missing force RLS")
	exec("ALTER TABLE subscription_commercial_revisions FORCE ROW LEVEL SECURITY")
	if e = subscription.VerifyCommercialPublicReader(ctx, pool, schema); e != nil {
		t.Fatal("restored valid role rejected", e)
	}
	query := func() (bool, subscription.CommercialPublicCatalogue, error) {
		t.Helper()
		return subscription.ReadCommercialPublicProjection(ctx, pool, 10)
	}
	if v, out, e := query(); e != nil || v || len(out.Terms) != 0 {
		t.Fatal("disabled marker", v, out, e)
	}
	// Synthetic activation only; actual independent payment admission stays false.
	exec(`UPDATE subscription_dynamic_public_catalogue SET visible=true; UPDATE subscription_commercial_offers SET state='active'`)
	v, out, e := query()
	if e != nil || !v || out.SalesEnabled || len(out.Terms) != 3 || out.Terms[0].Plan != subscription.Basic || out.Terms[1].PriceRial != 9900000 || out.Terms[2].PriceRial != 60000000 || out.Terms[2].DiscountPercent != 49 || out.Terms[2].SavingsRial != 58800000 || out.Terms[2].MonthlyEquivalentRial != 5000000 {
		t.Fatal("initial public projection", v, out, e)
	}
	exec(`INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,description,starts_at) VALUES('pro-monthly',2,'pro',1,7777770,'PRIVATE_DRAFT_SENTINEL','PRIVATE_DRAFT_SENTINEL',clock_timestamp())`)
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('fixture-limited','pro-annual'),('fixture-general','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit) VALUES
 ('fixture-limited',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'PRIVATE_LIMITED_SENTINEL',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2),
 ('fixture-general',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'جشنواره',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',NULL);
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-fixture-limited-r1','pro',12,3000000,0),('dynamic-pro-v1','promo-fixture-general-r1','pro',12,3000000,0)`)
	const publish = `INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,$2 FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1`
	exec(publish, "fixture-limited", "promo-fixture-limited-r1")
	v, out, e = query()
	if e != nil || !v || out.Terms[1].PriceRial != 9900000 || out.Terms[2].PriceRial != 60000000 || out.NextKnownChangeAt != nil {
		t.Fatal("private leak", v, out, e)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "PRIVATE_") {
		t.Fatal("private sentinel leaked")
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='fixture-limited'`)
	exec(publish, "fixture-general", "promo-fixture-general-r1")
	v, out, e = query()
	if e != nil || !v || out.Terms[2].PriceRial != 3000000 || out.Terms[2].PromotionLabel != "جشنواره" || out.Terms[2].PromotionEndsAt == nil || out.Terms[2].SalesAvailable {
		t.Fatal("public promo", v, out, e)
	}

	// Known public promo expiry wins over an unrelated later published successor.
	exec(`INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at) VALUES('pro-monthly',3,'pro',1,8700000,'PRIVATE_FUTURE_PRICE',statement_timestamp()+interval '20 minutes');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-monthly-r3','pro',1,8700000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-monthly',3,'pro',1,8700000,'pro-monthly-r3');
 UPDATE subscription_commercial_offers SET scheduled_revision=3,scheduled_starts_at=(SELECT starts_at FROM subscription_commercial_revisions WHERE offer_id='pro-monthly' AND revision=3) WHERE id='pro-monthly'`)
	v, out, e = query()
	if e != nil || !v || out.AsOf == nil || out.NextKnownChangeAt == nil || out.Terms[2].PromotionEndsAt == nil || !out.NextKnownChangeAt.Equal(*out.Terms[2].PromotionEndsAt) || out.Terms[1].PriceRial != 9900000 {
		t.Fatal("boundary priority", v, out, e)
	}
	raw, _ = json.Marshal(out)
	if strings.Contains(string(raw), "PRIVATE_FUTURE_PRICE") || strings.Contains(string(raw), "8700000") {
		t.Fatal("future terms leaked")
	}
	exec(`UPDATE subscription_commercial_offers SET state='inactive' WHERE id='pro-monthly'`)
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='fixture-general'`)
	v, out, e = query()
	if e != nil || !v || out.NextKnownChangeAt != nil || len(out.Terms) != 2 {
		t.Fatal("inactive schedule leaked boundary", v, out, e)
	}
	exec(`UPDATE subscription_commercial_offers SET state='active' WHERE id='pro-monthly';UPDATE subscription_commercial_offers SET scheduled_revision=NULL,scheduled_starts_at=NULL WHERE id='pro-monthly'`)

	v, out, e = query()
	if e != nil || !v || out.Terms[2].PriceRial != 60000000 {
		t.Fatal("terminated restore", v, out, e)
	}
	for _, sql := range []string{`SELECT * FROM subscription_commercial_revisions`, `SELECT * FROM subscription_commercial_promotion_revisions`, `SELECT * FROM subscription_orders`, `SELECT * FROM money_payments`, `SELECT * FROM admin_staff`, `UPDATE subscription_dynamic_public_catalogue SET visible=false`} {
		_, e = pool.Exec(ctx, sql)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatal("reader direct permission", sql, e)
		}
	}
	exec(`UPDATE subscription_commercial_offers SET state='inactive' WHERE id='basic-free'`)
	if v, out, e = query(); e == nil || v || len(out.Terms) != 0 {
		t.Fatal("missing Basic should fail", v, out, e)
	}
	exec(`DELETE FROM subscription_dynamic_public_catalogue`)
	if v, out, e = query(); e == nil || v || len(out.Terms) != 0 {
		t.Fatal("missing marker should fail", v, out, e)
	}
	if e = pool.QueryRow(ctx, `SELECT current_user`).Scan(&login); e != nil || login != readerRole {
		t.Fatal("scope leaked", login, e)
	}
	var admission bool
	if e = s.DB.QueryRow(ctx, `SELECT enabled FROM subscription_dynamic_admission`).Scan(&admission); e != nil || admission {
		t.Fatal("sales changed", admission, e)
	}
}
