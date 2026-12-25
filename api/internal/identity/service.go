// Package identity owns separate principals, OTP and revocable opaque sessions.
package identity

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
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrPhone    = errors.New("auth.invalid_phone")
	ErrCode     = errors.New("auth.invalid_code")
	ErrRate     = errors.New("auth.rate_limited")
	ErrSMS      = errors.New("auth.sms_unavailable")
	ErrSession  = errors.New("auth.session_expired")
	ErrCSRF     = errors.New("auth.csrf")
	ErrStale    = errors.New("profile.version_conflict")
	ErrName     = errors.New("profile.invalid_name")
	ErrRotation = errors.New("auth.refresh_in_flight")
)

type Sender interface {
	Send(context.Context, string, string) error
}

// originSender lets the OTP adapter select a template for an exact, already
// validated application origin. Legacy senders still use Sender.
type originSender interface {
	SendForOrigin(context.Context, string, string, string) error
}

type Service struct {
	db       *pgxpool.Pool
	key      []byte
	sms      Sender
	testCode string
}

func New(db *pgxpool.Pool, key []byte, sender Sender) (*Service, error) {
	if len(key) != 32 || sender == nil {
		return nil, errors.New("identity key and SMS adapter required")
	}
	return &Service{db: db, key: append([]byte(nil), key...), sms: sender}, nil
}

// UseTestCode is only wired after startup validates isolated test mode.
func (s *Service) UseTestCode(code string) { s.testCode = code }
func realmTable(realm string) (string, string, error) {
	switch realm {
	case "customer":
		return "customers", "cus", nil
	case "provider":
		return "providers", "prv", nil
	}
	return "", "", ErrSession
}

type Challenge struct {
	ID        string    `json:"challenge_id"`
	ExpiresAt time.Time `json:"expires_at"`
	ResendAt  time.Time `json:"resend_at"`
	TestMode  bool      `json:"test_mode"`
}
type Membership struct {
	BusinessID     string `json:"business_id"`
	LocationID     string `json:"location_id"`
	PractitionerID string `json:"practitioner_id"`
}
type Profile struct {
	ID          string       `json:"id"`
	Realm       string       `json:"realm"`
	Name        string       `json:"name"`
	Phone       string       `json:"phone"`
	Version     int64        `json:"version"`
	CSRF        string       `json:"csrf_token"`
	Memberships []Membership `json:"memberships"`
	TestMode    bool         `json:"test_mode"`
}
type Session struct {
	ID, Realm, Access, Refresh, CSRF string
	Principal                        int64
	ExpiresAt                        time.Time
}

func (s *Service) Request(ctx context.Context, realm, rawPhone, ip string) (Challenge, error) {
	return s.RequestForOrigin(ctx, realm, rawPhone, ip, "")
}

