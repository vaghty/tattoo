package sms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

var ErrUnavailable = errors.New("sms.unavailable")
var ErrNotSubmitted = errors.New("sms.not_submitted")

type Delivery struct {
	SentAt *time.Time
	ID     int64
	State  string
	Status int
	Code   int
	Cost   *int64
}
type Message struct {
	Local       int64
	Phone, Text string
}
type Transport struct {
	Key, Line, Purpose string
	AccountAlias       string
	HTTP               *http.Client
	Control            *Control
}

func Segments(s string) int {
	n := len(utf16.Encode([]rune(s)))
	if n == 0 {
		return 0
	}
	if n <= 70 {
		return 1
	}
	return (n + 66) / 67
}
func (t Transport) Account() string {
	if t.AccountAlias != "" {
		return t.AccountAlias
	}
	return "primary"
}

type vendorEntry struct {
	Date     int64  `json:"date"`
	ID       int64  `json:"messageid"`
	Status   int    `json:"status"`
	Receptor string `json:"receptor"`
	Cost     *int64 `json:"cost"`
}

func outcome(e vendorEntry) Delivery {
	d := Delivery{ID: e.ID, Status: e.Status, Cost: e.Cost, State: "unknown"}
	if e.Date > 0 {
		at := time.Unix(e.Date, 0)
		d.SentAt = &at
	}
	switch e.Status {
	case 1, 2, 4, 5:
		d.State = "accepted"
	case 10:
		d.State = "delivered"
	case 6, 11, 13, 14:
		d.State = "undelivered"
	}
	return d
}
func canonical(s string) string {
	s = strings.TrimPrefix(s, "+")
	s = strings.TrimPrefix(s, "00")
	if strings.HasPrefix(s, "98") {
		s = "0" + s[2:]
	}
	return s
}
func (t Transport) call(ctx context.Context, scope, method string, form url.Values, target any) (int, error) {
	if t.Control != nil {
		submission := scope == "sms" && (method == "send" || method == "sendarray") || scope == "verify" && method == "lookup"
		if e := t.Control.Wait(ctx, t.Purpose, submission); e != nil {
			return 0, ErrNotSubmitted
		}
		release, e := t.Control.Acquire(ctx, t.Purpose)
		if e != nil {
			return 0, ErrNotSubmitted
		}
		defer release()
	}
	httpMethod := "POST"
	if scope == "account" && method == "config" || scope == "verify" && method == "templatelist" {
		httpMethod = "GET"
	}
	req, e := http.NewRequestWithContext(ctx, httpMethod, "https://api.kavenegar.com/v1/"+url.PathEscape(t.Key)+"/"+scope+"/"+method+".json", strings.NewReader(form.Encode()))
	if e != nil {
		return 0, ErrUnavailable
	}
	if httpMethod == "GET" {
		req.URL.RawQuery = form.Encode()
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := t.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := client.Do(req)
	if e != nil {
		return 0, ErrUnavailable
	}
	defer res.Body.Close()
	if t.Control != nil {
		t.Control.HTTPBackoff(ctx, res.StatusCode, res.Header.Get("Retry-After"))
	}
	var out struct {
		Return struct {
			Status int `json:"status"`
		} `json:"return"`
		Entries json.RawMessage `json:"entries"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&out) != nil {
		return 0, ErrUnavailable
	}
	if out.Return.Status != 200 || res.StatusCode != 200 {
		if t.Control != nil {
			t.Control.Block(ctx, out.Return.Status)
		}
		if out.Return.Status == 0 {
			return 0, ErrUnavailable
		}
		return out.Return.Status, nil
	}
	if json.Unmarshal(out.Entries, target) != nil {
		return 0, ErrUnavailable
	}
	return 200, nil
}
func (t Transport) Send(ctx context.Context, local int64, phone, text string) (Delivery, error) {
	if Segments(text) == 0 || len([]rune(text)) > 1800 {
		return Delivery{State: "rejected", Code: 413}, nil
	}
	var entries []vendorEntry
	form := url.Values{"receptor": {phone}, "message": {text}, "localid": {strconv.FormatInt(local, 10)}}
	// Kavenegar selects the account default when sender is omitted. An empty
	// sender parameter is not the documented default-selection mechanism.
	if strings.TrimSpace(t.Line) != "" {
		form.Set("sender", t.Line)
	}
	code, e := t.call(ctx, "sms", "send", form, &entries)
	if errors.Is(e, ErrNotSubmitted) {
		return Delivery{State: "retry", Code: 451}, nil
	}
	if e != nil {
		return Delivery{}, e
	}
	if code != 200 {
		return rejection(code)
	}
	if len(entries) != 1 {
		return Delivery{}, ErrUnavailable
	}
	d := outcome(entries[0])
	if d.ID <= 0 {
		return Delivery{}, ErrUnavailable
	}
	return d, nil
}
func rejection(code int) (Delivery, error) {
	switch code {
	case 400, 404, 405, 406, 411, 412, 413, 414, 417, 419, 420, 422, 424, 426, 427, 431, 432, 607:
		return Delivery{State: "rejected", Code: code}, nil
	case 401, 403, 407, 416, 418, 429, 451, 501:
		return Delivery{State: "retry", Code: code}, nil
	}
	return Delivery{}, ErrUnavailable
}
func (t Transport) Batch(ctx context.Context, messages []Message) (map[int64]Delivery, error) {
	if len(messages) == 0 || len(messages) > 200 {
		return nil, ErrUnavailable
	}
	phones, texts, lines := []string{}, []string{}, []string{}
	ids := []int64{}
	byPhone := map[string]int64{}
	ambiguous := map[string]bool{}
	for _, m := range messages {
		if len([]rune(m.Text)) > 1800 || Segments(m.Text) == 0 {
			return nil, ErrUnavailable
		}
		p := canonical(m.Phone)
		if _, ok := byPhone[p]; ok {
			ambiguous[p] = true
		}
		byPhone[p] = m.Local
		phones = append(phones, m.Phone)
		texts = append(texts, m.Text)
		lines = append(lines, t.Line)
		ids = append(ids, m.Local)
	}
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	method := "sendarray"
	form := url.Values{"receptor": {encode(phones)}, "sender": {encode(lines)}, "message": {encode(texts)}, "localmessageids": {encode(ids)}}
	same := true
	for _, text := range texts {
		if text != texts[0] {
			same = false
			break
		}
	}
	if same {
		method = "send"
		locals := []string{}
		for _, id := range ids {
			locals = append(locals, strconv.FormatInt(id, 10))
		}
		form = url.Values{"receptor": {strings.Join(phones, ",")}, "sender": {t.Line}, "message": {texts[0]}, "localid": {strings.Join(locals, ",")}}
	}
	var entries []vendorEntry
	code, e := t.call(ctx, "sms", method, form, &entries)
	if errors.Is(e, ErrNotSubmitted) {
		out := map[int64]Delivery{}
		for _, m := range messages {
			out[m.Local] = Delivery{State: "retry", Code: 451}
		}
		return out, nil
	}
	if e != nil {
		return nil, e
	}
	out := map[int64]Delivery{}
	if code != 200 {
		d, e := rejection(code)
		if e != nil {
			return nil, e
		}
		for _, m := range messages {
			out[m.Local] = d
		}
		return out, nil
	}
	for _, entry := range entries {
		p := canonical(entry.Receptor)
		id, ok := byPhone[p]
		if !ok || ambiguous[p] || entry.ID <= 0 {
			continue
		}
		if _, exists := out[id]; exists {
			delete(out, id)
			ambiguous[p] = true
			continue
		}
		out[id] = outcome(entry)
	}
	// Missing/reordered/duplicate receptor entries remain unknown and are inquired
	// using the original local ID. Positional response mapping is never assumed.
	uniqueVendorIDs(out)
	return out, nil
}
func (t Transport) Status(ctx context.Context, local, external int64) (Delivery, error) {
	method, param, id := "statuslocalmessageid", "localid", local
	if external > 0 {
		method, param, id = "status", "messageid", external
	}
	var entries []vendorEntry
	code, e := t.call(ctx, "sms", method, url.Values{param: {strconv.FormatInt(id, 10)}}, &entries)
	if e != nil || code != 200 || len(entries) != 1 {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
}
func (t Transport) Details(ctx context.Context, external int64) (Delivery, error) {
	var entries []vendorEntry
	code, e := t.call(ctx, "sms", "select", url.Values{"messageid": {strconv.FormatInt(external, 10)}}, &entries)
	if e != nil || code != 200 || len(entries) != 1 || entries[0].ID != external {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
}
func (t Transport) Lookup(ctx context.Context, phone, code, template string) (Delivery, error) {
	return t.lookupOTP(ctx, phone, code, template, "")
}

func (t Transport) lookupOTP(ctx context.Context, phone, code, template, domain string) (Delivery, error) {
	var entries []vendorEntry
	fields := url.Values{"receptor": {canonical(phone)}, "token": {code}, "template": {template}, "type": {"sms"}}
	if domain != "" {
		fields.Set("token2", domain)
	}
	status, e := t.call(ctx, "verify", "lookup", fields, &entries)
	if e != nil || status != 200 || len(entries) != 1 {
		return Delivery{}, ErrUnavailable
	}
	d := outcome(entries[0])
	if d.ID <= 0 {
		return Delivery{}, ErrUnavailable
	}
	return d, nil
}
func (t Transport) BookingLookup(ctx context.Context, phone, template string, tokens url.Values) (Delivery, error) {
	tokens.Set("receptor", canonical(phone))
	tokens.Set("template", template)
	tokens.Set("type", "sms")
	var entries []vendorEntry
	code, err := t.call(ctx, "verify", "lookup", tokens, &entries)
	if errors.Is(err, ErrNotSubmitted) {
		return Delivery{State: "retry", Code: 451}, nil
	}
	if err != nil {
		return Delivery{}, err
	}
	if code != 200 {
		return rejection(code)
	}
	if len(entries) != 1 || entries[0].ID <= 0 || canonical(entries[0].Receptor) != canonical(phone) {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
}
func (t Transport) Balance(ctx context.Context) (int64, error) {
	var entry struct {
		Credit int64 `json:"remaincredit"`
	}
	code, e := t.call(ctx, "account", "info", nil, &entry)
	if e != nil || code != 200 {
		return 0, ErrUnavailable
	}
	return entry.Credit, nil
}

type Inquiry struct{ Local, External int64 }

// StatusMany separates vendor IDs from unresolved local IDs, with independent
// mapping. Missing entries stay unresolved instead of being marked rejected.
func (t Transport) StatusMany(ctx context.Context, items []Inquiry) (map[int64]Delivery, error) {
	if len(items) > 500 {
		return nil, ErrUnavailable
	}
	result := map[int64]Delivery{}
	for _, known := range []bool{true, false} {
		ids := []string{}
		mapping := map[int64]int64{}
		for _, i := range items {
			if (i.External > 0) != known {
				continue
			}
			id := i.Local
			if known {
				id = i.External
			}
			mapping[id] = i.Local
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		if len(ids) == 0 {
			continue
		}
		method, param := "status", "messageid"
		if !known {
			method, param = "statuslocalmessageid", "localid"
		}
		var entries []struct {
			ID     int64           `json:"messageid"`
			Local  json.RawMessage `json:"localid"`
			Status int             `json:"status"`
		}
		code, e := t.call(ctx, "sms", method, url.Values{param: {strings.Join(ids, ",")}}, &entries)
		if e != nil || code != 200 {
			return result, ErrUnavailable
		}
		for _, entry := range entries {
			id := entry.ID
			if !known {
				raw := strings.Trim(string(entry.Local), "\"")
				v, e := strconv.ParseInt(raw, 10, 64)
				if e != nil {
					continue
				}
				id = v
			}
			local, ok := mapping[id]
			if !ok {
				continue
			}
			result[local] = outcome(vendorEntry{ID: entry.ID, Status: entry.Status})
		}
	}
	uniqueVendorIDs(result)
	return result, nil
}

func uniqueVendorIDs(out map[int64]Delivery) {
	seen := map[int64]int64{}
	bad := map[int64]bool{}
	for local, d := range out {
		if d.ID <= 0 {
			continue
		}
		if previous, ok := seen[d.ID]; ok && previous != local {
			bad[d.ID] = true
		}
		seen[d.ID] = local
	}
	for local, d := range out {
		if bad[d.ID] {
			delete(out, local)
		}
	}
}
