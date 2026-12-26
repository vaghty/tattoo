package subscription

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommercialFinanceMetricsStrictDecoder(t *testing.T) {
	base := `{"as_of":"2026-12-26T12:00:00Z","scope":"dynamic_catalogue","successful_sales":1,"active_subscribers":1,"gross_captured_rial":"9900000","discounts_rial":"0","breakdown_complete":true,"by_offer":[{"offer_id":"pro-monthly","successful_sales":1,"active_subscribers":1,"gross_captured_rial":"9900000","discounts_rial":"0"}],"by_revision":[{"offer_id":"pro-monthly","revision":"1","successful_sales":1,"active_subscribers":1,"gross_captured_rial":"9900000","discounts_rial":"0"}]}`
	read := func(s string) (CommercialFinancialMetrics, error) {
		return ReadCommercialFinanceMetrics(t.Context(), providerPreviewFixture{raw: []byte(s)}, "session", bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32), 300)
	}
	if v, e := read(base); e != nil || v.GrossCapturedRial != "9900000" {
		t.Fatal(v, e)
	}
	for _, bad := range []string{strings.Replace(base, `"active_subscribers":1`, `"active_subscribers":2`, 1), strings.Replace(base, `"gross_captured_rial":"9900000"`, `"gross_captured_rial":"9900001"`, 1), strings.Replace(base, `"revision":"1"`, `"revision":"01"`, 1), strings.Replace(base, `"offer_id":"pro-monthly"`, `"offer_id":"foreign"`, 1), strings.Replace(base, `"scope":"dynamic_catalogue"`, `"scope":"dynamic_catalogue","scope":"dynamic_catalogue"`, 1), strings.Replace(base, `"breakdown_complete":true`, `"breakdown_complete":false`, 1)} {
		if _, e := read(bad); e == nil {
			t.Fatal("invalid metric accepted", bad)
		}
	}
}
