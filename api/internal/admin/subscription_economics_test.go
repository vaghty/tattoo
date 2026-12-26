package admin

import (
	"context"
	"errors"
	"testing"
	"time"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialEconomicsPreviewPermissionAndTariff(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := context.Background()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	in := subscription.CommercialEconomicsInput{Months: 12, BasePrice: 60000000, Kind: subscription.CommercialFixedPrice, AmountRial: 3000000}
	if _, e := s.EstimateCommercialEconomics(ctx, growth, in, "preview-denied"); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	// Preserve shared fixture controls, including NULL, for subsequent tests.
	var original *int64
	var at *time.Time
	if e := s.DB.QueryRow(ctx, `SELECT estimate_per_segment_rial,tariff_at FROM sms_controls WHERE singleton`).Scan(&original, &at); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := s.DB.Exec(ctx, `UPDATE sms_controls SET estimate_per_segment_rial=$1,tariff_at=$2 WHERE singleton`, original, at); e != nil {
			t.Error(e)
		}
	})
	for _, tc := range []struct {
		name, expr string
		known      bool
	}{{"missing", "NULL", false}, {"stale", "clock_timestamp()-interval '31 days'", false}, {"future", "clock_timestamp()+interval '1 hour'", false}, {"fresh", "clock_timestamp()-interval '1 day'", true}} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := s.DB.Exec(ctx, `UPDATE sms_controls SET estimate_per_segment_rial=1000,tariff_at=`+tc.expr+` WHERE singleton`); e != nil {
				t.Fatal(e)
			}
			v, e := s.EstimateCommercialEconomics(ctx, boss, in, "preview-"+tc.name)
			if e != nil || v.SalePriceRial != 3000000 || v.EligibleFirstSale.CommissionRial != 2700000 || v.GatewayCostRial != nil || v.GatewayCostSource != "unknown" || (v.SMSFullTermCostRial != nil) != tc.known || (v.SMSCostObservedAt != nil) != tc.known || v.EligibleFirstSale.EstimatedContributionRial != nil {
				t.Fatalf("%+v %v", v, e)
			}
			if tc.known && (v.SMSCostSource != "fresh_tariff_estimate" || *v.SMSFullTermCostRial != 1200000 || v.EligibleFirstSale.MarginStatus != "negative") {
				t.Fatalf("%+v", v)
			}
		})
	}
	fee := subscription.Rial(0)
	s.CommercialGatewayEstimateRial = &fee
	v, e := s.EstimateCommercialEconomics(ctx, boss, in, "preview-configured")
	if e != nil || v.GatewayCostSource != "configured_estimate" || v.EligibleFirstSale.EstimatedContributionRial == nil || *v.EligibleFirstSale.EstimatedContributionRial != "-900000" {
		t.Fatal(v, e)
	}
	var count int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE actor_id=$1 AND action='subscription.commerce.economics.read'`, boss.ID).Scan(&count); e != nil || count != 5 {
		t.Fatal(count, e)
	}
}
