package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	mathrand "math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLeaseLost = errors.New("job.lease_lost")

type Job struct {
	ID       int64
	Kind     string
	Payload  json.RawMessage
	Attempts int
	Token    string
}

// Enqueue is the outbox: call with the same transaction as the domain mutation.
func Enqueue(ctx context.Context, tx pgx.Tx, kind, key string, payload json.RawMessage, at time.Time) error {
	if kind == "" || key == "" || !json.Valid(payload) {
		return errors.New("invalid job")
	}
	_, err := tx.Exec(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,available_at) VALUES($1,$2,$3,$4) ON CONFLICT(dedupe_key) DO NOTHING`, kind, key, payload, at)
	return err
}

func Claim(ctx context.Context, pool *pgxpool.Pool, kinds []string, lease time.Duration) (*Job, error) {
	if lease < time.Second || lease > 5*time.Minute || len(kinds) == 0 {
		return nil, errors.New("invalid worker configuration")
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	job := &Job{Token: hex.EncodeToString(token)}
	err := InTx(ctx, pool, func(tx pgx.Tx) error {
		// Reconcile exhausted push work with its exact per-binding state. This
		// is separate from unchanged nonpush job recovery.
		if slices.Contains(kinds, "notification.push.device") {
			if err := closeExhaustedPush(ctx, tx); err != nil {
				return err
			}
		}
		// A crash on the final attempt must eventually become observable dead work.
		if _, err := tx.Exec(ctx, `UPDATE jobs SET state='dead',lease_until=NULL,lease_token=NULL,last_error_code='job.lease_expired' WHERE state='running' AND lease_until<=clock_timestamp() AND attempts>=max_attempts AND kind=ANY($1) AND kind<>'notification.push.device'`, kinds); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `WITH next AS (
    SELECT id FROM jobs WHERE kind=ANY($1) AND attempts<max_attempts AND
    ((state='queued' AND available_at<=clock_timestamp()) OR (state='running' AND lease_until<=clock_timestamp()))
    ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1
   ) UPDATE jobs SET state='running', attempts=attempts+1, lease_token=$2,
     lease_until=clock_timestamp()+make_interval(secs=>$3)
   FROM next WHERE jobs.id=next.id RETURNING jobs.id,kind,payload,attempts`, kinds, job.Token, lease.Seconds()).Scan(&job.ID, &job.Kind, &job.Payload, &job.Attempts)
		if errors.Is(err, pgx.ErrNoRows) {
			job = nil
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return job, nil
}

// closeExhaustedPush locks a bounded set of expired final leases, then
// reads a fresh post-lock snapshot of the exact delivery identity. A prior
// committed accepted/invalid/suppressed state is handled, not resent. A still
// pending row becomes an ambiguous terminal failure, never an acceptance.
func closeExhaustedPush(ctx context.Context, tx pgx.Tx) error {
	rows, err := tx.Query(ctx, `SELECT id FROM jobs WHERE kind='notification.push.device' AND state='running'
 AND lease_until<=clock_timestamp() AND attempts>=max_attempts ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 100`)
	if err != nil {
		return err
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil || len(ids) == 0 {
		return err
	}
	// Compare text encodings rather than casting payload values from potentially
	// malformed historical jobs. The exact owner in both session and inbox must
	// match before touching a delivery. Missing/mismatched rows still dead-letter
	// the lease, but never alter another owner's delivery.
	_, err = tx.Exec(ctx, `WITH matched AS MATERIALIZED (
 SELECT j.id,p.realm,p.notification_id,p.installation_id,p.session_id,p.binding_generation,p.state
 FROM jobs j LEFT JOIN notification_push_deliveries p ON
 j.payload->>'schema_version'='2' AND p.binding_generation>0 AND p.realm=j.payload->>'realm'
 AND p.notification_id::text=j.payload->>'notification_id' AND p.installation_id=j.payload->>'installation_id'
 AND p.session_id=j.payload->>'session_id' AND p.binding_generation::text=j.payload->>'binding_generation'
 AND EXISTS(SELECT 1 FROM auth_sessions a WHERE a.id=p.session_id AND a.realm=p.realm AND
 ((p.realm='provider' AND a.provider_id::text=j.payload->>'actor_id' AND EXISTS(SELECT 1 FROM provider_notifications n WHERE n.id=p.notification_id AND n.provider_id=a.provider_id))
 OR (p.realm='customer' AND a.customer_id::text=j.payload->>'actor_id' AND EXISTS(SELECT 1 FROM customer_notifications n WHERE n.id=p.notification_id AND n.customer_id=a.customer_id))))
 WHERE j.id=ANY($1::bigint[]) AND j.kind='notification.push.device' AND j.state='running' AND j.lease_until<=clock_timestamp() AND j.attempts>=j.max_attempts
 ), marked AS (
 UPDATE notification_push_deliveries p SET state='failed',last_error_code='push.lease_expired_ambiguous',updated_at=clock_timestamp()
 FROM matched m WHERE m.state='pending' AND p.state='pending' AND p.realm=m.realm AND p.notification_id=m.notification_id
 AND p.installation_id=m.installation_id AND p.session_id=m.session_id AND p.binding_generation=m.binding_generation RETURNING p.notification_id
 )
 UPDATE jobs j SET state=CASE WHEN m.state IN ('sent','invalid','suppressed') THEN 'complete' ELSE 'dead' END,
 completed_at=CASE WHEN m.state IN ('sent','invalid','suppressed') THEN clock_timestamp() ELSE NULL END,
 lease_until=NULL,lease_token=NULL,last_error_code=CASE WHEN m.state IN ('sent','invalid','suppressed') THEN NULL ELSE 'push.lease_expired_ambiguous' END
 FROM matched m WHERE j.id=m.id`, ids)
	return err
}

// A fencing token prevents an old worker from completing a reclaimed lease.
func Finish(ctx context.Context, pool *pgxpool.Pool, job *Job, code string) error {
	// code is an allowlisted diagnostic, never an upstream error or response body.
	switch code {
	case "", "job.delivery_failed", "job.timeout", "job.handler_failed":
	default:
		return errors.New("invalid job error code")
	}
	tag, err := pool.Exec(ctx, `UPDATE jobs SET
   state=CASE WHEN $3='' THEN 'complete' WHEN attempts>=max_attempts THEN 'dead' ELSE 'queued' END,
   completed_at=CASE WHEN $3='' THEN clock_timestamp() ELSE NULL END,
   available_at=clock_timestamp()+make_interval(secs=>LEAST(300, power(2,attempts)::integer)),
   last_error_code=NULLIF($3,''),lease_token=NULL,lease_until=NULL
   WHERE id=$1 AND state='running' AND lease_token=$2 AND lease_until>clock_timestamp()`, job.ID, job.Token, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

// A push handler may atomically persist its per-device state and job
// disposition in one transaction. Other job handlers use Finish unchanged.
var ErrPushHandled = errors.New("job.push_handled")
var ErrPushOutcomeUnpersisted = errors.New("job.push_outcome_unpersisted")

type PushOutcome struct {
	Code               string
	RetryAt, ExpiresAt time.Time
}
type PushCompletion struct {
	State, Code string
	AvailableAt time.Time
}

func pushRetryMode(code string) (retry, deferred bool, minimum time.Duration, err error) {
	switch code {
	case "push.cooldown", "push.quiet_hours", "push.preference_busy":
		return true, true, time.Second, nil
	case "push.rate_limited":
		return true, false, time.Minute, nil
	case "push.oauth_unavailable", "push.transient", "push.ambiguous":
		return true, false, 10 * time.Second, nil
	case "push.invalid_request", "push.invalid_payload", "push.configuration", "push.project_mismatch", "push.expired", "push.unknown", "push.attempts_exhausted":
		return false, false, 0, nil
	default:
		return false, false, 0, errors.New("invalid push outcome")
	}
}

// ceilMicros avoids shortening a provider floor at the PostgreSQL timestamp
// precision boundary.
func ceilMicros(at time.Time) time.Time {
	t := at.Truncate(time.Microsecond)
	if t.Before(at) {
		t = t.Add(time.Microsecond)
	}
	return t
}

func pushCompletion(now time.Time, attempts, maxAttempts int, out PushOutcome, jitter func(time.Duration) time.Duration) (PushCompletion, bool, error) {
	retry, deferred, minimum, err := pushRetryMode(out.Code)
	if err != nil || out.ExpiresAt.IsZero() {
		return PushCompletion{}, false, errors.New("invalid push outcome")
	}
	result := PushCompletion{State: "dead", Code: out.Code, AvailableAt: now}
	if !retry {
		return result, false, nil
	}
	if !now.Before(out.ExpiresAt) {
		result.Code = "push.expired"
		return result, false, nil
	}
	// Existing default 5 attempts is stricter than the proposed cap of 6.
	if !deferred && attempts >= min(6, maxAttempts) {
		return result, false, nil
	}
	// Respect the absolute provider floor. Add bounded jitter ABOVE—not below—
	// that floor. A provider minimum beyond the 15 minute policy cap wins.
	span := time.Duration(1<<min(max(attempts-1, 0), 7)) * 10 * time.Second
	if deferred {
		span = time.Second
	}
	base := now.Add(minimum)
	if out.RetryAt.After(base) {
		base = out.RetryAt
	}
	capAt := now.Add(15 * time.Minute)
	room := capAt.Sub(base)
	if room > 0 {
		span = min(span, room)
	} else {
		span = 0
	}
	next := ceilMicros(base.Add(jitter(span)))
	if !next.Before(out.ExpiresAt) {
		result.Code = "push.expired"
		return result, false, nil
	}
	result.State = "queued"
	result.AvailableAt = next
	return result, deferred, nil
}

// FinishPushTx fences both the job ID and durable current lease. The caller
// uses the same transaction for the associated per-installation disposition.
// Only actual push-device work may use this code path; no other job retries
// or state transitions are changed.
func FinishPushTx(ctx context.Context, tx pgx.Tx, job *Job, out PushOutcome) (PushCompletion, error) {
	if job == nil || job.Kind != "notification.push.device" || job.Token == "" || job.ID < 1 {
		return PushCompletion{}, ErrLeaseLost
	}
	var now time.Time
	var attempts, maximum int
	e := tx.QueryRow(ctx, `SELECT attempts,max_attempts,clock_timestamp() FROM jobs WHERE id=$1 AND kind='notification.push.device' AND state='running' AND lease_token=$2 AND lease_until>clock_timestamp() FOR UPDATE`, job.ID, job.Token).Scan(&attempts, &maximum, &now)
	if errors.Is(e, pgx.ErrNoRows) {
		return PushCompletion{}, ErrLeaseLost
	}
	if e != nil {
		return PushCompletion{}, e
	}
	result, refund, e := pushCompletion(now, attempts, maximum, out, func(span time.Duration) time.Duration {
		if span <= 0 {
			return 0
		}
		return time.Duration(mathrand.Int64N(int64(span) + 1))
	})
	if e != nil {
		return PushCompletion{}, e
	}
	tag, e := tx.Exec(ctx, `UPDATE jobs SET state=$3,available_at=$4,last_error_code=$5,completed_at=NULL,lease_until=NULL,lease_token=NULL,
 attempts=CASE WHEN $6 THEN GREATEST(0,attempts-1) ELSE attempts END
 WHERE id=$1 AND kind='notification.push.device' AND state='running' AND lease_token=$2 AND lease_until>clock_timestamp()`, job.ID, job.Token, result.State, result.AvailableAt, result.Code, refund)
	if e != nil {
		return PushCompletion{}, e
	}
	if tag.RowsAffected() != 1 {
		return PushCompletion{}, ErrLeaseLost
	}
	return result, nil
}

// Push intent replay requires a dedicated, reviewed admission/relevance
// workflow. Resetting a generic job alone is not safe for a terminal delivery.
var ErrPushReplayBlocked = errors.New("job.push_replay_requires_controlled_workflow")

// Replay is an operator use case. No public HTTP route is registered for it.
func Replay(ctx context.Context, pool *pgxpool.Pool, id int64, actor, reason, requestID string) error {
	if actor == "" || reason == "" || requestID == "" {
		return errors.New("replay requires audit context")
	}
	return InTx(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE jobs SET state='queued',attempts=0,available_at=clock_timestamp(),last_error_code=NULL WHERE id=$1 AND state='dead' AND kind NOT IN ('notification.push','notification.push.device')`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			var push bool
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM jobs WHERE id=$1 AND kind IN ('notification.push','notification.push.device'))`, id).Scan(&push); err != nil {
				return err
			}
			if push {
				return ErrPushReplayBlocked
			}
			return errors.New("job.not_dead")
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,'job.replay',$2,$3,$4)`, actor, fmtID(id), reason, requestID)
		return err
	})
}

func fmtID(id int64) string { return strconv.FormatInt(id, 10) }
