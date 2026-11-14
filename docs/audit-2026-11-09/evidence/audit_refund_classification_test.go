package money

import (
    "context"
    "errors"
    "io"
    "net/http"
    "strings"
    "testing"
)

func TestAuditDefiniteDeclineClassification(t *testing.T) {
    fixture := transport(func(r *http.Request) (*http.Response, error) {
        return &http.Response{StatusCode: http.StatusUnprocessableEntity, Body: io.NopCloser(strings.NewReader("{\"code\":\"not_enough_resource\"}"))}, nil
    })
    v := Vandar{Business: "audit-fixture", RefundAmountUnit: "rial", Client: &http.Client{Transport: fixture}}
    t.Run("payout_preserves_decline", func(t *testing.T) {
        _, err := v.Payout(context.Background(), "audit-payout", 50000, Identity{IBAN: "IR-synthetic"})
        if !errors.Is(err, ErrDeclined) { t.Fatalf("expected typed decline: %v", err) }
    })
    t.Run("refund_preserves_decline", func(t *testing.T) {
        _, err := v.Refund(context.Background(), "audit-refund", "audit-original", 50000)
        if !errors.Is(err, ErrDeclined) { t.Fatalf("definite pre-acceptance classification was lost: err=%v declined=%v unavailable=%v", err, errors.Is(err, ErrDeclined), errors.Is(err, ErrUnavailable)) }
    })
}
