package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/postgres"
)

func (a Auth) RegisterMedia(mux *http.ServeMux) {
	if a.Media == nil {
		return
	}
	s := a.Media
	mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/provider/"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, e := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, session)
		})))
	}
	command := func(w http.ResponseWriter, r *http.Request, out postgres.Result, e error) {
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	}
	image := func(w http.ResponseWriter, r *http.Request, actor int64) {
		data, mime, e := s.Image(r.Context(), actor, r.PathValue("id"))
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	}
	mount("GET", "media/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) { image(w, r, a.Principal) })
	mount("POST", "media", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		r.Body = http.MaxBytesReader(w, r.Body, media.MaxUpload+65536)
		reader, e := r.MultipartReader()
		if e != nil {
			mediaFail(w, r, media.ErrInvalid)
			return
		}
		part, e := reader.NextPart()
		if e != nil || part.FormName() != "file" {
			mediaFail(w, r, media.ErrInvalid)
			return
		}
		raw, e := io.ReadAll(io.LimitReader(part, media.MaxUpload+1))
		if e != nil || len(raw) > media.MaxUpload {
			mediaFail(w, r, media.ErrInvalid)
			return
		}
		if _, e = reader.NextPart(); e != io.EOF {
			mediaFail(w, r, media.ErrInvalid)
			return
		}
		out, e := s.Upload(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), raw)
		command(w, r, out, e)
	})
	mount("GET", "content", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		out, e := s.Feed(r.Context(), a.Principal, "")
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "content", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		var in media.Create
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Create(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	for _, method := range []string{"PATCH", "DELETE"} {
		mount(method, "content/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
			v, ok := Version(w, r)
			if !ok {
				return
			}
			var in media.Edit
			if method == "PATCH" && !Decode(w, r, &in) {
				return
			}
			out, e := s.Edit(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v, in, method == "DELETE")
			command(w, r, out, e)
		})
	}
	mount("POST", "avatar", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			MediaID string `json:"media_id"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Avatar(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), in.MediaID, v)
		command(w, r, out, e)
	})
	mux.HandleFunc("GET /v1/public/media/{id}", func(w http.ResponseWriter, r *http.Request) { image(w, r, 0) })
	mux.HandleFunc("GET /v1/public/content", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Feed(r.Context(), 0, r.URL.Query().Get("id"))
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
}
func mediaFail(w http.ResponseWriter, r *http.Request, e error) {
	status, code, message := 500, "media.unavailable", "ذخیره نشد. وضعیت را بررسی و دوباره تلاش کنید."
	switch {
	case errors.Is(e, media.ErrInvalid):
		status, code, message = 400, e.Error(), "تصویر JPEG یا PNG تا ۵ مگابایت و ۴۰۹۶ پیکسل انتخاب کنید؛ متن حداکثر ۱۰۰۰ نویسه باشد."
	case errors.Is(e, media.ErrMissing):
		status, code, message = 404, e.Error(), "این تصویر یا صفحه در دسترس نیست. ابتدا مشخصات کسب‌وکار را ذخیره کنید."
	case errors.Is(e, media.ErrStale):
		status, code, message = 412, e.Error(), "محتوا تغییر کرده است. صفحه را تازه کنید."
	case errors.Is(e, media.ErrQuota):
		status, code, message = 409, e.Error(), "فضای تصاویر پر شده است؛ محتوای قدیمی را حذف کنید. تصاویر حذف‌شده پس از یک روز پاک می‌شوند."
	case errors.Is(e, postgres.ErrInvalidKey), errors.Is(e, postgres.ErrKeyReused):
		status, code, message = 400, "command.invalid_key", "شناسهٔ درخواست معتبر نیست."
	case errors.Is(e, postgres.ErrInFlight):
		status, code, message = 409, "command.in_flight", "درخواست در حال انجام است. وضعیت را بررسی کنید."
	}
	Fail(w, r, status, code, message)
}
