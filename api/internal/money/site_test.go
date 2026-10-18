package money

import (
	"context"
	"errors"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
)

func TestTenantBookingFundingContextAndLimitedRead(t *testing.T) {
	s, customer, _, business := fixture(t)
	id := booking(t, s, customer, business)
	config, err := publicsite.New("https://vaghty.test", "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	ctx := publicsite.With(context.Background(), config.Site("ali.vaghty.test", business, "ali", true))
	r, err := s.Fund(ctx, customer, identity.NewID("key"), id, FundInput{Wallet: "0", Topup: "200000"})
	funded := decode[Funding](t, r, err)
	var host, biz string
	if err = s.DB.QueryRow(ctx, `SELECT return_host,return_business_id FROM money_payments WHERE id=$1`, funded.PaymentID).Scan(&host, &biz); err != nil || host != "ali.vaghty.test" || biz != business {
		t.Fatal("lost originating site", host, biz, err)
	}
	r, err = s.Purchase(context.Background(), "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "500000"})
	unrelated := decode[Payment](t, r, err)
	out, err := s.BookingMoney(ctx, customer, id)
	if err != nil || out.PendingPayment == nil || out.PendingPayment.ID != funded.PaymentID || out.PendingPayment.ID == unrelated.ID || out.Available != "0" {
		t.Fatalf("wrong limited read %+v %v", out, err)
	}
	wrong := publicsite.With(context.Background(), config.Site("bob.vaghty.test", "wrong-business", "bob", true))
	if _, err = s.BookingMoney(wrong, customer, id); !errors.Is(err, ErrMissing) {
		t.Fatal("other tenant read", err)
	}
}
