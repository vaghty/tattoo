package money

// exactSettlementSnapshot contains integer Rial amounts from the authoritative
// owned appointment row. A future adapter must populate it under the same
// owner/booking lock used for the request, cash and funding commands.
type exactSettlementSnapshot struct {
	status, paymentMode string
	requested, pending  bool
	version             int64
	total, online, cash int64
}

// The legacy worker can already be verifying a token when a different
// worker records a negative result. Do not consent anew until such an issued
// token has been reconciled; a no-token failure does not have this ambiguity.
const exactSettlementUnresolved = `(p.state NOT IN ('paid','failed') OR
	(p.state='failed' AND COALESCE(p.token,'')<>''))`

type exactSettlementMethod string

const (
	exactGateway exactSettlementMethod = "gateway"
	exactWallet  exactSettlementMethod = "wallet"
)

type exactSettlementAvailability struct {
	gateway, refunds bool
	minimumGateway   int64
	walletAvailable  int64
}

type exactSettlementOffer struct {
	due             int64
	wallet, gateway bool
}

// completedSettlementOffer does not create payments, modify the row, or infer
// ownership. Online here means applied to the appointment ledger, not the
// quote's configured deposit. Cash is the owner's recorded receipt.
func completedSettlementOffer(s exactSettlementSnapshot, a exactSettlementAvailability) (exactSettlementOffer, error) {
	if s.status != "completed" || s.paymentMode == "mock" || !s.requested || s.pending {
		return exactSettlementOffer{}, ErrConflict
	}
	if s.version < 1 || s.total < 0 || s.online < 0 ||
		s.cash < 0 || s.online > s.total || s.cash > s.total-s.online {
		return exactSettlementOffer{}, ErrInvalid
	}
	due := s.total - s.online - s.cash
	if due == 0 {
		return exactSettlementOffer{}, ErrConflict
	}
	// Current whole-Toman transport accepts only multiples of ten Rial.
	// Keep the balance visible even when neither method can collect it exactly.
	exact := due <= MaxAmount && due%10 == 0
	return exactSettlementOffer{
		due:     due,
		wallet:  exact && a.walletAvailable >= due,
		gateway: exact && a.gateway && a.refunds && a.minimumGateway > 0 && due >= a.minimumGateway,
	}, nil
}

// selectExactSettlement allows one method for the full presently due amount.
// The revalidated version/price from the transaction must match consent.
func selectExactSettlement(s exactSettlementSnapshot, a exactSettlementAvailability, version, due int64, method exactSettlementMethod) (int64, error) {
	o, err := completedSettlementOffer(s, a)
	if err != nil {
		return 0, err
	}
	if version != s.version || due != o.due {
		return 0, ErrConflict
	}
	switch method {
	case exactGateway:
		if !o.gateway {
			return 0, ErrUnavailable
		}
	case exactWallet:
		if !o.wallet {
			if due <= MaxAmount && due%10 == 0 {
				return 0, ErrFunds
			}
			return 0, ErrUnavailable
		}
	default:
		return 0, ErrInvalid
	}
	return o.due, nil
}
