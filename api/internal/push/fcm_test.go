package push

import (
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
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
func fakeResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}
}

var keyOnce sync.Once
var fixtureKey []byte
var fixtureKeyErr error

func fixtureCredential(t *testing.T) []byte {
	t.Helper()
	keyOnce.Do(func() {
		key, e := rsa.GenerateKey(rand.Reader, 2048)
		if e != nil {
			fixtureKeyErr = e
			return
		}
		der, e := x509.MarshalPKCS8PrivateKey(key)
		if e != nil {
			fixtureKeyErr = e
			return
		}
		fixtureKey, fixtureKeyErr = json.Marshal(map[string]string{"type": "service_account", "project_id": "synthetic-vaghty", "client_email": "synthetic@synthetic-vaghty.iam.gserviceaccount.com", "private_key_id": "synthetic-key", "private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), "token_uri": "https://oauth2.googleapis.com/token"})
	})
	if fixtureKeyErr != nil {
		t.Fatal("synthetic credential setup failed")
	}
	return fixtureKey
}

const fakeFCMName = "projects/synthetic-vaghty/messages/synthetic-accepted"
const fakeAccept = `{"name":"` + fakeFCMName + `"}`
const fakeAccess = `{"access_token":"synthetic-oauth-token","expires_in":3600,"token_type":"Bearer"}`

func fixtureFCM(t *testing.T, tr roundTripFunc) *FCM {
	t.Helper()
	f, e := NewFCM(fixtureCredential(t), &http.Client{Transport: tr})
	if e != nil {
		t.Fatal("synthetic adapter construction failed")
	}
	return f
}
func fixtureMessage() Message {
	return Message{Token: "synthetic-fcm-registration-token", Realm: "provider", NotificationID: "42", Path: "/booking/?realm=provider&id=apt_test"}
}

func TestAdapterExistingReviewDestination(t *testing.T) {
	var count atomic.Int32
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		count.Add(1)
		if req.URL.Host == "oauth2.googleapis.com" {
			return fakeResponse(req, 200, fakeAccess), nil
		}
		if req.URL.Host == "fcm.googleapis.com" {
			return fakeResponse(req, 200, fakeAccept), nil
		}
		return nil, errors.New("unexpected fake destination")
	})
	m := fixtureMessage()
	m.Path = "/provider/profile/?review=cmt_test"
	if e := f.Send(context.Background(), m); e != nil || count.Load() != 2 {
		t.Fatalf("expected accepted review hint and 2 fake requests; count=%d, error=%v", count.Load(), e)
	}
}
func TestAdapterRejectUnknownQueryBeforeOAuth(t *testing.T) {
	var count atomic.Int32
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		count.Add(1)
		if req.URL.Host == "oauth2.googleapis.com" {
			return fakeResponse(req, 200, fakeAccess), nil
		}
		return fakeResponse(req, 200, fakeAccept), nil
	})
	m := fixtureMessage()
	m.Path += "&redirect=https://wrong.invalid/"
	if e := f.Send(context.Background(), m); e == nil || count.Load() != 0 {
		t.Fatalf("unsafe path accepted or contacted fake host: count=%d", count.Load())
	}
}
func TestAdapterRejectWrongProjectAndTrailingSuccess(t *testing.T) {
	for _, body := range []string{`{"name":"projects/wrong-project/messages/123"}`, fakeAccept + " extra"} {
		f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == "oauth2.googleapis.com" {
				return fakeResponse(req, 200, fakeAccess), nil
			}
			return fakeResponse(req, 200, body), nil
		})
		if e := f.Send(context.Background(), fixtureMessage()); e == nil {
			t.Fatal("invalid provider acceptance classified successful")
		}
	}
}
func TestAdapterInjectedHTTPClientCannotRedirectAssertion(t *testing.T) {
	var requests atomic.Int32
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		if req.URL.Host == "oauth2.googleapis.com" {
			resp := fakeResponse(req, 307, "")
			resp.Header.Set("Location", "https://wrong.invalid/secret")
			return resp, nil
		}
		return fakeResponse(req, 200, fakeAccess), nil
	})
	if e := f.Send(context.Background(), fixtureMessage()); e == nil || requests.Load() != 1 {
		t.Fatalf("redirect followed, requests=%d", requests.Load())
	}
}
func TestAdapterAuthRefreshOnce(t *testing.T) {
	var auth, sends atomic.Int32
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "oauth2.googleapis.com" {
			n := auth.Add(1)
			return fakeResponse(req, 200, fmt.Sprintf(`{"access_token":"synthetic-%d","expires_in":3600,"token_type":"Bearer"}`, n)), nil
		}
		if sends.Add(1) == 1 {
			return fakeResponse(req, 401, `{"error":{"code":401,"status":"UNAUTHENTICATED"}}`), nil
		}
		if req.Header.Get("Authorization") != "Bearer synthetic-2" {
			return nil, errors.New("incorrect refreshed auth")
		}
		return fakeResponse(req, 200, fakeAccept), nil
	})
	if e := f.Send(context.Background(), fixtureMessage()); e != nil || auth.Load() != 2 || sends.Load() != 2 {
		t.Fatalf("conditional auth refresh failed: auth=%d send=%d error=%v", auth.Load(), sends.Load(), e)
	}
}
func TestAdapterInvalidTokenRequiresTrustedTypeAndStatus(t *testing.T) {
	for _, response := range []struct {
		status int
		body   string
	}{
		{500, `{"error":{"details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`},
		{404, `{"error":{"details":[{"@type":"anything-else","errorCode":"UNREGISTERED"}]}}`},
	} {
		f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == "oauth2.googleapis.com" {
				return fakeResponse(req, 200, fakeAccess), nil
			}
			return fakeResponse(req, response.status, response.body), nil
		})
		if e := f.Send(context.Background(), fixtureMessage()); errors.Is(e, ErrInvalidToken) {
			t.Fatal("untrusted detail can invalidate registration")
		}
	}
}

