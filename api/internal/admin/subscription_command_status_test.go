package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
)

func TestCommercialReceiptOwnCommittedOnly(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	other, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	in := CommercialCommandStatusInput{Operation: "offer", Key: identity.NewID("cmd")}
	status, e := s.CommercialCommandReceipt(ctx, boss, in, "unknown")
	if e != nil || status.State != "unknown" {
		t.Fatal(status, e)
	}
	offer := CommercialOfferInput{ID: "receipt-" + strings.ToLower(identity.NewID("offer")), Action: "draft", Reason: "Private receipt proof", Draft: &CommercialDraftInput{PaidMonths: 1, PriceRial: 9900000, Name: "نمونه", StartsAt: time.Now().UTC()}}
	if _, e = s.ChangeCommercialOffer(ctx, boss, in.Key, "create", offer); e != nil {
		t.Fatal(e)
	}
	status, e = s.CommercialCommandReceipt(ctx, boss, in, "committed")
	if e != nil || status.State != "committed" || status.AsOf.IsZero() {
		t.Fatal(status, e)
	}
	status, e = s.CommercialCommandReceipt(ctx, other, in, "foreign")
	if e != nil || status.State != "unknown" {
		t.Fatal("foreign receipt", status, e)
	}
	if _, e = s.CommercialCommandReceipt(ctx, growth, in, "denied"); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	in.Operation = "promotion"
	status, e = s.CommercialCommandReceipt(ctx, boss, in, "other-op")
	if e != nil || status.State != "unknown" {
		t.Fatal(status, e)
	}
	in.Operation = "wallet"
	if _, e = s.CommercialCommandReceipt(ctx, boss, in, "foreign-op"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	in.Operation = "offer"
	in.Key = "bad key"
	if _, e = s.CommercialCommandReceipt(ctx, boss, in, "invalid"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
