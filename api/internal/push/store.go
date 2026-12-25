package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/postgres"
)

type Store struct {
	DB     *pgxpool.Pool
	Sender Sender
	// Explicit operator-approved lower bound on event creation. Zero is disabled.
	NotBefore time.Time
}
type work struct {
	Realm         string `json:"realm"`
	ID            int64  `json:"notification_id"`
	Actor         int64  `json:"actor_id"`
	Installation  string `json:"installation_id,omitempty"`
	Session       string `json:"session_id,omitempty"`
	Generation    int64  `json:"binding_generation,omitempty"`
	SchemaVersion int    `json:"schema_version,omitempty"`
}

func table(realm string) (string, string, error) {
	if realm == "provider" {
		return "provider_notifications", "provider_id", nil
	}
	if realm == "customer" {
		return "customer_notifications", "customer_id", nil
	}
	return "", "", ErrUnavailable
}
func decodeWork(job *postgres.Job) (work, error) {
	var w work
	if job == nil || json.Unmarshal(job.Payload, &w) != nil || w.ID < 1 || w.Actor < 1 {
		return w, ErrUnavailable
	}
	_, _, e := table(w.Realm)
	return w, e
}

// Expand records per-device work atomically. A lease replay cannot fan out twice.
// lockLease fences domain state writes to the current durable worker lease.
func lockLease(ctx context.Context, tx pgx.Tx, job *postgres.Job, expectedKind string) error {
	if job == nil || job.ID < 1 || job.Token == "" || job.Kind != expectedKind {
		return postgres.ErrLeaseLost
	}
	var id int64
	e := tx.QueryRow(ctx, `SELECT id FROM jobs WHERE id=$1 AND kind=$2 AND state='running' AND lease_token=$3 AND lease_until>clock_timestamp() FOR UPDATE`, job.ID, expectedKind, job.Token).Scan(&id)
	if errors.Is(e, pgx.ErrNoRows) {
		return postgres.ErrLeaseLost
	}
	return e
}

