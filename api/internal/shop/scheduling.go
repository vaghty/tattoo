package shop

import (
	"context"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/subscription"
)

const schedulingVersion = "schedule-v1"

func schedulingAccess(ctx context.Context, tx pgx.Tx, w Workspace, newCustom bool) error {
	if w.BusinessType == "tattoo" {
		f := w.Document.Studio
		if !w.Published || !f.valid() || !f.Confirmed || len(w.Document.Services) != 0 {
			return ErrBookingUnavailable
		}
		var current bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses b JOIN studio_forms f ON f.business_id=b.id WHERE b.id=$1 AND b.published AND b.business_type='tattoo' AND f.version=$2 AND f.definition=b.document->'studio_form')`, w.ID, f.Version).Scan(&current); err != nil {
			return err
		}
		if current {
			paid, err := subscription.PaidForScheduling(ctx, tx, w.ID)
			if err != nil {
				return err
			}
			if paid {
				return nil
			}
		}
		return ErrBookingUnavailable
	}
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
