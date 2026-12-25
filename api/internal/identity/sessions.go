package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrSessionMissing  = errors.New("auth.session_not_found")
	ErrSessionInput    = errors.New("auth.invalid_session")
	ErrSessionName     = errors.New("auth.invalid_device_name")
	ErrSessionVersion  = errors.New("auth.session_version_conflict")
	ErrCurrentSession  = errors.New("auth.use_logout")
	ErrReauthenticate  = errors.New("auth.reauthentication_required")
	ErrBindingConflict = errors.New("notification.binding_conflict")
)

const sessionPageSize = 30

// SessionDevice describes a family, not a physical hardware identity or proof
// of OS receipt. LastAuthenticatedAt means only a successful login or refresh.
type SessionDevice struct {
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Version             int64      `json:"version"`
	Current             bool       `json:"current"`
	CreatedAt           time.Time  `json:"created_at"`
	LastAuthenticatedAt *time.Time `json:"last_authenticated_at"`
	ExpiresAt           time.Time  `json:"expires_at"`
	PushRegistered      bool       `json:"push_registered"`
}

type SessionDevices struct {
	Items      []SessionDevice `json:"items"`
	NextCursor string          `json:"next_cursor"`
}

func validSessionID(id string) bool {
	if len(id) != 30 || !strings.HasPrefix(id, "ses_") || id[4] < '0' || id[4] > '7' {
		return false
	}
	for _, c := range id[4:] {
		if !strings.ContainsRune("0123456789ABCDEFGHJKMNPQRSTVWXYZ", c) {
			return false
		}
	}
	return true
}

func validDeviceName(name string) bool {
	if name == "" || !utf8.ValidString(name) || len(name) > 256 || utf8.RuneCountInString(name) > 64 {
		return false
	}
	for _, c := range name {
		// Permit Persian ZWNJ/ZWJ, not bidi overrides, invisible format/control
		// characters or HTML-like device labels.
		if unicode.IsControl(c) || (unicode.Is(unicode.Cf, c) && c != '\u200c' && c != '\u200d') || c == '<' || c == '>' {
			return false
		}
	}
	return true
}

// LockActiveSession is for a trusted, authenticated transport Session value.
// It makes session-family expiry/revocation an admission check inside the
// transaction. Realm and owner are rechecked rather than trusted from ID alone.
func LockActiveSession(ctx context.Context, tx pgx.Tx, session Session) error {
	if session.Realm != "provider" && session.Realm != "customer" || session.ID == "" || session.Principal < 1 {
		return ErrSession
	}
	// PostgreSQL may evaluate the SELECT projection before actually obtaining
	// the row lock, even when no competing transaction changes the row. The
	// first query acquires the owned row; never trust its temporal projection.
	var beforeLock bool
	err := tx.QueryRow(ctx, `SELECT revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions
  WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3)) FOR UPDATE`,
		session.ID, session.Realm, session.Principal).Scan(&beforeLock)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSession
	}
	if err != nil {
		return err
	}
	return CheckLockedSession(ctx, tx, session)
}

// CheckLockedSession performs a fresh database-clock check after acquiring
// the family row lock. Callers must already hold that lock; recheck after
// another contended lock and before admitting related transactional effects.
func CheckLockedSession(ctx context.Context, tx pgx.Tx, session Session) error {
	var active bool
	err := tx.QueryRow(ctx, `SELECT revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions
 WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`,
		session.ID, session.Realm, session.Principal).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !active {
		return ErrSession
	}
	return err
}

// Session managers serialize same-owner mutations before taking session
// locks to prevent A-revokes-B / B-revokes-A lock cycles. Different realms
// and principals are independent.
func lockSessionManager(ctx context.Context, tx pgx.Tx, session Session) error {
	if session.Realm != "provider" && session.Realm != "customer" || session.Principal < 1 {
		return ErrSession
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("auth-session-management:%s:%d", session.Realm, session.Principal)); err != nil {
		return err
	}
	return LockActiveSession(ctx, tx, session)
}

const sessionView = `SELECT a.id,a.device_name,a.metadata_version,a.id=$3,a.created_at,a.last_authenticated_at,a.expires_at,
 EXISTS(SELECT 1 FROM notification_devices d WHERE d.realm=a.realm AND d.session_id=a.id AND d.transport='fcm' AND d.binding_verified)
 FROM auth_sessions a WHERE a.realm=$1 AND (($1='customer' AND a.customer_id=$2) OR ($1='provider' AND a.provider_id=$2))
 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp()`

type sessionScanner interface{ Scan(...any) error }

func scanSession(row sessionScanner, out *SessionDevice) error {
	return row.Scan(&out.ID, &out.Name, &out.Version, &out.Current, &out.CreatedAt, &out.LastAuthenticatedAt, &out.ExpiresAt, &out.PushRegistered)
}

