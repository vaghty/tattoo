package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/reviews"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterReviewComments(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	s := reviews.Store{DB: a.Shop.DB}
	customerRoot := "/v1/customer/businesses/{username}/comments"
	providerRoot := "/v1/provider/comments"
	list := func(w http.ResponseWriter, r *http.Request, handle string, actor reviews.ReplyActor) {
		if len(r.URL.Query()["cursor"]) > 1 {
			reviewFail(w, r, reviews.ErrInvalid)
			return
		}
		out, e := s.Comments(r.Context(), handle, r.URL.Query().Get("cursor"), actor)
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	}
	mux.HandleFunc("GET /v1/public/businesses/{username}/comments", func(w http.ResponseWriter, r *http.Request) {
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
			var input struct {
				Comment string `json:"comment"`
			}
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
			out, e := s.ChangeComment(r.Context(), handle, r.PathValue("id"), action, r.Header.Get("Idempotency-Key"), actor, version, input.Comment, reason.Reason)
			if e != nil {
				reviewFail(w, r, e)
				return
			}
			JSON(w, out.Status, json.RawMessage(out.Body))
		})))
	}
	mount("GET", customerRoot, "customer", "list")
	mount("POST", customerRoot, "customer", "create")
	mount("PATCH", customerRoot+"/{id}", "customer", "edit")
	mount("DELETE", customerRoot+"/{id}", "customer", "delete")
	mount("GET", providerRoot, "provider", "list")
	mount("POST", providerRoot+"/{id}/hide", "provider", "hide")
}
