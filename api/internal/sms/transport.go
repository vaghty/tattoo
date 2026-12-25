package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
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
	Date     int64           `json:"date"`
	ID       int64           `json:"messageid"`
	Local    json.RawMessage `json:"localid"`
	Status   int             `json:"status"`
	Receptor string          `json:"receptor"`
	Cost     *int64          `json:"cost"`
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

// Only the app's supported Iranian mobile contact formats may enter this
// single-recipient transport. In particular a comma cannot turn one intent
// into an accidental multi-recipient submission.
func canonical(s string) string {
	switch {
	case strings.HasPrefix(s, "+98"):
		s = "0" + s[3:]
	case strings.HasPrefix(s, "0098"):
		s = "0" + s[4:]
	case strings.HasPrefix(s, "98"):
		s = "0" + s[2:]
	case len(s) == 10 && strings.HasPrefix(s, "9"):
		s = "0" + s
	}
	if len(s) != 11 || !strings.HasPrefix(s, "09") {
		return ""
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return ""
		}
	}
	return s
}

func validEntry(e vendorEntry) bool {
	return e.ID > 0 && (e.Cost == nil || *e.Cost >= 0)
}

// Local IDs are signed 64-bit decimal database identities. Kavenegar
// documents a Long and exemplifies a quoted decimal in local-ID responses;
// never pass through floating-point JSON or match on result order.
func wireLocal(raw json.RawMessage) (int64, bool) {
	s := string(raw)
	if len(raw) > 0 && raw[0] == '"' {
		if json.Unmarshal(raw, &s) != nil {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n > 0 && strconv.FormatInt(n, 10) == s
}

func optionalLocalMatches(raw json.RawMessage, local int64) bool {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return true
	}
	n, ok := wireLocal(raw)
	return ok && n == local
}

// A definitive envelope rejection must contain no message observations. A
// contradictory success row may mean the request was submitted despite the
// error; the durable caller must retain its original ID and inquire.
func emptyEntries(raw json.RawMessage) bool {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return true
	}
	var entries []json.RawMessage
	return json.Unmarshal(raw, &entries) == nil && len(entries) == 0
}

// encoding/json accepts duplicate keys (including case-insensitive
// aliases) with later values superseding earlier ones. A contradictory vendor
// identity/status is not evidence to finalize or resubmit. Walk the bounded
// response once, rejecting duplicate object keys before typed decoding.
func responseJSONIsUnambiguous(raw []byte) bool {
	if !utf8.Valid(raw) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if !uniqueJSONValue(d, 0) {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}

func uniqueJSONValue(d *json.Decoder, depth int) bool {
	if depth > 64 {
		return false
	}
	t, err := d.Token()
	if err != nil {
		return false
	}
	switch t {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			keyToken, err := d.Token()
			key, ok := keyToken.(string)
			if err != nil || !ok {
				return false
			}
			// Match the JSON decoder's case-folding semantics without
			// quadratic comparisons or altering the decoded values.
			key = strings.Map(func(r rune) rune {
				folded := r
				for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
					if f < folded {
						folded = f
					}
				}
				return folded
			}, key)
			if seen[key] {
				return false
			}
			seen[key] = true
			if !uniqueJSONValue(d, depth+1) {
				return false
			}
		}
		end, err := d.Token()
		return err == nil && end == json.Delim('}')
	case json.Delim('['):
		for d.More() {
			if !uniqueJSONValue(d, depth+1) {
				return false
			}
		}
		end, err := d.Token()
		return err == nil && end == json.Delim(']')
	case json.Delim('}'), json.Delim(']'):
		return false
	default:
		return true
	}
}

