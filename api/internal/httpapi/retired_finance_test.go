package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"vaghty.com/barbers/internal/money"
)

func TestSubscriptionOnlyRoutes(t *testing.T) {
	s := &money.Store{}
	s.RestrictToSubscriptions()
	mux := http.NewServeMux()
	Auth{Money: s}.RegisterMoney(mux)
	for _, path := range []string{"provider/wallet", "customer/wallet", "provider/sms/credits", "customer/bookings/b/money", "customer/payments/p"} {
		checkMoneyRoute(t, mux, "GET", path, false)
	}
	for _, path := range []string{"provider/referral", "provider/payments", "customer/payments", "provider/wallet/sms", "customer/bookings/b/fund", "provider/kyc", "provider/appointments/a/cash", "provider/appointments/a/settlement-request", "provider/wallet/withdrawals", "customer/wallet/refunds", "customer/payments/p/simulate"} {
		checkMoneyRoute(t, mux, "POST", path, false)
	}
	for _, path := range []string{"provider/subscription/offers", "provider/payments/p", "customer/bookings", "payments/return"} {
		checkMoneyRoute(t, mux, "GET", path, true)
	}
	for _, path := range []string{"provider/subscription/purchase", "customer/bookings/b/cancel"} {
		checkMoneyRoute(t, mux, "POST", path, true)
	}
}

func checkMoneyRoute(t *testing.T, mux *http.ServeMux, method, path string, want bool) {
	t.Helper()
	_, pattern := mux.Handler(httptest.NewRequest(method, "/v1/"+path, nil))
	if (pattern != "") != want {
		t.Errorf("%s %s matched %q", method, path, pattern)
	}
}
