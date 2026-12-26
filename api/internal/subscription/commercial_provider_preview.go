package subscription

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

const CommercialProviderProjectionSQL = `SELECT projection FROM subscription_provider_quote_projection($1,$2,$3)`

var ErrCommercialProviderPreview = errors.New("commercial provider quote unavailable")

// ValidCommercialProviderOfferID validates the stable logical offer ID.
func ValidCommercialProviderOfferID(id string) bool { return commercialID(id) }

// A bounded own-account preview only. In particular SalesAvailable is false:
// a read snapshot does not reserve a promotion or certify checkout admission.
type CommercialProviderPreview struct {
	State          string                         `json:"state"`
	AsOf           time.Time                      `json:"as_of"`
	Offer          *CommercialProviderPreviewTerm `json:"offer"`
	SalesAvailable bool                           `json:"sales_available"`
}
type CommercialProviderPreviewTerm struct {
	ID               string     `json:"id"`
	OfferRevision    string     `json:"offer_revision"`
	CatalogueVersion string     `json:"catalogue_version"`
	BaseRevision     int64      `json:"base_revision"`
	Plan             Plan       `json:"plan"`
	PaidMonths       int        `json:"paid_months"`
	BasePriceRial    Rial       `json:"base_price_rial"`
	PriceRial        Rial       `json:"price_rial"`
	DisplayName      string     `json:"display_name"`
	Description      string     `json:"description"`
	Recommended      bool       `json:"recommended"`
	PromotionLabel   string     `json:"promotion_label,omitempty"`
	PromotionEndsAt  *time.Time `json:"promotion_ends_at,omitempty"`
}
type providerProjectionInput struct {
	ID                string                   `json:"id"`
	Revision          int64                    `json:"revision"`
	BaseVariant       string                   `json:"base_variant"`
	Variant           string                   `json:"variant"`
	Epoch             string                   `json:"epoch"`
	Plan              Plan                     `json:"plan"`
	Months            int                      `json:"months"`
	Base              Rial                     `json:"base_rial"`
	Payable           Rial                     `json:"payable_rial"`
	Name              string                   `json:"name"`
	Description       string                   `json:"description"`
	Recommended       bool                     `json:"recommended"`
	PromotionID       *string                  `json:"promotion_id"`
	PromotionRevision *int64                   `json:"promotion_revision"`
	PromotionKind     *CommercialPromotionKind `json:"promotion_kind"`
	PromotionDiscount *string                  `json:"promotion_discount_value"`
	PromotionLabel    *string                  `json:"promotion_label"`
	PromotionStarts   *time.Time               `json:"promotion_starts_at"`
	PromotionEnds     *time.Time               `json:"promotion_ends_at"`
}

func exactProjectionFields(raw []byte, required []string, nullable map[string]bool) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	tok, e := d.Token()
	if e != nil || tok != json.Delim('{') {
		return false
	}
	keys := map[string]json.RawMessage{}
	for d.More() {
		k, e := d.Token()
		key, ok := k.(string)
		if e != nil || !ok {
			return false
		}
		if _, duplicate := keys[key]; duplicate {
			return false
		}
		var v json.RawMessage
		if e = d.Decode(&v); e != nil {
			return false
		}
		keys[key] = v
	}
	tok, e = d.Token()
	if e != nil || tok != json.Delim('}') || len(keys) != len(required) {
		return false
	}
	if _, e = d.Token(); e != io.EOF {
		return false
	}
	for _, k := range required {
		v, ok := keys[k]
		if !ok || (!nullable[k] && bytes.Equal(v, []byte("null"))) {
			return false
		}
	}
	return true
}

