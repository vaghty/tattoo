package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/postgres"
)

func (a Auth) RegisterMedia(mux routeRegistrar) {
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
	serve := func(w http.ResponseWriter, r *http.Request, actor int64) {
		file, err := s.File(r.Context(), actor, r.PathValue("id"))
		if err != nil {
			mediaFail(w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if file.Key == "" {
			w.Header().Set("Content-Type", file.MIME)
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(file.Data))
			return
		}
		serveObject(w, r, s.Objects, file)
	}
	mount("GET", "media/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) { serve(w, r, a.Principal) })
	mount("POST", "media", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		release, ok := media.AdmitUpload()
		if !ok {
			mediaFail(w, r, postgres.ErrInFlight)
			return
		}
		defer release()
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
	mount("GET", "service-portfolios/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		out, e := s.ServicePortfolio(r.Context(), a.Principal, r.PathValue("id"))
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("PATCH", "service-portfolios/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in media.ServicePortfolioEdit
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.SetServicePortfolio(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v, in)
		command(w, r, out, e)
	})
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
	mux.HandleFunc("GET /v1/public/media/{id}", func(w http.ResponseWriter, r *http.Request) { serve(w, r, 0) })
	mux.HandleFunc("GET /v1/public/content", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Feed(r.Context(), 0, r.URL.Query().Get("id"))
		if e != nil {
			mediaFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
}
func serveObject(w http.ResponseWriter, r *http.Request, objects *media.Objects, file media.File) {
	if objects == nil {
		mediaFail(w, r, media.ErrStorage)
		return
	}
	// Authorization precedes conditional requests, including HEAD and Range.
	w.Header().Set("Accept-Ranges", "bytes")
	rangeHeader := r.Header.Get("Range")
	if r.Header.Get("If-Range") != "" {
		// Private responses do not issue validators.
		rangeHeader = ""
	}
	start, end, partial, err := mediaRange(rangeHeader, file.Size)
	if err != nil {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", file.Size))
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	if r.Method != http.MethodHead {
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		var body io.ReadCloser
		body, err = objects.Open(ctx, file.Key, start, end)
		if err != nil {
			mediaFail(w, r, fmt.Errorf("%w: %v", media.ErrStorage, err))
			return
		}
		defer body.Close()
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(25 * time.Second))
		writeMediaHeaders(w, file, start, end, partial)
		if _, err = io.CopyN(w, body, mediaLength(file.Size, start, end, partial)); err != nil && r.Context().Err() == nil {
			// Transport errors can include the private object key or URL.
			slog.WarnContext(r.Context(), "media stream interrupted", "request_id", RequestID(r.Context()), "error_code", "media.stream_interrupted")
		}
		return
	}
	writeMediaHeaders(w, file, start, end, partial)
}

func mediaLength(size, start, end int64, partial bool) int64 {
	if partial {
		return end - start + 1
	}
	return size
}

func writeMediaHeaders(w http.ResponseWriter, file media.File, start, end int64, partial bool) {
	w.Header().Set("Content-Type", file.MIME)
	w.Header().Set("Content-Length", strconv.FormatInt(mediaLength(file.Size, start, end, partial), 10))
	if partial {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, file.Size))
		w.WriteHeader(http.StatusPartialContent)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func mediaRange(header string, size int64) (int64, int64, bool, error) {
	if header == "" || strings.Contains(header, ",") {
		// Multi-range requests can receive the complete representation.
		return -1, -1, false, nil
	}
	value, bytes := strings.CutPrefix(header, "bytes=")
	first, last, set := strings.Cut(value, "-")
	invalid := errors.New("invalid media byte range")
	if !bytes || !set || size <= 0 {
		return 0, 0, false, invalid
	}
	if first == "" {
		suffix, err := strconv.ParseUint(last, 10, 63)
		if err != nil || suffix == 0 {
			return 0, 0, false, invalid
		}
		return max(0, size-int64(suffix)), size - 1, true, nil
	}
	start, err := strconv.ParseUint(first, 10, 63)
	if err != nil || start >= uint64(size) {
		return 0, 0, false, invalid
	}
	end := uint64(size - 1)
	if last != "" {
		end, err = strconv.ParseUint(last, 10, 63)
		if err != nil || end < start {
			return 0, 0, false, invalid
		}
		end = min(end, uint64(size-1))
	}
	return int64(start), int64(end), true, nil
}

func mediaFail(w http.ResponseWriter, r *http.Request, e error) {
	status, code, message := 500, "media.unavailable", "ذخیره نشد. وضعیت را بررسی و دوباره تلاش کنید."
	switch {
	case errors.Is(e, media.ErrStorage):
		// Upstream errors can include signed URLs, private object keys or
		// sensitive vendor response content. Keep bounded correlation only.
		slog.WarnContext(r.Context(), "media storage unavailable", "request_id", RequestID(r.Context()), "error_code", media.ErrStorage.Error())
		status, code = http.StatusServiceUnavailable, media.ErrStorage.Error()
	case errors.Is(e, media.ErrAvatarType):
		status, code, message = 400, e.Error(), "برای عکس پروفایل یک تصویر JPEG یا PNG انتخاب کنید."
	case errors.Is(e, media.ErrInvalid):
		status, code, message = 400, e.Error(), "تصویر JPEG یا PNG یا ویدیوی MP4 با حجم حداکثر ۵ مگابایت انتخاب کنید. ویدیو باید حداکثر ۶۰ ثانیه و با کدک H.264 باشد."
	case errors.Is(e, media.ErrMissing):
		status, code, message = 404, e.Error(), "این فایل یا صفحه در دسترس نیست. ابتدا مشخصات کسب‌وکار را ذخیره کنید."
	case errors.Is(e, media.ErrStale):
		status, code, message = 412, e.Error(), "محتوا تغییر کرده است. صفحه را تازه کنید."
	case errors.Is(e, media.ErrPortfolioSelection):
		status, code, message = 400, e.Error(), "فقط نمونه‌کارهای یکتا و خدمات فعال همین کسب‌وکار را انتخاب کن. کاور باید عکس باشد."
	case errors.Is(e, media.ErrPortfolioLimit):
		status, code, message = 409, e.Error(), "برای هر خدمت حداکثر ۱۲ نمونه‌کار می‌توانی انتخاب کنی."
	case errors.Is(e, media.ErrQuota):
		status, code, message = 409, e.Error(), "فضای رسانه پر شده است. می‌توانید محتوای قدیمی را حذف کنید."
	case errors.Is(e, postgres.ErrInvalidKey), errors.Is(e, postgres.ErrKeyReused):
		status, code, message = 400, "command.invalid_key", "شناسهٔ درخواست معتبر نیست."
	case errors.Is(e, postgres.ErrInFlight):
		status, code, message = 409, "command.in_flight", "درخواست در حال انجام است. وضعیت را بررسی کنید."
	}
	Fail(w, r, status, code, message)
}
