package identity

import (
	"bytes"
	"testing"
)

func TestClientNoteEncryptionPurposeAndTenantBinding(t *testing.T) {
	s := &Service{key: bytes.Repeat([]byte{18}, 32)}
	secret := "مدل مورد علاقه\nبدون عطر"
	a, err := s.ProtectClientNote("business-a", "client-a", secret)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.ProtectClientNote("business-a", "client-a", secret)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) || bytes.Contains(a, []byte(secret)) {
		t.Fatal("note must use randomized ciphertext")
	}
	got, err := s.ReadClientNote("business-a", "client-a", a)
	if err != nil || got != secret {
		t.Fatal(got, err)
	}
	for _, pair := range [][2]string{{"business-b", "client-a"}, {"business-a", "client-b"}} {
		if _, err = s.ReadClientNote(pair[0], pair[1], a); err == nil {
			t.Fatal("foreign note accepted")
		}
	}
	if _, err = s.ReadContact(a); err == nil {
		t.Fatal("note accepted as phone")
	}
	phone, err := s.encrypt("+989121234567")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ReadClientNote("business-a", "client-a", phone); err == nil {
		t.Fatal("phone accepted as note")
	}
	a[len(a)-1] ^= 1
	if _, err = s.ReadClientNote("business-a", "client-a", a); err == nil {
		t.Fatal("tampered note accepted")
	}
	if s.ClientNoteDigest(secret) == s.ClientNoteDigest(secret+"x") || s.ClientNoteDigest(secret) != s.ClientNoteDigest(secret) {
		t.Fatal("unstable command digest")
	}
}
