package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
)

const CommercialProviderReceiptSQL = `SELECT projection FROM subscription_provider_receipt_projection($1,$2,$3,$4,$5,$6,$7)`

var ErrCommercialProviderReceipt = errors.New("commercial provider receipt unavailable")
var receiptVariantID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,127}$`)
var receiptResourceID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{1,100}$`)

type ProviderPurchaseReceipt struct {
	State     string `json:"state"`
	OrderID   string `json:"order_id,omitempty"`
	PaymentID string `json:"payment_id,omitempty"`
}

// ReadProviderPurchaseReceipt observes a committed command; missing, in-flight
// and key-reused are NOT permission to create or replay any purchase.
func ReadProviderPurchaseReceipt(ctx context.Context, q CommercialProjectionQuerier, session string, accessHash, requestHash []byte, key, offer, variant string, expected int64) (ProviderPurchaseReceipt, error) {
	fail := func() (ProviderPurchaseReceipt, error) {
		return ProviderPurchaseReceipt{}, ErrCommercialProviderReceipt
	}
	if q == nil || len(session) == 0 || len(session) > 128 || len(accessHash) != 32 || len(requestHash) != 32 || !ValidProviderReceiptKey(key) || !commercialID(offer) || (variant == "" && expected != 0) || (variant != "" && (!receiptVariantID.MatchString(variant) || expected <= 0 || expected > int64(MaxCommercialPriceRial) || expected%10 != 0)) {
		return fail()
	}
	var raw []byte
	if e := q.QueryRow(ctx, CommercialProviderReceiptSQL, session, accessHash, key, requestHash, offer, variant, expected).Scan(&raw); e != nil || len(raw) > 1024 {
		return fail()
	}
	var out ProviderPurchaseReceipt
	if json.Unmarshal(raw, &out) != nil {
		return fail()
	}
	if out.State == "committed" {
		if !exactProjectionFields(raw, []string{"state", "order_id", "payment_id"}, nil) || !receiptResourceID.MatchString(out.OrderID) || !receiptResourceID.MatchString(out.PaymentID) {
			return fail()
		}
	} else if out.State == "missing" || out.State == "in_flight" || out.State == "key_reused" {
		if !exactProjectionFields(raw, []string{"state"}, nil) {
			return fail()
		}
	} else {
		return fail()
	}
	return out, nil
}
func ValidProviderReceiptKey(key string) bool {
	if len(key) < 8 || len(key) > 128 {
		return false
	}
	for _, ch := range key {
		if ch < 33 || ch > 126 {
			return false
		}
	}
	return true
}
