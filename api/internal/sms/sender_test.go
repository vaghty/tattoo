package sms

import (
	"context"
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
	}{{200, `{"return":{"status":200},"entries":[{"messageid":123,"status":5}]}`, false, true}, {200, `{"return":{"status":424}}`, false, false}, {503, `{}`, false, false}, {200, `not json`, false, false}, {200, `{"return":{"status":200},"entries":[]}`, false, false}, {200, `{"return":{"status":200},"entries":[{"messageid":123,"status":13}]}`, false, false}, {200, `{"return":{"status":200},"entries":[{"messageid":123,"status":6}]}`, false, false}, {0, "", true, false}} {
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
