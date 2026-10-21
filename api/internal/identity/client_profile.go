package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

// Contact profiles have their own key purpose and exact owner/client binding.
func (s *Service) clientProfileAEAD() (cipher.AEAD, error) {
	b, err := aes.NewCipher(s.keyed("client-profile-encryption-v1", ""))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}
func (s *Service) ProtectClientProfile(business, client string, value []byte) ([]byte, error) {
	a, err := s.clientProfileAEAD()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, value, []byte("barbers.client-profile.v1\x00"+business+"\x00"+client)), nil
}
func (s *Service) ReadClientProfile(business, client string, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	a, err := s.clientProfileAEAD()
	if err != nil {
		return nil, err
	}
	if len(data) < a.NonceSize() {
		return nil, errors.New("invalid protected client profile")
	}
	return a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte("barbers.client-profile.v1\x00"+business+"\x00"+client))
}
