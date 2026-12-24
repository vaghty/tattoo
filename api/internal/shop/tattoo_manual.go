package shop

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

const tattooManualKind = "tattoo_manual"
const tattooManualLabel = "جلسه تتو"

// The current authenticated provider's identity is needed by existing FORCE
// RLS policies and the deferred admission guard. It lives only on this command
// transaction, not in connection/session-global state.
func setProviderSchedulingContext(ctx context.Context, tx pgx.Tx, actor int64) error {
	if actor < 1 {
		return ErrBookingUnavailable
	}
	_, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(actor, 10))
	return err
}

// A studio appointment is an owner's explicit scheduling command, not a
// catalogue service, customer consultation submission, or customer checkout.
// Derive the snapshot from the current workspace and bounded civil-time input.
func tattooManualTime(in Book) (time.Time, time.Time, error) {
	d, err := parseDate(in.Date)
	m, valid := minutes(in.Start)
	if in.Kind != tattooManualKind || in.ServiceID != "" || in.End != "" || (in.ClientID == "") == (in.NewClient == nil) || err != nil || !valid || clock(m) != in.Start || m%5 != 0 || in.Duration < 5 || in.Duration > 480 || in.Duration%5 != 0 {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	start := d.Add(time.Duration(m) * time.Minute)
	return start, start.Add(time.Duration(in.Duration) * time.Minute), nil
}

// Unlike public intake, provider calendar management doesn't require a public
// questionnaire or publication; the provider's paid term and typed business
// must still be checked in the command transaction.
func (s Store) tattooManualAccess(ctx context.Context, tx pgx.Tx, actor int64, w Workspace) error {
	if !s.SchedulingOnly || w.BusinessType != "tattoo" || len(w.Document.Services) != 0 || w.ID == "" {
		return ErrBookingUnavailable
	}
	paid, err := subscription.PaidForOwnedWorkspace(ctx, tx, actor, w.ID)
	if err != nil {
		return err
	}
	if !paid {
		return ErrBookingUnavailable
	}
	return nil
}

// Admit lifecycle requests before postgres.Execute reads a durable receipt.
// A successful earlier operation does not confer permanent paid access. The
// discriminator is immutable at the database boundary, so classify only the
// actor's currently owned row before locking; legacy service-backed records
// keep their existing per-key lock/replay behavior.
func (s Store) authorizeAppointmentLifecycle(ctx context.Context, tx pgx.Tx, actor int64, id string) error {
	if err := setProviderSchedulingContext(ctx, tx, actor); err != nil {
		return err
	}
	var kind, business string
	err := tx.QueryRow(ctx, `SELECT a.appointment_kind,a.business_id FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE a.id=$1 AND b.owner_id=$2`, id, actor).Scan(&kind, &business)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStale
	}
	if err != nil {
		return err
	}
	if kind != tattooManualKind {
		return nil
	}
	// Grant revocation and subscription capture already serialize on the same
	// owner lock. Hold it through both cached and fresh command transactions.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", actor)); err != nil {
		return err
	}
	// Re-read the current owner workspace and owned typed appointment after any
	// lock wait. Do not compare version/status here: a paid identical retry is
	// specifically allowed to read the earlier successful command's receipt.
	w, err := read(ctx, tx, actor, false)
	if err != nil {
		return err
	}
	if w.ID == "" || w.ID != business {
		return ErrStale
	}
	var present bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM appointments WHERE business_id=$1 AND id=$2 AND appointment_kind=$3)`, w.ID, id, tattooManualKind).Scan(&present); err != nil {
		return err
	}
	if !present {
		return ErrStale
	}
	return s.tattooManualAccess(ctx, tx, actor, w)
}

func (s Store) bookTattooManual(ctx context.Context, actor int64, key string, in Book) (postgres.Result, error) {
	start, end, err := tattooManualTime(in)
	if err != nil {
		return postgres.Result{}, err
	}
	// Use the original command namespace: an idempotency key cannot create a
	// different appointment by switching shapes. Authorize before replay too.
	return s.authorizedCommand(ctx, actor, key, "appointment.create", in, func(tx pgx.Tx) error {
		// Serialize authorization and receipt replay with paid-term revocation.
		// The command body reacquires this same transaction-level lock.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", actor)); err != nil {
			return err
		}
		if err := setProviderSchedulingContext(ctx, tx, actor); err != nil {
			return err
		}
		w, err := read(ctx, tx, actor, false)
		if err != nil {
			return err
		}
		return s.tattooManualAccess(ctx, tx, actor, w)
	}, func(tx pgx.Tx) (any, error) {
		w, err := read(ctx, tx, actor, true)
		if err != nil {
			return nil, err
		}
		if err = s.tattooManualAccess(ctx, tx, actor, w); err != nil {
			return nil, err
		}
		var now time.Time
		if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
			return nil, err
		}
		if !start.After(now) || start.After(now.AddDate(0, 0, 180)) {
			return nil, ErrInvalid
		}
		if !fits(w.Document, start, end) {
			return nil, ErrConflict
		}
		if _, err = tx.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE business_id=$1 AND status='held' AND hold_expires_at<=clock_timestamp()`, w.ID); err != nil {
			return nil, err
		}
		clientID, clientName, err := s.manualAppointmentClient(ctx, tx, actor, w, in)
		if err != nil {
			return nil, err
		}
		a := Appointment{ID: identity.NewID("apt"), Kind: tattooManualKind, ClientID: clientID, ClientName: clientName, ServiceName: tattooManualLabel, Services: []Service{}, Start: start.UTC(), End: end.UTC(), Status: "confirmed", Version: 1, PaymentMode: "none", Online: "0", Offline: "0"}
		// The empty service_id is an absence marker for old NOT NULL string
		// decoders, not a catalogue or fabricated ID. The typed DB constraint
		// requires this absence, zero collections and the immutable duration.
		tag, err := tx.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,appointment_kind,service_id,service_name,price_rial,starts_at,ends_at,services,payment_mode,payment_status)
			SELECT $1,$2,$3,$4,'',$5,NULL,$6,$7,'[]'::jsonb,'none','none'
			WHERE $6::timestamptz>clock_timestamp()`, a.ID, w.ID, clientID, a.Kind, a.ServiceName, a.Start, a.End)
		if err != nil {
			return nil, overlapError(err)
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrInvalid
		}
		if err = event(ctx, tx, actor, w.ID, "appointment.created", a.ID); err != nil {
			return nil, err
		}
		// Waiting for an exclusion/notification lock must not admit a start
		// that passed or a provider whose entitlement is no longer valid.
		if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
			return nil, err
		}
		if !start.After(now) {
			return nil, ErrInvalid
		}
		if err = s.tattooManualAccess(ctx, tx, actor, w); err != nil {
			return nil, err
		}
		return a, nil
	})
}

// Keep a typed appointment's duration immutable across move commands.
func validTattooManualMove(start time.Time, duration time.Duration) bool {
	local := start.In(Tehran)
	return local.Minute()%5 == 0 && duration >= 5*time.Minute && duration <= 480*time.Minute && duration%(5*time.Minute) == 0
}
