package money

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"strconv"

	"vaghty.com/barbers/internal/subscription"
)

// ReadOwnSubscriptionReceipt hashes exactly the typed body used by historical
// CheckoutSubscription. It never invokes Command, a gateway, or a worker.
func (s *Store) ReadOwnSubscriptionReceipt(ctx context.Context, sessionID, access, key string, in SubscriptionCheckout) (subscription.ProviderPurchaseReceipt, error) {
	fail := func() (subscription.ProviderPurchaseReceipt, error) {
		return subscription.ProviderPurchaseReceipt{}, subscription.ErrCommercialProviderReceipt
	}
	if s == nil || s.CommercialProviderReceiptReader == nil || len(access) != 64 {
		return fail()
	}
	var expected int64
	if in.OfferRevision != "" || in.ExpectedPriceRial != "" {
		var e error
		expected, e = Amount(in.ExpectedPriceRial)
		if e != nil || expected <= 0 || strconv.FormatInt(expected, 10) != in.ExpectedPriceRial || in.OfferRevision == "" {
			return fail()
		}
	}
	raw, e := json.Marshal(in)
	if e != nil || len(raw) > 1024 {
		return fail()
	}
	a, h := sha256.Sum256([]byte(access)), sha256.Sum256(raw)
	return subscription.ReadProviderPurchaseReceipt(ctx, s.CommercialProviderReceiptReader, sessionID, a[:], h[:], key, in.OfferID, in.OfferRevision, expected)
}
