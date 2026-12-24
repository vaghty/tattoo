package money

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestSubscriptionOnlyCommandPolicyAllowsOnlyExplicitOperations(t *testing.T) {
	for _, tc := range []struct {
		realm, op string
		want      bool
	}{
		{"provider", "subscription.purchase", true},
		{"provider", "sms.contact", true},
		{"provider", "sms.consent:client", true},
		{"provider", "sms.cancel:campaign", true},
		{"customer", "booking.cancel:booking", true},
		{"provider", "sms.send:campaign", false},
		{"provider", "sms.draft:", false},
		{"provider", "sms.future_purchase", false},
		{"provider", "wallet.sms", false},
		{"provider", "money.purchase", false},
		{"customer", "booking.fund:booking", false},
		{"provider", "settlement.cash:booking", false},
		{"provider", "settlement.request:booking", false},
		{"provider", "wallet.withdraw", false},
		{"customer", "wallet.refund", false},
		{"customer", "subscription.purchase", false},
		{"customer", "sms.consent:client", false},
		{"provider", "booking.cancel:booking", false},
		{"admin", "sms.cancel:campaign", false},
		{"admin", "subscription.purchase", false},
		{"provider", "sms.cancel", false},
		{"provider", "sms.contact.injected", false},
	} {
		if got := subscriptionOnlyCommandAllowed(tc.realm, tc.op); got != tc.want {
			t.Errorf("%s %s: allowed=%v, want %v", tc.realm, tc.op, got, tc.want)
		}
		if !tc.want {
			// No DB needed: a denied operation must be rejected before
			// touching its command journal or invoking the application.
			s := &Store{}
			s.RestrictToSubscriptions()
			if _, err := s.Command(context.Background(), tc.realm, 1, "fixture", tc.op, nil, func(pgx.Tx) (any, error) {
				t.Fatal("forbidden command callback invoked")
				return nil, nil
			}); !errors.Is(err, ErrUnavailable) {
				t.Errorf("%s %s: %v", tc.realm, tc.op, err)
			}
		}
	}
}
