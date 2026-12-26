package subscription

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// CommercialPublicTerm is the bounded customer-facing pricing projection. The
// opaque variant ID identifies the immutable effective price, not a mutable row.
// This staged preview always reports sales closed; the future purchase adapter
// must independently authorize the account and validate the same quote.
type CommercialPublicTerm struct {
	ID                    string     `json:"id"`
	OfferRevision         string     `json:"offer_revision"`
	Plan                  Plan       `json:"plan"`
	PaidMonths            int        `json:"paid_months"`
	PriceRial             Rial       `json:"price_rial"`
	BasePriceRial         Rial       `json:"base_price_rial"`
	DisplayName           string     `json:"display_name"`
	Description           string     `json:"description"`
	Recommended           bool       `json:"recommended"`
	DiscountPercent       int64      `json:"discount_percent"`
	ComparisonPriceRial   Rial       `json:"comparison_price_rial"`
	ComparisonKind        string     `json:"comparison_kind"`
	MonthlyEquivalentRial Rial       `json:"monthly_equivalent_rial"`
	SavingsRial           Rial       `json:"savings_rial"`
	PromotionLabel        string     `json:"promotion_label,omitempty"`
	PromotionEndsAt       *time.Time `json:"promotion_ends_at,omitempty"`
	SalesAvailable        bool       `json:"sales_available"`
}

type CommercialPublicCatalogue struct {
	CatalogueVersion  string                 `json:"catalogue_version"`
	SalesEnabled      bool                   `json:"sales_enabled"`
	Terms             []CommercialPublicTerm `json:"terms"`
	AsOf              *time.Time             `json:"as_of,omitempty"`
	NextKnownChangeAt *time.Time             `json:"next_known_change_at"`
}

type commercialPreviewQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// ReadCommercialPublicPreview reads only current published active terms and
// unrestricted, currently effective promotions. Private draft fields, capacity
// counters, and account eligibility are never in the response. No owner fallback:
// the caller supplies the authorized connection; 089 has no public runtime grants.
// This is an isolated read adapter proof, not a production route registration.
func ReadCommercialPublicPreview(ctx context.Context, q commercialPreviewQuerier, floor Rial) (CommercialPublicCatalogue, error) {
	if !validCommercialFloor(floor) {
		return CommercialPublicCatalogue{}, ErrCommercialTerms
	}
	rows, err := q.Query(ctx, `WITH instant AS (SELECT statement_timestamp() AS n)
 SELECT logical.id,revision.revision,COALESCE(promo.variant_id,published.variant_id),revision.plan,revision.paid_months,
        revision.base_price_rial,COALESCE(promo.payable_rial,revision.base_price_rial),revision.name,revision.description,revision.recommended,
        COALESCE(promo.label,''),promo.ends_at
 FROM subscription_commercial_offers logical CROSS JOIN instant
 JOIN subscription_commercial_publications published ON published.offer_id=logical.id AND published.revision=(CASE WHEN logical.scheduled_starts_at<=instant.n THEN logical.scheduled_revision ELSE logical.current_revision END)
 JOIN subscription_commercial_revisions revision ON revision.offer_id=published.offer_id AND revision.revision=published.revision
 LEFT JOIN LATERAL (
   SELECT pp.variant_id,pp.payable_rial,pr.label,pr.ends_at
   FROM subscription_commercial_promotion_publications pp
   JOIN subscription_commercial_promotion_revisions pr ON pr.promotion_id=pp.promotion_id AND pr.revision=pp.revision
   WHERE pp.offer_id=logical.id AND pp.offer_revision=(CASE WHEN logical.scheduled_starts_at<=instant.n THEN logical.scheduled_revision ELSE logical.current_revision END) AND pp.state='published'
     AND pr.starts_at<=instant.n AND pr.ends_at>instant.n AND pr.eligibility='all'
     AND pr.total_limit IS NULL AND pr.per_account_limit IS NULL
 ) promo ON true
 WHERE logical.state='active' AND revision.starts_at<=instant.n AND (revision.ends_at IS NULL OR revision.ends_at>instant.n)
 ORDER BY revision.display_priority,logical.id`)
	if err != nil {
		return CommercialPublicCatalogue{}, err
	}
	defer rows.Close()
	var inputs []commercialPublicInput
	for rows.Next() {
		var t CommercialPublicTerm
		var revision int64
		var base, payable int64
		if err = rows.Scan(&t.ID, &revision, &t.OfferRevision, &t.Plan, &t.PaidMonths, &base, &payable, &t.DisplayName, &t.Description, &t.Recommended, &t.PromotionLabel, &t.PromotionEndsAt); err != nil {
			return CommercialPublicCatalogue{}, err
		}
		t.BasePriceRial, t.PriceRial = Rial(base), Rial(payable)
		inputs = append(inputs, commercialPublicInput{term: t, revision: revision})
		if len(inputs) > 100 {
			return CommercialPublicCatalogue{}, ErrCommercialTerms
		}
	}
	if err = rows.Err(); err != nil {
		return CommercialPublicCatalogue{}, err
	}
	return validateCommercialPublicInputs(inputs, floor)
}