func (s *Service) ListSessions(ctx context.Context, session Session, before string) (out SessionDevices, err error) {
	out.Items = []SessionDevice{}
	if before != "" && !validSessionID(before) {
		return out, ErrSessionInput
	}
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		if err := LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, sessionView+` AND ($4='' OR a.id<$4) ORDER BY a.id DESC LIMIT $5`, session.Realm, session.Principal, session.ID, before, sessionPageSize+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item SessionDevice
			if err = scanSession(rows, &item); err != nil {
				return err
			}
			out.Items = append(out.Items, item)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		rows.Close()
		if err = CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		if len(out.Items) > sessionPageSize {
			out.Items = out.Items[:sessionPageSize]
			out.NextCursor = out.Items[sessionPageSize-1].ID
		}
		return nil
	})
	if err != nil {
		return SessionDevices{}, err
	}
	return
}

func (s *Service) RenameSession(ctx context.Context, session Session, id, name string, version int64) (out SessionDevice, err error) {
	name = strings.TrimSpace(name)
	if !validSessionID(id) || version < 1 {
		return out, ErrSessionInput
	}
	if !validDeviceName(name) {
		return out, ErrSessionName
	}
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockSessionManager(ctx, tx, session); err != nil {
			return err
		}
		var previous string
		var current int64
		var available bool
		err := tx.QueryRow(ctx, `SELECT device_name,metadata_version,revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions
   WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3)) FOR UPDATE`, id, session.Realm, session.Principal).Scan(&previous, &current, &available)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionMissing
		}
		if err != nil {
			return err
		}
		if err = CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		// The target may have expired while waiting for its lock without a row
		// version change. Re-read all decision facts under the acquired lock.
		err = tx.QueryRow(ctx, `SELECT device_name,metadata_version,revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions
   WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`, id, session.Realm, session.Principal).Scan(&previous, &current, &available)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !available {
			return ErrSessionMissing
		}
		if err != nil {
			return err
		}
		if current != version {
			return ErrSessionVersion
		}
		if previous != name {
			if _, err = tx.Exec(ctx, `UPDATE auth_sessions SET device_name=$4,metadata_version=metadata_version+1
     WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`, id, session.Realm, session.Principal, name); err != nil {
				return err
			}
		}
		err = scanSession(tx.QueryRow(ctx, sessionView+` AND a.id=$4`, session.Realm, session.Principal, session.ID, id), &out)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionMissing
		}
		if err != nil {
			return err
		}
		return CheckLockedSession(ctx, tx, session)
	})
	if err != nil {
		return SessionDevice{}, err
	}
	return
}

// revokeBinding removes registration only from the same realm's exact family.
// Worker pre-send reauthorization is mandatory; accepted external notifications
// cannot be recalled.
func revokeBinding(ctx context.Context, tx pgx.Tx, realm, id string) error {
	_, err := tx.Exec(ctx, `DELETE FROM notification_devices WHERE realm=$1 AND session_id=$2`, realm, id)
	return err
}

// recordSecurityNotice is a same-transaction realm-specific inbox and audit
// entry. No phone, token, location or device label is embedded in notice copy.
func recordSecurityNotice(ctx context.Context, tx pgx.Tx, session Session, event, resource, key, requestID string) error {
	if requestID == "" {
		requestID = newID("request")
	}
	table, col, href := "customer_notifications", "customer_id", "/account/"
	if session.Realm == "provider" {
		table, col, href = "provider_notifications", "provider_id", "/provider/profile/"
	} else if session.Realm != "customer" {
		return ErrSession
	}
	title := "خروج از یک نشست حساب"
	if event == "security.revoke_others" {
		title = "خروج از نشست‌های دیگر حساب"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id)
   VALUES($1,$2,$3,$4,'owner_request',$5)`, session.Realm, strconv.FormatInt(session.Principal, 10), event, resource, requestID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO `+table+`(`+col+`,kind,title,body,href,event_key) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(event_key) DO NOTHING`,
		session.Principal, event, title, "نشست‌های حساب خود را بررسی کنید.", href, key)
	return err
}

// RevokeSession never accepts the current family as a remote target. A
// repeated remote revoke of an owned family is a true no-op; foreign or absent
// opaque IDs share ErrSessionMissing.
func (s *Service) RevokeSession(ctx context.Context, session Session, id, requestID string) error {
	if !validSessionID(id) {
		return ErrSessionInput
	}
	return postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockSessionManager(ctx, tx, session); err != nil {
			return err
		}
		if id == session.ID {
			return ErrCurrentSession
		}
		var revoked *time.Time
		var expired bool
		err := tx.QueryRow(ctx, `SELECT revoked_at,expires_at<=clock_timestamp() FROM auth_sessions
    WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3)) FOR UPDATE`, id, session.Realm, session.Principal).Scan(&revoked, &expired)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionMissing
		}
		if err != nil {
			return err
		}
		if err = CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT revoked_at,expires_at<=clock_timestamp() FROM auth_sessions
    WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`, id, session.Realm, session.Principal).Scan(&revoked, &expired)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionMissing
		}
		if err != nil {
			return err
		}
		if revoked != nil || expired {
			return nil
		}

		if _, err = tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp(),revoked_reason='remote' WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3)) AND revoked_at IS NULL`, id, session.Realm, session.Principal); err != nil {
			return err
		}
		if err = revokeBinding(ctx, tx, session.Realm, id); err != nil {
			return err
		}
		if err = recordSecurityNotice(ctx, tx, session, "security.session_revoked", id, "security:session-revoked:"+id, requestID); err != nil {
			return err
		}
		return CheckLockedSession(ctx, tx, session)
	})
}

