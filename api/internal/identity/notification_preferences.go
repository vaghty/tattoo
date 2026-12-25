package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrNotificationPreferences       = errors.New("notification.invalid_preferences")
	ErrNotificationPreferenceVersion = errors.New("notification.preferences_version_conflict")
)

const notificationPreferenceTimeZone = "Asia/Tehran"

// NotificationPushPreferences expresses requested optional push preferences,
// NOT approved channels, consent, per-device permission or delivery state.
type NotificationPushPreferences struct {
	Appointments  bool `json:"appointments"`
	Consultations bool `json:"consultations"`
	Reviews       bool `json:"reviews"`
	Reminders     bool `json:"reminders"`
	Subscriptions bool `json:"subscriptions"`
	Digest        bool `json:"digest"`
}

type NotificationQuietHours struct {
	Enabled  bool   `json:"enabled"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Timezone string `json:"timezone"`
}

// DispatchEnforced remains false until the entire supported preference
// contract is enforced. Only a bounded set of existing optional push kinds
// is evaluated in delivery; no essential inbox, security or SMS change.
type NotificationPreferences struct {
	SchemaVersion    int                         `json:"schema_version"`
	Version          int64                       `json:"version"`
	Push             NotificationPushPreferences `json:"push"`
	QuietHours       NotificationQuietHours      `json:"quiet_hours"`
	DispatchEnforced bool                        `json:"dispatch_enforced"`
}

func defaultNotificationPreferences() NotificationPreferences {
	return NotificationPreferences{
		SchemaVersion: 1, Version: 1,
		Push:       NotificationPushPreferences{Appointments: true, Consultations: true, Reviews: true},
		QuietHours: NotificationQuietHours{Start: "22:00", End: "08:00", Timezone: notificationPreferenceTimeZone},
	}
}

// Only exact writable fields are accepted. Unknown (including realm/owner,
// SMS, essential/security, timezone, schema/version and dispatch flags),
// case-folded, duplicated, null and empty objects are rejected.
type NotificationPreferencesPatch struct {
	push                 map[string]bool
	quietEnabled         *bool
	quietStart, quietEnd *string
}

func strictPreferenceObject(data []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, ErrNotificationPreferences
	}
	fields := map[string]json.RawMessage{}
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok {
			return nil, ErrNotificationPreferences
		}
		if _, duplicate := fields[name]; duplicate {
			return nil, ErrNotificationPreferences
		}
		var raw json.RawMessage
		if e := dec.Decode(&raw); e != nil {
			return nil, ErrNotificationPreferences
		}
		fields[name] = raw
	}
	tok, err = dec.Token()
	if err != nil || tok != json.Delim('}') || len(fields) == 0 {
		return nil, ErrNotificationPreferences
	}
	if _, err = dec.Token(); err != io.EOF {
		return nil, ErrNotificationPreferences
	}
	return fields, nil
}

func preferenceBool(raw json.RawMessage) (bool, error) {
	switch strings.TrimSpace(string(raw)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, ErrNotificationPreferences
}
func preferenceString(raw json.RawMessage) (string, error) {
	data := strings.TrimSpace(string(raw))
	if len(data) < 2 || data[0] != '"' {
		return "", ErrNotificationPreferences
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", ErrNotificationPreferences
	}
	return v, nil
}

func (p *NotificationPreferencesPatch) UnmarshalJSON(data []byte) error {
	fields, err := strictPreferenceObject(data)
	if err != nil {
		return err
	}
	var patch NotificationPreferencesPatch
	for key, raw := range fields {
		children, err := strictPreferenceObject(raw)
		if err != nil {
			return err
		}
		switch key {
		case "push":
			patch.push = make(map[string]bool, len(children))
			for kind, value := range children {
				switch kind {
				case "appointments", "consultations", "reviews", "reminders", "subscriptions", "digest":
				default:
					return ErrNotificationPreferences
				}
				b, err := preferenceBool(value)
				if err != nil {
					return err
				}
				patch.push[kind] = b
			}
		case "quiet_hours":
			for name, value := range children {
				switch name {
				case "enabled":
					b, err := preferenceBool(value)
					if err != nil {
						return err
					}
					patch.quietEnabled = &b
				case "start", "end":
					v, err := preferenceString(value)
					if err != nil {
						return err
					}
					if name == "start" {
						patch.quietStart = &v
					} else {
						patch.quietEnd = &v
					}
				default:
					return ErrNotificationPreferences
				}
			}
		default:
			return ErrNotificationPreferences
		}
	}
	*p = patch
	return nil
}

// Canonical API clock is ASCII HH:MM in a fixed Persian local time zone.
// Presentation localization is separate. Equal endpoints are invalid even
// when disabled, rather than silently meaning 24 hours or no quiet time.
func notificationClockMinute(v string) (int, error) {
	if len(v) != 5 || v[2] != ':' {
		return 0, ErrNotificationPreferences
	}
	for _, i := range []int{0, 1, 3, 4} {
		if v[i] < '0' || v[i] > '9' {
			return 0, ErrNotificationPreferences
		}
	}
	h := int(v[0]-'0')*10 + int(v[1]-'0')
	m := int(v[3]-'0')*10 + int(v[4]-'0')
	if h > 23 || m > 59 {
		return 0, ErrNotificationPreferences
	}
	return h*60 + m, nil
}
func notificationClockString(minute int) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}
func (q NotificationQuietHours) minutes() (int, int, error) {
	start, err := notificationClockMinute(q.Start)
	if err != nil {
		return 0, 0, err
	}
	end, err := notificationClockMinute(q.End)
	if err != nil || start == end || q.Timezone != notificationPreferenceTimeZone {
		return 0, 0, ErrNotificationPreferences
	}
	return start, end, nil
}

// Contains defines the persisted setting's intended semantics [start,end),
// including overnight windows. The bounded optional push evaluator uses it.
func (q NotificationQuietHours) Contains(at time.Time) (bool, error) {
	start, end, err := q.minutes()
	if err != nil {
		return false, err
	}
	if at.IsZero() {
		return false, ErrNotificationPreferences
	}
	if !q.Enabled {
		return false, nil
	}
	tehran, err := time.LoadLocation(notificationPreferenceTimeZone)
	if err != nil {
		return false, err
	}
	local := at.In(tehran)
	minute := local.Hour()*60 + local.Minute()
	if start < end {
		return minute >= start && minute < end, nil
	}
	return minute >= start || minute < end, nil
}

func (p NotificationPreferencesPatch) apply(current NotificationPreferences, realm string) (NotificationPreferences, error) {
	if len(p.push) == 0 && p.quietEnabled == nil && p.quietStart == nil && p.quietEnd == nil {
		return current, ErrNotificationPreferences
	}
	for kind, value := range p.push {
		switch kind {
		case "appointments":
			current.Push.Appointments = value
		case "consultations":
			current.Push.Consultations = value
		case "reviews":
			current.Push.Reviews = value
		case "reminders":
			current.Push.Reminders = value
		case "subscriptions":
			current.Push.Subscriptions = value
		case "digest":
			current.Push.Digest = value
		default:
			return current, ErrNotificationPreferences
		}
	}
	if p.quietEnabled != nil {
		current.QuietHours.Enabled = *p.quietEnabled
	}
	if p.quietStart != nil {
		current.QuietHours.Start = *p.quietStart
	}
	if p.quietEnd != nil {
		current.QuietHours.End = *p.quietEnd
	}
	if realm != "provider" && current.Push.Subscriptions {
		return current, ErrNotificationPreferences
	}
	if _, _, err := current.QuietHours.minutes(); err != nil {
		return current, err
	}
	return current, nil
}

// Shared serialization key used by authenticated writes and delivery reads.
func notificationPreferenceLockKey(session Session) string {
	return fmt.Sprintf("notification-preferences:%s:%d", session.Realm, session.Principal)
}

// Context is transaction-local and only ever derived from the freshly
// reauthorized trusted Session. Dedicated GUC names avoid broadening existing
// RLS policies or coupling this to business, device or staff privileges.
func preferenceContext(ctx context.Context, tx pgx.Tx, session Session) error {
	_, err := tx.Exec(ctx, `SELECT set_config('vaghty.notification_preference_realm',$1,true),set_config('vaghty.notification_preference_owner',$2,true)`, session.Realm, strconv.FormatInt(session.Principal, 10))
	return err
}
func readNotificationPreferences(ctx context.Context, tx pgx.Tx, session Session, forUpdate bool) (NotificationPreferences, bool, error) {
	var out = defaultNotificationPreferences()
	query := `SELECT schema_version,version,push_appointments,push_consultations,push_reviews,
 push_reminders,push_subscriptions,push_digest,quiet_enabled,quiet_start_minute,quiet_end_minute
 FROM notification_preferences WHERE realm=$1 AND principal_id=$2`
	if forUpdate {
		query += " FOR UPDATE"
	}
	var start, end int
	err := tx.QueryRow(ctx, query, session.Realm, session.Principal).Scan(&out.SchemaVersion, &out.Version, &out.Push.Appointments, &out.Push.Consultations, &out.Push.Reviews, &out.Push.Reminders, &out.Push.Subscriptions, &out.Push.Digest, &out.QuietHours.Enabled, &start, &end)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultNotificationPreferences(), false, nil
	}
	if err != nil {
		return NotificationPreferences{}, false, err
	}
	out.QuietHours.Start, out.QuietHours.End = notificationClockString(start), notificationClockString(end)
	return out, true, nil
}

// TryNotificationPreferencesForDelivery must be called only after the actual
// delivery, device, session and notification owner have been matched and the
// active family row locked. It uses the same account key and transaction-local
// RLS context as authenticated preferences. Do not wait on the account lock:
// PATCH takes it before locking a session and may be waiting on this family's
// row. A failed try is explicitly busy, never a virtual-default read. The
// successful shared transaction lock prevents concurrent PATCH (including an
// absent-row first write) until the admitted attempt transaction commits.
// This helper needs READ COMMITTED to read a fresh post-lock snapshot.
func TryNotificationPreferencesForDelivery(ctx context.Context, tx pgx.Tx, session Session) (NotificationPreferences, bool, error) {
	// Reentrant family lock in the delivery transaction; also protects this
	// internal helper against accidental use without a held active family.
	if err := LockActiveSession(ctx, tx, session); err != nil {
		return NotificationPreferences{}, false, err
	}
	var locked bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock_shared(hashtextextended($1,0))`, notificationPreferenceLockKey(session)).Scan(&locked); err != nil || !locked {
		return NotificationPreferences{}, false, err
	}
	if err := preferenceContext(ctx, tx, session); err != nil {
		return NotificationPreferences{}, false, err
	}
	out, _, err := readNotificationPreferences(ctx, tx, session, false)
	if err != nil {
		return NotificationPreferences{}, false, err
	}
	if err = CheckLockedSession(ctx, tx, session); err != nil {
		return NotificationPreferences{}, false, err
	}
	return out, true, nil
}

