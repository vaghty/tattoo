package httpapi

import (
	"crypto/hmac"
	"errors"
	"net/http"
	"strconv"

	"vaghty.com/barbers/internal/identity"
)

// Only exact, strong, quoted canonical numeric versions are accepted. Multiple
// headers, list/weak/wildcard/padded/noncanonical values are not CAS tokens.
func notificationPreferenceVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	values := r.Header.Values("If-Match")
	if len(values) == 0 {
		Fail(w, r, http.StatusPreconditionRequired, "request.version_required", "صفحه را تازه کنید و دوباره تلاش کنید.")
		return 0, false
	}
	if len(values) == 1 {
		raw := values[0]
		if len(raw) >= 3 && raw[0] == '"' && raw[len(raw)-1] == '"' {
			value, err := strconv.ParseInt(raw[1:len(raw)-1], 10, 64)
			if err == nil && value > 0 && raw == strconv.Quote(strconv.FormatInt(value, 10)) {
				return value, true
			}
		}
	}
	Fail(w, r, http.StatusBadRequest, "request.invalid_version", "نسخهٔ اطلاعات معتبر نیست.")
	return 0, false
}

func (a Auth) preferenceFailure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, identity.ErrNotificationPreferences):
		Fail(w, r, http.StatusBadRequest, err.Error(), "تنظیمات اعلان معتبر نیست.")
	case errors.Is(err, identity.ErrNotificationPreferenceVersion):
		Fail(w, r, http.StatusPreconditionFailed, err.Error(), "تنظیمات اعلان تغییر کرده است. وضعیت تازه را بررسی کنید.")
	default:
		a.fail(w, r, err)
	}
}

func (a Auth) RegisterNotificationPreferences(mux routeRegistrar) {
	for _, realm := range []string{"provider", "customer"} {
		for _, method := range []string{"GET", "PATCH"} {
			mux.Handle(method+" /v1/"+realm+"/notification-preferences", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				if method == "PATCH" {
					origins := r.Header.Values("Origin")
					sites := r.Header.Values("Sec-Fetch-Site")
					if len(origins) != 1 || origins[0] != effectiveOrigin(r, a.Origin) || len(sites) > 1 || len(sites) == 1 && sites[0] != "same-origin" && sites[0] != "none" {
						Fail(w, r, http.StatusForbidden, "request.origin", "این درخواست از نشانی مجاز ارسال نشده است.")
						return
					}
				}
				session, err := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
				if err != nil {
					a.fail(w, r, err)
					return
				}
				if method == "PATCH" {
					csrf := r.Header.Values("X-CSRF-Token")
					if len(csrf) != 1 || !hmac.Equal([]byte(session.CSRF), []byte(csrf[0])) {
						a.fail(w, r, identity.ErrCSRF)
						return
					}
				}
				if r.URL.RawQuery != "" || r.URL.ForceQuery {
					a.preferenceFailure(w, r, identity.ErrNotificationPreferences)
					return
				}
				var out identity.NotificationPreferences
				if method == "GET" {
					out, err = a.Service.NotificationPreferences(r.Context(), session)
				} else {
					version, ok := notificationPreferenceVersion(w, r)
					if !ok {
						return
					}
					if len(r.Header.Values("Content-Type")) > 1 {
						Fail(w, r, http.StatusUnsupportedMediaType, "request.content_type", "اطلاعات را با قالب JSON ارسال کنید.")
						return
					}
					var patch identity.NotificationPreferencesPatch
					if !Decode(w, r, &patch) {
						return
					}
					out, err = a.Service.PatchNotificationPreferences(r.Context(), session, patch, version)
				}
				if err != nil {
					a.preferenceFailure(w, r, err)
					return
				}
				w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(out.Version, 10)))
				JSON(w, http.StatusOK, out)
			})))
		}
	}
}
