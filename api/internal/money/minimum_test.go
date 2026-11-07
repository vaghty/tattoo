package money

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"vaghty.com/barbers/internal/identity"
)

type merchantMinimumGateway struct{ *fakeGateway }

func (merchantMinimumGateway) MinimumPaymentRial() int64 { return 17000 }

func TestMerchantMinimumRejectsBeforeIntentAndPreservesWallet(t *testing.T) {
	s, customer, _, _ := fixture(t)
	gateway := s.Gateway.(*fakeGateway)
	s.Gateway = merchantMinimumGateway{gateway}
	ctx := context.Background()
	_, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "10000"})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("below-minimum request: %v", err)
	}
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM money_payments WHERE realm='customer' AND actor_id=$1`, customer).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejection persisted an intent: %d %v", count, err)
	}
	result, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "17000"})
	payment := decode[Payment](t, result, err)
	if err = s.Process(ctx, "payment", payment.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Process(ctx, "payment", payment.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Process(ctx, "payment", payment.ID); err != nil {
		t.Fatal(err)
	}
	checkBalance(t, s, Account("customer", customer), 17000)
	wallet, err := s.Wallet(ctx, "customer", customer)
	if err != nil || wallet.MinimumPayment != "17000" {
		t.Fatalf("wallet minimum: %q %v", wallet.MinimumPayment, err)
	}
}

func TestVandarMerchantMinimumAvoidsRejectedGatewayCalls(t *testing.T) {
	calls := 0
	gateway := Vandar{MinimumAmount: 17000, Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		var request struct {
			Amount int64 `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Amount != 17000 {
			t.Fatalf("wrong Rial amount: %d %v", request.Amount, err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":1,"token":"test-token"}`))}, nil
	})}}
	if _, err := gateway.Request(context.Background(), "payment", 10000, "https://example.test/return"); !errors.Is(err, ErrInvalid) || calls != 0 {
		t.Fatalf("undersized request reached vendor: %v %d", err, calls)
	}
	if _, err := gateway.Request(context.Background(), "payment", 17000, "https://example.test/return"); err != nil || calls != 1 {
		t.Fatalf("valid minimum rejected: %v %d", err, calls)
	}
}