func wantFailure(t *testing.T, err error, code ErrorCode, retry bool, after time.Time) {
	t.Helper()
	var got *DeliveryError
	if !errors.As(err, &got) || got.Code != code || got.Retryable() != retry || !got.RetryAt.Equal(after) {
		t.Fatalf("expected class=%s retryable=%t retryAt=%v; actual=%v", code, retry, after, err)
	}
	if code == CodeInvalidToken {
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatal("invalid-token sentinel lost")
		}
	} else if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrInvalidToken) {
		t.Fatal("incorrect legacy sentinel")
	}
}

func TestAdapterWireContract(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	var adapter *FCM
	oauth, sends := 0, 0
	adapter = fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		raw, e := io.ReadAll(req.Body)
		if e != nil {
			t.Fatal("fake request unreadable")
		}
		if req.Method != "POST" || req.URL.Scheme != "https" || req.URL.RawQuery != "" || req.Header.Get("Cookie") != "" {
			t.Fatal("unexpected method, scheme, query or cookie")
		}
		switch req.URL.String() {
		case oauthURL:
			oauth++
			if req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || req.Header.Get("Authorization") != "" {
				t.Fatal("incorrect OAuth request header")
			}
			fields, e := url.ParseQuery(string(raw))
			if e != nil || len(fields) != 2 || fields.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
				t.Fatal("incorrect JWT form")
			}
			parts := strings.Split(fields.Get("assertion"), ".")
			if len(parts) != 3 {
				t.Fatal("invalid JWT shape")
			}
			header, err1 := base64.RawURLEncoding.DecodeString(parts[0])
			claims, err2 := base64.RawURLEncoding.DecodeString(parts[1])
			signature, err3 := base64.RawURLEncoding.DecodeString(parts[2])
			var h map[string]string
			var c map[string]any
			if err1 != nil || err2 != nil || err3 != nil || json.Unmarshal(header, &h) != nil || json.Unmarshal(claims, &c) != nil {
				t.Fatal("invalid JWT encoding")
			}
			if len(h) != 3 || h["alg"] != "RS256" || h["typ"] != "JWT" || h["kid"] != "synthetic-key" {
				t.Fatal("incorrect JWT header")
			}
			if len(c) != 5 || c["iss"] != adapter.email || c["scope"] != fcmScope || c["aud"] != oauthURL || c["iat"] != float64(now.Unix()) || c["exp"] != float64(now.Add(time.Hour).Unix()) {
				t.Fatal("incorrect JWT scope/audience/lifetime")
			}
			digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
			if rsa.VerifyPKCS1v15(&adapter.key.PublicKey, crypto.SHA256, digest[:], signature) != nil {
				t.Fatal("JWT signature verification failed")
			}
			return fakeResponse(req, 200, fakeAccess), nil
		case fcmURL + "synthetic-vaghty/messages:send":
			sends++
			if req.Header.Get("Content-Type") != "application/json" || req.Header.Get("Authorization") != "Bearer synthetic-oauth-token" {
				t.Fatal("wrong FCM request header")
			}
			var body map[string]map[string]any
			if json.Unmarshal(raw, &body) != nil || len(body) != 1 || len(body["message"]) != 3 {
				t.Fatal("FCM message must have three allowed fields")
			}
			m := body["message"]
			d, _ := m["data"].(map[string]any)
			w, _ := m["webpush"].(map[string]any)
			heads, _ := w["headers"].(map[string]any)
			if m["token"] != "synthetic-fcm-registration-token" || len(d) != 4 || d["realm"] != "customer" || d["notification_id"] != "42" || d["path"] != "/account/" || d["tag"] != "vaghty-customer-42" || len(w) != 1 || len(heads) != 2 || heads["TTL"] != "90" || heads["Urgency"] != "normal" {
				t.Fatal("incorrect data-only privacy envelope/TTL")
			}
			if strings.Contains(string(raw), "private_vendor_association") {
				t.Fatal("source business name sent externally")
			}
			return fakeResponse(req, 200, fakeAccept), nil
		default:
			t.Fatal("unexpected vendor URL in fake transport")
		}
		return nil, errors.New("fake transport failure")
	})
	adapter.clock = func() time.Time { return now }
	m := fixtureMessage()
	m.Realm = "customer"
	m.Path = "/business/@private_vendor_association?review=cmt_example"
	m.ExpiresAt = now.Add(90 * time.Second)
	if e := adapter.Send(context.Background(), m); e != nil {
		t.Fatal(e)
	}
	if e := adapter.Send(context.Background(), m); e != nil {
		t.Fatal(e)
	}
	if oauth != 1 || sends != 2 {
		t.Fatalf("OAuth cache reuse failed: oauth=%d FCM=%d", oauth, sends)
	}
}

