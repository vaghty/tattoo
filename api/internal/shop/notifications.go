package shop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type Notification struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Href      string     `json:"href"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}
type NotificationPage struct {
	Items       []Notification `json:"items"`
	UnreadCount int            `json:"unread_count"`
	NextCursor  string         `json:"next_cursor"`
}

func (s Store) Notifications(ctx context.Context, actor, before int64, unread bool) (NotificationPage, error) {
	out := NotificationPage{Items: []Notification{}}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	rows, e := tx.Query(ctx, `SELECT id::text,kind,title,body,href,created_at,read_at FROM provider_notifications WHERE provider_id=$1 AND ($2::bigint=0 OR id<$2) AND (NOT $3::boolean OR read_at IS NULL) ORDER BY provider_notifications.id DESC LIMIT 31`, actor, before, unread)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var n Notification
		if e = rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.Href, &n.CreatedAt, &n.ReadAt); e != nil {
			rows.Close()
			return out, e
		}
		out.Items = append(out.Items, n)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return out, e
	}
	if len(out.Items) > 30 {
		out.Items = out.Items[:30]
		out.NextCursor = out.Items[29].ID
	}
	e = tx.QueryRow(ctx, `SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND read_at IS NULL`, actor).Scan(&out.UnreadCount)
	if e != nil {
		return out, e
	}
	return out, tx.Commit(ctx)
}
func (s Store) ReadNotifications(ctx context.Context, actor int64, ids []string, all bool) (int, error) {
	if len(ids) > 100 || (!all && len(ids) == 0) {
		return 0, ErrInvalid
	}
	numbers := []int64{}
	for _, id := range ids {
		n, e := strconv.ParseInt(id, 10, 64)
		if e != nil || n < 1 {
			return 0, ErrInvalid
		}
		numbers = append(numbers, n)
	}
	var count int
	e := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE provider_notifications SET read_at=clock_timestamp() WHERE provider_id=$1 AND read_at IS NULL AND ($2::boolean OR id=ANY($3::bigint[]))`, actor, all, numbers)
		if e != nil {
			return e
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND read_at IS NULL`, actor).Scan(&count)
	})
	return count, e
}
func (s Store) NotificationRevision(ctx context.Context, actor int64) (string, error) {
	var revision string
	e := s.DB.QueryRow(ctx, `SELECT concat_ws(':',
 COALESCE((SELECT revision FROM provider_notification_revisions WHERE provider_id=$1),0),
 COALESCE((SELECT version FROM businesses WHERE owner_id=$1),0),
 COALESCE((SELECT min(a.hold_expires_at)::text FROM appointments a WHERE a.business_id=(SELECT id FROM businesses WHERE owner_id=$1) AND a.status='held' AND a.hold_expires_at>clock_timestamp()),''),
 (clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date)`, actor).Scan(&revision)
	return revision, e
}

type NotificationDevice struct {
	InstallationID string `json:"installation_id"`
	Transport      string `json:"transport"`
	Token          string `json:"token"`
	Permission     string `json:"permission"`
}

func validInstallation(v string) bool {
	if len(v) < 8 || len(v) > 128 {
		return false
	}
	for _, c := range v {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
func (s Store) RegisterNotificationDevice(ctx context.Context, session identity.Session, in NotificationDevice) error {
	if in.Transport == "mock" && !s.NotificationMock {
		return ErrMissing
	}
	if !validInstallation(in.InstallationID) || in.Permission != "granted" || (in.Transport != "mock" && in.Transport != "fcm") ||
		(in.Transport == "fcm" && len(in.Token) < 8) || len(in.Token) > 4096 || strings.TrimSpace(in.Token) != in.Token || strings.ContainsRune(in.Token, '\x00') {
		return ErrInvalid
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		// Lock the authoritative family before any registration mutation. Logout,
		// refresh replay and remote revoke lock this same row.
		if err := identity.LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		// Session -> owner -> installation -> token. Holding this until
		// commit makes same-owner generation allocation commit-ordered
		// relative to the initial fanout high-water capture.
		if err := postgres.LockNotificationOwnerGeneration(ctx, tx, session.Realm, session.Principal); err != nil {
			return err
		}
		if err := identity.CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "notification-installation:"+in.InstallationID); err != nil {
			return err
		}
		fingerprint := sha256.Sum256([]byte(in.Token))
		if in.Transport == "fcm" {
			// Cross-realm lock; do not put the raw registration token in a lock key.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "notification-token:"+hex.EncodeToString(fingerprint[:])); err != nil {
				return err
			}
		}
		if err := identity.CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		// An installation UUID or token string alone does not authorize transfer
		// from another active session. Detect legacy and new bindings; no owner
		// details leave the store.
		var conflict bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id
    WHERE ((d.installation_id=$1 AND d.realm=$2) OR ($3='fcm' AND d.transport='fcm' AND
      (d.installation_id=$1 OR d.token_fingerprint=$4))) AND d.session_id<>$5
    AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp())`, in.InstallationID, session.Realm, in.Transport, fingerprint[:], session.ID).Scan(&conflict); err != nil {
			return err
		}
		if conflict {
			return identity.ErrBindingConflict
		}
		// Only release an inactive previous binding or consolidate a duplicate
		// token in this exact family. An active foreign row is never deleted.
		if _, err := tx.Exec(ctx, `DELETE FROM notification_devices d USING auth_sessions a WHERE a.id=d.session_id AND
    ((d.installation_id=$1 AND d.realm=$2) OR ($3='fcm' AND d.transport='fcm' AND
      (d.installation_id=$1 OR d.token_fingerprint=$4))) AND
    ((a.revoked_at IS NOT NULL OR a.expires_at<=clock_timestamp()) OR
      (d.session_id=$5 AND d.realm=$2 AND d.installation_id<>$1 AND $3='fcm' AND d.transport='fcm' AND d.token_fingerprint=$4))`,
			in.InstallationID, session.Realm, in.Transport, fingerprint[:], session.ID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM notification_devices WHERE realm=$1 AND session_id=$2 AND installation_id<>$3`, session.Realm, session.ID, in.InstallationID).Scan(&count); err != nil {
			return err
		}
		if count >= 10 {
			return identity.ErrRate
		}
		if err := identity.CheckLockedSession(ctx, tx, session); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified)
      VALUES($1,$2,$3,$4,$5,true)
      ON CONFLICT(installation_id,realm) DO UPDATE SET
       transport=EXCLUDED.transport,token=EXCLUDED.token,updated_at=clock_timestamp(),binding_verified=true,
       generation=CASE WHEN notification_devices.binding_verified AND notification_devices.transport=EXCLUDED.transport AND notification_devices.token=EXCLUDED.token
                  THEN notification_devices.generation ELSE EXCLUDED.generation END
      WHERE notification_devices.session_id=EXCLUDED.session_id`, in.InstallationID, session.Realm, session.ID, in.Transport, in.Token)
		if err != nil {
			// A concurrent legacy writer or digest collision can only deny registration.
			var pgErr interface{ SQLState() string }
			if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
				return identity.ErrBindingConflict
			}
			return err
		}
		if result.RowsAffected() != 1 {
			return identity.ErrBindingConflict
		}
		return identity.CheckLockedSession(ctx, tx, session)
	})
}
func (s Store) DeleteNotificationDevice(ctx context.Context, session identity.Session, id string) error {
	if !validInstallation(id) {
		return ErrInvalid
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := identity.LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM notification_devices WHERE installation_id=$1 AND session_id=$2 AND realm=$3`, id, session.ID, session.Realm)
		if err != nil {
			return err
		}
		return identity.CheckLockedSession(ctx, tx, session)
	})
}
func (s Store) MockNotification(ctx context.Context, actor int64, key string) (postgres.Result, error) {
	if !s.NotificationMock {
		return postgres.Result{}, ErrMissing
	}
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(actor, 10), Operation: "notifications.test", Key: key, Body: []byte(`{}`)}, func(tx pgx.Tx) (postgres.Result, error) {
		_, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "notification-test:"+strconv.FormatInt(actor, 10))
		if e != nil {
			return postgres.Result{}, e
		}
		var count int
		e = tx.QueryRow(ctx, `SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND kind='system.test' AND created_at>clock_timestamp()-interval '1 minute'`, actor).Scan(&count)
		if e != nil {
			return postgres.Result{}, e
		}
		if count >= 3 {
			return postgres.Result{}, identity.ErrRate
		}
		n := Notification{Kind: "system.test", Title: "اعلان آزمایشی", Body: "اعلان‌های این حساب روی دستگاه‌های متصل در دسترس‌اند.", Href: "/"}
		e = tx.QueryRow(ctx, `INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text,created_at`, actor, n.Kind, n.Title, n.Body, n.Href, identity.NewID("notice")).Scan(&n.ID, &n.CreatedAt)
		if e != nil {
			return postgres.Result{}, e
		}
		result, e := tx.Exec(ctx, `INSERT INTO notification_mock_deliveries(notification_id,installation_id) SELECT $1,d.installation_id FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id WHERE d.realm='provider' AND d.transport='mock' AND a.realm='provider' AND a.provider_id=$2 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp()`, n.ID, actor)
		if e != nil {
			return postgres.Result{}, e
		}
		body, e := json.Marshal(map[string]any{"notification": n, "devices": result.RowsAffected()})
		return postgres.Result{Status: 201, Body: body}, e
	})
}

type NotificationDeviceState struct {
	InstallationID    string `json:"installation_id"`
	Transport         string `json:"transport"`
	Permission        string `json:"permission"`
	BindingGeneration int64  `json:"binding_generation"`
}

func (s Store) NotificationDevices(ctx context.Context, session identity.Session) ([]NotificationDeviceState, error) {
	out := []NotificationDeviceState{}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := identity.LockActiveSession(ctx, tx, session); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT installation_id,transport,generation FROM notification_devices WHERE realm=$1 AND session_id=$2 AND binding_verified ORDER BY updated_at DESC`, session.Realm, session.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var device NotificationDeviceState
			if err = rows.Scan(&device.InstallationID, &device.Transport, &device.BindingGeneration); err != nil {
				return err
			}
			device.Permission = "granted"
			out = append(out, device)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		rows.Close()
		return identity.CheckLockedSession(ctx, tx, session)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
