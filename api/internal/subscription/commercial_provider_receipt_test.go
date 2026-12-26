package subscription

import (
	"bytes"
	"testing"
)

func TestCommercialProviderReceiptStrictDecoder(t *testing.T) {
	for _, test := range []struct{ raw, state string }{
		{`{"state":"committed","order_id":"order_a","payment_id":"payment_a"}`, "committed"},
		{`{"state":"missing"}`, "missing"}, {`{"state":"in_flight"}`, "in_flight"}, {`{"state":"key_reused"}`, "key_reused"},
		{`{"state":"committed","order_id":"order_a"}`, ""}, {`{"state":"missing","payment_id":"payment_a"}`, ""},
		{`{"state":"committed","order_id":"order_a","payment_id":"payment_a","token":"hidden"}`, ""},
		{`{"state":"missing","state":"key_reused"}`, ""}, {`{"state":["committed"]}`, ""}, {`null`, ""},
	} {
		got, e := ReadProviderPurchaseReceipt(t.Context(), providerPreviewFixture{raw: []byte(test.raw)}, "session", bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32), "key-safe-123", "pro-1m-v1", "", 0)
		if test.state == "" {
			if e == nil {
				t.Fatalf("invalid receipt accepted: %s", test.raw)
			}
		} else if e != nil || got.State != test.state {
			t.Fatal(got, e)
		}
	}
}
