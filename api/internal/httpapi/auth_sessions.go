package httpapi

import (
	"crypto/hmac"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func (a Auth) RegisterSessions(mux routeRegistrar) {
	for _, realm := range []string{"customer", "provider"} {
		mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
			mux.Handle(method+" /v1/"+realm+"/auth/sessions"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				if method != "GET" {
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
				if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
					a.fail(w, r, identity.ErrCSRF)
					return
				}
				fn(w, r, session)
			})))
		}
		mount("GET", "", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			q, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil || len(q) > 1 || len(q) != 0 && len(q["before"]) != 1 {
				a.fail(w, r, identity.ErrSessionInput)
				return
			}
			out, err := a.Service.ListSessions(r.Context(), session, q.Get("before"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			JSON(w, http.StatusOK, out)
		})
		mount("PATCH", "/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			if r.URL.RawQuery != "" {
				a.fail(w, r, identity.ErrSessionInput)
				return
			}
			version, ok := Version(w, r)
			if !ok {
				return
			}
			var in struct {
				Name *string `json:"name"`
			}
			if !Decode(w, r, &in) {
				return
			}
			if in.Name == nil {
				a.fail(w, r, identity.ErrSessionName)
				return
			}
			out, err := a.Service.RenameSession(r.Context(), session, r.PathValue("id"), *in.Name, version)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(out.Version, 10)))
			JSON(w, http.StatusOK, out)
		})
		mount("DELETE", "/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			if r.URL.RawQuery != "" {
				a.fail(w, r, identity.ErrSessionInput)
				return
			}
			if r.Body != nil {
				var probe [1]byte
				n, err := r.Body.Read(probe[:])
				if n != 0 || err != io.EOF {
					a.fail(w, r, identity.ErrSessionInput)
					return
				}
			}
			if err := a.Service.RevokeSession(r.Context(), session, r.PathValue("id"), RequestID(r.Context())); err != nil {
				a.fail(w, r, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
		mount("POST", "/revoke-others", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			if r.URL.RawQuery != "" {
				a.fail(w, r, identity.ErrSessionInput)
				return
			}
			// A non-null empty object makes confirmation an explicit caller action.
			var in *struct{}
			if !Decode(w, r, &in) {
				return
			}
			if in == nil {
				a.fail(w, r, identity.ErrSessionInput)
				return
			}
			keys := r.Header.Values("Idempotency-Key")
			if len(keys) != 1 || strings.Contains(keys[0], ",") {
				a.fail(w, r, postgres.ErrInvalidKey)
				return
			}
			count, err := a.Service.RevokeOthers(r.Context(), session, keys[0], RequestID(r.Context()))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			JSON(w, http.StatusOK, map[string]int{"revoked_count": count})
		})
	}
}
