package money

import (
	"errors"
	"math"
	"testing"
)

func TestCompletedExactSettlementOffer(t *testing.T) {
	ready := exactSettlementSnapshot{status: "completed", paymentMode: "none", requested: true, version: 5, total: 5_000_000}
	available := exactSettlementAvailability{gateway: true, refunds: true, minimumGateway: 10_000, walletAvailable: 5_000_000}
	tests := []struct {
		name   string
		mutate func(*exactSettlementSnapshot, *exactSettlementAvailability)
		want   exactSettlementOffer
		err    error
	}{
		{"full after service", func(*exactSettlementSnapshot, *exactSettlementAvailability) {}, exactSettlementOffer{5_000_000, true, true}, nil},
		{"subtract applied deposit and cash", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) {
			s.online, s.cash = 1_500_000, 250_000
		}, exactSettlementOffer{3_250_000, true, true}, nil},
		{"whole wallet only below gateway minimum", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.cash = 4_999_900 }, exactSettlementOffer{100, true, false}, nil},
		{"odd rial never rounded", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.cash = 4_900_001 }, exactSettlementOffer{99_999, false, false}, nil},
		{"gateway off if refunds unavailable", func(_ *exactSettlementSnapshot, a *exactSettlementAvailability) { a.refunds = false }, exactSettlementOffer{5_000_000, true, false}, nil},
		{"no wallet split", func(_ *exactSettlementSnapshot, a *exactSettlementAvailability) { a.walletAvailable = 2_500_000 }, exactSettlementOffer{5_000_000, false, true}, nil},
		{"valid original quote above per-payment cap", func(s *exactSettlementSnapshot, a *exactSettlementAvailability) {
			s.total, s.online, a.walletAvailable = MaxAmount+1_000_000_000, 5_000_000_000, MaxAmount
		}, exactSettlementOffer{6_000_000_000, true, true}, nil},
		{"due at exact per-payment cap", func(s *exactSettlementSnapshot, a *exactSettlementAvailability) {
			s.total, a.walletAvailable = MaxAmount, MaxAmount
		}, exactSettlementOffer{MaxAmount, true, true}, nil},
		{"over-limit balance displayed but not charged", func(s *exactSettlementSnapshot, a *exactSettlementAvailability) {
			s.total, a.walletAvailable = MaxAmount+10, MaxAmount+10
		}, exactSettlementOffer{MaxAmount + 10, false, false}, nil},
		{"pending attempt", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.pending = true }, exactSettlementOffer{}, ErrConflict},
		{"no request", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.requested = false }, exactSettlementOffer{}, ErrConflict},
		{"before completion", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.status = "in_progress" }, exactSettlementOffer{}, ErrConflict},
		{"legacy mock payment row", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.paymentMode = "mock" }, exactSettlementOffer{}, ErrConflict},
		{"free completed service is not payable", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) {
			s.total = 0
		}, exactSettlementOffer{}, ErrConflict},
		{"already paid", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) { s.cash = s.total }, exactSettlementOffer{}, ErrConflict},
		{"invalid allocation overflow guard", func(s *exactSettlementSnapshot, _ *exactSettlementAvailability) {
			s.cash, s.online = math.MaxInt64, s.total
		}, exactSettlementOffer{}, ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, a := ready, available
			tc.mutate(&s, &a)
			got, err := completedSettlementOffer(s, a)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %+v (%v), want %+v (%v)", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestSelectExactSettlementRequiresFreshConsent(t *testing.T) {
	s := exactSettlementSnapshot{status: "completed", paymentMode: "wallet", requested: true, version: 5, total: 5_000_000, online: 1_500_000}
	a := exactSettlementAvailability{gateway: true, refunds: true, minimumGateway: 1000, walletAvailable: 3_500_000}
	for _, method := range []exactSettlementMethod{exactGateway, exactWallet} {
		if got, err := selectExactSettlement(s, a, 5, 3_500_000, method); got != 3_500_000 || err != nil {
			t.Fatalf("exact amount rejected: %d (%v)", got, err)
		}
		if _, err := selectExactSettlement(s, a, 4, 3_500_000, method); !errors.Is(err, ErrConflict) {
			t.Fatalf("accepted stale version: %v", err)
		}
		if _, err := selectExactSettlement(s, a, 5, 3_500_010, method); !errors.Is(err, ErrConflict) {
			t.Fatalf("accepted a different amount: %v", err)
		}
	}
	if _, err := selectExactSettlement(s, a, 5, 3_500_000, "split"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("accepted unsupported settlement method: %v", err)
	}
	s.total, s.online, a.walletAvailable = MaxAmount+10, 0, MaxAmount+10
	if _, err := selectExactSettlement(s, a, 5, MaxAmount+10, exactWallet); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("accepted an amount above the per-payment cap: %v", err)
	}
	s.total, s.online = 5_000_000, 1_500_000
	s.cash = 3_499_950
	if _, err := selectExactSettlement(s, a, 5, 50, exactGateway); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("accepted an amount below the exact gateway minimum: %v", err)
	}
}
