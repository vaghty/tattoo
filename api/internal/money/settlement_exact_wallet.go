package money

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

// ExactWalletConsent is the customer's explicit confirmation of a preview.
// Only the exhibited version and the agreed, exact Rial amount are accepted.
type ExactWalletConsent struct {
	Version int64 `json:"version"`
	DueRial int64 `json:"due_rial"`
}

type exactWalletSettlementResult struct {
	BookingID string `json:"booking_id"`
	PaidRial  int64  `json:"paid_rial"`
	State     string `json:"state"`
}

// PayExactSettlementFromWallet has no production caller. When wired, it must
// receive the actor from an authenticated customer session protected by CSRF.
// It never buys wallet credit, mixes payment methods, or calls the gateway.
func (s *Store) PayExactSettlementFromWallet(ctx context.Context, customer int64, key, id string, in ExactWalletConsent) (postgres.Result, error) {
	if s.subscriptionOnly {
		return postgres.Result{}, ErrUnavailable
	}
	site := publicsite.From(ctx)
	if customer <= 0 || id == "" || (site.Tenant && site.BusinessID == "") {
		return postgres.Result{}, ErrMissing
	}
	if in.Version < 1 || in.DueRial <= 0 || in.DueRial > MaxAmount || in.DueRial%10 != 0 {
		return postgres.Result{}, ErrInvalid
	}
	var owner int64
	body, err := json.Marshal(in)
	if err != nil {
		return postgres.Result{}, err
	}
	cmd := postgres.Command{
		Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Key: key,
		Operation: "settlement.wallet.exact:" + id, Body: body,
		// Check ownership and tenant even if Execute can replay a cached result.
		Authorize: func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `
				SELECT b.owner_id FROM appointments a JOIN businesses b ON b.id=a.business_id
				WHERE a.id=$1 AND a.customer_id=$2 AND ($3='' OR a.business_id=$3)
			`, id, customer, site.BusinessID).Scan(&owner)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMissing
			}
			return err
		},
	}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		// Share the shop → appointment → customer wallet lock order with legacy
		// funding/cash/worker operations. Check the relationship again under lock.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner)); err != nil {
			return postgres.Result{}, err
		}
		var snapshot exactSettlementSnapshot
		err := tx.QueryRow(ctx, `
			SELECT a.status,a.payment_mode,a.settlement_requested,a.version,a.price_rial,a.online_rial,a.offline_rial
			  FROM appointments a JOIN businesses b ON b.id=a.business_id
			 WHERE a.id=$1 AND a.customer_id=$2 AND ($3='' OR a.business_id=$3) AND b.owner_id=$4
			   FOR UPDATE OF a
		`, id, customer, site.BusinessID, owner).Scan(&snapshot.status, &snapshot.paymentMode,
			&snapshot.requested, &snapshot.version, &snapshot.total, &snapshot.online, &snapshot.cash)
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if err != nil {
			return postgres.Result{}, err
		}
		// A separate statement after acquiring the appointment lock sees any
		// active attempt created by a previous holder before it released the lock.
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM money_payments p
			WHERE p.booking_id=$1 AND `+exactSettlementUnresolved+`)`, id).Scan(&snapshot.pending)
		if err != nil {
			return postgres.Result{}, err
		}
		if err = LockWallet(ctx, tx, "customer", customer); err != nil {
			return postgres.Result{}, err
		}
		available, err := balance(ctx, tx, Account("customer", customer))
		if err != nil {
			return postgres.Result{}, err
		}
		amount, err := selectExactSettlement(snapshot, exactSettlementAvailability{walletAvailable: available}, in.Version, in.DueRial, exactWallet)
		if err != nil {
			return postgres.Result{}, err
		}

		// payBooking verifies/allocates the original source lots before posting.
		// A failure (including insufficient lots) rolls back the entire command.
		if err = payBooking(ctx, tx, customer, owner, id, snapshot.status, amount, "settle-wallet-exact:"+id+":"+key); err != nil {
			return postgres.Result{}, err
		}
		if _, err = tx.Exec(ctx, `UPDATE appointments SET settlement_requested=false,payment_status='paid' WHERE id=$1`, id); err != nil {
			return postgres.Result{}, err
		}
		return Result(exactWalletSettlementResult{BookingID: id, PaidRial: amount, State: "paid"})
	})
}
