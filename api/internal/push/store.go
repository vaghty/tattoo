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
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type Store struct {
	DB     *pgxpool.Pool
	Sender Sender
	// Explicit operator-approved lower bound on event creation. Zero is disabled.
	NotBefore time.Time
}
type work struct {
	Realm              string `json:"realm"`
	ID                 int64  `json:"notification_id"`
	Actor              int64  `json:"actor_id"`
	Installation       string `json:"installation_id,omitempty"`
	Session            string `json:"session_id,omitempty"`
	Generation         int64  `json:"binding_generation,omitempty"`
	SchemaVersion      int    `json:"schema_version,omitempty"`
	FanoutHighWater    *int64 `json:"fanout_high_water,omitempty"`
	CursorGeneration   int64  `json:"fanout_cursor_generation,omitempty"`
	CursorInstallation string `json:"fanout_cursor_installation,omitempty"`
	FanoutDone         bool   `json:"fanout_done,omitempty"`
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

// Historical financial inquiry, local mock and new-session inbox notices are never remote push.
func remoteKindAllowed(kind string) bool {
	// Subscription notices are approved for authenticated inbox only in 085.
	if strings.HasPrefix(kind, "subscription.") {
		return false
	}
	switch kind {
	case "appointment.payment", "appointment.settlement_requested", "booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "system.test", "security.new_session":
		return false
	default:
		return true
	}
}

// New provider request-expiry notices are private inbox-only (088). This
// recipient-specific restriction also fences historical queued parent/device
// work, without changing current customer expiry or every other kind policy.
func remoteRecipientAllowed(realm, kind string) bool {
	if realm == "provider" && (kind == "booking_request.expired" || kind == "custom_booking_request.expired") {
		return false
	}
	return remoteKindAllowed(kind)
}

// A page uses current active bindings under a finite, persisted generation
// cap. Generation allocation in authorized registrations is serialized with
// initial capture; no later registration can commit a same-owner generation
// below that bound. Existing generations may disappear or rotate, so delivery
// still reauthorizes each exact binding.
const fanoutEligible = ` FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id
 WHERE d.realm=$1 AND a.realm=$1 AND d.transport='fcm' AND d.binding_verified AND d.generation>0
 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp()
 AND (($1='provider' AND a.provider_id=$2) OR ($1='customer' AND a.customer_id=$2))`

func lockedParent(ctx context.Context, tx pgx.Tx, job *postgres.Job) (work, error) {
	if err := lockLease(ctx, tx, job, "notification.push"); err != nil {
		return work{}, err
	}
	var raw json.RawMessage
	if err := tx.QueryRow(ctx, `SELECT payload FROM jobs WHERE id=$1`, job.ID).Scan(&raw); err != nil {
		return work{}, err
	}
	durableJob := *job
	durableJob.Payload = raw
	w, err := decodeWork(&durableJob)
	if err != nil {
		return w, err
	}
	if w.SchemaVersion != 2 {
		return w, nil
	}
	if w.Installation != "" || w.Session != "" || w.Generation != 0 {
		return w, ErrUnavailable
	}
	if w.FanoutHighWater == nil && (w.CursorGeneration != 0 || w.CursorInstallation != "") {
		return w, ErrUnavailable
	}
	if w.FanoutHighWater != nil && (*w.FanoutHighWater < 0 || w.CursorGeneration < 0 || w.CursorGeneration > *w.FanoutHighWater || (w.CursorGeneration == 0) != (w.CursorInstallation == "")) {
		return w, ErrUnavailable
	}
	return w, nil
}
func (s *Store) eligibleParent(ctx context.Context, tx pgx.Tx, w work) (bool, error) {
	if w.SchemaVersion != 2 || s.NotBefore.IsZero() || w.FanoutDone {
		return false, nil
	}
	t, owner, _ := table(w.Realm)
	var kind string
	err := tx.QueryRow(ctx, "SELECT kind FROM "+t+" WHERE id=$1 AND "+owner+"=$2 AND created_at>clock_timestamp()-interval '24 hours' AND created_at >= $3", w.ID, w.Actor, s.NotBefore).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return remoteRecipientAllowed(w.Realm, kind), nil
}
func saveParent(ctx context.Context, tx pgx.Tx, job *postgres.Job, w work) error {
	raw, err := json.Marshal(w)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE jobs SET payload=$2 WHERE id=$1`, job.ID, raw); err != nil {
		return err
	}
	// Revalidate the durable lease after every potentially blocking operation.
	return lockLease(ctx, tx, job, "notification.push")
}

// captureFanoutHighWater is deliberately its own transaction. If a
// registration holds its session row and waits on the owner lock, inserting
// deliveries while holding that owner lock could deadlock on the implicit
// FK key-share session lock. Only nonlocking reads and the already locked
// job payload update happen here; release owner before any delivery insert.
// READ COMMITTED ensures the post-owner-lock generation read sees committed
// registrations even when they committed while our first row lock waited.
func (s *Store) captureFanoutHighWater(ctx context.Context, job *postgres.Job) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	w, err := lockedParent(ctx, tx, job)
	if err != nil {
		return err
	}
	if w.SchemaVersion != 2 || s.NotBefore.IsZero() || w.FanoutDone || w.FanoutHighWater != nil {
		return tx.Commit(ctx)
	}
	if err = postgres.LockNotificationOwnerGeneration(ctx, tx, w.Realm, w.Actor); err != nil {
		return err
	}
	if err = lockLease(ctx, tx, job, "notification.push"); err != nil {
		return err
	}
	allowed, err := s.eligibleParent(ctx, tx, w)
	if err != nil {
		return err
	}
	if !allowed {
		return tx.Commit(ctx)
	}
	var highWater int64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(max(d.generation),0)`+fanoutEligible, w.Realm, w.Actor).Scan(&highWater); err != nil {
		return err
	}
	// Persist even a zero high-water. A crash or lost acknowledgment between
	// this transaction and the first page cannot enlarge the original bound.
	w.FanoutHighWater = &highWater
	if err = saveParent(ctx, tx, job, w); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) Expand(ctx context.Context, job *postgres.Job) error {
	incoming, err := decodeWork(job)
	if err != nil {
		return err
	}
	if incoming.SchemaVersion == 2 && !s.NotBefore.IsZero() && !incoming.FanoutDone && incoming.FanoutHighWater == nil {
		if err = s.captureFanoutHighWater(ctx, job); err != nil {
			return err
		}
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		// Fresh durable payload: stale in-memory job replay is not authoritative.
		w, err := lockedParent(ctx, tx, job)
		if err != nil {
			return err
		}
		allowed, err := s.eligibleParent(ctx, tx, w)
		if err != nil {
			return err
		}
		if !allowed {
			return nil
		}
		if w.FanoutHighWater == nil {
			return ErrUnavailable
		} // never expand without the committed snapshot
		const pageSize = 50
		rows, err := tx.Query(ctx, `SELECT d.installation_id,d.session_id,d.generation`+fanoutEligible+`
 AND d.generation<=$3 AND (d.generation>$4 OR (d.generation=$4 AND d.installation_id>$5))
 ORDER BY d.generation,d.installation_id LIMIT 51`, w.Realm, w.Actor, *w.FanoutHighWater, w.CursorGeneration, w.CursorInstallation)
		if err != nil {
			return err
		}
		items := make([]work, 0, pageSize+1)
		for rows.Next() {
			item := work{Realm: w.Realm, ID: w.ID, Actor: w.Actor, SchemaVersion: w.SchemaVersion}
			if err = rows.Scan(&item.Installation, &item.Session, &item.Generation); err != nil {
				rows.Close()
				return err
			}
			items = append(items, item)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		limit := min(pageSize, len(items))
		for _, item := range items[:limit] {
			tag, e := tx.Exec(ctx, `INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id,binding_generation)
 VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, item.Realm, item.ID, item.Installation, item.Session, item.Generation)
			if e != nil {
				return e
			}
			if tag.RowsAffected() != 1 {
				continue
			}
			payload, _ := json.Marshal(item)
			if e = postgres.Enqueue(ctx, tx, "notification.push.device", fmt.Sprintf("notification:push:device:%s:%d:%s", item.Realm, item.ID, item.Installation), payload, time.Now()); e != nil {
				return e
			}
		}
		if len(items) > pageSize {
			// One deterministic continuation per page; cursor strictly advances.
			last := items[pageSize-1]
			next := w
			next.CursorGeneration = last.Generation
			next.CursorInstallation = last.Installation
			payload, _ := json.Marshal(next)
			key := fmt.Sprintf("notification:push:page:%s:%d:%d:%d:%s", w.Realm, w.ID, *w.FanoutHighWater, next.CursorGeneration, next.CursorInstallation)
			if err = postgres.Enqueue(ctx, tx, "notification.push", key, payload, time.Now()); err != nil {
				return err
			}
		}
		// Page completion, intents and continuation commit atomically. A replay
		// of an already committed page is no-op even if binding membership
		// changed before acknowledgment, preventing a second continuation fork.
		w.FanoutDone = true
		return saveParent(ctx, tx, job, w)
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
	e = pushAdmissionTx(ctx, s.DB, func(tx pgx.Tx) error {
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
		if !remoteRecipientAllowed(w.Realm, kind) {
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
		// Preferences are account-wide, but only the exact independently
		// classified optional inbox hints read them. Ownership is already
		// established by the joined, locked session+device+delivery query.
		optional := identity.OptionalPushPreferenceCategory(kind) != ""
		var preferences identity.NotificationPreferences
		preferenceExpiry := expires
		if optional {
			if err := lockLease(ctx, tx, job, "notification.push.device"); err != nil {
				return err
			}
			if !optionalPushRecipient(kind, w.Realm) {
				return markTx(ctx, tx, w, "suppressed", "policy.optional_recipient")
			}
			var ready bool
			session := identity.Session{ID: w.Session, Realm: w.Realm, Principal: w.Actor}
			preferences, ready, err = identity.TryNotificationPreferencesForDelivery(ctx, tx, session)
			// Fresh lease after any DB read/lock, including session expiry.
			if leaseErr := lockLease(ctx, tx, job, "notification.push.device"); leaseErr != nil {
				return leaseErr
			}
			if errors.Is(err, identity.ErrSession) {
				return markTx(ctx, tx, w, "suppressed", "session.changed")
			}
			if err != nil {
				return err
			}
			if sessionExpiry.Before(preferenceExpiry) {
				preferenceExpiry = sessionExpiry
			}
			var now time.Time
			if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
				return err
			}
			if !preferenceExpiry.After(now) {
				if err := lockLease(ctx, tx, job, "notification.push.device"); err != nil {
					return err
				}
				return markTx(ctx, tx, w, "suppressed", "foreground.or.expired")
			}
			if !ready {
				handled, err = deferOptionalPush(ctx, tx, job, w, "push.preference_busy", now.Add(15*time.Second), preferenceExpiry)
				return err
			}
			stop, done, err := checkOptionalPushPreference(ctx, tx, job, w, preferences, kind, now, preferenceExpiry)
			if stop || err != nil {
				handled = done
				return err
			}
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
		// The lane can be contended across a quiet-hour boundary. The shared
		// account lock still protects the same preference snapshot; evaluate
		// it again at this fresh database clock before any attempt/probe.
		if optional {
			stop, done, err := checkOptionalPushPreference(ctx, tx, job, w, preferences, kind, now, preferenceExpiry)
			if stop || err != nil {
				handled = done
				return err
			}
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
