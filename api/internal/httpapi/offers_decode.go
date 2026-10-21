package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// Ten thousand explicit recipient IDs fit a bounded 512KiB request. Other
// commands retain the application's 64KiB limit and strict JSON decoding.
func decodeOfferRecipients(w http.ResponseWriter, r *http.Request, out any) bool {
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		Fail(w, r, 415, "request.content_type", "اطلاعات را با قالب JSON ارسال کنید.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	e := d.Decode(out)
	if e == nil {
		var trailing any
		if d.Decode(&trailing) != io.EOF {
			e = errors.New("trailing JSON")
		}
	}
	if e == nil {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(e, &tooLarge) {
		Fail(w, r, 413, "request.too_large", "حجم درخواست بیش از حد مجاز است.")
	} else {
		Fail(w, r, 400, "request.invalid", "اطلاعات درخواست معتبر نیست.")
	}
	return false
}
