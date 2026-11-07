// Package admin owns the independent, invite-only staff realm. Customer and
// provider sessions are never accepted, and domain mutations remain in their
// owning modules. Cross-tenant reads are explicitly named and audited.
package admin

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrSession  = errors.New("admin.session_expired")
	ErrDenied   = errors.New("admin.permission_denied")
	ErrCode     = errors.New("admin.invalid_code")
	ErrRate     = errors.New("admin.rate_limited")
	ErrInvalid  = errors.New("admin.invalid_request")
	ErrMissing  = errors.New("admin.not_found")
	ErrFresh    = errors.New("admin.fresh_auth_required")
	ErrConflict = errors.New("admin.version_conflict")
)

// Unlisted rights are denied, including for super_admin. No role has any
// ledger, financial execution, booking override, PII reveal or policy write.
var roles = map[string][]string{
	"support":      {"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "notifications.read", "policies.read"},
	"operations":   {"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "cases.assign", "notifications.read", "policies.read"},
	"verification": {"businesses.read", "cases.read", "cases.write", "policies.read"},
	"finance":      {"finance.read", "cases.read", "cases.write", "policies.read"},
	"trust":        {"cases.read", "cases.write", "policies.read"},
	"growth":       {"policies.read", "offers.read", "offers.manage"},
	"analyst":      {"overview.read", "policies.read"},
	"auditor":      {"audit.read", "staff.read", "policies.read"},
	"super_admin":  {"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "cases.assign", "notifications.read", "finance.read", "audit.read", "staff.read", "staff.revoke", "policies.read", "offers.read", "offers.manage"},
}

var operationalRights = map[string][]string{
	"support": {"activity.read"}, "operations": {"activity.read", "system.read"},
	"verification": {"activity.read"}, "finance": {"activity.read"}, "trust": {"activity.read"},
	"super_admin": {"activity.read", "system.read"},
}

func Permissions(role string) []string {
	return append(append([]string{}, roles[role]...), operationalRights[role]...)
}
func Allowed(role, permission string) bool {
	for _, right := range Permissions(role) {
		if right == permission {
			return true
		}
	}
	return false
}

type Settings struct{ Lifetime, Idle, Fresh time.Duration }
type Service struct {
	DB       *pgxpool.Pool
	Identity *identity.Service
	Sender   identity.Sender
	key      []byte
	Settings Settings
}

func New(db *pgxpool.Pool, key []byte, id *identity.Service, sender identity.Sender, settings Settings) (*Service, error) {
	if len(key) != 32 || sender == nil || id == nil || settings.Lifetime <= 0 || settings.Lifetime > time.Hour || settings.Idle <= 0 || settings.Idle > settings.Lifetime || settings.Fresh <= 0 || settings.Fresh > 5*time.Minute {
		return nil, ErrInvalid
	}
	return &Service{DB: db, key: append([]byte{}, key...), Identity: id, Sender: sender, Settings: settings}, nil
}
func Token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b)
}
func (s *Service) keyed(purpose, value string) []byte {
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte("admin." + purpose + "\x00" + value))
	return h.Sum(nil)
}
func (s *Service) Device(token, ua string) string {
	return hex.EncodeToString(s.keyed("device", token+"\x00"+ua))
}
func (s *Service) protect(value, purpose string) ([]byte, error) {
	b, e := aes.NewCipher(s.key)
	if e != nil {
		return nil, e
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	return a.Seal(nonce, nonce, []byte(value), []byte("admin."+purpose+".v1")), nil
}
func (s *Service) unprotect(value []byte, purpose string) (string, error) {
	b, e := aes.NewCipher(s.key)
	if e != nil {
		return "", e
	}
	a, e := cipher.NewGCM(b)
	if e != nil || len(value) < a.NonceSize() {
		return "", ErrInvalid
	}
	v, e := a.Open(nil, value[:a.NonceSize()], value[a.NonceSize():], []byte("admin."+purpose+".v1"))
	return string(v), e
}
func validText(value string, min, max int) bool {
	n := len([]rune(strings.TrimSpace(value)))
	if n < min || n > max {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || r == '\u202e' || r == '\u202d' || r == '\u202c' || r == '\u2066' || r == '\u2067' || r == '\u2068' || r == '\u2069' {
			return false
		}
	}
	return true
}

// TOTP implements RFC 6238 SHA-1/6 digits with a single adjacent time step.
// The accepted counter is persisted under row lock to prevent replay.
func totpStep(secret, code string, now time.Time) int64 {
	code = identity.Digits(strings.TrimSpace(code))
	if len(code) != 6 {
		return -1
	}
	key, e := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimRight(secret, "=")))
	if e != nil || len(key) < 20 {
		return -1
	}
	for delta := int64(-1); delta <= 1; delta++ {
		step := now.Unix()/30 + delta
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(step))
		h := hmac.New(sha1.New, key)
		h.Write(b[:])
		hash := h.Sum(nil)
		o := hash[len(hash)-1] & 15
		n := (binary.BigEndian.Uint32(hash[o:o+4]) & 0x7fffffff) % 1000000
		if hmac.Equal([]byte(fmt.Sprintf("%06d", n)), []byte(code)) {
			return step
		}
	}
	return -1
}

