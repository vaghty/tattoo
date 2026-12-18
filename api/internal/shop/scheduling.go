package shop

import (
	"context"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/subscription"
)

const schedulingVersion = "schedule-v1"

// Until publication has an immutable questionnaire, no studio may
// enter either the catalogue or an unvalidated custom brief.
func schedulingAccess(ctx context.Context, tx pgx.Tx, w Workspace, newCustom bool) error {
	var eligible bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1 AND published AND business_type='salon' AND (NOT $2 OR custom_requests_enabled))`, w.ID, newCustom).Scan(&eligible); err != nil {
		return err
	}
	if !eligible {
		return ErrBookingUnavailable
	}
	for _, svc := range w.Document.Services {
		if !svc.Archived && svc.Duration > 0 {
			paid, err := subscription.PaidForScheduling(ctx, tx, w.ID)
			if err != nil {
				return err
			}
			if paid {
				return nil
			}
			break
		}
	}
	return ErrBookingUnavailable
}

// The held row is transaction-local. Link any negotiated request first so
// the existing status trigger and outbox observe the same final appointment.
func confirmSchedule(ctx context.Context, tx pgx.Tx, w Workspace, id string, q BookingQuote) error {
	if q.PolicyVersion != schedulingVersion || q.DueNow != "0" || q.Duration <= 0 {
		return ErrQuote
	}
	if err := schedulingAccess(ctx, tx, w, false); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE appointments SET status='confirmed',payment_status='none',hold_expires_at=NULL,version=version+1 WHERE id=$1 AND business_id=$2 AND status='held' AND payment_mode='none' AND starts_at>clock_timestamp() AND $3::timestamptz>clock_timestamp()`, id, w.ID, q.ExpiresAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrExpired
	}
	return nil
}
