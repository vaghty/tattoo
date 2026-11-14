package admin

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type Challenge struct {
	ID        string    `json:"challenge_id"`
	ExpiresAt time.Time `json:"expires_at"`
	ResendAt  time.Time `json:"resend_at"`
}

func (s *Service) RequestOTP(ctx context.Context, raw, ip, device string) (out Challenge, err error) {
	phone, e := identity.Phone(raw)
	if e != nil || len(device) != 64 {
		return out, ErrInvalid
	}
	pk, ik := s.keyed("phone", phone), s.keyed("ip", ip)
	n, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		return out, e
	}
	code := fmt.Sprintf("%06d", n.Int64())
	out.ID = identity.NewID("aotp")
	var staff *string
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		for _, lock := range []string{"admin-ip:" + hex.EncodeToString(ik), "admin-phone:" + hex.EncodeToString(pk)} {
			if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, lock); e != nil {
				return e
			}
		}
		var pc, ic int
		var cool bool
		if e := tx.QueryRow(ctx, `SELECT count(*),COALESCE(bool_or(created_at>clock_timestamp()-interval '60 seconds'),false) FROM admin_challenges WHERE phone_key=$1 AND created_at>clock_timestamp()-interval '1 hour'`, pk).Scan(&pc, &cool); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM admin_challenges WHERE ip_key=$1 AND created_at>clock_timestamp()-interval '1 hour'`, ik).Scan(&ic); e != nil {
			return e
		}
		if cool || pc >= 5 || ic >= 20 {
			return ErrRate
		}
		if e := tx.QueryRow(ctx, `SELECT id FROM admin_staff WHERE phone_key=$1 AND active`, pk).Scan(&staff); e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE admin_challenges SET consumed=true WHERE phone_key=$1 AND NOT consumed`, pk); e != nil {
			return e
		}
		return tx.QueryRow(ctx, `INSERT INTO admin_challenges(id,staff_id,phone_key,ip_key,device_key,code_hash) VALUES($1,$2,$3,$4,$5,$6) RETURNING expires_at,created_at+interval '60 seconds'`, out.ID, staff, pk, ik, s.keyed("device-db", device), s.keyed("otp", out.ID+":"+code)).Scan(&out.ExpiresAt, &out.ResendAt)
	})
	if err != nil {
		return
	}
	// Identical public response for unknown/disabled accounts and ambiguous sends.
	// No fixed or development OTP is supported by this realm.
	if staff != nil {
		sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if e = s.Sender.Send(sendCtx, phone, code); e == nil {
			_, err = s.DB.Exec(ctx, `UPDATE admin_challenges SET ready=true WHERE id=$1 AND NOT consumed`, out.ID)
		}
	}
	return
}
func (s *Service) VerifyOTP(ctx context.Context, id, code, ip, device string) error {
	if len(id) > 40 || len(code) > 12 {
		return ErrCode
	}
	code = identity.Digits(strings.TrimSpace(code))
	var rejected bool
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var hash []byte
		var usable bool
		var attempts int
		e := tx.QueryRow(ctx, `SELECT code_hash,ready AND NOT consumed AND NOT otp_verified AND expires_at>clock_timestamp(),attempts FROM admin_challenges WHERE id=$1 AND ip_key=$2 AND device_key=$3 FOR UPDATE`, id, s.keyed("ip", ip), s.keyed("device-db", device)).Scan(&hash, &usable, &attempts)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrCode
		}
		if e != nil {
			return e
		}
		if !usable || attempts >= 5 {
			return ErrCode
		}
		if !hmac.Equal(hash, s.keyed("otp", id+":"+code)) {
			rejected = true
			_, e = tx.Exec(ctx, `UPDATE admin_challenges SET attempts=attempts+1 WHERE id=$1`, id)
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE admin_challenges SET otp_verified=true,attempts=0 WHERE id=$1`, id)
		return e
	})
	if err == nil && rejected {
		return ErrCode
	}
	return err
}
func (s *Service) VerifyMFA(ctx context.Context, id, code, ip, device, purpose string) (token string, err error) {
	if !validText(purpose, 8, 500) || len(id) > 40 || len(code) > 12 {
		return "", ErrInvalid
	}
	var rejected bool
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var staff string
		var cipher []byte
		var last int64
		var usable bool
		e := tx.QueryRow(ctx, `SELECT u.id,u.totp_cipher,u.last_totp_step,c.ready AND c.otp_verified AND NOT c.consumed AND c.expires_at>clock_timestamp() AND c.attempts<5 AND u.active AND (u.locked_until IS NULL OR u.locked_until<clock_timestamp()) FROM admin_challenges c JOIN admin_staff u ON u.id=c.staff_id WHERE c.id=$1 AND c.ip_key=$2 AND c.device_key=$3 FOR UPDATE OF c,u`, id, s.keyed("ip", ip), s.keyed("device-db", device)).Scan(&staff, &cipher, &last, &usable)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrCode
		}
		if e != nil {
			return e
		}
		if !usable {
			return ErrCode
		}
		secret, e := s.unprotect(cipher, "totp")
		if e != nil {
			return e
		}
		step := totpStep(secret, code, time.Now())
		if step < 0 || step <= last {
			rejected = true
			if _, e = tx.Exec(ctx, `UPDATE admin_challenges SET attempts=attempts+1 WHERE id=$1`, id); e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `UPDATE admin_staff SET mfa_failures=mfa_failures+1,locked_until=CASE WHEN mfa_failures>=4 THEN clock_timestamp()+interval '15 minutes' ELSE locked_until END WHERE id=$1`, staff)
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_staff SET last_totp_step=$2,mfa_failures=0,locked_until=NULL,mfa_enrolled=true WHERE id=$1`, staff, step); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_challenges SET consumed=true WHERE id=$1`, id); e != nil {
			return e
		}
		token = Token()
		// Cap concurrent active staff sessions; a new login explicitly ends older ones.
		if _, e = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE staff_id=$1 AND revoked_at IS NULL`, staff); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO admin_sessions(id,staff_id,token_hash,device_key,purpose,expires_at) VALUES($1,$2,$3,$4,$5,clock_timestamp()+($6::bigint*interval '1 second'))`, identity.NewID("ases"), staff, s.keyed("session", token), s.keyed("device-db", device), purpose, int64(s.Settings.Lifetime.Seconds()))
		return e
	})
	if err == nil && rejected {
		err = ErrCode
	}
	return
}
func (s *Service) StepUp(ctx context.Context, p Principal, code string) error {
	if len(code) > 12 {
		return ErrCode
	}
	var rejected bool
	e := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var cipher []byte
		var last int64
		var usable bool
		if e := tx.QueryRow(ctx, `SELECT u.totp_cipher,u.last_totp_step,u.locked_until IS NULL OR u.locked_until<clock_timestamp() FROM admin_staff u JOIN admin_sessions a ON a.staff_id=u.id WHERE u.id=$1 AND a.id=$2 AND u.active AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() FOR UPDATE OF u,a`, p.ID, p.SessionID).Scan(&cipher, &last, &usable); errors.Is(e, pgx.ErrNoRows) {
			return ErrSession
		} else if e != nil {
			return e
		}
		if !usable {
			return ErrRate
		}
		secret, e := s.unprotect(cipher, "totp")
		if e != nil {
			return e
		}
		step := totpStep(secret, code, time.Now())
		if step < 0 || step <= last {
			rejected = true
			_, e = tx.Exec(ctx, `UPDATE admin_staff SET mfa_failures=mfa_failures+1,locked_until=CASE WHEN mfa_failures>=4 THEN clock_timestamp()+interval '15 minutes' ELSE locked_until END WHERE id=$1`, p.ID)
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_staff SET last_totp_step=$2,mfa_failures=0,locked_until=NULL,mfa_enrolled=true WHERE id=$1`, p.ID, step); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp() WHERE id=$1`, p.SessionID)
		return e
	})
	if e == nil && rejected {
		return ErrCode
	}
	return e
}
