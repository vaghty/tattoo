package shop

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func notificationTable(realm string) (string, string, error) {
	if realm == "provider" {
		return "provider_notifications", "provider_id", nil
	}
	if realm == "customer" {
		return "customer_notifications", "customer_id", nil
	}
	return "", "", ErrInvalid
}
func (s Store) RealmNotifications(ctx context.Context, realm string, actor, before int64, unread bool) (NotificationPage, error) {
	if realm == "provider" {
		return s.Notifications(ctx, actor, before, unread)
	}
	out := NotificationPage{Items: []Notification{}}
	table, column, e := notificationTable(realm)
	if e != nil {
		return out, e
	}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	rows, e := tx.Query(ctx, "SELECT id::text,kind,title,body,href,created_at,read_at FROM "+table+" WHERE "+column+"=$1 AND ($2::bigint=0 OR id<$2) AND (NOT $3::boolean OR read_at IS NULL) ORDER BY id DESC LIMIT 31", actor, before, unread)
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
	if e = tx.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE "+column+"=$1 AND read_at IS NULL", actor).Scan(&out.UnreadCount); e != nil {
		return out, e
	}
	return out, tx.Commit(ctx)
}
func notificationIDs(ids []string) ([]int64, error) {
	if len(ids) > 100 {
		return nil, ErrInvalid
	}
	numbers := []int64{}
	for _, id := range ids {
		n, e := strconv.ParseInt(id, 10, 64)
		if e != nil || n < 1 {
			return nil, ErrInvalid
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
func (s Store) RealmReadNotifications(ctx context.Context, realm string, actor int64, ids []string, all bool) (int, error) {
	if realm == "provider" {
		return s.ReadNotifications(ctx, actor, ids, all)
	}
	table, column, e := notificationTable(realm)
	if e != nil {
		return 0, e
	}
	numbers, e := notificationIDs(ids)
	if e != nil || !all && len(numbers) == 0 {
		return 0, ErrInvalid
	}
	var count int
	e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "UPDATE "+table+" SET read_at=clock_timestamp() WHERE "+column+"=$1 AND read_at IS NULL AND ($2::boolean OR id=ANY($3::bigint[]))", actor, all, numbers); e != nil {
			return e
		}
		return tx.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE "+column+"=$1 AND read_at IS NULL", actor).Scan(&count)
	})
	return count, e
}
func (s Store) RealmNotificationRevision(ctx context.Context, realm string, actor int64) (string, error) {
	if realm == "provider" {
		return s.NotificationRevision(ctx, actor)
	}
	if realm != "customer" {
		return "", ErrInvalid
	}
	var revision string
	e := s.DB.QueryRow(ctx, `SELECT concat_ws(':',COALESCE((SELECT revision FROM customer_notification_revisions WHERE customer_id=$1),0),(clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date)`, actor).Scan(&revision)
	return revision, e
}

// Receipt is a foreground delivery acknowledgment, separate from user read state.
// It can suppress only a device owned by this exact active realm/session.
func (s Store) AcknowledgeNotifications(ctx context.Context, session identity.Session, installation string, ids []string) (int64, error) {
	return s.AcknowledgeBindingNotifications(ctx, session, installation, ids, nil)
}

// A legacy client can record only a generation-zero receipt (never suppresses
// a verified current push). A current client must present the exact generation
// obtained through its authorized registration list.
func (s Store) AcknowledgeBindingNotifications(ctx context.Context, session identity.Session, installation string, ids []string, generation *int64) (int64, error) {
	if !validInstallation(installation) || len(ids) == 0 || generation != nil && *generation < 1 {
		return 0, ErrInvalid
	}
	numbers, e := notificationIDs(ids)
	if e != nil {
		return 0, e
	}
	table, column, e := notificationTable(session.Realm)
	if e != nil {
		return 0, e
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var count int64
	e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var active bool
		err := tx.QueryRow(ctx, `SELECT revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3)) FOR UPDATE`, session.ID, session.Realm, session.Principal).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !active {
			return identity.ErrSession
		}
		if err != nil {
			return err
		}
		var current int64
		var verified bool
		err = tx.QueryRow(ctx, `SELECT generation,binding_verified FROM notification_devices WHERE installation_id=$1 AND realm=$2 AND session_id=$3 FOR UPDATE`, installation, session.Realm, session.ID).Scan(&current, &verified)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// A projected volatile predicate may have been evaluated before a
		// row-lock wait. Re-evaluate the authoritative session with a fresh
		// statement after both row locks, before recording a receipt.
		err = tx.QueryRow(ctx, `SELECT revoked_at IS NULL AND expires_at>clock_timestamp() FROM auth_sessions WHERE id=$1 AND realm=$2 AND (($2='customer' AND customer_id=$3) OR ($2='provider' AND provider_id=$3))`, session.ID, session.Realm, session.Principal).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !active {
			return identity.ErrSession
		}
		if err != nil {
			return err
		}
		var g int64
		if generation != nil {
			if !verified || current != *generation {
				return nil
			}
			g = *generation
		}
		tag, err := tx.Exec(ctx, `INSERT INTO notification_receipts(realm,notification_id,installation_id,session_id,binding_generation)
 SELECT $1,n.id,$2,$3,$6 FROM `+table+` n WHERE n.`+column+`=$4 AND n.id=ANY($5::bigint[])
 ON CONFLICT(realm,notification_id,installation_id) DO UPDATE SET session_id=EXCLUDED.session_id,received_at=clock_timestamp(),binding_generation=EXCLUDED.binding_generation
 WHERE notification_receipts.binding_generation<EXCLUDED.binding_generation`, session.Realm, installation, session.ID, session.Principal, numbers, g)
		if err == nil {
			count = tag.RowsAffected()
		}
		return err
	})
	return count, e
}
