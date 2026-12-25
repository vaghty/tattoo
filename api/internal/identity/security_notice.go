package identity

import (
	"context"
	"github.com/jackc/pgx/v5"
)

const newSessionKind = "security.new_session"
const newSessionTitle = "نشست تازه‌ای در حساب شما ایجاد شد"
const newSessionBody = "نشست‌های حساب خود را بررسی کنید."

// recordNewSessionNotice is called only inside Verify's successful OTP
// transaction, after the exact family and first refresh credential exist.
// An ordinary inbox event is not a new risk verdict or external dispatch.
// Family ID is an internal dedupe key; it is not copied into notice payload.
func recordNewSessionNotice(ctx context.Context, tx pgx.Tx, session Session) error {
	table, owner, href := "customer_notifications", "customer_id", "/account/"
	if session.Realm == "provider" {
		table, owner, href = "provider_notifications", "provider_id", "/provider/account/"
	} else if session.Realm != "customer" {
		return ErrSession
	}
	key := "security:new-session:" + session.ID
	result, err := tx.Exec(ctx, `INSERT INTO `+table+`(`+owner+`,kind,title,body,href,event_key)
   SELECT a.`+owner+`,$4,$5,$6,$7,$8 FROM auth_sessions a
   WHERE a.id=$1 AND a.realm=$2 AND a.`+owner+`=$3 AND a.revoked_at IS NULL
    AND EXISTS(SELECT 1 FROM auth_refresh_tokens r WHERE r.session_id=a.id AND r.used_at IS NULL)
   ON CONFLICT(event_key) DO NOTHING`, session.ID, session.Realm, session.Principal, newSessionKind, newSessionTitle, newSessionBody, href, key)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 1 {
		return nil
	}
	// A duplicate is valid only when the exact owned generic notice already
	// exists. An owner mismatch must never silently claim a notification.
	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM `+table+` WHERE `+owner+`=$1 AND event_key=$2 AND kind=$3 AND title=$4 AND body=$5 AND href=$6)`,
		session.Principal, key, newSessionKind, newSessionTitle, newSessionBody, href).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return ErrSession
	}
	return nil
}
