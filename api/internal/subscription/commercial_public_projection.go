package subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const CommercialPublicProjectionSQL = `SELECT visible,terms FROM subscription_public_catalogue_projection()`

type CommercialProjectionQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type publicProjectionInput struct {
	ID          string     `json:"id"`
	Revision    int64      `json:"revision"`
	Variant     string     `json:"variant"`
	Plan        Plan       `json:"plan"`
	Months      int        `json:"months"`
	Base        Rial       `json:"base_rial"`
	Payable     Rial       `json:"payable_rial"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Recommended bool       `json:"recommended"`
	Label       string     `json:"promotion_label"`
	Ends        *time.Time `json:"promotion_ends_at"`
}

// ReadCommercialPublicProjection reads one fixed SQL projection. A false
// marker is authoritative legacy display; absence, overflow, malformed rows
// or unavailable capability are errors, never a successful legacy fallback.
// No new sale is advertised: this projection carries no account or gateway
// admission evidence.
func ReadCommercialPublicProjection(ctx context.Context, q CommercialProjectionQuerier, floor Rial) (bool, CommercialPublicCatalogue, error) {
	var visible bool
	var raw []byte
	if !validCommercialFloor(floor) {
		return false, CommercialPublicCatalogue{}, ErrCommercialTerms
	}
	if e := q.QueryRow(ctx, CommercialPublicProjectionSQL).Scan(&visible, &raw); e != nil {
		return false, CommercialPublicCatalogue{}, e
	}
	if len(raw) > 1024*1024 {
		return false, CommercialPublicCatalogue{}, ErrCommercialTerms
	}
	var envelope struct {
		AsOf              time.Time         `json:"as_of"`
		NextKnownChangeAt *time.Time        `json:"next_known_change_at"`
		Rows              []json.RawMessage `json:"rows"`
	}
	if !exactProjectionFields(raw, []string{"as_of", "next_known_change_at", "rows"}, map[string]bool{"next_known_change_at": true}) || json.Unmarshal(raw, &envelope) != nil || envelope.Rows == nil || !validCommercialTime(envelope.AsOf) || (envelope.NextKnownChangeAt != nil && (!validCommercialTime(*envelope.NextKnownChangeAt) || !envelope.NextKnownChangeAt.After(envelope.AsOf))) {
		return false, CommercialPublicCatalogue{}, ErrCommercialTerms
	}
	in := envelope.Rows
	if !visible {
		if len(in) != 0 || envelope.NextKnownChangeAt != nil {
			return false, CommercialPublicCatalogue{}, ErrCommercialTerms
		}
		return false, CommercialPublicCatalogue{}, nil
	}
	if len(in) > 100 {
		return false, CommercialPublicCatalogue{}, fmt.Errorf("%w: public catalogue exceeds bound", ErrCommercialTerms)
	}
	rows := make([]commercialPublicInput, 0, len(in))
	for _, rawRow := range in {
		if !exactProjectionFields(rawRow, []string{"id", "revision", "variant", "plan", "months", "base_rial", "payable_rial", "name", "description", "recommended", "promotion_label", "promotion_ends_at"}, map[string]bool{"promotion_ends_at": true}) {
			return false, CommercialPublicCatalogue{}, ErrCommercialTerms
		}

		var r publicProjectionInput
		if e := json.Unmarshal(rawRow, &r); e != nil {
			return false, CommercialPublicCatalogue{}, ErrCommercialTerms
		}
		if r.Revision < 1 || (r.Ends != nil && (!r.Ends.After(envelope.AsOf) || envelope.NextKnownChangeAt == nil || envelope.NextKnownChangeAt.After(*r.Ends))) {
			return false, CommercialPublicCatalogue{}, ErrCommercialTerms
		}
		rows = append(rows, commercialPublicInput{revision: r.Revision, term: CommercialPublicTerm{ID: r.ID, OfferRevision: r.Variant, Plan: r.Plan, PaidMonths: r.Months, BasePriceRial: r.Base, PriceRial: r.Payable, DisplayName: r.Name, Description: r.Description, Recommended: r.Recommended, PromotionLabel: r.Label, PromotionEndsAt: r.Ends}})
	}
	out, e := validateCommercialPublicInputs(rows, floor)
	if e != nil {
		return false, CommercialPublicCatalogue{}, e
	}
	asof := envelope.AsOf.UTC()
	out.AsOf = &asof
	if envelope.NextKnownChangeAt != nil {
		next := envelope.NextKnownChangeAt.UTC()
		out.NextKnownChangeAt = &next
	}
	return true, out, nil
}
