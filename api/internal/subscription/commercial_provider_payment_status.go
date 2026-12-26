package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"
)

const CommercialProviderPaymentStatusSQL = `SELECT projection FROM subscription_provider_payment_status_projection($1,$2,$3)`

var ErrCommercialProviderPaymentStatusMissing = errors.New("commercial provider payment status not found")
var ErrCommercialProviderPaymentStatus = errors.New("commercial provider payment status unavailable")

// ProviderPaymentObservation is internal projection evidence; the adapter must
// never serialize ReadyToken to the client (only its existing fixed-origin URL).
type ProviderPaymentObservation struct {
	OrderID    string    `json:"order_id"`
	PaymentID  string    `json:"payment_id"`
	AmountRial Rial      `json:"amount_rial"`
	CreatedAt  time.Time `json:"created_at"`
	State      string    `json:"state"`
	ReadyToken *string   `json:"-"`
}

func ReadProviderPaymentObservation(ctx context.Context, q CommercialProjectionQuerier, session string, accessHash []byte, paymentID string) (ProviderPaymentObservation, error) {
	fail := func() (ProviderPaymentObservation, error) {
		return ProviderPaymentObservation{}, ErrCommercialProviderPaymentStatus
	}
	if q == nil || len(session) == 0 || len(session) > 128 || len(accessHash) != 32 || !ValidProviderPaymentStatusID(paymentID) {
		return fail()
	}
	var raw []byte
	if e := q.QueryRow(ctx, CommercialProviderPaymentStatusSQL, session, accessHash, paymentID).Scan(&raw); errors.Is(e, pgx.ErrNoRows) {
		return ProviderPaymentObservation{}, ErrCommercialProviderPaymentStatusMissing
	} else if e != nil || len(raw) > 4096 {
		return fail()
	}
	var out ProviderPaymentObservation
	wire := struct {
		*ProviderPaymentObservation
		Token *string `json:"ready_token"`
	}{ProviderPaymentObservation: &out}
	if !exactProjectionFields(raw, []string{"order_id", "payment_id", "amount_rial", "created_at", "state", "ready_token"}, map[string]bool{"ready_token": true}) || json.Unmarshal(raw, &wire) != nil || out.PaymentID != paymentID || !receiptResourceID.MatchString(out.OrderID) || out.AmountRial < 1000 || out.AmountRial > MaxCommercialPriceRial || out.AmountRial%10 != 0 || !validCommercialTime(out.CreatedAt) {
		return fail()
	}
	out.ReadyToken = wire.Token
	switch out.State {
	case "ready":
		if out.ReadyToken == nil || len(*out.ReadyToken) < 8 || len(*out.ReadyToken) > 512 {
			return fail()
		}
	case "created", "requesting", "verifying", "paid", "failed", "review":
		if out.ReadyToken != nil {
			return fail()
		}
	default:
		return fail()
	}
	return out, nil
}

func ValidProviderPaymentStatusID(id string) bool { return receiptResourceID.MatchString(id) }
