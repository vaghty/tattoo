package identity

import (
	"bytes"
	"testing"
)

func TestSMSPayloadIsBoundToExactOwnerAndPurpose(t *testing.T) {
	s := &Service{key: bytes.Repeat([]byte{29}, 32)}
	cipher, e := s.ProtectSMS("event:1:customer", "اطلاعات خصوصی 09123456789")
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(cipher, []byte("09123456789")) {
		t.Fatal("plaintext leaked")
	}
	if _, e = s.ReadSMS("event:2:customer", cipher); e == nil {
		t.Fatal("cross-event decryption accepted")
	}
	if _, e = s.ReadClientNote("sms-v1", "event:1:customer", cipher); e == nil {
		t.Fatal("cross-purpose decryption accepted")
	}
	if _, e = s.ReadSMS("event:1:customer", cipher); e != nil {
		t.Fatal(e)
	}
}
