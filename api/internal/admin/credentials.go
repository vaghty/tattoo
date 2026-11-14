package admin

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/argon2"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

var ErrCredentials = errors.New("admin.invalid_credentials")
var usernamePattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]{2,63}$`)

const passwordParameters = "$argon2id$v=19$m=19456,t=2,p=1$"

func passwordHash(password string) (string, error) {
	if utf8.RuneCountInString(password) < 8 || len(password) > 256 {
		return "", ErrInvalid
	}
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return "", e
	}
	hash := argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
	return passwordParameters + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}

func passwordMatches(password, encoded string) bool {
	// Strict parameters bound memory/CPU even if a stored hash is malformed.
	if !strings.HasPrefix(encoded, passwordParameters) || len(password) > 256 {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(encoded, passwordParameters), "$")
	if len(parts) != 2 {
		return false
	}
	salt, e := base64.RawStdEncoding.DecodeString(parts[0])
	if e != nil || len(salt) != 16 {
		return false
	}
	want, e := base64.RawStdEncoding.DecodeString(parts[1])
	if e != nil || len(want) != 32 {
		return false
	}
	return hmac.Equal(want, argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32))
}

// BootstrapCredentials is host configuration, never an HTTP request body.
// It creates one initial staff identity, never resets or reactivates one.
type BootstrapCredentials struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	Name       string `json:"name"`
	TOTPSecret string `json:"totp_secret"`
	Phone      string `json:"phone"`
	EnrollMFA  bool   `json:"enroll_mfa"`
	Operator   string `json:"operator"`
	Reason     string `json:"reason"`
}

func (s *Service) Bootstrap(ctx context.Context, in BootstrapCredentials) error {
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	secret, e := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimRight(in.TOTPSecret, "=")))
	if !usernamePattern.MatchString(in.Username) || e != nil || len(secret) < 20 || len(secret) > 64 || !validText(in.Name, 1, 100) || !validText(in.Operator, 3, 100) || !validText(in.Reason, 8, 500) {
		return ErrInvalid
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('admin:bootstrap',0))`); e != nil {
			return e
		}
		var done bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM admin_bootstrap)`).Scan(&done); e != nil {
			return e
		}
		if done {
			// Startup cannot overwrite password/MFA/role or resurrect revoked access.
			return nil
		}
		var occupied bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM admin_staff)`).Scan(&occupied); e != nil {
			return e
		}
		if occupied {
			return ErrConflict
		}
		hash, e := passwordHash(in.Password)
		if e != nil {
			return e
		}
		cipher, e := s.protect(in.TOTPSecret, "totp")
		if e != nil {
			return e
		}
		id := identity.NewID("adm")
		if _, e = tx.Exec(ctx, `INSERT INTO admin_staff(id,name,totp_cipher,role) VALUES($1,$2,$3,'super_admin')`, id, in.Name, cipher); e != nil {
			return e
		}
		if in.Phone != "" {
			phone, e := identity.Phone(in.Phone)
			if e != nil {
				return ErrInvalid
			}
			pc, e := s.protect(phone, "phone")
			if e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `UPDATE admin_staff SET phone_key=$2,phone_cipher=$3 WHERE id=$1`, id, s.keyed("phone", phone), pc); e != nil {
				return e
			}
		}
		if in.EnrollMFA {
			if _, e = tx.Exec(ctx, `UPDATE admin_staff SET mfa_enrolled=false WHERE id=$1`, id); e != nil {
				return e
			}
		}
		if _, e = tx.Exec(ctx, `INSERT INTO admin_credentials(staff_id,username,password_hash) VALUES($1,$2,$3)`, id, in.Username, hash); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO admin_bootstrap(staff_id) VALUES($1)`, id); e != nil {
			return e
		}
		return audit(ctx, tx, Principal{ID: "host:" + in.Operator}, "staff.bootstrap", id, in.Reason, identity.NewID("req"))
	})
}

func (s *Service) PasswordChallenge(ctx context.Context, username, password, ip, device string) (out Challenge, err error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) || len(password) > 256 || len(device) != 64 {
		return out, ErrCredentials
	}
	uk, ik := s.keyed("username", username), s.keyed("ip", ip)
	// Rate admission commits even on invalid credentials; a failed password must
	// not roll back its own attempt counter. Cross-process locks prevent races.
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		for _, value := range []string{"login-ip:" + base64.RawStdEncoding.EncodeToString(ik), "login-user:" + base64.RawStdEncoding.EncodeToString(uk)} {
			if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, value); e != nil {
				return e
			}
		}
		var users, ips int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM admin_login_attempts WHERE username_key=$1 AND created_at>clock_timestamp()-interval '15 minutes'`, uk).Scan(&users); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM admin_login_attempts WHERE ip_key=$1 AND created_at>clock_timestamp()-interval '1 hour'`, ik).Scan(&ips); e != nil {
			return e
		}
		if users >= 5 || ips >= 20 {
			return ErrRate
		}
		_, e := tx.Exec(ctx, `INSERT INTO admin_login_attempts(username_key,ip_key) VALUES($1,$2)`, uk, ik)
		return e
	})
	if err != nil {
		return
	}
	var id, encoded string
	err = s.DB.QueryRow(ctx, `SELECT u.id,c.password_hash FROM admin_credentials c JOIN admin_staff u ON u.id=c.staff_id WHERE c.username=$1 AND u.active AND (u.locked_until IS NULL OR u.locked_until<clock_timestamp())`, username).Scan(&id, &encoded)
	if errors.Is(err, pgx.ErrNoRows) {
		// Match the same Argon2id work for unknown/disabled accounts, using a
		// non-credential dummy digest. It can never create a staff challenge.
		passwordMatches(password, passwordParameters+base64.RawStdEncoding.EncodeToString(make([]byte, 16))+"$"+base64.RawStdEncoding.EncodeToString(make([]byte, 32)))
		return out, ErrCredentials
	}
	if err != nil {
		return
	}
	if !passwordMatches(password, encoded) {
		return out, ErrCredentials
	}
	out.ID = identity.NewID("aotp")
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var active bool
		if e := tx.QueryRow(ctx, `SELECT active AND (locked_until IS NULL OR locked_until<clock_timestamp()) AND EXISTS(SELECT 1 FROM admin_credentials WHERE staff_id=$1 AND password_hash=$2) FROM admin_staff WHERE id=$1 FOR UPDATE`, id, encoded).Scan(&active); e != nil {
			return e
		}
		if !active {
			return ErrCredentials
		}
		if _, e := tx.Exec(ctx, `UPDATE admin_challenges SET consumed=true WHERE staff_id=$1 AND primary_method='password' AND NOT consumed`, id); e != nil {
			return e
		}
		return tx.QueryRow(ctx, `INSERT INTO admin_challenges(id,staff_id,phone_key,ip_key,device_key,code_hash,ready,otp_verified,primary_method) VALUES($1,$2,$3,$4,$5,$6,true,true,'password') RETURNING expires_at,created_at`, out.ID, id, uk, ik, s.keyed("device-db", device), s.keyed("unused-password-challenge", Token())).Scan(&out.ExpiresAt, &out.ResendAt)
	})
	return
}