func (t Transport) call(ctx context.Context, scope, method string, form url.Values, target any) (int, error) {
	if t.Control != nil {
		submission := scope == "sms" && method == "send" || scope == "verify" && method == "lookup"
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
	// Copy the existing client, rather than mutating it or allowing an injected
	// client to forward a credential-bearing URL/form through a redirect.
	client := http.Client{Timeout: 10 * time.Second}
	if t.HTTP != nil {
		client = *t.HTTP
		if client.Timeout <= 0 || client.Timeout > 10*time.Second {
			client.Timeout = 10 * time.Second
		}
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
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
	const maxResponse = 2 << 20
	body, e := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if e != nil || len(body) > maxResponse || !responseJSONIsUnambiguous(body) || json.Unmarshal(body, &out) != nil {
		return 0, ErrUnavailable
	}
	if out.Return.Status != 200 || res.StatusCode != http.StatusOK {
		if t.Control != nil {
			t.Control.Block(ctx, out.Return.Status)
		}
		// Preserve legacy HTTP 200 + explicit business-error envelope behavior,
		// but do not convert inconsistent transport/envelope codes, malformed
		// responses or a response with message rows into a resend license.
		if out.Return.Status <= 0 || out.Return.Status == http.StatusOK ||
			(res.StatusCode != http.StatusOK && res.StatusCode != out.Return.Status) ||
			!emptyEntries(out.Entries) {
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
	phone = canonical(phone)
	if phone == "" {
		return Delivery{State: "rejected", Code: 411}, nil
	}
	if local <= 0 {
		return Delivery{State: "rejected", Code: 400}, nil
	}
	// Bound work before counting UTF-16 units: malformed or oversized
	// direct input cannot allocate against an unbounded message body.
	if len(text) > 4*1800 || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 1800 {
		return Delivery{State: "rejected", Code: 413}, nil
	}
	if segments := Segments(text); segments == 0 || segments > 30 {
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
	if len(entries) != 1 || !validEntry(entries[0]) ||
		canonical(entries[0].Receptor) != phone || !optionalLocalMatches(entries[0].Local, local) {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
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
func (t Transport) Status(ctx context.Context, local, external int64) (Delivery, error) {
	if local <= 0 || external < 0 {
		return Delivery{}, ErrUnavailable
	}
	method, param, id := "statuslocalmessageid", "localid", local
	if external > 0 {
		method, param, id = "status", "messageid", external
	}
	var entries []vendorEntry
	code, e := t.call(ctx, "sms", method, url.Values{param: {strconv.FormatInt(id, 10)}}, &entries)
	if e != nil || code != 200 || len(entries) != 1 || !validEntry(entries[0]) {
		return Delivery{}, ErrUnavailable
	}
	entry := entries[0]
	if external > 0 {
		if entry.ID != external || !optionalLocalMatches(entry.Local, local) {
			return Delivery{}, ErrUnavailable
		}
	} else if echoed, ok := wireLocal(entry.Local); !ok || echoed != local {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entry), nil
}
func (t Transport) Details(ctx context.Context, external int64) (Delivery, error) {
	if external <= 0 {
		return Delivery{}, ErrUnavailable
	}
	var entries []vendorEntry
	code, e := t.call(ctx, "sms", "select", url.Values{"messageid": {strconv.FormatInt(external, 10)}}, &entries)
	if e != nil || code != 200 || len(entries) != 1 || !validEntry(entries[0]) || entries[0].ID != external {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
}
func (t Transport) lookupOTP(ctx context.Context, phone, code, template, domain string) (Delivery, error) {
	phone = canonical(phone)
	if phone == "" {
		return Delivery{}, ErrUnavailable
	}
	var entries []vendorEntry
	fields := url.Values{"receptor": {phone}, "token": {code}, "template": {template}, "type": {"sms"}}
	if domain != "" {
		fields.Set("token2", domain)
	}
	status, e := t.call(ctx, "verify", "lookup", fields, &entries)
	if e != nil || status != 200 || len(entries) != 1 ||
		!validEntry(entries[0]) || canonical(entries[0].Receptor) != phone {
		return Delivery{}, ErrUnavailable
	}
	return outcome(entries[0]), nil
}
func (t Transport) Balance(ctx context.Context) (int64, error) {
	var entry struct {
		Credit *int64 `json:"remaincredit"`
	}
	code, e := t.call(ctx, "account", "info", nil, &entry)
	if e != nil || code != 200 || entry.Credit == nil {
		return 0, ErrUnavailable
	}
	return *entry.Credit, nil
}

type Inquiry struct{ Local, External int64 }

// StatusMany separates vendor IDs from unresolved local IDs, with independent
// mapping. Missing entries stay unresolved instead of being marked rejected.
func (t Transport) StatusMany(ctx context.Context, items []Inquiry) (map[int64]Delivery, error) {
	if len(items) > 500 {
		return nil, ErrUnavailable
	}
	// Reject ambiguous caller rosters before sending an inquiry.
	locals := map[int64]bool{}
	vendorOwner := map[int64]int64{}
	for _, item := range items {
		if item.Local <= 0 || item.External < 0 || locals[item.Local] ||
			(item.External > 0 && vendorOwner[item.External] != 0) {
			return nil, ErrUnavailable
		}
		locals[item.Local] = true
		if item.External > 0 {
			// A persisted known ID belongs to its original requested
			// local identity even if the vendor omits it from this reply.
			vendorOwner[item.External] = item.Local
		}
	}
	result := map[int64]Delivery{}
	seenLocal, badLocal, badVendor := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
	filtered := func() map[int64]Delivery {
		for local, delivery := range result {
			if badLocal[local] || badVendor[delivery.ID] {
				delete(result, local)
			}
		}
		uniqueVendorIDs(result)
		return result
	}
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
		var entries []vendorEntry
		code, e := t.call(ctx, "sms", method, url.Values{param: {strings.Join(ids, ",")}}, &entries)
		if e != nil || code != 200 || len(entries) > 500 {
			return filtered(), ErrUnavailable
		}
		for _, entry := range entries {
			id := entry.ID
			if !known {
				v, ok := wireLocal(entry.Local)
				if !ok {
					// Even an uncorrelated row can contradict a positive
					// vendor ID elsewhere in this response set.
					if entry.ID > 0 {
						badVendor[entry.ID] = true
					}
					continue
				}
				id = v
			}
			local, ok := mapping[id]
			// A mismatched or unrequested known-vendor row can explicitly
			// name another requested local ID. Quarantine that claimed local
			// too, not just the vendor ID or the first local. Otherwise a
			// later local-ID response could finalize the contradictory claim.
			if known {
				if echoed, valid := wireLocal(entry.Local); valid && locals[echoed] && (!ok || echoed != local) {
					badLocal[echoed] = true
				}
			}
			if !ok {
				// Similarly, the local-ID endpoint must not claim a local
				// whose persisted vendor ID was queried in the known group.
				if !known && locals[id] {
					badLocal[id] = true
				}
				if entry.ID > 0 {
					badVendor[entry.ID] = true
				}
				continue
			}
			if seenLocal[local] {
				badLocal[local] = true
			}
			seenLocal[local] = true
			if !validEntry(entry) || (known && !optionalLocalMatches(entry.Local, local)) {
				badLocal[local] = true
			}
			// Track identities even for a rejected duplicate row, so a
			// second local ID cannot inherit its conflicting vendor ID.
			if entry.ID > 0 {
				if owner, found := vendorOwner[entry.ID]; found && owner != local {
					badVendor[entry.ID] = true
				} else {
					vendorOwner[entry.ID] = local
				}
			}
			if !badLocal[local] {
				result[local] = outcome(entry)
			}
		}
	}
	return filtered(), nil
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