// requireRecentLockedSession checks current family and original OTP time
// after lock acquisition, never refresh time. A completed receipt does not
// need a second OTP because no new mutation occurs.
func requireRecentLockedSession(ctx context.Context, tx pgx.Tx, session Session) error {
	if err := CheckLockedSession(ctx, tx, session); err != nil {
		return err
	}
	var recent bool
	err := tx.QueryRow(ctx, `SELECT created_at>clock_timestamp()-interval '10 minutes' FROM auth_sessions WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`, session.ID, session.Realm, session.Principal).Scan(&recent)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSession
	}
	if err != nil {
		return err
	}
	if !recent {
		return ErrReauthenticate
	}
	return nil
}

// RevokeOthers is a durable logical command scoped to the authenticated
// account, realm and current family. A completed retry returns the original
// count (even if a new family has since logged in); it never reselects targets.
// New commands require fresh OTP. Before reading a completed receipt, current
// family authorization is always rechecked. The receipt is bound to this
// exact family and cannot be replayed as a new command by a different family.
func (s *Service) RevokeOthers(ctx context.Context, session Session, key, requestID string) (count int, err error) {
	body, err := json.Marshal(struct {
		SessionID string `json:"session_id"`
	}{session.ID})
	if err != nil {
		return 0, err
	}
	result, err := postgres.Execute(ctx, s.db, postgres.Command{
		Realm: session.Realm, ActorID: strconv.FormatInt(session.Principal, 10), Operation: "auth.sessions.revoke_others", Key: key, Body: body,
		Authorize: func(tx pgx.Tx) error { return lockSessionManager(ctx, tx, session) },
	}, func(tx pgx.Tx) (postgres.Result, error) {
		if err := requireRecentLockedSession(ctx, tx, session); err != nil {
			return postgres.Result{}, err
		}
		// Capture and lock the initial owned roster before the update. A later
		// login is not selected by the command. The first SELECT's clock filter can
		// become stale while waiting; the UPDATE rechecks expiry only after all
		// target row locks are acquired. OTP time and current family are checked
		// again after that wait. No cross-realm or unrelated principal rows lock.
		var roster []string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(id ORDER BY id),ARRAY[]::text[]) FROM (
    SELECT id FROM auth_sessions WHERE realm=$1 AND (($1='customer' AND customer_id=$2) OR ($1='provider' AND provider_id=$2)) AND id<>$3
     AND revoked_at IS NULL AND expires_at>clock_timestamp() ORDER BY id FOR UPDATE
   ) owned`, session.Realm, session.Principal, session.ID).Scan(&roster); err != nil {
			return postgres.Result{}, err
		}
		if err := requireRecentLockedSession(ctx, tx, session); err != nil {
			return postgres.Result{}, err
		}
		var n int
		if err := tx.QueryRow(ctx, `WITH revoked AS (
    UPDATE auth_sessions SET revoked_at=clock_timestamp(),revoked_reason='revoke_others'
    WHERE realm=$1 AND (($1='customer' AND customer_id=$2) OR ($1='provider' AND provider_id=$2)) AND id<>$3
    AND id=ANY($4::text[]) AND revoked_at IS NULL AND expires_at>clock_timestamp() RETURNING id
   ), unbound AS (
    DELETE FROM notification_devices d USING revoked r WHERE d.realm=$1 AND d.session_id=r.id RETURNING d.session_id
   ) SELECT count(*) FROM revoked`, session.Realm, session.Principal, session.ID, roster).Scan(&n); err != nil {
			return postgres.Result{}, err
		}
		if n > 0 {
			if err := recordSecurityNotice(ctx, tx, session, "security.revoke_others", session.ID, "security:revoke-others:"+newID("event"), requestID); err != nil {
				return postgres.Result{}, err
			}
		}
		if err := requireRecentLockedSession(ctx, tx, session); err != nil {
			return postgres.Result{}, err
		}
		response, err := json.Marshal(struct {
			Count int `json:"revoked_count"`
		}{n})
		return postgres.Result{Status: 200, Body: response}, err
	})
	if err != nil {
		return 0, err
	}
	var response struct {
		Count *int `json:"revoked_count"`
	}
	if result.Status != 200 {
		return 0, errors.New("invalid session command receipt")
	}
	if err = json.Unmarshal(result.Body, &response); err != nil || response.Count == nil || *response.Count < 0 {
		return 0, errors.New("invalid session command receipt")
	}
	return *response.Count, nil
}
