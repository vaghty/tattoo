package subscription

import (
	"errors"
	"math"
	"math/big"
	"testing"
)

func TestCommissionHalfUpWholeTomanAndOverflowBoundaries(t *testing.T) {
	for _, tc := range []struct{ base, want Rial }{
		{0, 0}, {1, 0}, {5, 0}, {6, 10}, {10, 10}, {49, 40}, {50, 50},
		{55, 50}, {99, 90}, {100, 90}, {150, 140}, {3300000, 2970000},
	} {
		got, err := FirstSubscriptionCommission(tc.base)
		if err != nil || got != tc.want || got%10 != 0 {
			t.Fatalf("commission(%s): %s, %v; want %s", tc.base, got, err, tc.want)
		}
	}
	// Independently use arbitrary-precision rational arithmetic as the oracle
	// at int64 extremes, where multiplying the eligible base first overflows.
	for _, base := range []Rial{math.MaxInt64, math.MaxInt64 - 1, math.MaxInt64 - 50, math.MaxInt64 / 2} {
		n := big.NewInt(int64(base))
		n.Mul(n, big.NewInt(9))
		n.Add(n, big.NewInt(50))
		n.Quo(n, big.NewInt(100))
		n.Mul(n, big.NewInt(10))
		got, err := FirstSubscriptionCommission(base)
		if err != nil || int64(got) != n.Int64() || got < 0 {
			t.Fatalf("overflow at %s: %s, %v; want %s", base, got, err, n)
		}
	}
}

func TestCumulativeRefundsPreserveRoundedCommissionEntitlement(t *testing.T) {
	// A 100-Rial eligible base earns 90 Rial. Refunding 5 Rial leaves 95,
	// still earning 90 Rial; another 5 leaves 90 and earning 80 Rial. Treating
	// each refund as an isolated 5-Rial commission would wrongly reverse zero.
	first, err := AdjustCommissionForRefund(100, 5, 0)
	if err != nil || first.AdditionalReversalRial != 0 || first.RemainingCommissionRial != 90 {
		t.Fatalf("wrong first refund: %+v, %v", first, err)
	}
	second, err := AdjustCommissionForRefund(100, 10, first.CumulativeReversalRial)
	if err != nil || second.AdditionalReversalRial != 10 || second.RemainingCommissionRial != 80 || second.CumulativeReversalRial != 10 {
		t.Fatalf("split refund lost rounding remainder: %+v, %v", second, err)
	}
	replay, err := AdjustCommissionForRefund(100, 10, second.CumulativeReversalRial)
	if err != nil || replay.AdditionalReversalRial != 0 {
		t.Fatalf("refund replay created duplicate reversal: %+v, %v", replay, err)
	}
	final, err := AdjustCommissionForRefund(100, 100, second.CumulativeReversalRial)
	if err != nil || final.AdditionalReversalRial != 80 || final.CumulativeReversalRial != 90 || final.RemainingCommissionRial != 0 {
		t.Fatalf("full refund failed to reverse original exactly: %+v, %v", final, err)
	}
	for _, args := range [][3]Rial{{-1, 0, 0}, {100, -1, 0}, {100, 101, 0}, {100, 10, -1}, {100, 10, 1}, {100, 10, 20}} {
		if _, err := AdjustCommissionForRefund(args[0], args[1], args[2]); !errors.Is(err, ErrAmount) {
			t.Fatalf("invalid refund accepted: %v, %v", args, err)
		}
	}
}
