package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// Client notes have a separate derived key and are authenticated to their exact
// tenant/contact. Ciphertext cannot be transplanted to another client's record.
func (s *Service) clientNoteAEAD() (cipher.AEAD, error) {
	b, err := aes.NewCipher(s.keyed("client-note-encryption-v1", ""))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}
func (s *Service) ProtectClientNote(business, client, note string) ([]byte, error) {
	a, err := s.clientNoteAEAD()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, []byte(note), []byte("barbers.client-note.v1\x00"+business+"\x00"+client)), nil
}
func (s *Service) ReadClientNote(business, client string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	a, err := s.clientNoteAEAD()
	if err != nil {
		return "", err
	}
	if len(data) < a.NonceSize() {
		return "", errors.New("invalid protected client note")
	}
	value, err := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte("barbers.client-note.v1\x00"+business+"\x00"+client))
	return string(value), err
}

// The idempotency record stores only a purpose-separated keyed digest, never
// plaintext or a guessable unkeyed hash of a short private note.
func (s *Service) ClientNoteDigest(note string) string {
	return hex.EncodeToString(s.keyed("client-note-command-v1", note))
}