func TestAdapterProviderErrorTaxonomy(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name             string
		status           int
		body, retryAfter string
		code             ErrorCode
		delay            time.Duration
		retry            bool
	}{
		{"unregistered", 404, `{"error":{"code":404,"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`, "", CodeInvalidToken, 0, false},
		{"unregistered-duplicate", 404, `{"error":{"code":404,"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"INVALID_ARGUMENT","errorCode":"UNREGISTERED"}]}}`, "", CodeConfiguration, 0, false},
		{"unregistered-unicode-fold", 404, `{"error":{"code":404,"status":"PERMISSION_DENIED","ſtatus":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`, "", CodeConfiguration, 0, false},
		{"unregistered-conflicting", 404, `{"error":{"code":404,"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"},{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"INVALID_ARGUMENT"}]}}`, "", CodeConfiguration, 0, false},
		{"wrongtype", 404, `{"error":{"code":404,"status":"NOT_FOUND","details":[{"@type":"other","errorCode":"UNREGISTERED"}]}}`, "", CodeConfiguration, 0, false},
		{"badrequest", 400, `{"error":{"code":400,"status":"INVALID_ARGUMENT","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"INVALID_ARGUMENT"}]}}`, "", CodeInvalidPayload, 0, false},
		{"sender-mismatch", 403, `{"error":{"code":403,"status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"SENDER_ID_MISMATCH"}]}}`, "", CodeProjectMismatch, 0, false},
		{"permission", 403, `{"error":{"code":403,"status":"PERMISSION_DENIED"}}`, "", CodeConfiguration, 0, false},
		{"thirdparty-auth", 401, `{"error":{"code":401,"status":"UNAUTHENTICATED","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"THIRD_PARTY_AUTH_ERROR"}]}}`, "", CodeConfiguration, 0, false},
		{"malformed-auth", 401, `not-json`, "", CodeConfiguration, 0, false},
		{"quota", 429, `{}`, "", CodeRateLimited, 60 * time.Second, true},
		{"quota-short", 429, `{}`, "3", CodeRateLimited, 60 * time.Second, true},
		{"quota-long", 429, `{}`, "120", CodeRateLimited, 120 * time.Second, true},
		{"quota-date", 429, `{}`, now.Add(180 * time.Second).Format(http.TimeFormat), CodeRateLimited, 180 * time.Second, true},
		{"server", 500, `{}`, "", CodeTransient, 10 * time.Second, true},
		{"server-date", 503, `{}`, now.Add(90 * time.Second).Format(http.TimeFormat), CodeTransient, 90 * time.Second, true},
		{"server-invalid", 503, `{}`, "-100", CodeTransient, 10 * time.Second, true},
		{"provider-redirect", 307, `{}`, "", CodeConfiguration, 0, false},
		{"wrong-project", 200, `{"name":"projects/other-project/messages/123"}`, "", CodeAmbiguous, 10 * time.Second, true},
		{"oversize", 200, strings.Repeat("x", maxResponseBytes+1), "", CodeAmbiguous, 10 * time.Second, true},
		{"duplicate-key-success", 200, `{"name":"bad","Name":"projects/synthetic-vaghty/messages/123"}`, "", CodeAmbiguous, 10 * time.Second, true},
		{"no-id-success", 204, `{}`, "", CodeAmbiguous, 10 * time.Second, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			auth, sends := 0, 0
			f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
				if req.URL.Host == "oauth2.googleapis.com" {
					auth++
					return fakeResponse(req, 200, fakeAccess), nil
				}
				if req.URL.Host != "fcm.googleapis.com" {
					t.Fatal("redirect escaped fake FCM host")
				}
				sends++
				r := fakeResponse(req, c.status, c.body)
				if c.retryAfter != "" {
					r.Header.Set("Retry-After", c.retryAfter)
				}
				if c.status == 307 {
					r.Header.Set("Location", "https://wrong.invalid/secret")
				}
				return r, nil
			})
			f.clock = func() time.Time { return now }
			expected := time.Time{}
			if c.delay > 0 {
				expected = now.Add(c.delay)
			}
			wantFailure(t, f.Send(context.Background(), fixtureMessage()), c.code, c.retry, expected)
			if auth != 1 || sends != 1 {
				t.Fatalf("unexpected in-adapter retry: auth=%d send=%d", auth, sends)
			}
		})
	}
	h := make(http.Header)
	h.Add("Retry-After", "184467440737095516160000")
	if !retryAt(h, now, transientFloor).After(now.Add(365 * 24 * time.Hour)) {
		t.Fatal("overflow retry-after shortened")
	}
	h = make(http.Header)
	h.Add("Retry-After", "20")
	h.Add("Retry-After", "120")
	if !retryAt(h, now, transientFloor).Equal(now.Add(120 * time.Second)) {
		t.Fatal("larger duplicate Retry-After ignored")
	}
}
func TestAdapterNetworkAmbiguityAndExpiry(t *testing.T) {
	now := time.Now().UTC()
	var auth, sends int
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "oauth2.googleapis.com" {
			auth++
			return fakeResponse(req, 200, fakeAccess), nil
		}
		sends++
		return nil, errors.New("private upstream error sentinel")
	})
	f.clock = func() time.Time { return now }
	m := fixtureMessage()
	m.ExpiresAt = now
	wantFailure(t, f.Send(context.Background(), m), CodeExpired, false, time.Time{})
	if auth+sends != 0 {
		t.Fatal("expired intent reached network")
	}
	m.ExpiresAt = now.Add(5 * time.Minute)
	e := f.Send(context.Background(), m)
	wantFailure(t, e, CodeAmbiguous, true, now.Add(transientFloor))
	if e.Error() != "push.ambiguous" || auth != 1 || sends != 1 {
		t.Fatal("raw upstream disclosure or immediate resend")
	}
	// Expiry while OAuth is outstanding prevents the FCM request.
	f = fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "oauth2.googleapis.com" {
			t.Fatal("expired post-OAuth work reached FCM")
		}
		now = now.Add(10 * time.Minute)
		return fakeResponse(req, 200, fakeAccess), nil
	})
	f.clock = func() time.Time { return now }
	wantFailure(t, f.Send(context.Background(), m), CodeExpired, false, time.Time{})
}
func TestAdapterPersistentOAuthDenialCooldown(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	var auth, sends int
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "oauth2.googleapis.com" {
			auth++
			return fakeResponse(req, 200, fakeAccess), nil
		}
		sends++
		return fakeResponse(req, 401, `{"error":{"code":401,"status":"UNAUTHENTICATED"}}`), nil
	})
	f.clock = func() time.Time { return now }
	wantFailure(t, f.Send(context.Background(), fixtureMessage()), CodeConfiguration, false, time.Time{})
	wantFailure(t, f.Send(context.Background(), fixtureMessage()), CodeConfiguration, false, time.Time{})
	if auth != 2 || sends != 2 {
		t.Fatalf("persistent 401 causes additional auth/send: %d %d", auth, sends)
	}
}
func TestAdapterOAuthFailureNoSend(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name             string
		status           int
		body, retryAfter string
		code             ErrorCode
		delay            time.Duration
		retry            bool
	}{
		{"quota", 429, "{}", "180", CodeRateLimited, 180 * time.Second, true},
		{"unavailable", 503, "{}", "120", CodeOAuthUnavailable, 120 * time.Second, true},
		{"rejected", 400, "{}", "", CodeConfiguration, 0, false},
		{"wrong-type", 200, `{"access_token":"synthetic-token","expires_in":3600,"token_type":"Basic"}`, "", CodeConfiguration, 0, false},
		{"duplicate-token", 200, `{"access_token":"synthetic-one","access_token":"synthetic-two","expires_in":3600,"token_type":"Bearer"}`, "", CodeConfiguration, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			auth := 0
			f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "oauth2.googleapis.com" {
					t.Fatal("invalid credential reached FCM")
				}
				auth++
				r := fakeResponse(req, c.status, c.body)
				r.Header.Set("Retry-After", c.retryAfter)
				return r, nil
			})
			f.clock = func() time.Time { return now }
			exp := time.Time{}
			if c.delay > 0 {
				exp = now.Add(c.delay)
			}
			wantFailure(t, f.Send(context.Background(), fixtureMessage()), c.code, c.retry, exp)
			wantFailure(t, f.Send(context.Background(), fixtureMessage()), c.code, c.retry, exp)
			if auth != 1 {
				t.Fatal("negative refresh cache absent")
			}
		})
	}
}
func TestAdapterSingleFlightAndCancelableWaiter(t *testing.T) {
	var auth atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "oauth2.googleapis.com" {
			return nil, errors.New("only auth expected")
		}
		if auth.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-release:
			return fakeResponse(req, 200, fakeAccess), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	const count = 32
	result := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := f.access(ctx); result <- e }()
	}
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("OAuth fake did not start")
	}
	waiting, stop := context.WithCancel(ctx)
	stop()
	if _, e := f.access(waiting); e == nil {
		t.Fatal("canceled waiter succeeded")
	}
	// A waiter entering during active refresh must be able to cancel without
	// canceling the legitimate leader or creating a second network request.
	waiting, stop = context.WithTimeout(ctx, 20*time.Millisecond)
	waiterDone := make(chan error, 1)
	go func() { _, e := f.access(waiting); waiterDone <- e }()
	select {
	case e := <-waiterDone:
		if e == nil {
			t.Error("blocked waiter ignored context")
		}
	case <-time.After(time.Second):
		t.Error("waiter did not cancel independently")
	}
	stop()
	close(release)
	wg.Wait()
	for i := 0; i < count; i++ {
		if e := <-result; e != nil {
			t.Fatal("valid waiter failed", e)
		}
	}
	if auth.Load() != 1 {
		t.Fatalf("OAuth cache/flight got %d refreshes", auth.Load())
	}
}
func TestAdapterStaleGrantCannotInvalidateNewGrantWithSameToken(t *testing.T) {
	var auth int
	f := fixtureFCM(t, func(req *http.Request) (*http.Response, error) {
		auth++
		return fakeResponse(req, 200, fakeAccess), nil
	})
	old, e := f.access(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	f.invalidate(old, false)
	fresh, e := f.access(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if old.token != fresh.token || old.generation == fresh.generation {
		t.Fatal("refresh generation fixture invalid")
	}
	f.invalidate(old, true)
	still, e := f.access(context.Background())
	if e != nil || still != fresh || auth != 2 {
		t.Fatal("stale 401 disrupted newly refreshed token")
	}
}
func TestAdapterInputValidationAndSecretParser(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Message)
	}{
		{"realm", func(m *Message) { m.Realm = "admin" }},
		{"id-zero", func(m *Message) { m.NotificationID = "0" }},
		{"id-leading-zero", func(m *Message) { m.NotificationID = "01" }},
		{"id-overflow", func(m *Message) { m.NotificationID = "9223372036854775808" }},
		{"token-short", func(m *Message) { m.Token = "short" }},
		{"token-space", func(m *Message) { m.Token = "synthetic-fcm bad" }},
		{"token-control", func(m *Message) { m.Token = "synthetic-fcm\n" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := fixtureFCM(t, func(*http.Request) (*http.Response, error) {
				t.Fatal("invalid input reached transport")
				return nil, errors.New("unexpected")
			})
			m := fixtureMessage()
			c.change(&m)
			wantFailure(t, f.Send(context.Background(), m), CodeInvalidRequest, false, time.Time{})
		})
	}
	for _, c := range []struct{ key, val string }{
		{"token_uri", "https://wrong.invalid/token"}, {"type", "other"}, {"project_id", "../../wrong"}, {"client_email", "bad\n"},
	} {
		var raw map[string]string
		_ = json.Unmarshal(fixtureCredential(t), &raw)
		raw[c.key] = c.val
		b, _ := json.Marshal(raw)
		if _, e := NewFCM(b, &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("constructor requested transport")
			return nil, nil
		})}); !errors.Is(e, ErrUnavailable) {
			t.Fatal("unsafe credential accepted")
		}
	}
}
