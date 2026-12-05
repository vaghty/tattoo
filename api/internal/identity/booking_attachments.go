package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"strings"
)

func (s *Service) bookingAttachmentCipher() (cipher.AEAD, error) {
	block, err := aes.NewCipher(s.keyed("booking-attachment-encryption-v1", ""))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func bookingAttachmentScope(business, request, id, mime string) []byte {
	return []byte(strings.Join([]string{"barbers.booking-attachment.v1", business, request, id, mime}, "\x00"))
}

func (s *Service) ProtectBookingAttachment(business, request, id, mime string, plain []byte) ([]byte, error) {
	a, err := s.bookingAttachmentCipher()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, plain, bookingAttachmentScope(business, request, id, mime)), nil
}

func (s *Service) ReadBookingAttachment(business, request, id, mime string, encrypted []byte) ([]byte, error) {
	a, err := s.bookingAttachmentCipher()
	if err != nil {
		return nil, err
	}
	if len(encrypted) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("invalid booking attachment")
	}
	return a.Open(nil, encrypted[:a.NonceSize()], encrypted[a.NonceSize():], bookingAttachmentScope(business, request, id, mime))
}
