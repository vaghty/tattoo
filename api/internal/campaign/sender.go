package campaign

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"vaghty.com/barbers/internal/money"
)

// Final campaign text always contains Persian business identification and footer,
// so UTF-16 segmentation is deterministic (70 single / 67 concatenated units).
func Segments(text string) int {
	units := len(utf16.Encode([]rune(text)))
	if units == 0 {
		return 0
	}
	if units <= 70 {
		return 1
	}
	return (units + 66) / 67
}

type Delivery struct {
	ID    int64
	State string
}
type Sender interface {
	Send(context.Context, int64, string, string) (Delivery, error)
	Status(context.Context, int64, int64) (Delivery, error)
}
type Kavenegar struct {
	Key, Line string
	Client    *http.Client
}

func (k Kavenegar) request(ctx context.Context, method string, form url.Values) (Delivery, error) {
	req, e := http.NewRequestWithContext(ctx, "POST", "https://api.kavenegar.com/v1/"+url.PathEscape(k.Key)+"/sms/"+method+".json", strings.NewReader(form.Encode()))
	if e != nil {
		return Delivery{}, money.ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := k.Client
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := client.Do(req)
	if e != nil {
		return Delivery{}, money.ErrUnavailable
	}
	defer res.Body.Close()
	var out struct {
		Return struct {
			Status int `json:"status"`
		} `json:"return"`
		Entries []struct {
			ID     int64 `json:"messageid"`
			Status int   `json:"status"`
		} `json:"entries"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out) != nil {
		return Delivery{}, money.ErrUnavailable
	}
	// Explicit validation/recipient rejection guarantees no acceptance. Credit or
	// provider outages are retriable/uncertain, not recipient rejection.
	if out.Return.Status == 411 || out.Return.Status == 413 || out.Return.Status == 412 {
		return Delivery{State: "rejected"}, nil
	}
	if res.StatusCode != 200 || out.Return.Status != 200 || len(out.Entries) != 1 {
		return Delivery{}, money.ErrUnavailable
	}
	entry := out.Entries[0]
	state := "accepted"
	switch entry.Status {
	case 10:
		state = "delivered"
	case 6, 11, 13, 14:
		state = "undelivered"
	case 100:
		state = "unknown"
		if method == "send" {
			state = "rejected"
		}
	case 1, 2, 4, 5:
		state = "accepted"
	default:
		return Delivery{}, money.ErrUnavailable
	}
	if entry.ID <= 0 && state != "unknown" && state != "rejected" {
		return Delivery{}, money.ErrUnavailable
	}
	return Delivery{ID: entry.ID, State: state}, nil
}
func (k Kavenegar) Send(ctx context.Context, id int64, phone, text string) (Delivery, error) {
	return k.request(ctx, "send", url.Values{"receptor": {phone}, "message": {text}, "sender": {k.Line}, "localid": {strconv.FormatInt(id, 10)}})
}
func (k Kavenegar) Status(ctx context.Context, local, external int64) (Delivery, error) {
	if external > 0 {
		return k.request(ctx, "status", url.Values{"messageid": {strconv.FormatInt(external, 10)}})
	}
	return k.request(ctx, "statuslocalmessageid", url.Values{"localid": {strconv.FormatInt(local, 10)}})
}
