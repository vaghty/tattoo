package httpapi

import (
	"context"
	"net/http"
	"strings"
	"vaghty.com/barbers/internal/businesspolicy"
	"vaghty.com/barbers/internal/subscription"
)

func (a Auth) accessState(ctx context.Context, id int64) (businesspolicy.Reason, error) {
	c, e := (subscription.Store{DB: a.Shop.DB}).ObserveCapabilities(ctx, id)
	return c.ProviderState, e
}

// Exceptions still go through their own authentication, CSRF and ownership checks.
func recoveryEndpoint(method, path string) bool {
	switch method + " " + path {
	case "POST auth/otp/request", "POST auth/otp/verify", "POST auth/refresh", "POST auth/logout",
		"GET profile", "GET capabilities", "POST enrollment", "GET subscription", "GET subscription/offers":
		return true
	}
	parts := strings.Split(path, "/")
	return len(parts) >= 2 && parts[0] == "payments" && parts[1] != "" && ((len(parts) == 2 && method == "GET") || (len(parts) == 3 && method == "POST" && parts[2] == "simulate"))
}

func (a Auth) ProviderBoundary(next http.Handler) http.Handler {
	if a.Money == nil || !a.Money.SubscriptionOnly() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, provider := strings.CutPrefix(r.URL.Path, "/v1/provider/")
		if !provider {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		if recoveryEndpoint(r.Method, path) {
			next.ServeHTTP(w, r)
			return
		}
		session, e := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		state, e := a.accessState(r.Context(), session.Principal)
		if e != nil {
			Fail(w, r, 503, "provider.unavailable", "بررسی دسترسی ممکن نشد. دوباره تلاش کنید.")
			return
		}
		if state == businesspolicy.Allowed || (state == businesspolicy.SubscriptionRequired && r.Method == "POST" && path == "subscription/purchase") {
			next.ServeHTTP(w, r)
			return
		}
		Fail(w, r, 403, "provider."+string(state), "برای ادامه، ثبت کسب‌وکار و وضعیت اشتراک را بررسی کنید.")
	})
}