// ReadCommercialProviderPreview uses a separately authorized fixed reader;
// never pass an ordinary application pool as a fallback. Only the authenticated
// server's session ID and cookie are accepted locally; the database receives a
// SHA-256 digest and checks the same live provider session/own business. Neither
// customer nor provider identifier is selected by the request. This is staged
// capability code, not an enabled runtime endpoint.
func ReadCommercialProviderPreview(ctx context.Context, reader CommercialProjectionQuerier, sessionID, access, offerID string, floor Rial) (CommercialProviderPreview, error) {
	fail := func() (CommercialProviderPreview, error) {
		return CommercialProviderPreview{}, ErrCommercialProviderPreview
	}
	if reader == nil || len(sessionID) == 0 || len(sessionID) > 128 || len(access) != 64 || !commercialID(offerID) || !validCommercialFloor(floor) {
		return fail()
	}
	digest := sha256.Sum256([]byte(access))
	var raw []byte
	if e := reader.QueryRow(ctx, CommercialProviderProjectionSQL, sessionID, digest[:], offerID).Scan(&raw); e != nil || len(raw) > 16*1024 {
		return fail()
	}
	if !exactProjectionFields(raw, []string{"state", "as_of", "offer"}, map[string]bool{"offer": true}) {
		return fail()
	}
	var root struct {
		State string          `json:"state"`
		AsOf  time.Time       `json:"as_of"`
		Offer json.RawMessage `json:"offer"`
	}
	if e := json.Unmarshal(raw, &root); e != nil || !validCommercialTime(root.AsOf) {
		return fail()
	}
	out := CommercialProviderPreview{State: root.State, AsOf: root.AsOf.UTC()}
	switch root.State {
	case "closed", "unavailable":
		if !bytes.Equal(root.Offer, []byte("null")) {
			return fail()
		}
		return out, nil
	case "quoted":
	default:
		return fail()
	}
	promoFields := []string{"promotion_id", "promotion_revision", "promotion_kind", "promotion_discount_value", "promotion_label", "promotion_starts_at", "promotion_ends_at"}
	keys := append([]string{"id", "revision", "base_variant", "variant", "epoch", "plan", "months", "base_rial", "payable_rial", "name", "description", "recommended"}, promoFields...)
	nullable := map[string]bool{}
	for _, k := range promoFields {
		nullable[k] = true
	}
	if !exactProjectionFields(root.Offer, keys, nullable) {
		return fail()
	}
	var v providerProjectionInput
	if e := json.Unmarshal(root.Offer, &v); e != nil {
		return fail()
	}
	base := CommercialOfferRevision{ID: v.ID, Revision: v.Revision, CatalogueVersion: v.Epoch, Plan: v.Plan, Months: v.Months, BasePrice: v.Base}
	if v.ID != offerID || base.Validate(floor) != nil || v.BaseVariant != fmt.Sprintf("%s-r%d", v.ID, v.Revision) || v.Name == "" || !validCommercialPrice(v.Payable, floor) || v.Payable > v.Base {
		return fail()
	}
	t := &CommercialProviderPreviewTerm{ID: v.ID, OfferRevision: v.Variant, CatalogueVersion: v.Epoch, BaseRevision: v.Revision, Plan: v.Plan, PaidMonths: v.Months, BasePriceRial: v.Base, PriceRial: v.Payable, DisplayName: v.Name, Description: v.Description, Recommended: v.Recommended}
	if v.PromotionID == nil {
		if v.PromotionRevision != nil || v.PromotionKind != nil || v.PromotionDiscount != nil || v.PromotionLabel != nil || v.PromotionStarts != nil || v.PromotionEnds != nil || v.Variant != v.BaseVariant || v.Payable != v.Base {
			return fail()
		}
	} else {
		if v.PromotionRevision == nil || v.PromotionKind == nil || v.PromotionDiscount == nil || v.PromotionLabel == nil || v.PromotionStarts == nil || v.PromotionEnds == nil || *v.PromotionLabel == "" || v.Variant != fmt.Sprintf("promo-%s-r%d", *v.PromotionID, *v.PromotionRevision) {
			return fail()
		}
		p := CommercialPromotion{ID: *v.PromotionID, Revision: *v.PromotionRevision, OfferID: v.ID, OfferRevision: v.Revision, Published: true, StartsAt: *v.PromotionStarts, EndsAt: *v.PromotionEnds, Kind: *v.PromotionKind, Audience: CommercialAll}
		value, e := ParseRial(*v.PromotionDiscount)
		if e != nil {
			return fail()
		}
		if p.Kind == CommercialPercentBPS {
			p.BasisPoints = int64(value)
		} else {
			p.AmountRial = value
		}
		expected, e := p.effectivePrice(base, floor)
		if e != nil || expected != v.Payable || v.Payable >= v.Base || out.AsOf.Before(p.StartsAt) || !out.AsOf.Before(p.EndsAt) {
			return fail()
		}
		end := p.EndsAt.UTC()
		t.PromotionEndsAt = &end
		t.PromotionLabel = *v.PromotionLabel
	}
	out.Offer = t
	return out, nil
}