func (s *Service) NotificationPreferences(ctx context.Context, session Session) (out NotificationPreferences, err error) {
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		if err := LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		if err := preferenceContext(ctx, tx, session); err != nil {
			return err
		}
		var e error
		out, _, e = readNotificationPreferences(ctx, tx, session, false)
		if e != nil {
			return e
		}
		return CheckLockedSession(ctx, tx, session)
	})
	if err != nil {
		return NotificationPreferences{}, err
	}
	return
}

func (s *Service) PatchNotificationPreferences(ctx context.Context, session Session, patch NotificationPreferencesPatch, version int64) (out NotificationPreferences, err error) {
	if session.Realm != "provider" && session.Realm != "customer" || session.Principal < 1 || session.ID == "" {
		return out, ErrSession
	}
	if version < 1 {
		return out, ErrNotificationPreferences
	}
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		// Serialize the absent-row/default case as well as existing records across
		// devices. Lock this account key before the one active session row; no other
		// identity path takes this preference lock or any second session row here.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, notificationPreferenceLockKey(session)); err != nil {
			return err
		}
		if err := LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		if err := preferenceContext(ctx, tx, session); err != nil {
			return err
		}
		current, stored, err := readNotificationPreferences(ctx, tx, session, true)
		if err != nil {
			return err
		}
		if err = CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		if current.Version != version {
			return ErrNotificationPreferenceVersion
		}
		next, err := patch.apply(current, session.Realm)
		if err != nil {
			return err
		}
		if next == current {
			out = current
			return CheckLockedSession(ctx, tx, session)
		}
		if version == int64(^uint64(0)>>1) {
			return ErrNotificationPreferenceVersion
		}
		next.Version = current.Version + 1
		start, end, err := next.QuietHours.minutes()
		if err != nil {
			return err
		}
		args := []any{session.Realm, session.Principal, next.Version, next.Push.Appointments, next.Push.Consultations, next.Push.Reviews, next.Push.Reminders, next.Push.Subscriptions, next.Push.Digest, next.QuietHours.Enabled, start, end}
		if stored {
			tag, err := tx.Exec(ctx, `UPDATE notification_preferences SET version=$3,push_appointments=$4,push_consultations=$5,push_reviews=$6,push_reminders=$7,push_subscriptions=$8,push_digest=$9,quiet_enabled=$10,quiet_start_minute=$11,quiet_end_minute=$12 WHERE realm=$1 AND principal_id=$2 AND version=$13`, append(args, version)...)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrNotificationPreferenceVersion
			}
		} else {
			tag, err := tx.Exec(ctx, `INSERT INTO notification_preferences(realm,principal_id,version,push_appointments,push_consultations,push_reviews,push_reminders,push_subscriptions,push_digest,quiet_enabled,quiet_start_minute,quiet_end_minute) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT(realm,principal_id) DO NOTHING`, args...)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrNotificationPreferenceVersion
			}
		}
		out = next
		return CheckLockedSession(ctx, tx, session)
	})
	if err != nil {
		return NotificationPreferences{}, err
	}
	return
}
