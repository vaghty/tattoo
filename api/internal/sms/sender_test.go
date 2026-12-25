package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestKavenegarAcceptanceAndFailures(t *testing.T) {
	for _, tc := range []struct {
		status  int
		body    string
		network bool
		ok      bool
	}{{200, `{"return":{"status":200},"entries":[{"messageid":123,"status":5,"receptor":"09123456789"}]}`, false, true}, {200, `{"return":{"status":424}}`, false, false}, {503, `{}`, false, false}, {200, `not json`, false, false}, {200, `{"return":{"status":200},"entries":[]}`, false, false}, {200, `{"return":{"status":200},"entries":[{"messageid":123,"status":13}]}`, false, false}, {200, `{"return":{"status":200},"entries":[{"messageid":123,"status":6}]}`, false, false}, {0, "", true, false}} {
		s := Kavenegar{Key: "test-private-key", Template: "vaghtyotp", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.Host != "api.kavenegar.com" || !strings.HasSuffix(r.URL.Path, "/verify/lookup.json") {
				t.Fatal("vendor contract")
			}
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.PostForm.Get("receptor") != "09123456789" || r.PostForm.Get("token") != "123456" || r.PostForm.Get("template") != "vaghtyotp" {
				t.Fatal("invalid form")
			}
			if tc.network {
				return nil, errors.New("private transport detail")
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
		})}}
		err := s.Send(context.Background(), "+989123456789", "123456")
		if (err == nil) != tc.ok {
			t.Fatal(err)
		}
		if err != nil && err != ErrDelivery {
			t.Fatal("unredacted error")
		}
	}
}

func TestDomainBoundLookup(t *testing.T) {
	for _, tc := range []struct {
		name, origin, option, domain string
	}{
		{"apex", "https://vaghty.com", "bound", "vaghty.com"},
		{"tenant", "https://barber-shop.vaghty.com", "bound", "barber-shop.vaghty.com"},
		{"blank configuration", "https://vaghty.com", "", ""},
		{"plain HTTP", "http://vaghty.com", "bound", ""},
		{"local", "https://localhost", "bound", ""},
		{"loopback address", "https://127.0.0.1", "bound", ""},
		{"explicit port", "https://vaghty.com:8443", "bound", ""},
		{"malformed segment", "https://bad_label.vaghty.com", "bound", ""},
		{"100 character host", "https://" + strings.Repeat("a", 61) + "." + strings.Repeat("b", 34) + ".com", "bound", strings.Repeat("a", 61) + "." + strings.Repeat("b", 34) + ".com"},
		{"host too long", "https://" + strings.Repeat("a", 61) + "." + strings.Repeat("b", 35) + ".com", "bound", ""},
		{"credentials", "https://user@vaghty.com", "bound", ""},
		{"URL rather than origin", "https://vaghty.com/path", "bound", ""},
		{"query delimiter", "https://vaghty.com?", "bound", ""},
		{"fragment delimiter", "https://vaghty.com#", "bound", ""},
		{"trailing dot", "https://vaghty.com.", "bound", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			sender := Kavenegar{Key: "test-key", Template: "old", DomainTemplate: tc.option, Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if err := r.ParseForm(); err != nil {
					t.Fatal(err)
				}
				template := "old"
				if tc.domain != "" {
					template = tc.option
				}
				if r.PostForm.Get("template") != template || r.PostForm.Get("token2") != tc.domain || r.PostForm.Has("token2") != (tc.domain != "") || r.PostForm.Get("token") != "012345" {
					t.Fatal("lookup did not preserve the expected template, domain and six-digit code")
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"return":{"status":200},"entries":[{"messageid":123,"status":5,"receptor":"09123456789"}]}`)), Header: make(http.Header)}, nil
			})}}
			if err := sender.SendForOrigin(context.Background(), "+989123456789", "012345", tc.origin); err != nil || calls != 1 {
				t.Fatalf("expected exactly one accepted lookup: %v, calls=%d", err, calls)
			}
		})
	}
}

func TestDomainBoundLookupNeverFallsBackAfterError(t *testing.T) {
	for _, status := range []int{0, http.StatusOK} {
		calls := 0
		sender := Kavenegar{Key: "test-key", Template: "old", DomainTemplate: "bound", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if status == 0 {
				return nil, errors.New("simulated uncertain send")
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"return":{"status":424}}`)), Header: make(http.Header)}, nil
		})}}
		if err := sender.SendForOrigin(context.Background(), "+989123456789", "012345", "https://vaghty.com"); !errors.Is(err, ErrDelivery) || calls != 1 {
			t.Fatalf("expected one attempt and sanitized error, got %v and %d attempts", err, calls)
		}
	}
}

func TestValidateDomainTemplate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		valid bool
	}{
		{"", true}, {"vaghty-otp-domain", true}, {"legacy", false}, {"LEGACY", false},
		{"wrong_name", false}, {" contains-space", false}, {"نام", false}, {strings.Repeat("a", 101), false},
	} {
		if got := ValidateDomainTemplate("legacy", tc.name) == nil; got != tc.valid {
			t.Errorf("valid for %q: %t, want %t", tc.name, got, tc.valid)
		}
	}
}

func TestApprovedDomainOTPTemplateRequiresExactFinalLine(t *testing.T) {
	for _, tc := range []struct {
		name, approval, sms string
		valid               bool
	}{
		{"approved LF", "Approved", "کد: %token\n\n@%token2 #%token", true},
		{"approved CRLF", "Approved", "کد ورود\r\n@%token2 #%token", true},
		{"approval pending", "PendingReview", "کد ورود\n@%token2 #%token", false},
		{"no footer metadata", "Approved", "", false},
		{"static or wrong token", "Approved", "کد ورود\n@vaghty.com #%token2", false},
		{"text after footer", "Approved", "کد ورود\n@%token2 #%token\nوقتی", false},
		{"leading whitespace", "Approved", "کد ورود\n @%token2 #%token", false},
		{"trailing whitespace", "Approved", "کد ورود\n@%token2 #%token ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vendor := Transport{Key: "test-key", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || !strings.HasSuffix(r.URL.Path, "/verify/templatelist.json") {
					t.Fatal("template preflight must not submit or mutate SMS")
				}
				raw, err := json.Marshal(map[string]any{"return": map[string]int{"status": 200}, "entries": []Template{{Name: "approved-name", Approval: tc.approval, SMSMessage: tc.sms}}})
				if err != nil {
					t.Fatal(err)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(raw)), Header: make(http.Header)}, nil
			})}}
			if got := vendor.ApprovedDomainOTPTemplate(context.Background(), "approved-name") == nil; got != tc.valid {
				t.Fatalf("preflight valid = %t, want %t", got, tc.valid)
			}
		})
	}
}
