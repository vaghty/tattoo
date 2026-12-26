package admin

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

type CommercialEconomicsPreview struct {
	AsOf              time.Time  `json:"as_of"`
	GatewayCostSource string     `json:"gateway_cost_source"`
	SMSCostSource     string     `json:"sms_cost_source"`
	SMSCostObservedAt *time.Time `json:"sms_cost_observed_at"`
	subscription.CommercialEconomics
}

// EstimateCommercialEconomics is audited, permission-scoped and hypothetical.
// It neither opens a checkout nor reserves promotion capacity. Only the server
// may supply configured costs; no client-supplied eligibility or expense claims.
func (s *Service) EstimateCommercialEconomics(ctx context.Context, p Principal, in subscription.CommercialEconomicsInput, requestID string) (out CommercialEconomicsPreview, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCommerceMetricsRead); e != nil {
			return e
		}
		if s.Finance == nil {
			return errors.New("commercial gateway minimum unavailable")
		}
		if e := tx.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&out.AsOf); e != nil {
			return e
		}
		costs := subscription.CommercialEconomicsCosts{GatewayRial: s.CommercialGatewayEstimateRial}
		out.GatewayCostSource = "unknown"
		if costs.GatewayRial != nil {
			out.GatewayCostSource = "configured_estimate"
		}
		out.SMSCostSource = "unknown"
		// Existing SMS-control tariff is a cost estimate only when fresh, positive,
		// and already readable by this role. Never extend privileges for preview.
		var readable bool
		if e := tx.QueryRow(ctx, `SELECT has_column_privilege(current_user,'sms_controls','singleton','SELECT') AND has_column_privilege(current_user,'sms_controls','estimate_per_segment_rial','SELECT') AND has_column_privilege(current_user,'sms_controls','tariff_at','SELECT')`).Scan(&readable); e != nil {
			return e
		}
		if readable {
			var tariff *subscription.Rial
			var observed *time.Time
			e := tx.QueryRow(ctx, `SELECT estimate_per_segment_rial,tariff_at FROM sms_controls WHERE singleton AND tariff_at>$1::timestamptz-interval '30 days' AND tariff_at<=$1 AND estimate_per_segment_rial BETWEEN 1 AND $2`, out.AsOf, int64(subscription.MaxCommercialPriceRial)).Scan(&tariff, &observed)
			if e != nil && !errors.Is(e, pgx.ErrNoRows) {
				return e
			}
			if e == nil && tariff != nil && observed != nil {
				costs.SMSPerSegmentRial = tariff
				out.SMSCostSource = "fresh_tariff_estimate"
				out.SMSCostObservedAt = observed
			}
		}
		v, e := subscription.EstimateCommercialEconomics(in, subscription.Rial(s.Finance.MinimumPaymentRial()), costs)
		if e != nil {
			return ErrInvalid
		}
		out.CommercialEconomics = v
		return audit(ctx, tx, p, "subscription.commerce.economics.read", "subscriptions", p.Purpose, requestID)
	})
	return
}