type Principal struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	Permissions []string  `json:"permissions"`
	ExpiresAt   time.Time `json:"expires_at"`
	FreshAt     time.Time `json:"fresh_at"`
	CSRF        string    `json:"csrf_token"`
	SessionID   string    `json:"-"`
	Purpose     string    `json:"purpose"`
}

func (s *Service) Authenticate(ctx context.Context, token, device string) (p Principal, err error) {
	if len(token) != 64 || len(device) != 64 {
		return p, ErrSession
	}
	err = s.DB.QueryRow(ctx, `SELECT u.id,u.name,u.role,a.id,a.expires_at,a.fresh_at,a.purpose FROM admin_sessions a JOIN admin_staff u ON a.staff_id=u.id WHERE a.token_hash=$1 AND a.device_key=$2 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-($3::bigint*interval '1 second') AND u.active`, s.keyed("session", token), s.keyed("device-db", device), int64(s.Settings.Idle.Seconds())).Scan(&p.ID, &p.Name, &p.Role, &p.SessionID, &p.ExpiresAt, &p.FreshAt, &p.Purpose)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrSession
	}
	p.Permissions = Permissions(p.Role)
	p.CSRF = hex.EncodeToString(s.keyed("csrf", p.SessionID))
	return
}
func (s *Service) authorize(ctx context.Context, tx pgx.Tx, p Principal, permission string) error {
	var role string
	// Revalidate the principal and role in the same transaction as access/write.
	if e := tx.QueryRow(ctx, `SELECT u.role FROM admin_staff u JOIN admin_sessions a ON a.staff_id=u.id WHERE u.id=$1 AND a.id=$2 AND u.active AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-($3::bigint*interval '1 second') FOR SHARE OF u,a`, p.ID, p.SessionID, int64(s.Settings.Idle.Seconds())).Scan(&role); errors.Is(e, pgx.ErrNoRows) {
		return ErrSession
	} else if e != nil {
		return e
	}
	if !Allowed(role, permission) {
		return ErrDenied
	}
	if role != p.Role {
		return ErrSession
	}
	_, e := tx.Exec(ctx, `SELECT set_config('barbers.actor','admin',true),set_config('vaghty.realm','admin',true),set_config('vaghty.admin_justified','on',true),set_config('vaghty.admin_id',$1,true)`, p.ID)
	return e
}
func (s *Service) Audit(ctx context.Context, actor, action, target, reason, requestID string) error {
	_, e := s.DB.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,$2,$3,$4,$5)`, actor, action, target, reason, requestID)
	return e
}
func audit(ctx context.Context, tx pgx.Tx, p Principal, action, target, reason, requestID string) error {
	_, e := tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,$2,$3,$4,$5)`, p.ID, action, target, reason, requestID)
	return e
}
func (s *Service) Logout(ctx context.Context, p Principal) error {
	_, e := s.DB.Exec(ctx, `UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE id=$1 AND staff_id=$2`, p.SessionID, p.ID)
	return e
}

// Activity is an explicit same-origin/CSRF protected interaction heartbeat.
// Background reads never prolong idle expiry, and this cannot extend the
// absolute deadline or revive a session already expired/revoked.
func (s *Service) Activity(ctx context.Context, p Principal) error {
	tag, e := s.DB.Exec(ctx, `UPDATE admin_sessions a SET last_seen_at=clock_timestamp() FROM admin_staff u WHERE a.id=$1 AND a.staff_id=$2 AND u.id=a.staff_id AND u.active AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-($3::bigint*interval '1 second')`, p.SessionID, p.ID, int64(s.Settings.Idle.Seconds()))
	if e == nil && tag.RowsAffected() != 1 {
		return ErrSession
	}
	return e
}

// Provision is host-only, never mounted on HTTP. Enrollment proof is required.
// Existing identities/roles/TOTP secrets cannot be replaced by this operation.
func (s *Service) Provision(ctx context.Context, name, phone, role, secret, proof, operator, reason string) (string, error) {
	phone, e := identity.Phone(phone)
	if e != nil || !validText(name, 1, 100) || len(Permissions(role)) == 0 || !validText(operator, 3, 100) || !validText(reason, 8, 500) || totpStep(secret, proof, time.Now()) < 0 {
		return "", ErrInvalid
	}
	pc, e := s.protect(phone, "phone")
	if e != nil {
		return "", e
	}
	tc, e := s.protect(secret, "totp")
	if e != nil {
		return "", e
	}
	id := identity.NewID("adm")
	e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `INSERT INTO admin_staff(id,name,phone_key,phone_cipher,totp_cipher,role,last_totp_step) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, name, s.keyed("phone", phone), pc, tc, role, totpStep(secret, proof, time.Now())); e != nil {
			return e
		}
		return audit(ctx, tx, Principal{ID: "host:" + operator}, "staff.provision", id, reason, identity.NewID("req"))
	})
	return id, e
}