// Historical financial inquiry and local mock messages are never remote push.
func remoteKindAllowed(kind string) bool {
	// Subscription notices are approved for authenticated inbox only in 085.
	if strings.HasPrefix(kind, "subscription.") {
		return false
	}
	switch kind {
	case "appointment.payment", "appointment.settlement_requested", "booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "system.test":
		return false
	default:
		return true
	}
}
func (s *Store) Expand(ctx context.Context, job *postgres.Job) error {
	w, e := decodeWork(job)
	if e != nil {
		return e
	}
	t, owner, _ := table(w.Realm)
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := lockLease(ctx, tx, job, "notification.push"); e != nil {
			return e
		}
		if w.SchemaVersion != 2 || s.NotBefore.IsZero() {
			return nil
		} // Never drain legacy/pre-activation backlog.
		var kind string
		e := tx.QueryRow(ctx, "SELECT kind FROM "+t+" WHERE id=$1 AND "+owner+"=$2 AND created_at>clock_timestamp()-interval '24 hours' AND created_at >= $3", w.ID, w.Actor, s.NotBefore).Scan(&kind)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		if !remoteKindAllowed(kind) {
			return nil
		}
		rows, e := tx.Query(ctx, `SELECT d.installation_id,d.session_id,d.generation FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id WHERE d.realm=$1 AND a.realm=$1 AND d.transport='fcm' AND d.binding_verified AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND (($1='provider' AND a.provider_id=$2) OR ($1='customer' AND a.customer_id=$2)) ORDER BY d.installation_id LIMIT 101`, w.Realm, w.Actor)
		if e != nil {
			return e
		}
		items := []work{}
		for rows.Next() {
			item := w
			if e = rows.Scan(&item.Installation, &item.Session, &item.Generation); e != nil {
				rows.Close()
				return e
			}
			items = append(items, item)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		if len(items) > 100 {
			return ErrUnavailable
		}
		for _, item := range items {
			tag, e := tx.Exec(ctx, `INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id,binding_generation) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, item.Realm, item.ID, item.Installation, item.Session, item.Generation)
			if e != nil {
				return e
			}
			if tag.RowsAffected() != 1 {
				continue
			} // Existing logical per-installation work remains historical.
			payload, _ := json.Marshal(item)
			if e = postgres.Enqueue(ctx, tx, "notification.push.device", fmt.Sprintf("notification:push:device:%s:%d:%s", item.Realm, item.ID, item.Installation), payload, time.Now()); e != nil {
				return e
			}
		}
		return lockLease(ctx, tx, job, "notification.push") // row locks/expansion may have consumed the lease
	})
}

// Deliver uses a durable fenced job lease and persisted per-device state. It never
// holds a database connection across FCM I/O. The foreground receipt cutoff is
// this decision, not a guess based on whether an SSE socket appears connected.
func (s *Store) Deliver(ctx context.Context, job *postgres.Job) error {
	w, e := decodeWork(job)
	if e != nil || w.Installation == "" || w.Session == "" {
		return ErrUnavailable
	}
	t, owner, _ := table(w.Realm)
	var token, href, state, kind string
	var permitted, received bool
	var deliveryAttempts int
	var created, sessionExpiry, expires time.Time
	admitted, probe, handled := false, false, false
	// Admission and attempt counter must be fenced atomically. Release the DB
	// transaction before any transport call; already admitted network I/O cannot
	// be recalled after later revocation or lease expiry.
	e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockLease(ctx, tx, job, "notification.push.device"); err != nil {
			return err
		}
		if w.SchemaVersion != 2 || w.Generation < 1 {
			return markTx(ctx, tx, w, "suppressed", "binding.legacy")
		}
		if s.NotBefore.IsZero() {
			return markTx(ctx, tx, w, "suppressed", "policy.disabled")
		}
		// Match registration/revocation lock order: session before device.
		var active bool
		e := tx.QueryRow(ctx, `SELECT revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions WHERE id=$1 AND realm=$2 AND (($2='provider' AND provider_id=$3) OR ($2='customer' AND customer_id=$3)) FOR UPDATE`, w.Session, w.Realm, w.Actor).Scan(&active)
		if errors.Is(e, pgx.ErrNoRows) || e == nil && !active {
			return markTx(ctx, tx, w, "suppressed", "session.changed")
		}
		if e != nil {
			return e
		}
		err := tx.QueryRow(ctx, `SELECT d.token,n.href,p.state,n.kind,n.created_at,a.expires_at,p.attempts,
 a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND n.created_at>clock_timestamp()-interval '24 hours',
 EXISTS(SELECT 1 FROM notification_receipts r WHERE r.realm=$1 AND r.notification_id=$2 AND r.installation_id=$3 AND r.session_id=$4 AND r.binding_generation=$6)
 FROM notification_push_deliveries p JOIN notification_devices d ON d.installation_id=p.installation_id AND d.realm=p.realm AND d.session_id=p.session_id AND d.generation=p.binding_generation AND d.binding_verified AND d.transport='fcm'
 JOIN auth_sessions a ON a.id=d.session_id JOIN `+t+` n ON n.id=p.notification_id
 WHERE p.realm=$1 AND p.notification_id=$2 AND p.installation_id=$3 AND p.session_id=$4 AND p.binding_generation=$6 AND n.`+owner+`=$5 AND a.realm=$1 AND (($1='provider' AND a.provider_id=$5) OR ($1='customer' AND a.customer_id=$5)) FOR UPDATE OF d,p`, w.Realm, w.ID, w.Installation, w.Session, w.Actor, w.Generation).Scan(&token, &href, &state, &kind, &created, &sessionExpiry, &deliveryAttempts, &permitted, &received)
		if errors.Is(err, pgx.ErrNoRows) {
			return markTx(ctx, tx, w, "suppressed", "session.changed")
		}
		if err != nil {
			return err
		}
		if state != "pending" {
			return nil
		}
		if !remoteKindAllowed(kind) {
			return markTx(ctx, tx, w, "suppressed", "policy.disabled")
		}
		if !permitted || received {
			return markTx(ctx, tx, w, "suppressed", "foreground.or.expired")
		}
		if created.Before(s.NotBefore) {
			return markTx(ctx, tx, w, "suppressed", "policy.before_cutoff")
		}
		expires = created.Add(24 * time.Hour)
		if deliveryAttempts >= 6 {
			result, err := postgres.FinishPushTx(ctx, tx, job, postgres.PushOutcome{Code: "push.attempts_exhausted", ExpiresAt: expires})
			if err != nil {
				return err
			}
			handled = true
			return markPushCompletion(ctx, tx, w, result)
		}
		// The shared circuit is consulted only after current realm, owner,
		// generation, receipt, cutoff and preference checks. No external I/O
		// occurs while the row is locked.
		lane, err := lockPushLane(ctx, tx)
		if err != nil {
			return err
		}
		if err := lockLease(ctx, tx, job, "notification.push.device"); err != nil {
			return err
		}
		// Clock conditions can change while waiting for the lane row.
		var now time.Time
		if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
			return err
		}
		if !expires.After(now) || !sessionExpiry.After(now) {
			return markTx(ctx, tx, w, "suppressed", "foreground.or.expired")
		}
		if until := lane.deferUntil(now); !until.IsZero() {
			result, e := postgres.FinishPushTx(ctx, tx, job, postgres.PushOutcome{Code: "push.cooldown", RetryAt: until, ExpiresAt: expires})
			if e != nil {
				return e
			}
			handled = true
			return markPushCompletion(ctx, tx, w, result)
		}
		if s.Sender == nil {
			result, e := postgres.FinishPushTx(ctx, tx, job, postgres.PushOutcome{Code: "push.configuration", ExpiresAt: expires})
			if e != nil {
				return e
			}
			if e = markPushCompletion(ctx, tx, w, result); e != nil {
				return e
			}
			if e = blockPushLane(ctx, tx, "push.configuration", time.Time{}); e != nil {
				return e
			}
			handled = true
			return nil
		}
		if lane.needsProbe() {
			if err := reserveProbe(ctx, tx, job.Token); err != nil {
				return err
			}
			probe = true
		}
		if err := lockLease(ctx, tx, job, "notification.push.device"); err != nil {
			return err
		}
		// Row locks can consume time, and projected SELECT expressions may
		// have been evaluated before a lock wait. Reauthorize in this fresh
		// statement at the final attempt mutation, with the rows already locked.
		tag, err := tx.Exec(ctx, `UPDATE notification_push_deliveries p SET attempts=attempts+1,updated_at=clock_timestamp()
 WHERE p.realm=$1 AND p.notification_id=$2 AND p.installation_id=$3 AND p.session_id=$4 AND p.binding_generation=$5 AND p.state='pending'
 AND EXISTS(SELECT 1 FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id
 WHERE d.realm=$1 AND d.installation_id=$3 AND d.session_id=$4 AND d.generation=$5 AND d.token=$6 AND d.binding_verified AND d.transport='fcm'
 AND a.realm=$1 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp()
 AND (($1='provider' AND a.provider_id=$7) OR ($1='customer' AND a.customer_id=$7)))
 AND EXISTS(SELECT 1 FROM `+t+` n WHERE n.id=$2 AND n.`+owner+`=$7 AND n.kind=$8 AND n.created_at=$9
 AND n.created_at >= $10 AND n.created_at+interval '24 hours'>clock_timestamp())
 AND NOT EXISTS(SELECT 1 FROM notification_receipts r WHERE r.realm=$1 AND r.notification_id=$2 AND r.installation_id=$3 AND r.session_id=$4 AND r.binding_generation=$5)`,
			w.Realm, w.ID, w.Installation, w.Session, w.Generation, token, w.Actor, kind, created, s.NotBefore)
		if err != nil {
			return err
		}
		admitted = tag.RowsAffected() == 1
		if !admitted {
			if probe {
				if err := closePushProbe(ctx, tx, job.Token, false); err != nil {
					return err
				}
			}
			return markTx(ctx, tx, w, "suppressed", "foreground.or.expired")
		}
		return nil
	})
	if e != nil {
		return e
	}
	if handled {
		return postgres.ErrPushHandled
	}
	if !admitted {
		return nil
	}
	e = s.Sender.Send(ctx, Message{Token: token, Realm: w.Realm, NotificationID: strconv.FormatInt(w.ID, 10), Path: href, ExpiresAt: expires})
	// A canceled send context must not turn a known result into a generic
	// short retry. No more network I/O; give durable finalization a bounded
	// independent window. A DB outage still leaves a recoverable ambiguous lease.
	finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancelFinish()
	if errors.Is(e, ErrInvalidToken) {
		err := postgres.InTx(finishCtx, s.DB, func(tx pgx.Tx) error {
			if err := lockLease(finishCtx, tx, job, "notification.push.device"); err != nil {
				return err
			}
			// Exact binding-generation cleanup; a newer registration survives.
			if _, err := tx.Exec(finishCtx, `DELETE FROM notification_devices WHERE realm=$1 AND installation_id=$2 AND session_id=$3 AND token=$4 AND generation=$5 AND binding_verified`, w.Realm, w.Installation, w.Session, token, w.Generation); err != nil {
				return err
			}
			if err := markTx(finishCtx, tx, w, "invalid", "token.invalid"); err != nil {
				return err
			}
			if probe {
				return closePushProbe(finishCtx, tx, job.Token, true)
			}
			return nil
		})
		return unpersistedPush(err)
	}
	if e != nil {
		outcome := classifyPushOutcome(e, expires)
		err := postgres.InTx(finishCtx, s.DB, func(tx pgx.Tx) error {
			if err := lockLease(finishCtx, tx, job, "notification.push.device"); err != nil {
				return err
			}
			result, err := postgres.FinishPushTx(finishCtx, tx, job, outcome)
			if err != nil {
				return err
			}
			if err = markPushCompletion(finishCtx, tx, w, result); err != nil {
				return err
			}
			if outcome.Code == "push.project_mismatch" {
				// Quarantine only the exact old generation; retain the session
				// and original token for explicit safe re-registration/review.
				if _, err = tx.Exec(finishCtx, `UPDATE notification_devices SET binding_verified=false WHERE realm=$1 AND installation_id=$2 AND session_id=$3 AND token=$4 AND generation=$5 AND binding_verified`, w.Realm, w.Installation, w.Session, token, w.Generation); err != nil {
					return err
				}
			}
			if laneBlockDuration(outcome.Code) > 0 {
				return blockPushLane(finishCtx, tx, outcome.Code, outcome.RetryAt)
			}
			if probe {
				return closePushProbe(finishCtx, tx, job.Token, false)
			}
			return nil
		})
		if err != nil {
			return unpersistedPush(err)
		}
		return postgres.ErrPushHandled
	}
	err := postgres.InTx(finishCtx, s.DB, func(tx pgx.Tx) error {
		if e := lockLease(finishCtx, tx, job, "notification.push.device"); e != nil {
			return e
		}
		if err := markTx(finishCtx, tx, w, "sent", ""); err != nil {
			return err
		}
		if probe {
			return closePushProbe(finishCtx, tx, job.Token, true)
		}
		return nil
	})
	return unpersistedPush(err)
}
func markTx(ctx context.Context, tx pgx.Tx, w work, state, code string) error {
	_, e := tx.Exec(ctx, `UPDATE notification_push_deliveries SET state=$5,last_error_code=$6,updated_at=clock_timestamp() WHERE realm=$1 AND notification_id=$2 AND installation_id=$3 AND session_id=$4 AND binding_generation=$7 AND state='pending'`, w.Realm, w.ID, w.Installation, w.Session, state, code, w.Generation)
	return e
}
