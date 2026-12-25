package push

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// The master catalog's existing optional recipients are narrower than the
// historical enqueue triggers. Suppress only these exact incompatible hints;
// do not change inbox creation or authorize any new recipient or kind.
func optionalPushRecipient(kind, realm string) bool {
	switch kind {
	case "appointment.completed":
		return realm == "customer"
	case "review.comment":
		return realm == "provider"
	case "appointment.in_progress", "review.reply":
		return realm == "customer" || realm == "provider"
	default:
		return false
	}
}

// A fresh post-owner-lock read must see the latest committed preference row
// even if the cluster default isolation is stronger than READ COMMITTED.
func pushAdmissionTx(ctx context.Context, pool *pgxpool.Pool, f func(pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err = f(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// No attempt was made: a preference lock or local quiet window is not a
// transport failure. Requeue/refund the claim via the durable fenced path;
// do not requeue anything that cannot remain valid until the wake instant.
// An already admitted send remains beyond this cutoff and cannot be recalled.
func deferOptionalPush(ctx context.Context, tx pgx.Tx, job *postgres.Job, w work, code string, until, expires time.Time) (handled bool, err error) {
	if err = lockLease(ctx, tx, job, "notification.push.device"); err != nil {
		return false, err
	}
	if !until.Before(expires) {
		return false, markTx(ctx, tx, w, "suppressed", "policy.preference_window_expired")
	}
	result, err := postgres.FinishPushTx(ctx, tx, job, postgres.PushOutcome{Code: code, RetryAt: until, ExpiresAt: expires})
	if err != nil {
		return false, err
	}
	// The durable retry helper can hit the deadline after a clock advance or
	// minimum delay/jitter. Record a terminal policy suppression, not a false
	// vendor attempt failure. The completed/dead lease cannot be replayed.
	if result.State == "dead" && result.Code == "push.expired" {
		return true, markTx(ctx, tx, w, "suppressed", "policy.preference_window_expired")
	}
	return true, markPushCompletion(ctx, tx, w, result)
}

// The caller owns the session/device/delivery rows, current lease and the
// shared account preference serialization lock. The DB-clock instant is a
// cutoff for this admission, not a guarantee of transport acceptance.
func checkOptionalPushPreference(ctx context.Context, tx pgx.Tx, job *postgres.Job, w work, p identity.NotificationPreferences, kind string, now, expires time.Time) (stop, handled bool, err error) {
	decision, err := p.EvaluateOptionalPush(kind, now)
	if err != nil {
		return true, false, err
	}
	switch decision.Disposition {
	case identity.OptionalPushAllowed:
		return false, false, nil
	case identity.OptionalPushSuppressed:
		if err = lockLease(ctx, tx, job, "notification.push.device"); err != nil {
			return true, false, err
		}
		return true, false, markTx(ctx, tx, w, "suppressed", "policy.preference_disabled")
	case identity.OptionalPushDeferred:
		handled, err = deferOptionalPush(ctx, tx, job, w, "push.quiet_hours", decision.RetryAt, expires)
		return true, handled, err
	default:
		// An evaluator recognition mismatch must not be permission.
		return true, false, ErrUnavailable
	}
}
