package subscription

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"testing"
)

func TestCommercialProviderPaymentStatusStrictDecoder(t *testing.T) {
	base := `{"order_id":"order_a","payment_id":"payment_a","amount_rial":"9900000","created_at":"2026-12-26T12:00:00Z","state":"created","ready_token":null}`
	read := func(raw string) (ProviderPaymentObservation, error) {
		return ReadProviderPaymentObservation(t.Context(), providerPreviewFixture{raw: []byte(raw)}, "session", bytes.Repeat([]byte{1}, 32), "payment_a")
	}
	for _, state := range []string{"created", "requesting", "verifying", "paid", "failed", "review"} {
		t.Run(state, func(t *testing.T) {
			v, e := read(strings.Replace(base, "\"created\"", "\""+state+"\"", 1))
			if e != nil || v.State != state || v.ReadyToken != nil {
				t.Fatal(v.State, e)
			}
		})
	}
	ready := strings.Replace(strings.Replace(base, "\"created\"", "\"ready\"", 1), "\"ready_token\":null", "\"ready_token\":\"test-only-token\"", 1)
	v, e := read(ready)
	if e != nil || v.ReadyToken == nil {
		t.Fatal("ready", e)
	}
	raw, e := json.Marshal(v)
	if e != nil || strings.Contains(string(raw), "test-only-token") || strings.Contains(string(raw), "ready_token") {
		t.Fatal("raw token serialized")
	}
	for _, tc := range []struct{ name, raw string }{
		{"wrong payment", strings.Replace(base, "payment_a", "payment_b", 1)},
		{"noncanonical amount", strings.Replace(base, "\"9900000\"", "\"09900000\"", 1)},
		{"amount number", strings.Replace(base, "\"9900000\"", "9900000", 1)},
		{"fractional toman", strings.Replace(base, "9900000", "9900001", 1)},
		{"wrong state", strings.Replace(base, "\"created\"", "\"complete\"", 1)},
		{"duplicate state", strings.Replace(base, "\"state\":\"created\"", "\"state\":\"created\",\"state\":\"paid\"", 1)},
		{"missing token", strings.Replace(base, ",\"ready_token\":null", "", 1)},
		{"non-ready token", strings.Replace(base, "\"ready_token\":null", "\"ready_token\":\"test-token\"", 1)},
		{"ready without token", strings.Replace(base, "\"created\"", "\"ready\"", 1)},
		{"short ready token", strings.Replace(ready, "test-only-token", "x", 1)},
		{"additional secret", strings.Replace(base, "\"ready_token\":null", "\"ready_token\":null,\"secret\":\"x\"", 1)},
		{"null date", strings.Replace(base, "\"2026-12-26T12:00:00Z\"", "null", 1)},
		{"malformed date", strings.Replace(base, "2026-12-26T12:00:00Z", "not-a-date", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := read(tc.raw); e == nil {
				t.Fatal("invalid observation accepted")
			}
		})
	}
	if _, e := ReadProviderPaymentObservation(t.Context(), providerPreviewFixture{err: pgx.ErrNoRows}, "session", bytes.Repeat([]byte{1}, 32), "payment_a"); !errors.Is(e, ErrCommercialProviderPaymentStatusMissing) {
		t.Fatal(e)
	}
}