// RequestForOrigin takes a server-trusted origin; it must not be copied from
// client-controlled input. The realm and durable challenge logic are shared.
func (s *Service) RequestForOrigin(ctx context.Context, realm, rawPhone, ip, origin string) (out Challenge, err error) {
	if _, _, err = realmTable(realm); err != nil {
		return
	}
	phone, err := Phone(rawPhone)
	if err != nil {
		return out, err
	}
	pk, ik := s.keyed("phone", phone), s.keyed("ip", ip)
	encrypted, err := s.encrypt(phone)
	if err != nil {
		return out, err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return out, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if s.testCode != "" {
		code = s.testCode
	}
	out.ID = newID("otp")
	out.TestMode = s.testCode != ""
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		// Durable abuse limits survive Redis loss and serialize concurrent sends.
		for _, lock := range []string{"ip:" + hex.EncodeToString(ik), "phone:" + hex.EncodeToString(pk)} {
			if _, e := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", lock); e != nil {
				return e
			}
		}
		var phoneCount, ipCount int
		var cooling bool
		if e := tx.QueryRow(ctx, `SELECT count(*),COALESCE(bool_or(created_at>clock_timestamp()-interval '60 seconds'),false) FROM otp_challenges WHERE phone_key=$1 AND created_at>clock_timestamp()-interval '1 hour'`, pk).Scan(&phoneCount, &cooling); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM otp_challenges WHERE ip_key=$1 AND created_at>clock_timestamp()-interval '1 hour'`, ik).Scan(&ipCount); e != nil {
			return e
		}
		if cooling || phoneCount >= 5 || ipCount >= 20 {
			return ErrRate
		}
		if _, e := tx.Exec(ctx, `UPDATE otp_challenges SET consumed=true WHERE realm=$1 AND phone_key=$2 AND NOT consumed`, realm, pk); e != nil {
			return e
		}
		return tx.QueryRow(ctx, `INSERT INTO otp_challenges(id,realm,phone_key,phone_cipher,ip_key,code_hash) VALUES($1,$2,$3,$4,$5,$6) RETURNING expires_at,created_at+interval '60 seconds'`, out.ID, realm, pk, encrypted, ik, s.keyed("otp", out.ID+":"+code)).Scan(&out.ExpiresAt, &out.ResendAt)
	})
	if err != nil {
		return out, err
	}
	sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if sender, ok := s.sms.(originSender); ok && origin != "" {
		err = sender.SendForOrigin(sendCtx, phone, code, origin)
	} else {
		err = s.sms.Send(sendCtx, phone, code)
	}
	if err != nil {
		return out, ErrSMS
	} // Never blindly retry an ambiguous SMS send.
	tag, err := s.db.Exec(ctx, `UPDATE otp_challenges SET ready=true WHERE id=$1 AND NOT consumed AND expires_at>clock_timestamp()`, out.ID)
	if err != nil {
		return out, err
	}
	if tag.RowsAffected() != 1 {
		return out, ErrCode
	}
	return out, nil
}
func (s *Service) Verify(ctx context.Context, realm, id, rawCode string) (session Session, err error) {
	table, prefix, err := realmTable(realm)
	if err != nil {
		return session, err
	}
	code := Digits(strings.TrimSpace(rawCode))
	if len(code) != 6 || len(id) > 40 {
		return session, ErrCode
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return session, ErrCode
		}
	}
	var rejected bool
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		var hash, pk, encrypted []byte
		var attempts int
		var usable bool
		e := tx.QueryRow(ctx, `SELECT code_hash,phone_key,phone_cipher,attempts,ready AND NOT consumed AND expires_at>clock_timestamp() FROM otp_challenges WHERE id=$1 AND realm=$2 FOR UPDATE`, id, realm).Scan(&hash, &pk, &encrypted, &attempts, &usable)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrCode
		}
		if e != nil {
			return e
		}
		// The lock-taking SELECT may have projected clock_timestamp() before
		// waiting on the row. Read decision facts again while holding the lock.
		e = tx.QueryRow(ctx, `SELECT code_hash,phone_key,phone_cipher,attempts,ready AND NOT consumed AND expires_at>clock_timestamp() FROM otp_challenges WHERE id=$1 AND realm=$2`, id, realm).Scan(&hash, &pk, &encrypted, &attempts, &usable)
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
			_, e = tx.Exec(ctx, `UPDATE otp_challenges SET attempts=attempts+1 WHERE id=$1`, id)
			rejected = true
			return e // Commit failed-attempt counter.
		}
		if _, e = tx.Exec(ctx, `UPDATE otp_challenges SET consumed=true WHERE id=$1`, id); e != nil {
			return e
		}
		var principal int64
		e = tx.QueryRow(ctx, `INSERT INTO `+table+`(public_id,phone_key,phone_cipher) VALUES($1,$2,$3) ON CONFLICT(phone_key) DO UPDATE SET phone_key=EXCLUDED.phone_key RETURNING id`, newID(prefix), pk, encrypted).Scan(&principal)
		if e != nil {
			return e
		}
		session = Session{ID: newID("ses"), Realm: realm, Principal: principal, Access: token(), Refresh: token()}
		session.CSRF = s.csrf(session.ID)
		var customer, provider *int64
		if realm == "customer" {
			customer = &principal
		} else {
			provider = &principal
		}
		if e = tx.QueryRow(ctx, `INSERT INTO auth_sessions(id,realm,customer_id,provider_id,access_hash) VALUES($1,$2,$3,$4,$5) RETURNING expires_at`, session.ID, realm, customer, provider, digest(session.Access)).Scan(&session.ExpiresAt); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO auth_refresh_tokens(token_hash,session_id) VALUES($1,$2)`, digest(session.Refresh), session.ID); e != nil {
			return e
		}
		// The committed OTP family and its ordinary private inbox notice are one
		// transaction. No vendor call, raw credential or inference of risky login.
		return recordNewSessionNotice(ctx, tx, session)
	})
	if err == nil && rejected {
		err = ErrCode
	}
	// A rollback or commit error must not return unused opaque credentials.
	if err != nil {
		session = Session{}
	}
	return
}
func (s *Service) Authenticate(ctx context.Context, realm, access string) (session Session, err error) {
	if len(access) != 64 {
		return session, ErrSession
	}
	session.Realm = realm
	err = s.db.QueryRow(ctx, `SELECT id,COALESCE(customer_id,provider_id),expires_at FROM auth_sessions WHERE realm=$1 AND access_hash=$2 AND revoked_at IS NULL AND access_expires_at>clock_timestamp() AND expires_at>clock_timestamp()`, realm, digest(access)).Scan(&session.ID, &session.Principal, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrSession
	}
	session.CSRF = s.csrf(session.ID)
	return
}
func (s *Service) Refresh(ctx context.Context, realm, refresh, csrf string) (session Session, err error) {
	if len(refresh) != 64 {
		return session, ErrSession
	}
	var rejection error
	err = postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		var used *time.Time
		var usable, recent bool
		e := tx.QueryRow(ctx, `SELECT s.id,COALESCE(s.customer_id,s.provider_id),s.expires_at,t.used_at,s.revoked_at IS NULL AND s.expires_at>clock_timestamp(),COALESCE(t.used_at>clock_timestamp()-interval '10 seconds',false) FROM auth_refresh_tokens t JOIN auth_sessions s ON s.id=t.session_id WHERE t.token_hash=$1 AND s.realm=$2 FOR UPDATE OF s,t`, digest(refresh), realm).Scan(&session.ID, &session.Principal, &session.ExpiresAt, &used, &usable, &recent)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrSession
		}
		if e != nil {
			return e
		}
		// Re-evaluate family expiry and replay age after obtaining BOTH locks.
		// Time passing during an uncontended row version must not admit expiry.
		e = tx.QueryRow(ctx, `SELECT s.id,COALESCE(s.customer_id,s.provider_id),s.expires_at,t.used_at,s.revoked_at IS NULL AND s.expires_at>clock_timestamp(),COALESCE(t.used_at>clock_timestamp()-interval '10 seconds',false) FROM auth_refresh_tokens t JOIN auth_sessions s ON s.id=t.session_id WHERE t.token_hash=$1 AND s.realm=$2`, digest(refresh), realm).Scan(&session.ID, &session.Principal, &session.ExpiresAt, &used, &usable, &recent)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrSession
		}
		if e != nil {
			return e
		}
		if !usable {
			return ErrSession
		}
		if !hmac.Equal([]byte(csrf), []byte(s.csrf(session.ID))) {
			return ErrCSRF
		}
		if used != nil {
			if recent {
				return ErrRotation
			}
			_, e = tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp(),revoked_reason='refresh_replay' WHERE id=$1`, session.ID)
			rejection = ErrSession
			if e != nil {
				return e
			}
			return revokeBinding(ctx, tx, realm, session.ID)
		}
		session.Realm = realm
		session.Access = token()
		session.Refresh = token()
		session.CSRF = s.csrf(session.ID)
		if _, e = tx.Exec(ctx, `UPDATE auth_refresh_tokens SET used_at=clock_timestamp() WHERE token_hash=$1`, digest(refresh)); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE auth_sessions SET access_hash=$2,access_expires_at=LEAST(expires_at,clock_timestamp()+interval '15 minutes'),last_authenticated_at=clock_timestamp() WHERE id=$1`, session.ID, digest(session.Access)); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO auth_refresh_tokens(token_hash,session_id) VALUES($1,$2)`, digest(session.Refresh), session.ID)
		return e
	})
	if err == nil {
		err = rejection
	}
	return
}
func (s *Service) Logout(ctx context.Context, realm, refresh, csrf string) error {
	if len(refresh) != 64 {
		return nil
	}
	return postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `SELECT s.id FROM auth_refresh_tokens t JOIN auth_sessions s ON s.id=t.session_id WHERE t.token_hash=$1 AND s.realm=$2 AND s.revoked_at IS NULL FOR UPDATE OF s`, digest(refresh), realm).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !hmac.Equal([]byte(csrf), []byte(s.csrf(id))) {
			return ErrCSRF
		}
		if _, err = tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp(),revoked_reason='logout' WHERE id=$1 AND realm=$2 AND revoked_at IS NULL`, id, realm); err != nil {
			return err
		}
		return revokeBinding(ctx, tx, realm, id)
	})
}
func (s *Service) Profile(ctx context.Context, session Session) (p Profile, err error) {
	table, _, err := realmTable(session.Realm)
	if err != nil {
		return p, err
	}
	var encrypted []byte
	err = s.db.QueryRow(ctx, `SELECT public_id,name,phone_cipher,version FROM `+table+` WHERE id=$1`, session.Principal).Scan(&p.ID, &p.Name, &encrypted, &p.Version)
	if err != nil {
		return p, err
	}
	p.Phone, err = s.decrypt(encrypted)
	p.Realm = session.Realm
	p.CSRF = session.CSRF
	p.Memberships = []Membership{}
	if session.Realm == "provider" {
		rows, e := s.db.Query(ctx, `SELECT b.id,l.id,p.id FROM businesses b JOIN locations l ON l.business_id=b.id JOIN practitioners p ON p.business_id=b.id WHERE b.owner_id=$1`, session.Principal)
		if e != nil {
			return p, e
		}
		defer rows.Close()
		for rows.Next() {
			var m Membership
			if e = rows.Scan(&m.BusinessID, &m.LocationID, &m.PractitionerID); e != nil {
				return p, e
			}
			p.Memberships = append(p.Memberships, m)
		}
		if e = rows.Err(); e != nil {
			return p, e
		}
	}
	p.TestMode = s.testCode != ""
	return
}
func (s *Service) Update(ctx context.Context, session Session, name string, version int64) error {
	name = strings.TrimSpace(name)
	if !validName(name) {
		return ErrName
	}
	table, _, err := realmTable(session.Realm)
	if err != nil {
		return err
	}
	return postgres.InTx(ctx, s.db, func(tx pgx.Tx) error {
		if session.Realm == "provider" {
			if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", session.Principal)); e != nil {
				return e
			}
			var published bool
			e := tx.QueryRow(ctx, `SELECT published FROM businesses WHERE owner_id=$1 FOR UPDATE`, session.Principal).Scan(&published)
			if e != nil && !errors.Is(e, pgx.ErrNoRows) {
				return e
			}
			if published && name == "" {
				return ErrName
			}
		}
		tag, e := tx.Exec(ctx, `UPDATE `+table+` SET name=$2,version=version+1 WHERE id=$1 AND version=$3`, session.Principal, name, version)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return ErrStale
		}
		if session.Realm == "provider" {
			_, e = tx.Exec(ctx, `UPDATE businesses SET document=jsonb_set(document,'{owner_name}',to_jsonb($2::text)),version=version+1 WHERE owner_id=$1 AND document->>'owner_name'<>$2`, session.Principal, name)
			if e != nil {
				return e
			}
		}
		return nil
	})
}
