package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

func (s *Service) smsAEAD() (cipher.AEAD, error) {
	b, e := aes.NewCipher(s.keyed("sms-payload-encryption-v1", ""))
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(b)
}

// SMS payloads have a dedicated derived key and bind ciphertext to its owner.
func (s *Service) ProtectSMS(scope, text string) ([]byte, error) {
	a, e := s.smsAEAD()
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	return a.Seal(nonce, nonce, []byte(text), []byte("barbers.sms.v1\x00"+scope)), nil
}
func (s *Service) ReadSMS(scope string, data []byte) (string, error) {
	a, e := s.smsAEAD()
	if e != nil {
		return "", e
	}
	if len(data) < a.NonceSize() {
		return "", errors.New("invalid protected SMS")
	}
	out, e := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte("barbers.sms.v1\x00"+scope))
	return string(out), e
}
