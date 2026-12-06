package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

// Register through the normal owner session, origin and CSRF boundary.
func (a Auth) mountSubdomains(mount func(string, string, func(http.ResponseWriter, *http.Request, identity.Session))) {
	const path = "workspace/subdomain"
	mount("GET", path, func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, err := a.Shop.Subdomain(r.Context(), session.Principal)
		if err != nil {
			subdomainFail(w, r, err)
			return
		}
		JSON(w, http.StatusOK, a.withSubdomainURL(out))
	})
	mount("GET", path+"/availability", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		q := r.URL.Query()
		if len(q) != 1 || len(q["name"]) != 1 || len(q.Get("name")) > 100 {
			subdomainFail(w, r, shop.ErrSubdomainInvalid)
			return
		}
		if !a.allowSubdomain(w, r, session.Principal, false) {
			return
		}
		out, err := a.Shop.SubdomainAvailability(r.Context(), session.Principal, q.Get("name"))
		if err != nil {
			subdomainFail(w, r, err)
			return
		}
		if out.Eligible && out.Available && a.Sites != nil {
			if origin := a.Sites.TenantOrigin(out.Name); origin != "" {
				out.URL = origin + "/"
			}
		}
		JSON(w, http.StatusOK, out)
	})
	for _, method := range []string{"PUT", "PATCH"} {
		mount(method, path, func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			version, ok := Version(w, r)
			if !ok {
				return
			}
			var in struct {
				Subdomain *string `json:"subdomain"`
				Enabled   *bool   `json:"enabled"`
			}
			if !Decode(w, r, &in) {
				return
			}
			if in.Enabled == nil || (method == "PUT") != (in.Subdomain != nil) {
				subdomainFail(w, r, shop.ErrSubdomainInvalid)
				return
			}
			if !a.allowSubdomain(w, r, session.Principal, true) {
				return
			}
			result, err := a.Shop.SetSubdomain(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), version, in.Subdomain, *in.Enabled)
			if err != nil {
				subdomainFail(w, r, err)
				return
			}
			var out shop.SubdomainStatus
			if err := json.Unmarshal(result.Body, &out); err != nil {
				subdomainFail(w, r, err)
				return
			}
			JSON(w, result.Status, a.withSubdomainURL(out))
		})
	}
}

func (a Auth) withSubdomainURL(out shop.SubdomainStatus) shop.SubdomainStatus {
	out.AvailableOnPlatform = a.Sites != nil
	out.Active, out.URL = false, ""
	if a.Sites != nil && out.Subdomain != "" {
		if origin := a.Sites.TenantOrigin(out.Subdomain); origin != "" {
			out.Active = out.Eligible && out.Enabled && out.Published
			if out.Active {
				out.URL = origin + "/"
			}
		}
	}
	return out
}

func (a Auth) allowSubdomain(w http.ResponseWriter, r *http.Request, actor int64, mutation bool) bool {
	ok, err := a.Shop.SubdomainRate(r.Context(), actor, mutation)
	if err != nil {
		subdomainFail(w, r, err)
		return false
	}
	if !ok {
		w.Header().Set("Retry-After", "60")
		Fail(w, r, http.StatusTooManyRequests, "subdomain.rate_limit", "کمی صبر کن و دوباره تلاش کن.")
	}
	return ok
}

func subdomainFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, shop.ErrSubdomainInvalid):
		Fail(w, r, 400, "subdomain.invalid", "نام ساب‌دامنه باید ۳ تا ۳۰ کاراکتر باشد و به حرف یا عدد ختم شود.")
	case errors.Is(err, shop.ErrSubdomainReserved):
		Fail(w, r, 400, "subdomain.reserved", "این نام رزرو شده است.")
	case errors.Is(err, shop.ErrSubdomainTaken):
		Fail(w, r, 409, "subdomain.taken", "این ساب‌دامنه قبلاً انتخاب شده است.")
	case errors.Is(err, shop.ErrSubdomainProRequired):
		Fail(w, r, 403, "subdomain.pro_required", "برای مدیریت ساب‌دامنه، اشتراک پرو باید فعال باشد.")
	case errors.Is(err, shop.ErrSubdomainCooldown):
		Fail(w, r, 429, "subdomain.cooldown", "ساب‌دامنه را فقط روزی یک بار می‌توانی تغییر بدهی.")
	case errors.Is(err, shop.ErrSubdomainUnavailable):
		Fail(w, r, 409, "subdomain.unavailable", "ابتدا یک ساب‌دامنه انتخاب کن.")
	case errors.Is(err, shop.ErrStale):
		Fail(w, r, 412, "workspace.stale", "تنظیمات تغییر کرده است. صفحه را تازه کن و دوباره تلاش کن.")
	default:
		shopFail(w, r, err)
	}
}
