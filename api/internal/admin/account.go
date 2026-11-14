package admin

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

// Enrollment material is returned only after a valid password challenge, bound
// to the same IP/device, and never after successful enrollment.
func (s *Service) Enrollment(ctx context.Context, id, ip, device string) (string, error) {
	var encrypted []byte
	e := s.DB.QueryRow(ctx, `SELECT u.totp_cipher FROM admin_staff u JOIN admin_challenges c ON c.staff_id=u.id WHERE c.id=$1 AND c.ip_key=$2 AND c.device_key=$3 AND c.primary_method='password' AND c.ready AND c.otp_verified AND NOT c.consumed AND c.expires_at>clock_timestamp() AND u.active AND NOT u.mfa_enrolled AND (u.locked_until IS NULL OR u.locked_until<clock_timestamp())`, id, s.keyed("ip", ip), s.keyed("device-db", device)).Scan(&encrypted)
	if errors.Is(e, pgx.ErrNoRows) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_challenges SET expires_at=created_at+interval '10 minutes' WHERE id=$1 AND NOT consumed`, id); e != nil {
		return "", e
	}
	return s.unprotect(encrypted, "totp")
}
func newMFASecret() (string, error) {
	b := make([]byte, 20)
	_, e := rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), e
}
func (s *Service) ChangePassword(ctx context.Context, p Principal, current, next, requestID string) error {
	hash, e := passwordHash(next)
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var encoded string
		e := tx.QueryRow(ctx, `SELECT c.password_hash FROM admin_credentials c JOIN admin_staff u ON u.id=c.staff_id JOIN admin_sessions a ON a.staff_id=u.id WHERE u.id=$1 AND a.id=$2 AND u.active AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-($3::bigint*interval '1 second') FOR UPDATE OF u,c,a`, p.ID, p.SessionID, int64(s.Settings.Idle.Seconds())).Scan(&encoded)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrSession
		}
		if e != nil {
			return e
		}
		if !passwordMatches(current, encoded) {
			return ErrCredentials
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_credentials SET password_hash=$2 WHERE staff_id=$1`, p.ID, hash); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE staff_id=$1 AND id<>$2 AND revoked_at IS NULL`, p.ID, p.SessionID); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_challenges SET consumed=true WHERE staff_id=$1 AND NOT consumed`, p.ID); e != nil {
			return e
		}
		return audit(ctx, tx, p, "staff.password.changed", p.ID, "Self-service password change", requestID)
	})
}
