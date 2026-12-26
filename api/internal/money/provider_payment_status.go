package money

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/url"
	"vaghty.com/barbers/internal/subscription"
)

// ReadOwnSubscriptionPaymentStatus is a read-only observation, never a worker
// wake, gateway request, verification, simulation, or command ledger replay.
func (s *Store) ReadOwnSubscriptionPaymentStatus(ctx context.Context, sessionID, access, paymentID string) (Payment, error) {
	if s == nil || !s.SubscriptionOnly() || s.CommercialProviderPaymentStatusReader == nil || len(access) != 64 {
		return Payment{}, ErrUnavailable
	}
	if !subscription.ValidProviderPaymentStatusID(paymentID) {
		return Payment{}, ErrMissing
	}
	digest := sha256.Sum256([]byte(access))
	v, e := subscription.ReadProviderPaymentObservation(ctx, s.CommercialProviderPaymentStatusReader, sessionID, digest[:], paymentID)
	if errors.Is(e, subscription.ErrCommercialProviderPaymentStatusMissing) {
		return Payment{}, ErrMissing
	}
	if e != nil {
		return Payment{}, ErrUnavailable
	}
	p := Payment{ID: v.PaymentID, SubscriptionOrderID: v.OrderID, Purpose: "subscription", Amount: v.AmountRial.String(), State: v.State, CreatedAt: v.CreatedAt}
	if v.ReadyToken != nil {
		if _, ok := s.Gateway.(Simulator); ok {
			p.Simulated = true
		} else {
			p.Redirect = "https://ipg.vandar.io/v4/" + url.PathEscape(*v.ReadyToken)
		}
	}
	return p, nil
}
