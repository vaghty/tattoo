package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/reviews"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterReviewThreads(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	s := reviews.Store{DB: a.Shop.DB}
	customerRoot := "/v1/customer/businesses/{username}/comments/{id}/replies"
	providerRoot := "/v1/provider/comments/{id}/replies"
	cursor := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		if len(r.URL.Query()["cursor"]) > 1 {
			reviewFail(w, r, reviews.ErrInvalid)
			return "", false
		}
		return r.URL.Query().Get("cursor"), true
	}
	list := func(w http.ResponseWriter, r *http.Request, handle string, actor reviews.ReplyActor) {
		next, ok := cursor(w, r)
		if !ok {
			return
		}
		result, e := s.Thread(r.Context(), handle, r.PathValue("id"), next, actor)
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, 200, result)
	}
	mux.HandleFunc("GET /v1/public/businesses/{username}/comments/{id}/replies", func(w http.ResponseWriter, r *http.Request) {
		handle, e := shop.NormalizeUsername(r.PathValue("username"))
		if e != nil {
			reviewFail(w, r, reviews.ErrMissing)
			return
		}
		allowed, e := a.Shop.PublicBookingRate(r.Context(), a.ip(r))
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "60")
			Fail(w, r, 429, "reviews.rate_limit", "کمی صبر کن و دوباره تلاش کن.")
			return
		}
		list(w, r, handle, reviews.ReplyActor{})
	})
	mount := func(method, path, realm, action string) {
		mux.Handle(method+" "+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(user.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			var handle string
			if realm == "customer" {
				handle, e = shop.NormalizeUsername(r.PathValue("username"))
				if e != nil {
					reviewFail(w, r, reviews.ErrMissing)
					return
				}
			}
			actor := reviews.ReplyActor{Realm: realm, ID: user.Principal}
			if action == "list" {
				list(w, r, handle, actor)
				return
			}
			var version int64
			if action != "create" {
				var ok bool
				if version, ok = Version(w, r); !ok {
					return
				}
			}
			var input reviews.ReplyInput
			var reason reviewReason
			switch action {
			case "create", "edit":
				if !Decode(w, r, &input) {
					return
				}
			case "hide":
				if !Decode(w, r, &reason) {
					return
				}
			}
			out, e := s.ChangeReply(r.Context(), handle, r.PathValue("id"), r.PathValue("reply"), action, r.Header.Get("Idempotency-Key"), actor, version, input, reason.Reason)
			if e != nil {
				reviewFail(w, r, e)
				return
			}
			JSON(w, out.Status, json.RawMessage(out.Body))
		})))
	}
	for _, route := range []struct{ path, realm string }{{customerRoot, "customer"}, {providerRoot, "provider"}} {
		mount("GET", route.path, route.realm, "list")
		mount("POST", route.path, route.realm, "create")
		mount("PATCH", route.path+"/{reply}", route.realm, "edit")
		mount("DELETE", route.path+"/{reply}", route.realm, "delete")
	}
	mount("POST", providerRoot+"/{reply}/hide", "provider", "hide")
}
