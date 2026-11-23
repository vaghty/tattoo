package subscription

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestBasicOnlyCatalogueAndMatchingFirstPurchaseBonus(t *testing.T) {
	want := []struct {
		months int
		toman  int64
		share  Rial
	}{{1, 330000, 2970000}, {3, 990000, 8910000}, {6, 1980000, 17820000}, {12, 3960000, 35640000}}
	if len(Catalogue()) != len(want) {
		t.Fatal("unexpected purchasable plan")
	}
	for _, tc := range want {
		offer, err := FindOffer(Basic, tc.months)
		if err != nil {
			t.Fatal(err)
		}
		price, err := offer.PriceRial.Toman()
		if err != nil || price != tc.toman || offer.PotentialFirstPurchaseBonusMonths != tc.months || offer.CatalogueVersion != CatalogueVersion {
			t.Fatalf("wrong %d-month offer: %+v", tc.months, offer)
		}
		share, err := FirstSubscriptionCommission(offer.PriceRial)
		if err != nil || share != tc.share {
			t.Fatalf("wrong first commission: %s, %v", share, err)
		}
		b, err := json.Marshal(offer)
		if err != nil {
			t.Fatal(err)
		}
		var wire map[string]any
		if err := json.Unmarshal(b, &wire); err != nil {
			t.Fatal(err)
		}
		if wire["price_rial"] != offer.PriceRial.String() {
			t.Fatalf("money exposed as JSON number: %s", b)
		}
		if wire["potential_first_purchase_bonus_months"] != float64(tc.months) {
			t.Fatalf("subscription bonus is not integer months: %s", b)
		}
		if _, exists := wire["first_purchase_campaign_bonus_rial"]; exists {
			t.Fatalf("subscription duration exposed as money: %s", b)
		}
	}
	for _, plan := range []Plan{Pro, "enterprise", "", Basic} {
		months := 1
		if plan == Basic {
			months = 2
		}
		if _, err := FindOffer(plan, months); !errors.Is(err, ErrOffer) {
			t.Fatalf("sold unsupported plan %q/%d: %v", plan, months, err)
		}
	}
}

func TestCatalogueMutationCannotChangePriceOrCommission(t *testing.T) {
	items := Catalogue()
	items[0].PriceRial = 10
	items[0].PotentialFirstPurchaseBonusMonths = 99
	if err := ValidateOfferSnapshot(items[0]); !errors.Is(err, ErrOffer) {
		t.Fatalf("tampered offer accepted: %v", err)
	}
	got, err := OfferByID("basic-1m")
	if err != nil || got.PriceRial != 3300000 || got.PotentialFirstPurchaseBonusMonths != 1 {
		t.Fatalf("catalogue mutated through returned slice: %+v, %v", got, err)
	}
}

func TestHistoricalSnapshotValidationUsesFrozenVersion(t *testing.T) {
	for _, archived := range archivedCatalogueV1() {
		if err := ValidateOfferSnapshot(archived); err != nil {
			t.Fatalf("frozen v1 snapshot rejected: %+v, %v", archived, err)
		}
		unknown := archived
		unknown.CatalogueVersion = "unknown-future-version"
		if err := ValidateOfferSnapshot(unknown); !errors.Is(err, ErrOffer) {
			t.Fatalf("unknown snapshot version accepted: %v", err)
		}
	}
}

func TestCommissionUsesActualEligibleCollectedBase(t *testing.T) {
	// The catalogue price is not the commission base when a discount or tax
	// changes the eligible amount actually collected.
	got, err := FirstSubscriptionCommission(3000000)
	if err != nil || got != 2700000 {
		t.Fatalf("commission ignored eligible base: %s, %v", got, err)
	}
	for _, base := range []Rial{-10, -1} {
		if _, err := FirstSubscriptionCommission(base); !errors.Is(err, ErrAmount) {
			t.Fatalf("negative base: %s, %v", base, err)
		}
	}
}

func TestLaunchCataloguePricesAndLegacyIsolation(t *testing.T) {
	want := []Offer{
		{"basic-free", "basic-pro-2026-11-21-v1", Basic, 0, 0, 0},
		{"pro-monthly-v1", "basic-pro-2026-11-21-v1", Pro, 1, 9900000, 0},
	}
	offers := LaunchCatalogue()
	if len(offers) != len(want) {
		t.Fatalf("expected exactly two plans, got %d", len(offers))
	}
	for i, offer := range offers {
		if offer != want[i] {
			t.Errorf("offer %d: got %+v, want %+v", i, offer, want[i])
		}
		if _, err := OfferByID(offer.ID); err == nil {
			t.Errorf("legacy checkout admitted new offer %q", offer.ID)
		}
	}
	offers[1].PriceRial = 0
	if LaunchCatalogue()[1] != want[1] {
		t.Fatal("mutation changed frozen Pro terms")
	}
	legacy := Offer{"basic-1m", "basic-2026-11-14-v1", Basic, 1, 3300000, 1}
	if err := ValidateOfferSnapshot(legacy); err != nil {
		t.Fatalf("historical Basic invoice: %v", err)
	}
}

func TestLaunchCatalogueSnapshotAndInvoiceValidation(t *testing.T) {
	for _, offer := range LaunchCatalogue() {
		if err := ValidateOfferSnapshot(offer); err != nil {
			t.Fatalf("canonical %s snapshot rejected: %v", offer.ID, err)
		}
		invoice := Purchase{ID: "invoice", BusinessID: "business", ProviderID: 1, Offer: offer, State: AwaitingPayment}
		if invoice.valid() != (offer.Plan == Pro) {
			t.Fatalf("unexpected invoice eligibility for %s", offer.ID)
		}
		invoice.Offer.PriceRial += 10
		if invoice.valid() || ValidateOfferSnapshot(invoice.Offer) == nil {
			t.Fatalf("altered %s price accepted", offer.ID)
		}
	}
}
