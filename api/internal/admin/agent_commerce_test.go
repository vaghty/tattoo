package admin

import "testing"

func TestAgentCheckoutURL(t *testing.T) {
	const want = "https://vaghty.com/pricing/?ref=agent-shop_01"
	if got := agentCheckoutURL("agent-shop_01"); got != want {
		t.Fatalf("checkout URL = %q; want %q", got, want)
	}
}

func TestMatchesStaffPhoneKey(t *testing.T) {
	service := &Service{key: []byte("staff-phone-test-key")}
	key := service.keyed("phone", "+989120000001")
	if !service.MatchesPhoneKey("09120000001", key) {
		t.Fatal("canonical form of the same phone did not match")
	}
	for _, phone := range []string{"09120000002", "invalid phone"} {
		if service.MatchesPhoneKey(phone, key) {
			t.Fatalf("phone %q matched another identity", phone)
		}
	}
	if service.MatchesPhoneKey("09120000001", service.keyed("agent-wallet", "+989120000001")) {
		t.Fatal("an equal phone value in a different key namespace matched")
	}
}
