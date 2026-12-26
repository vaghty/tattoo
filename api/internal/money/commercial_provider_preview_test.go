package money

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
)

func TestCommercialProviderPreviewRestrictedLogin(t *testing.T) {
	s, customer, a, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	var e error
	var schema string
	if e = s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); e != nil {
		t.Fatal(e)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	b := commercialBuyer(t, s)
	type cred struct{ id, access string }
	providerSession := func(id int64, access string) cred {
		t.Helper()
		session := identity.NewID("session")
		digest := sha256.Sum256([]byte(access))
		exec(`INSERT INTO auth_sessions(id,realm,provider_id,access_hash) VALUES($1,'provider',$2,$3)`, session, id, digest[:])
		return cred{session, access}
	}
	ca := providerSession(a, strings.Repeat("a", 64))
	cb := providerSession(b, strings.Repeat("b", 64))
	var noBusiness, agent int64
	if e = s.DB.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,account_kind) VALUES($1,$2,$2,'business') RETURNING id`, identity.NewID("pro"), []byte(identity.NewID("phone"))).Scan(&noBusiness); e != nil {
		t.Fatal(e)
	}
	if e = s.DB.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,account_kind) VALUES($1,$2,$2,'agent_wallet') RETURNING id`, identity.NewID("agent"), []byte(identity.NewID("phone"))).Scan(&agent); e != nil {
		t.Fatal(e)
	}
	noBusinessCred := providerSession(noBusiness, strings.Repeat("x", 64))
	agentCred := providerSession(agent, strings.Repeat("y", 64))
	cc := cred{identity.NewID("customer-session"), strings.Repeat("c", 64)}
	cd := sha256.Sum256([]byte(cc.access))
	exec(`INSERT INTO auth_sessions(id,realm,customer_id,access_hash) VALUES($1,'customer',$2,$3)`, cc.id, customer, cd[:])
	fixture := testfixture.ProviderQuoteReader(t, s.DB)
	pool, cap, other := fixture.Pool, fixture.Cap, fixture.Other
	capRole, readerRole, otherRole := fixture.CapRole, fixture.ReaderRole, fixture.OtherRole
	ns := pgx.Identifier{fixture.Schema}.Sanitize()
	sources := fixture.Sources
	var login string
	var super, bypass, member, create, otherExec, capLogin, capOwner, capCreate bool
	if e = pool.QueryRow(ctx, `SELECT current_user,rolsuper,rolbypassrls,pg_has_role(current_user,$1,'MEMBER'),has_schema_privilege(current_user,$2,'CREATE'),has_function_privilege($3,$4,'EXECUTE'),(SELECT rolcanlogin FROM pg_roles WHERE rolname=$1),pg_has_role($1,(SELECT relowner FROM pg_class WHERE oid='subscription_orders'::regclass),'MEMBER'),has_schema_privilege($1,$2,'CREATE') FROM pg_roles WHERE rolname=current_user`, capRole, schema, otherRole, ns+".subscription_provider_quote_projection(text,bytea,text)").Scan(&login, &super, &bypass, &member, &create, &otherExec, &capLogin, &capOwner, &capCreate); e != nil || login != readerRole || super || bypass || member || create || otherExec || capLogin || capOwner || capCreate {
		t.Fatal("provider role boundary", login, super, bypass, member, create, otherExec, capLogin, capOwner, capCreate, e)
	}
	quote := func(c cred) (subscription.CommercialProviderPreview, error) {
		t.Helper()
		return subscription.ReadCommercialProviderPreview(ctx, pool, c.id, c.access, "pro-annual", 10)
	}
	price := func(c cred, want subscription.Rial, variant string) {
		t.Helper()
		out, e := quote(c)
		if e != nil || out.State != "quoted" || out.SalesAvailable || out.Offer == nil || out.Offer.PriceRial != want || out.Offer.OfferRevision != variant || out.Offer.BasePriceRial != 60000000 {
			t.Fatal("scoped quote mismatch", out, e)
		}
		raw, _ := json.Marshal(out)
		for _, secret := range []string{"provider_id", "total_limit", "per_account_limit", "access_hash", "payment_id", "reservation"} {
			if strings.Contains(string(raw), secret) {
				t.Fatal("private quote field", secret)
			}
		}
	}
	deny := func(c cred) {
		t.Helper()
		if _, e := quote(c); !errors.Is(e, subscription.ErrCommercialProviderPreview) {
			t.Fatal("invalid provider proof accepted", e)
		}
	}
	if out, e := quote(ca); e != nil || out.State != "closed" || out.Offer != nil || out.SalesAvailable {
		t.Fatal("closed marker", out, e)
	}
	deny(cred{cb.id, ca.access})
	deny(cc)
	deny(cred{"unknown", ca.access})
	deny(noBusinessCred)
	deny(agentCred)
	// Establish actual verified historical paid purchase before dynamic fixture.
	openProCheckout(t, s)
	old := checkoutPro(t, s, a, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, old.PaymentID)
	dynamicFixtureEnabled(t, s)
	exec(`UPDATE subscription_dynamic_public_catalogue SET visible=true`)
	price(ca, 60000000, "pro-annual-r1")
	price(cb, 60000000, "pro-annual-r1")
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('preview-new','pro-annual'),('preview-all','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES
 ('preview-new',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'جدید',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',1,1,'new'),
 ('preview-all',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'همه',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',1,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-preview-new-r1','pro',12,3000000,0),('dynamic-pro-v1','promo-preview-all-r1','pro',12,3000000,0)`)
	const publish = `INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,$2 FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1 AND revision=$3`
	exec(publish, "preview-new", "promo-preview-new-r1", 1)
	price(ca, 60000000, "pro-annual-r1")
	price(cb, 3000000, "promo-preview-new-r1")
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='preview-new'`)
	exec(publish, "preview-all", "promo-preview-all-r1", 1)
	price(ca, 3000000, "promo-preview-all-r1")
	price(cb, 3000000, "promo-preview-all-r1")
	// An actual reservation from A, not a bypassed/forged row, consumes B's
	// current promotion despite B's own underlying RLS not seeing A's order.
	pending := checkoutPro(t, s, a, identity.NewID("cmd"), dynamicInput("pro-annual", "promo-preview-all-r1", "3000000"))
	price(cb, 60000000, "pro-annual-r1")
	exec("DROP POLICY commercial_provider_quote_read ON subscription_promotion_reservations")
	deny(cb)
	exec("CREATE POLICY commercial_provider_quote_read ON subscription_promotion_reservations FOR SELECT TO " + cap + " USING(true)")
	price(cb, 60000000, "pro-annual-r1")
	exec("ALTER POLICY commercial_provider_quote_read ON subscription_promotion_reservations USING(false)")
	deny(cb)
	exec("ALTER POLICY commercial_provider_quote_read ON subscription_promotion_reservations USING(true)")
	exec("REVOKE SELECT(provider_id) ON subscription_promotion_reservations FROM " + cap)
	deny(cb)
	exec("GRANT SELECT(provider_id) ON subscription_promotion_reservations TO " + cap)
	price(cb, 60000000, "pro-annual-r1")
	exec("GRANT " + cap + " TO " + other)
	deny(cb)
	exec("REVOKE " + cap + " FROM " + other)
	price(cb, 60000000, "pro-annual-r1")
	exec("CREATE POLICY fixture_restrictive_drift ON subscription_orders AS RESTRICTIVE FOR SELECT TO " + cap + " USING(false)")
	deny(cb)
	exec("DROP POLICY fixture_restrictive_drift ON subscription_orders")
	price(cb, 60000000, "pro-annual-r1")
	fake := s.Gateway
	if e = s.Process(ctx, "payment", pending.PaymentID); e != nil {
		t.Fatal(e)
	}
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "ambiguous"}
	if e = s.Process(ctx, "payment", pending.PaymentID); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	price(cb, 60000000, "pro-annual-r1")
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "mismatch"}
	if e = s.Process(ctx, "payment", pending.PaymentID); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	price(cb, 60000000, "pro-annual-r1")
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "failed"}
	if e = s.Process(ctx, "payment", pending.PaymentID); e != nil {
		t.Fatal(e)
	}
	price(cb, 3000000, "promo-preview-all-r1")
	s.Gateway = fake
	paid := checkoutPro(t, s, b, identity.NewID("cmd"), dynamicInput("pro-annual", "promo-preview-all-r1", "3000000"))
	capturePro(t, s, paid.PaymentID)
	price(ca, 60000000, "pro-annual-r1")
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='preview-all';
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES('preview-all',2,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',4000000,4000000,'نسخه جدید',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-preview-all-r2','pro',12,4000000,0)`)
	exec(publish, "preview-all", "promo-preview-all-r2", 2)
	price(ca, 4000000, "promo-preview-all-r2")
	price(cb, 60000000, "pro-annual-r1")
	// Compare against the existing authoritative owner-fixture quote on the same
	// underlying synthetic snapshot, away from a time edge.
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	direct, e := subscription.ResolveCommercialQuoteTx(ctx, tx, a, "pro-annual", 10)
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Rollback(ctx); e != nil {
		t.Fatal(e)
	}
	out, e := quote(ca)
	if e != nil || out.Offer.OfferRevision != direct.VariantID || out.Offer.PriceRial != direct.Quote.Payable {
		t.Fatal("resolver parity", out, direct, e)
	}
	// Per-account cap remains consumed even though the total has one slot;
	// a genuinely new A reservation consumes the remaining total.
	checkoutPro(t, s, a, identity.NewID("cmd"), dynamicInput("pro-annual", "promo-preview-all-r2", "4000000"))
	c := commercialBuyer(t, s)
	third := providerSession(c, strings.Repeat("d", 64))
	price(third, 60000000, "pro-annual-r1")
	// Same physical connection can alternate identities; GUC is not a credential.
	conn, e := pool.Acquire(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var pid, afterPID int
	if e = conn.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	if _, e = conn.Exec(ctx, `SELECT set_config('vaghty.realm','provider',false),set_config('vaghty.provider_id',$1,false)`, "999999"); e != nil {
		t.Fatal(e)
	}
	conn.Release()
	price(cb, 60000000, "pro-annual-r1")
	if e = pool.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&afterPID); e != nil || afterPID != pid {
		t.Fatal("physical session reuse", pid, afterPID, e)
	}
	deny(cred{ca.id, cb.access})
	rotated := cred{ca.id, strings.Repeat("z", 64)}
	rotateDigest := sha256.Sum256([]byte(rotated.access))
	exec(`UPDATE auth_sessions SET access_hash=$2 WHERE id=$1`, ca.id, rotateDigest[:])
	deny(ca)
	price(rotated, 60000000, "pro-annual-r1")
	exec(`UPDATE auth_sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, rotated.id)
	deny(rotated)

	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, cb.id)
	deny(cb)
	exec(`UPDATE auth_sessions SET access_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, ca.id)
	deny(ca)
	for _, source := range sources {
		var anyColumn bool
		if e = pool.QueryRow(ctx, `SELECT has_any_column_privilege(current_user,$1,'SELECT,INSERT,UPDATE,REFERENCES')`, ns+"."+source.Table).Scan(&anyColumn); e != nil || anyColumn {
			t.Fatal("unexpected reader column privilege", source.Table, e)
		}
		_, e = pool.Exec(ctx, "SELECT "+strings.Split(source.Columns, ",")[0]+" FROM "+source.Table+" LIMIT 1")
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatal("reader direct projected column", source.Table, e)
		}
	}
	for _, sql := range []string{`SELECT * FROM auth_sessions`, `SELECT * FROM subscription_orders`, `SELECT * FROM subscription_promotion_reservations`, `SELECT * FROM money_payments`, `UPDATE subscription_dynamic_public_catalogue SET visible=false`} {
		_, e = pool.Exec(ctx, sql)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatal("direct source permission", sql, e)
		}
	}
}
