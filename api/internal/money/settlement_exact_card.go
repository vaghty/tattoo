package money

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/postgres"
)

const exactCardPurpose = "settlement_exact_card"

// postVerifiedExactCard is an uncalled transaction candidate; the future
// worker must derive this proof from server verification for this exact
// payment ID and token. It never requests a charge or calls out to a vendor.
func (s *Store) postVerifiedExactCard(ctx context.Context, paymentID, verifiedToken string, proof Capture) (exactCaptureDisposition, error) {
	out := exactCaptureReview
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		// Obtain coordinates for the normal shop → booking → wallet →
		// payment lock order. Values are revalidated on the locked read.
		var customer int64
		var bookingID string
		err := tx.QueryRow(ctx, `SELECT p.actor_id,p.booking_id
		                          FROM exact_card_settlement_intents i JOIN money_payments p ON p.id=i.payment_id
		                          WHERE p.id=$1 AND p.purpose=$2 AND p.realm='customer' AND p.booking_id IS NOT NULL`,
			paymentID, exactCardPurpose).Scan(&customer, &bookingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		owner, _, _, _, _, _, _, err := lockBooking(ctx, tx, customer, bookingID)
		if err != nil {
			return err
		}
		var snapshot exactSettlementSnapshot
		var businessID string
		err = tx.QueryRow(ctx, `SELECT a.status,a.payment_mode,a.settlement_requested,a.version,
										a.price_rial,a.online_rial,a.offline_rial,a.business_id,
		                 EXISTS(SELECT 1 FROM money_payments p WHERE p.booking_id=a.id AND p.id<>$2
							                                AND `+exactSettlementUnresolved+`)
		                 FROM appointments a JOIN businesses b ON b.id=a.business_id
		                 WHERE a.id=$1 AND a.customer_id=$3 AND b.owner_id=$4`,
			bookingID, paymentID, customer, owner).Scan(&snapshot.status, &snapshot.paymentMode,
			&snapshot.requested, &snapshot.version, &snapshot.total, &snapshot.online, &snapshot.cash, &businessID, &snapshot.pending)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		if err := LockWallet(ctx, tx, "customer", customer); err != nil {
			return err
		}
		var intent exactGatewayIntent
		var state, token, external string
		err = tx.QueryRow(ctx, `SELECT p.state,COALESCE(p.token,''),COALESCE(p.external_id,''),
		                               p.amount,i.booking_version
		                        FROM exact_card_settlement_intents i JOIN money_payments p ON p.id=i.payment_id
		                        WHERE p.id=$1 AND p.actor_id=$2 AND p.booking_id=$3 AND p.purpose=$4 AND p.realm='customer'
		                          AND i.booking_id=$3 AND i.business_id=$5 AND i.customer_id=$2
		                          AND i.provider_id=$6 AND i.amount_rial=p.amount
		                        FOR UPDATE OF p,i`, paymentID, customer, bookingID, exactCardPurpose, businessID, owner).
			Scan(&state, &token, &external, &intent.amount, &intent.version)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		if token == "" || token != verifiedToken {
			return ErrConflict
		}
		if state == "paid" {
			if external == "" {
				return ErrConflict
			}
			intent.appliedReference = external
		} else if state == "review" && external != "" {
			// A previously captured payment awaits manual reconciliation.
			// Never turn repeated delivery into the original booking debit.
			if !validExactPaidCapture(intent, proof) || proof.Reference != external {
				return ErrConflict
			}
			var fee int64
			if err := tx.QueryRow(ctx, `SELECT fee_rial FROM exact_card_settlement_reviews
			                       WHERE payment_id=$1 AND external_reference=$2 AND verified_rial=$3`,
				paymentID, proof.Reference, proof.Amount).Scan(&fee); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrConflict
				}
				return err
			}
			if fee != proof.Fee {
				return ErrConflict
			}
			return nil
		} else if (state != "ready" && state != "verifying" && state != "review") || external != "" {
			return ErrConflict
		}
		out = decideExactGatewayCapture(intent, snapshot, proof)
		if out == exactCaptureReplay {
			var bookedFee int64
			if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT amount FROM money_transfers WHERE id=$1),0)`,
				"fee:"+paymentID).Scan(&bookedFee); err != nil {
				return err
			}
			if bookedFee != proof.Fee {
				return ErrConflict
			}
			return nil
		}
		if out == exactCaptureReview && state != "paid" && validExactPaidCapture(intent, proof) {
			// Reserve the bank reference in the existing globally unique
			// column, but do not grant any spendable or provider credit.
			if _, err := tx.Exec(ctx, `UPDATE money_payments SET state='review',external_id=$2,
			                     error_code='exact.capture_review',updated_at=clock_timestamp() WHERE id=$1`,
				paymentID, proof.Reference); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO exact_card_settlement_reviews(payment_id,external_reference,verified_rial,fee_rial)
			                   VALUES($1,$2,$3,$4)`, paymentID, proof.Reference, proof.Amount, proof.Fee)
			return err
		}
		if out != exactCaptureApply {
			return nil
		}

		// Direct clearing-to-owner posting. The original source is represented
		// by a zero-available lot linked to the booking, not a wallet top-up.
		if _, err := tx.Exec(ctx, `INSERT INTO money_lots(payment_id,customer_id,amount,available)
		                           VALUES($1,$2,$3,0)`, paymentID, customer, intent.amount); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO money_booking_lots(booking_id,payment_id,amount)
		                           VALUES($1,$2,$3)`, bookingID, paymentID, intent.amount); err != nil {
			return err
		}
		if err := Transfer(ctx, tx, "exact-card:"+paymentID, "system:clearing", Account("provider", owner),
			intent.amount, "booking.payment", bookingID); err != nil {
			return err
		}
		if proof.Fee > 0 {
			if err := Transfer(ctx, tx, "fee:"+paymentID, "system:expenses", "system:clearing",
				proof.Fee, "gateway.fee", paymentID); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE appointments SET online_rial=online_rial+$2,
		                           collected_rial=online_rial+$2+offline_rial,payment_mode='wallet',
		                           payment_status='paid',version=version+1,settlement_requested=false
		                           WHERE id=$1 AND version=$3 AND status='completed'`, bookingID, intent.amount, intent.version)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrConflict
		}
		_, err = tx.Exec(ctx, `UPDATE money_payments SET state='paid',external_id=$2,error_code='',
		                      updated_at=clock_timestamp() WHERE id=$1`, paymentID, proof.Reference)
		return err
	})
	if err != nil {
		return exactCaptureReview, err
	}
	return out, nil
}
