package money

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
)

func TestCommercialFinanceMetricsRestrictedLogin(t *testing.T) {
	s, _, a, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	var staff, session = identity.NewID("staff"), identity.NewID("session")
	token, device := bytes.Repeat([]byte{7}, 32), bytes.Repeat([]byte{8}, 32)
	exec(`INSERT INTO admin_staff(id,name,phone_key,phone_cipher,totp_cipher,role) VALUES($1,'Synthetic admin',$2,$2,$2,'super_admin')`, staff, []byte(staff))
	exec(`INSERT INTO admin_sessions(id,staff_id,token_hash,device_key,purpose,expires_at) VALUES($1,$2,$3,$4,'Synthetic metrics proof',clock_timestamp()+interval '10 minutes')`, session, staff, token, device)
	fixture := testfixture.FinanceMetricsReader(t, s.DB)
	var viewBody string
	if e := fixture.Pool.QueryRow(ctx, `SELECT pg_catalog.pg_get_viewdef('subscription_capture_journal_source'::regclass,false)`).Scan(&viewBody); e != nil {
		t.Fatal(e)
	}
	t.Logf("canonical synthetic journal view SHA256 %x", sha256.Sum256([]byte(viewBody)))
	if e := subscription.VerifyCommercialFinanceMetricsReader(ctx, fixture.Pool, fixture.Schema); e != nil {
		t.Fatal("finance role verifier", e)
	}
	type metrics struct {
		Sales    int64  `json:"successful_sales"`
		Active   int64  `json:"active_subscribers"`
		Gross    string `json:"gross_captured_rial"`
		Discount string `json:"discounts_rial"`
		Complete bool   `json:"breakdown_complete"`
	}
	check := func(sales, active int64, gross, discount string) {
		t.Helper()
		out, e := subscription.ReadCommercialFinanceMetrics(ctx, fixture.Pool, session, token, device, 300)
		got := metrics{out.SuccessfulSales, out.ActiveSubscribers, out.GrossCapturedRial, out.DiscountsRial, out.BreakdownComplete}
		if e != nil || got.Sales != sales || got.Active != active || got.Gross != gross || got.Discount != discount || !got.Complete {
			t.Fatal("financial mismatch", got, e)
		}
	}
	deny := func() {
		t.Helper()
		var raw []byte
		if e := fixture.Pool.QueryRow(ctx, `SELECT projection FROM subscription_finance_metrics_projection($1,$2,$3,$4)`, session, token, device, int64(300)).Scan(&raw); e == nil {
			t.Fatal("unexpected financial result", string(raw))
		}
	}
	check(0, 0, "0", "0")
	// A legacy order is not relabelled as a dynamic sale.
	openProCheckout(t, s)
	old := checkoutPro(t, s, a, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, old.PaymentID)
	check(0, 0, "0", "0")
	dynamicFixtureEnabled(t, s)
	b, c, d := commercialBuyer(t, s), commercialBuyer(t, s), commercialBuyer(t, s)
	monthly := checkoutPro(t, s, b, identity.NewID("cmd"), dynamicInput("pro-monthly", "pro-monthly-r1", "9900000"))
	annual := checkoutPro(t, s, c, identity.NewID("cmd"), dynamicInput("pro-annual", "pro-annual-r1", "60000000"))
	capturePro(t, s, monthly.PaymentID)
	capturePro(t, s, annual.PaymentID)
	check(2, 2, "69900000", "0")
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('metrics-promo','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES
 ('metrics-promo',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-metrics-promo-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-metrics-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='metrics-promo'`)
	promo := checkoutPro(t, s, d, identity.NewID("cmd"), dynamicInput("pro-annual", "promo-metrics-promo-r1", "3000000"))
	check(2, 2, "69900000", "0")
	capturePro(t, s, promo.PaymentID)
	check(3, 3, "72900000", "57000000")
	// Future chained grant is paid but not active; same provider is deduplicated.
	renewal := checkoutPro(t, s, b, identity.NewID("cmd"), dynamicInput("pro-monthly", "pro-monthly-r1", "9900000"))
	capturePro(t, s, renewal.PaymentID)
	check(4, 3, "82800000", "57000000")
	exec(`UPDATE subscription_dynamic_admission SET enabled=false; UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='metrics-promo'`)
	check(4, 3, "82800000", "57000000")
	exec("DROP POLICY commercial_finance_metrics_read ON subscription_captures")
	deny()
	exec("CREATE POLICY commercial_finance_metrics_read ON subscription_captures FOR SELECT TO " + fixture.Cap + " USING(true)")
	check(4, 3, "82800000", "57000000")
	exec(`UPDATE subscription_grants SET state='revoked',reversal_reference='synthetic-revocation',reversal_reason='Isolated metrics test' WHERE source_order_id=$1 AND source_kind='paid'`, promo.OrderID)
	check(4, 2, "82800000", "57000000")
	// No raw journal SELECT at either role. Deliberate contradictory synthetic
	// extra capture journal must prevent a false financial result.
	var rawGrant bool
	if e := s.DB.QueryRow(ctx, `SELECT has_any_column_privilege($1,'money_transfers','SELECT')`, fixture.CapRole).Scan(&rawGrant); e != nil || rawGrant {
		t.Fatal("raw journal grant", e)
	}
	var raw []byte
	if e := fixture.Pool.QueryRow(ctx, `SELECT amount FROM subscription_capture_journal_source LIMIT 1`).Scan(&raw); e == nil {
		t.Fatal("reader exposed journal")
	}
	if e := s.DB.QueryRow(ctx, `SELECT 1`).Scan(new(int)); e != nil {
		t.Fatal(e)
	}
	exec(`INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES($1,'system:clearing','system:subscriptions',3000000,'subscription.capture',$2)`, identity.NewID("synthetic-conflict"), promo.OrderID)
	deny()

	exec(`UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, session)
	deny()
}
