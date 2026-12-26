package subscription

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// CommercialResolvedQuote binds the logical offer to its immutable effective
// variant and the exact pricing result. It is not a payment or reservation.
type CommercialResolvedQuote struct {
	Quote         CommercialQuote
	BaseVariantID string
	VariantID     string
	At            time.Time
}

func (r CommercialResolvedQuote) RequireExpected(variant string, price Rial) error {
	if variant == "" || variant != r.VariantID || price <= 0 || price != r.Quote.Payable {
		return ErrCommercialQuoteStale
	}
	return nil
}

// ResolveCommercialQuoteTx is a staged, unmounted transaction resolver. Caller
// must already have an authenticated provider and acquire existing owner,
// provider and business locks. It acquires the logical offer lock; future
// publication/admission must use the same lock before updating commercial state.
// A capability with complete authoritative reservation visibility is required;
// 089 has no such runtime grant and dynamic order admission remains CLOSED.
// The owner fixture verifies the resolver, never a production role or reservation.
func ResolveCommercialQuoteTx(ctx context.Context, tx pgx.Tx, providerID int64, offerID string, floor Rial) (CommercialResolvedQuote, error) {
	fail := func(err error) (CommercialResolvedQuote, error) { return CommercialResolvedQuote{}, err }
	if providerID < 1 || !commercialID(offerID) || !validCommercialFloor(floor) {
		return fail(ErrCommercialTerms)
	}
	var providerExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM providers WHERE id=$1 AND account_kind='business')`, providerID).Scan(&providerExists); err != nil {
		return fail(err)
	}
	if !providerExists {
		return fail(ErrCommercialTerms)
	}
	var id string
	if err := tx.QueryRow(ctx, `SELECT id FROM subscription_commercial_offers WHERE id=$1 AND plan='pro' FOR UPDATE`, offerID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fail(ErrOffer)
		}
		return fail(err)
	}
	var at time.Time
	if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return fail(err)
	}
	at = at.UTC()
	o := CommercialOfferRevision{ID: id}
	var base int64
	var baseVariant string
	err := tx.QueryRow(ctx, `SELECT r.revision,r.plan,r.paid_months,r.base_price_rial,p.variant_id,p.epoch
 FROM subscription_commercial_offers o
 JOIN subscription_commercial_revisions r ON (r.offer_id,r.revision)=(o.id,(CASE WHEN o.scheduled_starts_at<=$2 THEN o.scheduled_revision ELSE o.current_revision END))
 JOIN subscription_commercial_publications p ON (p.offer_id,p.revision)=(r.offer_id,r.revision)
 WHERE o.id=$1 AND o.state='active' AND r.plan='pro' AND r.starts_at<=$2 AND (r.ends_at IS NULL OR $2<r.ends_at)`, id, at).Scan(&o.Revision, &o.Plan, &o.Months, &base, &baseVariant, &o.CatalogueVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(ErrOffer)
	}
	if err != nil {
		return fail(err)
	}
	o.BasePrice = Rial(base)
	if err = o.Validate(floor); err != nil {
		return fail(err)
	}
	var existing bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_orders o JOIN subscription_captures c ON c.order_id=o.id AND c.payment_id=o.payment_id AND c.captured_rial=o.price_rial
 JOIN money_payments p ON p.id=o.payment_id AND p.actor_id=o.provider_id AND p.realm='provider' AND p.purpose='subscription' AND p.amount=c.captured_rial AND p.external_id=c.source_reference
 WHERE o.provider_id=$1 AND o.state='paid' AND p.state='paid')`, providerID).Scan(&existing)
	if err != nil {
		return fail(err)
	}
	eligibility := CommercialEligibility{Known: true, Existing: existing}
	rows, err := tx.Query(ctx, `SELECT p.promotion_id,p.revision,p.variant_id,p.payable_rial,r.kind,r.discount_value,r.eligibility,r.total_limit,r.per_account_limit,r.starts_at,r.ends_at
 FROM subscription_commercial_promotion_publications p JOIN subscription_commercial_promotion_revisions r ON (r.promotion_id,r.revision)=(p.promotion_id,p.revision)
 WHERE p.offer_id=$1 AND p.offer_revision=$2 AND p.state='published' AND p.starts_at<=$3 AND $3<p.ends_at LIMIT 2`, id, o.Revision, at)
	if err != nil {
		return fail(err)
	}
	var promotions []CommercialPromotion
	var promoVariant string
	var promoPayable int64
	for rows.Next() {
		var p CommercialPromotion
		var discount int64
		var total, account *int64
		if err = rows.Scan(&p.ID, &p.Revision, &promoVariant, &promoPayable, &p.Kind, &discount, &p.Audience, &total, &account, &p.StartsAt, &p.EndsAt); err != nil {
			rows.Close()
			return fail(err)
		}
		p.OfferID, p.OfferRevision, p.Published = o.ID, o.Revision, true
		if p.Kind == CommercialPercentBPS {
			p.BasisPoints = discount
		} else {
			p.AmountRial = Rial(discount)
		}
		if total != nil {
			p.TotalLimit = *total
		}
		if account != nil {
			p.AccountLimit = *account
		}
		promotions = append(promotions, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return fail(err)
	}
	if len(promotions) > 1 {
		return fail(ErrCommercialConflict)
	}
	if len(promotions) == 1 {
		p := promotions[0]
		effective, err := p.effectivePrice(o, floor)
		if err != nil {
			return fail(err)
		}
		if effective != Rial(promoPayable) {
			return fail(ErrCommercialTerms)
		}
		// Count across all revisions of the stable promotion. Unknown/missing or
		// ambiguous payment evidence remains consumed. Only exact definitive failed
		// order + provider payment, without capture, can release capacity.
		err = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE r.provider_id=$2) FROM subscription_promotion_reservations r WHERE r.promotion_id=$1
  AND NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id AND p.realm='provider' AND p.actor_id=o.provider_id AND p.purpose='subscription' AND p.amount=o.price_rial
  WHERE o.id=r.order_id AND o.provider_id=r.provider_id AND o.state='failed' AND p.state='failed' AND p.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=o.id))`, p.ID, providerID).Scan(&eligibility.TotalUsed, &eligibility.AccountUsed)
		if err != nil {
			return fail(err)
		}
	}
	quote, err := ResolveCommercialQuote(o, promotions, at, eligibility, floor)
	if err != nil {
		return fail(err)
	}
	variant := baseVariant
	if quote.PromotionID != "" {
		variant = promoVariant
	}
	if variant == "" || baseVariant == "" {
		return fail(ErrCommercialTerms)
	}
	return CommercialResolvedQuote{Quote: quote, BaseVariantID: baseVariant, VariantID: variant, At: at}, nil
}

// DynamicSalesOpenTx keeps the private admission switch and existing payment
// controls independent. Both are locked until completion of the new order.
func DynamicSalesOpenTx(ctx context.Context, tx pgx.Tx) (bool, error) {
	var singleton bool
	err := tx.QueryRow(ctx, `SELECT singleton FROM subscription_controls WHERE singleton FOR SHARE`).Scan(&singleton)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var flag bool
	err = tx.QueryRow(ctx, `SELECT enabled FROM subscription_dynamic_admission WHERE singleton FOR SHARE`).Scan(&flag)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !flag {
		return false, nil
	}
	enabled, catalogue, version, policy, err := readControls(ctx, tx)
	return enabled && catalogue == DynamicCatalogueVersion && version == ProPolicyVersion && policy.AdmitPurchase(true) == nil && policy.Commission && policy.VisualRelease, err
}

// ValidateDynamicOrderTx verifies the historical immutable order evidence.
// Publication, eligibility, sale controls and current price are deliberately not
// consulted after order admission; verified payment recovery never reprices.
func ValidateDynamicOrderTx(ctx context.Context, tx pgx.Tx, id string) error {
	var valid bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_orders o JOIN subscription_commercial_orders x ON x.order_id=o.id
 JOIN subscription_offers f ON (f.catalogue_version,f.offer_id)=(o.catalogue_version,o.offer_id)
 WHERE o.id=$1 AND o.catalogue_version='dynamic-pro-v1' AND x.epoch=o.catalogue_version AND x.variant_id=o.offer_id AND x.payable_rial=o.price_rial
 AND f.plan='pro' AND f.paid_months=x.paid_months AND f.price_rial=o.price_rial AND x.policy_version=o.policy_version AND x.commission_basis_points=9000
 AND o.granted_bonus_months=0 AND o.campaign_snapshot='{}'::jsonb AND o.offer_snapshot=jsonb_build_object('id',f.offer_id,'catalogue_version',f.catalogue_version,'plan',f.plan,'paid_months',f.paid_months,'price_rial',f.price_rial::text,'potential_first_purchase_bonus_months',0)
 AND ((x.promotion_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id)) OR (x.promotion_id IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id AND r.provider_id=o.provider_id AND r.promotion_id=x.promotion_id AND r.promotion_revision=x.promotion_revision))))`, id).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return ErrPurchase
	}
	return nil
}
