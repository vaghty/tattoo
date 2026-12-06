package money

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/publicsite"
)

// ExactSettlementQuote is a read-only preview in integer Rial. It is not a
// reservation, authorization to collect, or evidence of payment.
type ExactSettlementQuote struct {
	Version                     int64
	Total, Online, Cash, Due    int64
	CanUseWallet, CanUseGateway bool
}

// PreviewExactSettlement projects one completed appointment owned by the
// authenticated customer. A caller must derive customer from its session, not
// from request data. This does not change BookingMoney or legacy Fund.
func (s *Store) PreviewExactSettlement(ctx context.Context, customer int64, id string) (ExactSettlementQuote, error) {
	site := publicsite.From(ctx)
	if customer <= 0 || id == "" || (site.Tenant && site.BusinessID == "") {
		return ExactSettlementQuote{}, ErrMissing
	}

	// A single statement reads the financial projection, outstanding gateway
	// work, and spendable wallet provenance from the same DB snapshot.
	var snapshot exactSettlementSnapshot
	var available int64
	err := s.DB.QueryRow(ctx, `
		SELECT a.status,a.payment_mode,a.settlement_requested,a.version,
		       a.price_rial,a.online_rial,a.offline_rial,
		       EXISTS (SELECT 1 FROM money_payments p
		               WHERE p.booking_id=a.id AND p.state NOT IN ('paid','failed')),
		       LEAST(COALESCE(w.balance,0),
		             COALESCE((SELECT SUM(l.available) FROM money_lots l
		                       WHERE l.customer_id=a.customer_id AND l.available>0),0))::bigint
		  FROM appointments a
		  LEFT JOIN money_accounts w ON w.id=$4
		 WHERE a.id=$1 AND a.customer_id=$2 AND ($3='' OR a.business_id=$3)
	`, id, customer, site.BusinessID, Account("customer", customer)).Scan(
		&snapshot.status, &snapshot.paymentMode, &snapshot.requested, &snapshot.version,
		&snapshot.total, &snapshot.online, &snapshot.cash, &snapshot.pending, &available)
	if errors.Is(err, pgx.ErrNoRows) {
		return ExactSettlementQuote{}, ErrMissing
	}
	if err != nil {
		return ExactSettlementQuote{}, err
	}
	offer, err := completedSettlementOffer(snapshot, exactSettlementAvailability{
		gateway: s.PaymentsEnabled && s.Gateway != nil, refunds: s.RefundsEnabled,
		minimumGateway: s.MinimumPaymentRial(), walletAvailable: available,
	})
	if err != nil {
		return ExactSettlementQuote{}, err
	}
	return ExactSettlementQuote{
		Version: snapshot.version, Total: snapshot.total, Online: snapshot.online, Cash: snapshot.cash,
		Due: offer.due, CanUseWallet: offer.wallet, CanUseGateway: offer.gateway,
	}, nil
}
