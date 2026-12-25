package push

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type pushLane struct {
	blockedUntil, probeUntil time.Time
	reason                   string
}

func lockPushLane(ctx context.Context, tx pgx.Tx) (lane pushLane, err error) {
	err = tx.QueryRow(ctx, `SELECT blocked_until,probe_until,last_error_code FROM notification_push_control WHERE lane='fcm' FOR UPDATE`).Scan(&lane.blockedUntil, &lane.probeUntil, &lane.reason)
	return
}
func (lane pushLane) deferUntil(now time.Time) time.Time {
	until := lane.blockedUntil
	if lane.probeUntil.After(until) {
		until = lane.probeUntil
	}
	if until.After(now) {
		return until
	}
	return time.Time{}
}
func (lane pushLane) needsProbe() bool { return lane.reason != "" }

func reserveProbe(ctx context.Context, tx pgx.Tx, token string) error {
	_, e := tx.Exec(ctx, `UPDATE notification_push_control SET probe_token=$1,probe_until=clock_timestamp()+interval '20 seconds' WHERE lane='fcm'`, token)
	return e
}

// Only the one still-current half-open probe may close the circuit. A
// concurrent quota/configuration failure clears its token and extends the
// block, so a late success from an older admitted request cannot reopen it.
func closePushProbe(ctx context.Context, tx pgx.Tx, token string, success bool) error {
	_, e := tx.Exec(ctx, `UPDATE notification_push_control SET probe_token='',probe_until='epoch',
 blocked_until=CASE WHEN $2 THEN 'epoch'::timestamptz ELSE blocked_until END,
 last_error_code=CASE WHEN $2 THEN '' ELSE last_error_code END
 WHERE lane='fcm' AND probe_token=$1`, token, success)
	return e
}

func classifyPushOutcome(err error, expires time.Time) postgres.PushOutcome {
	out := postgres.PushOutcome{Code: "push.unknown", ExpiresAt: expires}
	var typed *DeliveryError
	if errors.As(err, &typed) && typed != nil {
		switch typed.Code {
		case CodeInvalidRequest, CodeInvalidPayload, CodeProjectMismatch, CodeConfiguration, CodeOAuthUnavailable, CodeRateLimited, CodeTransient, CodeAmbiguous, CodeExpired:
			out.Code = "push." + string(typed.Code)
			out.RetryAt = typed.RetryAt
		}
	}
	return out
}
func laneBlockDuration(code string) time.Duration {
	switch code {
	case "push.rate_limited":
		return time.Minute
	case "push.transient", "push.ambiguous", "push.oauth_unavailable":
		return 10 * time.Second
	case "push.configuration", "push.project_mismatch":
		return 15 * time.Minute
	}
	return 0
}

func blockPushLane(ctx context.Context, tx pgx.Tx, code string, retryAt time.Time) error {
	duration := laneBlockDuration(code)
	if duration == 0 {
		return errors.New("invalid push circuit code")
	}
	// Timestamp conversion is never allowed to round down the vendor floor.
	at := retryAt.Truncate(time.Microsecond)
	if at.Before(retryAt) {
		at = at.Add(time.Microsecond)
	}
	_, e := tx.Exec(ctx, `UPDATE notification_push_control SET blocked_until=GREATEST(blocked_until,$2::timestamptz,clock_timestamp()+make_interval(secs=>$3)),
 last_error_code=$1,probe_until='epoch',probe_token='' WHERE lane='fcm'`, code, at, duration.Seconds())
	return e
}

func markPushCompletion(ctx context.Context, tx pgx.Tx, w work, result postgres.PushCompletion) error {
	state := "pending"
	if result.State == "dead" {
		state = "failed"
	}
	return markTx(ctx, tx, w, state, result.Code)
}

func unpersistedPush(err error) error {
	if err == nil {
		return nil
	}
	// Preserve the typed fencing error to direct callers without handing raw
	// provider responses to worker logs. Let the durable lease recover.
	return errors.Join(postgres.ErrPushOutcomeUnpersisted, err)
}
