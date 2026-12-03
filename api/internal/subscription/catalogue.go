package subscription

import (
	"errors"
	"fmt"
)

// CatalogueVersion identifies this founder-approved price snapshot. Later price
// changes must not rewrite a purchase that already references this version.
const catalogueV1 = "basic-2026-11-14-v1"
const CatalogueVersion = catalogueV1

type Plan string

const (
	Basic Plan = "basic"
	Pro   Plan = "pro"
)

var ErrOffer = errors.New("subscription.offer_unavailable")

type Offer struct {
	ID                                string `json:"id"`
	CatalogueVersion                  string `json:"catalogue_version"`
	Plan                              Plan   `json:"plan"`
	PaidMonths                        int    `json:"paid_months"`
	PriceRial                         Rial   `json:"price_rial"`
	PotentialFirstPurchaseBonusMonths int    `json:"potential_first_purchase_bonus_months"`
}

// LaunchCatalogueVersion identifies the November 21 Basic/Pro price terms.
const LaunchCatalogueVersion = "basic-pro-2026-11-21-v1"

// LaunchCatalogue describes Basic's indefinite free access (zero billed
// months) and one prepaid month of Pro. Admission to checkout and historical
// order validation use their own approved catalogue until rollout.
func LaunchCatalogue() []Offer {
	return []Offer{
		{ID: "basic-free", CatalogueVersion: LaunchCatalogueVersion, Plan: Basic},
		{ID: "pro-monthly-v1", CatalogueVersion: LaunchCatalogueVersion, Plan: Pro, PaidMonths: 1, PriceRial: 9900000},
	}
}

// ProCatalogueVersion freezes the six-term online Pro rollout.
const ProCatalogueVersion = "basic-pro-2026-12-03-v1"
const ProPolicyVersion = "pro-commerce-2026-12-03-v1"
const proMonthlyPriceRial Rial = 9900000

func ProCatalogue() []Offer {
	offers := []Offer{{ID: "basic-free", CatalogueVersion: ProCatalogueVersion, Plan: Basic}}
	for _, months := range []int{1, 3, 6, 9, 12, 24} {
		offers = append(offers, Offer{
			ID: fmt.Sprintf("pro-%dm-v1", months), CatalogueVersion: ProCatalogueVersion,
			Plan: Pro, PaidMonths: months, PriceRial: Rial(months) * proMonthlyPriceRial,
		})
	}
	return offers
}

func ProOfferByID(id string) (Offer, error) {
	for _, offer := range ProCatalogue() {
		if offer.ID == id && offer.Plan == Pro {
			return offer, nil
		}
	}
	return Offer{}, ErrOffer
}

func allowedProMonths(months int) bool {
	switch months {
	case 1, 3, 6, 9, 12, 24:
		return true
	default:
		return false
	}
}

// Catalogue returns independent values; callers cannot mutate future reads.
// The potential campaign bonus is extra subscription months, never money or
// SMS credit. Listing it does not approve a campaign or grant it on an invoice.
func Catalogue() []Offer {
	return archivedCatalogueV1()
}

// This version is frozen independently of whichever catalogue is active later.
// Add a new version for repricing; retain this one for old invoice verification.
func archivedCatalogueV1() []Offer {
	return []Offer{
		{"basic-1m", catalogueV1, Basic, 1, 3300000, 1},
		{"basic-3m", catalogueV1, Basic, 3, 9900000, 3},
		{"basic-6m", catalogueV1, Basic, 6, 19800000, 6},
		{"basic-12m", catalogueV1, Basic, 12, 39600000, 12},
	}
}

func FindOffer(plan Plan, months int) (Offer, error) {
	for _, offer := range Catalogue() {
		if offer.Plan == plan && offer.PaidMonths == months {
			return offer, nil
		}
	}
	return Offer{}, ErrOffer
}

func OfferByID(id string) (Offer, error) {
	for _, offer := range Catalogue() {
		if offer.ID == id {
			return offer, nil
		}
	}
	return Offer{}, ErrOffer
}

// ValidateOfferSnapshot uses a frozen version registry, not the active sales
// catalogue. Historic purchases must survive offer removal and future repricing.
func ValidateOfferSnapshot(o Offer) error {
	var archived []Offer
	switch o.CatalogueVersion {
	case catalogueV1:
		archived = archivedCatalogueV1()
	case LaunchCatalogueVersion:
		archived = LaunchCatalogue()
	case ProCatalogueVersion:
		archived = ProCatalogue()
	default:
		return ErrOffer
	}
	for _, expected := range archived {
		if o == expected {
			return nil
		}
	}
	return ErrOffer
}

// FirstSubscriptionCommission calculates the fixed 90% rate on the eligible
// amount actually collected after discounts, excluding tax. Qualification and
// captured-amount validation are separate from this exact arithmetic function.
// Booking payments, renewals, wallet topups and SMS purchases are not eligible.
func FirstSubscriptionCommission(eligibleBase Rial) (Rial, error) {
	if eligibleBase < 0 {
		return 0, ErrAmount
	}
	// 9000bps, rounded half-up to a whole Toman: floor((base*9+50)/100)
	// Toman. Split quotient/remainder so even MaxInt64 Rial cannot overflow.
	toman := eligibleBase/100*9 + (eligibleBase%100*9+50)/100
	return toman * 10, nil
}