type commercialPublicInput struct {
	term     CommercialPublicTerm
	revision int64
}

func validateCommercialPublicInputs(inputs []commercialPublicInput, floor Rial) (CommercialPublicCatalogue, error) {
	out := CommercialPublicCatalogue{CatalogueVersion: DynamicCatalogueVersion, Terms: []CommercialPublicTerm{}}
	if !validCommercialFloor(floor) || len(inputs) > 100 {
		return CommercialPublicCatalogue{}, ErrCommercialTerms
	}
	seen := map[string]bool{}
	basic := 0
	var monthly Rial
	for _, input := range inputs {
		t, revision := input.term, input.revision
		if seen[t.ID] || t.OfferRevision == "" || t.DisplayName == "" || t.PriceRial > t.BasePriceRial {
			return CommercialPublicCatalogue{}, ErrCommercialTerms
		}
		seen[t.ID] = true
		if t.PromotionEndsAt != nil {
			stamp := t.PromotionEndsAt.UTC()
			t.PromotionEndsAt = &stamp
		}
		if t.Plan == Basic {
			if t.ID != "basic-free" || revision != 1 || t.OfferRevision != "basic-free-r1" || t.Recommended || t.PaidMonths != 0 || t.PriceRial != 0 || t.BasePriceRial != 0 || t.PromotionLabel != "" || t.PromotionEndsAt != nil {
				return CommercialPublicCatalogue{}, ErrCommercialTerms
			}
			basic++
		} else {
			r := CommercialOfferRevision{ID: t.ID, Revision: revision, CatalogueVersion: DynamicCatalogueVersion, Plan: t.Plan, Months: t.PaidMonths, BasePrice: t.BasePriceRial}
			if r.Validate(floor) != nil || !validCommercialPrice(t.PriceRial, floor) || (t.PromotionLabel == "") != (t.PromotionEndsAt == nil) {
				return CommercialPublicCatalogue{}, ErrCommercialTerms
			}
			if t.PromotionLabel == "" && (t.OfferRevision != fmt.Sprintf("%s-r%d", t.ID, revision) || t.PriceRial != t.BasePriceRial) {
				return CommercialPublicCatalogue{}, ErrCommercialTerms
			}
			if t.PromotionLabel != "" && (!strings.HasPrefix(t.OfferRevision, "promo-") || t.PriceRial >= t.BasePriceRial) {
				return CommercialPublicCatalogue{}, ErrCommercialTerms
			}
			t.MonthlyEquivalentRial = Rial((int64(t.PriceRial/10)+int64(t.PaidMonths/2))/int64(t.PaidMonths)) * 10
			if t.ID == "pro-monthly" && t.PaidMonths == 1 {
				monthly = t.PriceRial
			}
		}
		t.ComparisonKind = "regular"
		t.ComparisonPriceRial = t.BasePriceRial
		out.Terms = append(out.Terms, t)
	}
	if basic != 1 {
		return CommercialPublicCatalogue{}, fmt.Errorf("%w: current Basic publication unavailable", ErrCommercialTerms)
	}
	for i := range out.Terms {
		t := &out.Terms[i]
		if t.PaidMonths == 12 && monthly > 0 && monthly*12 > t.PriceRial {
			t.ComparisonKind = "annualized_monthly"
			t.ComparisonPriceRial = monthly * 12
		}
		t.SavingsRial = t.ComparisonPriceRial - t.PriceRial
		if t.ComparisonPriceRial > 0 {
			t.DiscountPercent = int64(t.SavingsRial) * 100 / int64(t.ComparisonPriceRial)
		}
	}
	return out, nil
}
