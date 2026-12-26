package subscription

import (
	"encoding/json"
	"strings"
	"testing"
)

func estimateRial(n Rial) *Rial { return &n }
func TestCommercialEconomics(t *testing.T) {
	for _, tc := range []struct {
		name              string
		input             CommercialEconomicsInput
		costs             CommercialEconomicsCosts
		sale, commission  Rial
		remaining, status string
		known             bool
	}{
		{"monthly unknown", CommercialEconomicsInput{Months: 1, BasePrice: 9900000}, CommercialEconomicsCosts{}, 9900000, 8910000, "990000", "indeterminate", false},
		{"annual explicit fees", CommercialEconomicsInput{Months: 12, BasePrice: 60000000}, CommercialEconomicsCosts{estimateRial(0), estimateRial(1000)}, 60000000, 54000000, "4800000", "nonnegative", true},
		{"discount loss despite unknown gateway", CommercialEconomicsInput{Months: 12, BasePrice: 60000000, Kind: CommercialFixedPrice, AmountRial: 3000000}, CommercialEconomicsCosts{nil, estimateRial(1000)}, 3000000, 2700000, "-900000", "negative", false},
		{"discount fixed amount", CommercialEconomicsInput{Months: 1, BasePrice: 9900000, Kind: CommercialFixedAmount, AmountRial: 1000000}, CommercialEconomicsCosts{}, 8900000, 8010000, "890000", "indeterminate", false},
		{"percentage rounding", CommercialEconomicsInput{Months: 1, BasePrice: 10010, Kind: CommercialPercentBPS, BasisPoints: 5000}, CommercialEconomicsCosts{}, 5010, 4510, "500", "indeterminate", false},
		{"whole toman commission rounding", CommercialEconomicsInput{Months: 1, BasePrice: 10}, CommercialEconomicsCosts{}, 10, 10, "0", "indeterminate", false},
		{"maximum bounded", CommercialEconomicsInput{Months: 24, BasePrice: MaxCommercialPriceRial}, CommercialEconomicsCosts{estimateRial(MaxCommercialPriceRial), estimateRial(MaxCommercialPriceRial)}, MaxCommercialPriceRial, 9000000000, "-24009000000000", "negative", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, e := EstimateCommercialEconomics(tc.input, 10, tc.costs)
			if e != nil || got.SalePriceRial != tc.sale || got.EligibleFirstSale.CommissionRial != tc.commission || got.Direct.CommissionRial != 0 || got.EligibleFirstSale.RemainingBeforeUnknownCostsRial != tc.remaining || got.EligibleFirstSale.MarginStatus != tc.status || (got.EligibleFirstSale.EstimatedContributionRial != nil) != tc.known || got.FullTermSegments != tc.input.Months*100 {
				t.Fatalf("%+v %v", got, e)
			}
			b, e := json.Marshal(got)
			if e != nil || !strings.Contains(string(b), "\"remaining_before_unknown_costs_rial\":\""+tc.remaining+"\"") {
				t.Fatal(string(b), e)
			}
		})
	}
}
func TestCommercialEconomicsRejectsInvalidInputs(t *testing.T) {
	for _, in := range []CommercialEconomicsInput{{Months: 0, BasePrice: 1000}, {Months: 25, BasePrice: 1000}, {Months: 1, BasePrice: 1005}, {Months: 1, BasePrice: 900}, {Months: 1, BasePrice: 1000, Kind: CommercialFixedPrice, AmountRial: 500}, {Months: 1, BasePrice: 1000, AmountRial: 10}, {Months: 1, BasePrice: 1000, Kind: CommercialPercentBPS, BasisPoints: 10000}} {
		if _, e := EstimateCommercialEconomics(in, 1000, CommercialEconomicsCosts{}); e == nil {
			t.Fatalf("accepted %+v", in)
		}
	}
	for _, c := range []CommercialEconomicsCosts{{estimateRial(-1), nil}, {estimateRial(MaxCommercialPriceRial + 1), nil}, {nil, estimateRial(0)}, {nil, estimateRial(MaxCommercialPriceRial + 1)}} {
		if _, e := EstimateCommercialEconomics(CommercialEconomicsInput{Months: 1, BasePrice: 1000}, 1000, c); e == nil {
			t.Fatal("accepted invalid costs")
		}
	}
}
