package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode"
)

func Digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '۰' && r <= '۹' {
			return '0' + r - '۰'
		}
		if r >= '٠' && r <= '٩' {
			return '0' + r - '٠'
		}
		return r
	}, s)
}
func Phone(s string) (string, error) {
	s = Digits(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '(' || r == ')' {
			return -1
		}
		return r
	}, s)
	if strings.HasPrefix(s, "0098") {
		s = "+98" + s[4:]
	}
	if strings.HasPrefix(s, "09") {
		s = "+98" + s[1:]
	}
	if len(s) != 13 || !strings.HasPrefix(s, "+989") {
		return "", ErrPhone
	}
	for _, r := range s[1:] {
		if r < '0' || r > '9' {
			return "", ErrPhone
		}
	}
	return s, nil
}
func token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b)
}
func digest(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }
func (s *Service) keyed(purpose, value string) []byte {
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(purpose + "\x00" + value))
	return h.Sum(nil)
}
func (s *Service) csrf(id string) string { return hex.EncodeToString(s.keyed("csrf", id)) }
func (s *Service) encrypt(phone string) ([]byte, error) {
	b, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, []byte(phone), []byte("barbers.phone.v1")), nil
}
func (s *Service) decrypt(data []byte) (string, error) {
	b, err := aes.NewCipher(s.key)
	if err != nil {
		return "", err
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return "", err
	}
	if len(data) < a.NonceSize() {
		return "", errors.New("invalid protected phone")
	}
	v, err := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte("barbers.phone.v1"))
	return string(v), err
}
func newID(prefix string) string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("random source unavailable")
	}
	ms := time.Now().UnixMilli()
	for i := 5; i >= 0; i-- {
		b[i] = byte(ms)
		ms >>= 8
	}
	n := new(big.Int).SetBytes(b)
	base := big.NewInt(32)
	rem := new(big.Int)
	out := make([]byte, 26)
	alphabet := "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	for i := 25; i >= 0; i-- {
		n.QuoRem(n, base, rem)
		out[i] = alphabet[rem.Int64()]
	}
	return prefix + "_" + string(out)
}
func validName(name string) bool {
	if len([]rune(name)) > 100 {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// NewID generates public identifiers for domain resources.
func NewID(prefix string) string { return newID(prefix) }

// ProtectContact reuses the stable protected-phone boundary; callers scope lookup keys by tenant.
func (s *Service) ProtectContact(raw string) ([]byte, []byte, error) {
	phone, err := Phone(raw)
	if err != nil {
		return nil, nil, err
	}
	encrypted, err := s.encrypt(phone)
	return s.keyed("contact", phone), encrypted, err
}
func (s *Service) ReadContact(encrypted []byte) (string, error) { return s.decrypt(encrypted) }

// Booking signatures authenticate server-priced quote snapshots, never identities.
func (s *Service) SignBookingQuote(data []byte) string {
	return hex.EncodeToString(s.keyed("booking-quote-v1", string(data)))
}
func (s *Service) VerifyBookingQuote(data []byte, signature string) bool {
	return hmac.Equal([]byte(s.SignBookingQuote(data)), []byte(signature))
}
