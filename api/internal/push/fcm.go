// Package push sends generic authenticated inbox hints; private appointment
// content is always fetched through the participant's normal realm session.
package push

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrUnavailable  = errors.New("push.unavailable")
	ErrInvalidToken = errors.New("push.invalid_token")
)

const (
	oauthURL         = "https://oauth2.googleapis.com/token"
	fcmURL           = "https://fcm.googleapis.com/v1/projects/"
	fcmScope         = "https://www.googleapis.com/auth/firebase.messaging"
	fcmDetail        = "type.googleapis.com/google.firebase.fcm.v1.FcmError"
	maxResponseBytes = 65536
	requestTimeout   = 10 * time.Second
	sendBudget       = 15 * time.Second
	maxTTL           = 24 * time.Hour
	transientFloor   = 10 * time.Second
	quotaFloor       = 60 * time.Second
)

var projectID = regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}$`)

// ErrorCode is the version-one bounded transport taxonomy. No upstream
// message/body, registration token, OAuth token or raw URL is retained.
type ErrorCode string

const (
	CodeInvalidRequest   ErrorCode = "invalid_request"
	CodeInvalidPayload   ErrorCode = "invalid_payload"
	CodeInvalidToken     ErrorCode = "invalid_token"
	CodeProjectMismatch  ErrorCode = "project_mismatch"
	CodeConfiguration    ErrorCode = "configuration"
	CodeOAuthUnavailable ErrorCode = "oauth_unavailable"
	CodeRateLimited      ErrorCode = "rate_limited"
	CodeTransient        ErrorCode = "transient"
	CodeAmbiguous        ErrorCode = "ambiguous"
	CodeExpired          ErrorCode = "expired"
)

type DeliveryError struct {
	Code ErrorCode
	// RetryAt is a minimum absolute time, not an instruction to keep retrying.
	// Durable worker policy still applies attempts, relevance, expiry, jitter,
	// distributed cooldown and revalidation.
	RetryAt time.Time
}

func (e *DeliveryError) Error() string { return "push." + string(e.Code) }
func (e *DeliveryError) Unwrap() error {
	if e.Code == CodeInvalidToken {
		return ErrInvalidToken
	}
	return ErrUnavailable
}
func (e *DeliveryError) Retryable() bool {
	switch e.Code {
	case CodeOAuthUnavailable, CodeRateLimited, CodeTransient, CodeAmbiguous:
		return true
	default:
		return false
	}
}
func failure(code ErrorCode, at time.Time) *DeliveryError {
	return &DeliveryError{Code: code, RetryAt: at}
}

type Message struct {
	Token, Realm, NotificationID, Path string
	// ExpiresAt is the event's absolute relevance deadline. A zero value keeps
	// the old 24h transport limit for legacy Store callers; queue integration
	// must pin the original event deadline before enabling delivery.
	ExpiresAt time.Time
}
type Sender interface {
	Send(context.Context, Message) error
}

type accessGrant struct {
	token      string
	generation uint64
}
type refreshFlight struct {
	done  chan struct{}
	grant accessGrant
	err   error
}

type FCM struct {
	project, email, keyID string
	key                   *rsa.PrivateKey
	client                *http.Client
	clock                 func() time.Time

	mu        sync.Mutex
	grant     accessGrant
	refreshAt time.Time
	flight    *refreshFlight
	// Prevent a burst of callers from serially refreshing a broken credential.
	// This process-local defensive cache does not replace durable worker policy.
	refreshFailure error
	failureUntil   time.Time
}

func NewFCM(raw []byte, client *http.Client) (*FCM, error) {
	var c struct {
		Type     string `json:"type"`
		Project  string `json:"project_id"`
		Email    string `json:"client_email"`
		KeyID    string `json:"private_key_id"`
		Key      string `json:"private_key"`
		TokenURI string `json:"token_uri"`
	}
	if len(raw) == 0 || len(raw) > maxResponseBytes || !decodeJSONObject(raw, &c) || c.Type != "service_account" ||
		!projectID.MatchString(c.Project) || len(c.Email) == 0 || len(c.Email) > 320 || !printableASCII(c.Email) ||
		!strings.Contains(c.Email, "@") || len(c.KeyID) > 256 || !printableASCII(c.KeyID) ||
		(c.TokenURI != "" && c.TokenURI != oauthURL) {
		return nil, ErrUnavailable
	}
	block, rest := pem.Decode([]byte(c.Key))
	if block == nil || block.Type != "PRIVATE KEY" || len(block.Headers) != 0 || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, ErrUnavailable
	}
	parsed, e := x509.ParsePKCS8PrivateKey(block.Bytes)
	if e != nil {
		return nil, ErrUnavailable
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok || key.N.BitLen() < 2048 || key.N.BitLen() > 8192 || key.Validate() != nil {
		return nil, ErrUnavailable
	}
	// Copy only the supplied transport and a shorter timeout. Never inherit
	// redirect policy, cookie jar, mutable client pointer or unrestricted URL.
	// A trusted injection point permits a fully fake test RoundTripper.
	var transport http.RoundTripper
	timeout := requestTimeout
	if client != nil {
		transport = client.Transport
		if client.Timeout > 0 && client.Timeout < timeout {
			timeout = client.Timeout
		}
	}
	if transport == nil {
		// Standard TLS verification and bounded keepalive connections. No ambient
		// HTTP proxy: sender egress must be established through the reviewed host.
		transport = &http.Transport{
			MaxIdleConns: 16, MaxIdleConnsPerHost: 8, MaxConnsPerHost: 16,
			IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 5 * time.Second,
			ForceAttemptHTTP2: true,
		}
	}
	safeClient := &http.Client{Transport: transport, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &FCM{project: c.Project, email: c.Email, keyID: c.KeyID, key: key, client: safeClient, clock: time.Now}, nil
}

func encode(v any) string { b, _ := json.Marshal(v); return base64.RawURLEncoding.EncodeToString(b) }

func readJSON(r io.Reader, dest any) bool {
	raw, e := io.ReadAll(io.LimitReader(r, maxResponseBytes+1))
	return e == nil && len(raw) <= maxResponseBytes && decodeJSONObject(raw, dest)
}

// A duplicate/ambiguous field in an otherwise valid JSON object must never
// turn a malformed result into accepted delivery or invalid-token deletion.
// Limit nesting before the ordinary typed decode; Go's case-insensitive
// struct-field matching is why case variants are also treated as duplicates.
func decodeJSONObject(raw []byte, dest any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	first, e := d.Token()
	if e != nil || first != json.Delim('{') {
		return false
	}
	if !uniqueValue(d, first, 0) {
		return false
	}
	_, e = d.Token()
	return e == io.EOF && json.Unmarshal(raw, dest) == nil
}
func uniqueValue(d *json.Decoder, token json.Token, depth int) bool {
	if depth > 16 {
		return false
	}
	switch token {
	case json.Delim('{'):
		keys := map[string]bool{}
		for d.More() {
			raw, e := d.Token()
			if e != nil {
				return false
			}
			key, ok := raw.(string)
			// Provider schema field names are ASCII. Go's JSON struct
			// decoder also accepts Unicode folding variants (e.g. long s),
			// so ASCII-only keys remove non-ASCII aliases before folding.
			if !ok || key == "" || !printableASCII(key) {
				return false
			}
			folded := strings.ToLower(key)
			if keys[folded] {
				return false
			}
			keys[folded] = true
			next, e := d.Token()
			if e != nil || !uniqueValue(d, next, depth+1) {
				return false
			}
		}
		end, e := d.Token()
		return e == nil && end == json.Delim('}')
	case json.Delim('['):
		for d.More() {
			next, e := d.Token()
			if e != nil || !uniqueValue(d, next, depth+1) {
				return false
			}
		}
		end, e := d.Token()
		return e == nil && end == json.Delim(']')
	default:
		return true
	}
}

// Retry-After accepts both delta-seconds and HTTP-date. Ignore malformed
// values, but never shorten a valid large delta (it should expire the work).
func retryAt(h http.Header, now time.Time, floor time.Duration) time.Time {
	at := now.Add(floor)
	for _, raw := range h.Values("Retry-After") {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		var candidate time.Time
		digits := true
		for _, c := range value {
			if c < '0' || c > '9' {
				digits = false
				break
			}
		}
		if digits {
			seconds, e := strconv.ParseUint(value, 10, 64)
			// Year 9999 is safely later than any permitted event TTL.
			maxDelay := uint64(365 * 24 * 60 * 60)
			if e != nil || seconds > maxDelay {
				candidate = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
			} else {
				candidate = now.Add(time.Duration(seconds) * time.Second)
			}
		} else if date, e := http.ParseTime(value); e == nil {
			candidate = date
		}
		if candidate.After(at) {
			at = candidate
		}
	}
	return at
}

func (f *FCM) refresh(ctx context.Context) (string, time.Time, error) {
	if ctx.Err() != nil {
		return "", time.Time{}, failure(CodeOAuthUnavailable, f.clock().Add(transientFloor))
	}
	now := f.clock().UTC()
	header := map[string]string{"alg": "RS256", "typ": "JWT"}
	if f.keyID != "" {
		header["kid"] = f.keyID
	}
	signed := encode(header) + "." + encode(map[string]any{"iss": f.email, "scope": fcmScope, "aud": oauthURL, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()})
	hash := sha256.Sum256([]byte(signed))
	signature, e := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, hash[:])
	if e != nil {
		return "", time.Time{}, failure(CodeConfiguration, time.Time{})
	}
	assertion := signed + "." + base64.RawURLEncoding.EncodeToString(signature)
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, oauthURL, strings.NewReader(form.Encode()))
	if e != nil {
		return "", time.Time{}, failure(CodeConfiguration, time.Time{})
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := f.client.Do(req)
	if e != nil {
		return "", time.Time{}, failure(CodeOAuthUnavailable, f.clock().Add(transientFloor))
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		switch {
		case res.StatusCode == http.StatusTooManyRequests:
			return "", time.Time{}, failure(CodeRateLimited, retryAt(res.Header, f.clock(), quotaFloor))
		case res.StatusCode >= 500 && res.StatusCode <= 599:
			return "", time.Time{}, failure(CodeOAuthUnavailable, retryAt(res.Header, f.clock(), transientFloor))
		default:
			return "", time.Time{}, failure(CodeConfiguration, time.Time{})
		}
	}
	var out struct {
		Token   string `json:"access_token"`
		Expires int64  `json:"expires_in"`
		Type    string `json:"token_type"`
	}
	if !readJSON(res.Body, &out) || out.Token == "" || len(out.Token) > 8192 || !printableASCII(out.Token) || !strings.EqualFold(out.Type, "Bearer") || out.Expires < 60 || out.Expires > 86400 {
		return "", time.Time{}, failure(CodeConfiguration, time.Time{})
	}
	lifetime := time.Duration(out.Expires) * time.Second
	skew := min(time.Minute, lifetime/2)
	return out.Token, now.Add(lifetime - skew), nil
}

func (f *FCM) access(ctx context.Context) (accessGrant, error) {
	if ctx.Err() != nil {
		return accessGrant{}, failure(CodeOAuthUnavailable, f.clock().Add(transientFloor))
	}
	f.mu.Lock()
	now := f.clock()
	if f.grant.token != "" && now.Before(f.refreshAt) {
		grant := f.grant
		f.mu.Unlock()
		return grant, nil
	}
	if f.refreshFailure != nil && now.Before(f.failureUntil) {
		err := f.refreshFailure
		f.mu.Unlock()
		return accessGrant{}, err
	}
	if existing := f.flight; existing != nil {
		f.mu.Unlock()
		select {
		case <-ctx.Done():
			return accessGrant{}, failure(CodeOAuthUnavailable, f.clock().Add(transientFloor))
		case <-existing.done:
			return existing.grant, existing.err
		}
	}
	flight := &refreshFlight{done: make(chan struct{})}
	f.flight = flight
	f.mu.Unlock()

	// Do not hold the token mutex across RSA computation or network I/O.
	// Waiters may cancel independently; they share this one refresh result.
	token, refreshAt, err := f.refresh(ctx)
	f.mu.Lock()
	if err == nil {
		f.grant = accessGrant{token: token, generation: f.grant.generation + 1}
		f.refreshAt = refreshAt
		f.refreshFailure = nil
		f.failureUntil = time.Time{}
		flight.grant = f.grant
	} else if ctx.Err() == nil {
		// A canceled leader must not poison later independent callers.
		f.refreshFailure = err
		f.failureUntil = f.clock().Add(quotaFloor)
		var classified *DeliveryError
		if errors.As(err, &classified) && classified.RetryAt.After(f.failureUntil) {
			f.failureUntil = classified.RetryAt
		}
	}
	flight.err = err
	f.flight = nil
	close(flight.done)
	f.mu.Unlock()
	return flight.grant, flight.err
}

func (f *FCM) invalidate(grant accessGrant, repeated bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.grant.generation == grant.generation {
		f.grant.token = ""
		f.refreshAt = time.Time{}
		if repeated {
			// A second explicit OAuth rejection gets a local fail-closed
			// cooldown. Durable cross-replica project admission remains the
			// worker's responsibility.
			f.refreshFailure = failure(CodeConfiguration, time.Time{})
			f.failureUntil = f.clock().Add(quotaFloor)
		}
	}
}

type providerErrorBody struct {
	Error struct {
		Code    int    `json:"code"`
		Status  string `json:"status"`
		Details []struct {
			Type string `json:"@type"`
			Code string `json:"errorCode"`
		} `json:"details"`
	} `json:"error"`
}

func providerFailure(status int, h http.Header, r io.Reader, now time.Time) (*DeliveryError, bool) {
	var out providerErrorBody
	valid := readJSON(r, &out)
	code := ""
	if valid && out.Error.Code == status {
		for _, detail := range out.Error.Details {
			if detail.Type == fcmDetail {
				if code != "" || detail.Code == "" {
					code = "conflicting_detail"
					break
				}
				code = detail.Code
			}
		}
	}
	switch {
	case status == http.StatusTooManyRequests:
		return failure(CodeRateLimited, retryAt(h, now, quotaFloor)), false
	case status >= 500 && status <= 599:
		return failure(CodeTransient, retryAt(h, now, transientFloor)), false
	case status == http.StatusNotFound && code == "UNREGISTERED" && out.Error.Status == "NOT_FOUND":
		return failure(CodeInvalidToken, time.Time{}), false
	case status == http.StatusForbidden && code == "SENDER_ID_MISMATCH" && out.Error.Status == "PERMISSION_DENIED":
		return failure(CodeProjectMismatch, time.Time{}), false
	case status == http.StatusUnauthorized && valid && out.Error.Code == status && out.Error.Status == "UNAUTHENTICATED" && code == "":
		// An explicit OAuth authentication rejection is a definitive pre-acceptance
		// result; only this case permits one conditional credential refresh.
		// THIRD_PARTY_AUTH_ERROR (APNs/WebPush) is not an expired OAuth credential.
		return failure(CodeConfiguration, time.Time{}), true
	case status == http.StatusBadRequest:
		// INVALID_ARGUMENT can refer to an invalid registration OR the payload.
		// Without unambiguous UNREGISTERED evidence, never delete a registration.
		return failure(CodeInvalidPayload, time.Time{}), false
	default:
		return failure(CodeConfiguration, time.Time{}), false
	}
}

func (f *FCM) ttl(m Message) (time.Duration, bool) {
	if m.ExpiresAt.IsZero() {
		return maxTTL, true
	}
	left := m.ExpiresAt.Sub(f.clock())
	if left <= 0 {
		return 0, false
	}
	return min(left, maxTTL), true
}

func (f *FCM) Send(ctx context.Context, m Message) error {
	path, valid := destination(m.Realm, m.Path)
	if !valid || !validNotificationID(m.NotificationID) || len(m.Token) < 8 || len(m.Token) > 4096 || !printableASCII(m.Token) {
		return failure(CodeInvalidRequest, time.Time{})
	}
	if _, ok := f.ttl(m); !ok {
		return failure(CodeExpired, time.Time{})
	}
	ctx, cancel := context.WithTimeout(ctx, sendBudget)
	defer cancel()
	grant, e := f.access(ctx)
	if e != nil {
		return e
	}
	// Only an explicit pre-acceptance OAuth rejection can cause this one
	// conditional refresh. Never retry quota/5xx/network ambiguity in-line.
	for attempt := 0; attempt < 2; attempt++ {
		err, refresh := f.sendAttempt(ctx, m, path, grant)
		if !refresh {
			return err
		}
		f.invalidate(grant, attempt == 1)
		if attempt == 1 || ctx.Err() != nil {
			return err
		}
		if _, ok := f.ttl(m); !ok {
			return failure(CodeExpired, time.Time{})
		}
		grant, e = f.access(ctx)
		if e != nil {
			return e
		}
	}
	return failure(CodeConfiguration, time.Time{})
}

func (f *FCM) sendAttempt(ctx context.Context, m Message, path string, grant accessGrant) (error, bool) {
	ttl, ok := f.ttl(m)
	if !ok {
		return failure(CodeExpired, time.Time{}), false
	}
	if ctx.Err() != nil {
		return failure(CodeTransient, f.clock().Add(transientFloor)), false
	}
	// Data-only web push: one existing worker owns user-visible generic copy.
	// The stable semantic tag is a display hint, not an exactly-once guarantee.
	raw, _ := json.Marshal(map[string]any{"message": map[string]any{
		"token":   m.Token,
		"data":    map[string]string{"realm": m.Realm, "notification_id": m.NotificationID, "path": path, "tag": "vaghty-" + m.Realm + "-" + m.NotificationID},
		"webpush": map[string]any{"headers": map[string]string{"TTL": strconv.FormatInt(int64(ttl/time.Second), 10), "Urgency": "normal"}},
	}})
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, fcmURL+url.PathEscape(f.project)+"/messages:send", strings.NewReader(string(raw)))
	if e != nil {
		return failure(CodeConfiguration, time.Time{}), false
	}
	req.Header.Set("Authorization", "Bearer "+grant.token)
	req.Header.Set("Content-Type", "application/json")
	res, e := f.client.Do(req)
	if e != nil {
		return failure(CodeAmbiguous, f.clock().Add(transientFloor)), false
	}
	defer res.Body.Close()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		var out struct {
			Name string `json:"name"`
		}
		prefix := "projects/" + f.project + "/messages/"
		if !readJSON(res.Body, &out) || !strings.HasPrefix(out.Name, prefix) {
			return failure(CodeAmbiguous, f.clock().Add(transientFloor)), false
		}
		id := strings.TrimPrefix(out.Name, prefix)
		if id == "" || len(id) > 512 || !printableASCII(id) || strings.ContainsAny(id, "/\\?#") {
			return failure(CodeAmbiguous, f.clock().Add(transientFloor)), false
		}
		// A provider message ID means accepted by FCM, not delivered/read/displayed.
		return nil, false
	}
	err, refresh := providerFailure(res.StatusCode, res.Header, res.Body, f.clock())
	return err, refresh
}
