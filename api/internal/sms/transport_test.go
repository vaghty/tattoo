package sms

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSendRequiresCorrelatedRecipientAndPreservesCost(t *testing.T) {
	for _, phone := range []string{"09123456001", "09123456002"} {
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			_ = r.ParseForm()
			if r.URL.Host != "api.kavenegar.com" || !strings.HasSuffix(r.URL.Path, "/sms/send.json") || r.Form.Get("localid") != "17" || r.Form.Get("receptor") != "09123456001" {
				t.Fatal("incorrect send")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"return":{"status":200},"entries":[{"messageid":22,"receptor":"` + phone + `","status":14,"cost":450}]}`))}, nil
		})}
		d, err := (Transport{Key: "fixture", Line: "1000", HTTP: client}).Send(context.Background(), 17, "+989123456001", "سلام")
		if phone == "09123456002" {
			if err == nil {
				t.Fatal("mismatched receptor accepted")
			}
		} else if err != nil || d.ID != 22 || d.Status != 14 || d.Cost == nil || *d.Cost != 450 {
			t.Fatal(d, err)
		}
	}
}
func TestExplicitRejectionAndUncertainFailureAreDistinct(t *testing.T) {
	for _, code := range []int{411, 418, 409, 451} {
		t.Run(string(rune(code)), func(t *testing.T) {
			b, _ := json.Marshal(map[string]any{"return": map[string]any{"status": code}})
			c := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
			})}
			d, e := (Transport{HTTP: c, Key: "fixture"}).Send(context.Background(), 1, "09123456001", "سلام")
			switch code {
			case 411:
				if e != nil || d.State != "rejected" {
					t.Fatal(d, e)
				}
			case 418, 451:
				if e != nil || d.State != "retry" {
					t.Fatal(d, e)
				}
			case 409:
				if e == nil {
					t.Fatal("uncertainty became failure")
				}
			}
		})
	}
}

func TestConflictingVendorIdentityCannotFinalizeTwoRecipients(t *testing.T) {
	out := map[int64]Delivery{1: {ID: 99, State: "accepted"}, 2: {ID: 99, State: "accepted"}, 3: {ID: 100, State: "delivered"}}
	uniqueVendorIDs(out)
	if len(out) != 1 || out[3].ID != 100 {
		t.Fatal("conflicting external identity was accepted")
	}
}

func TestAPIKeyRotationPreservesVendorAccountingIdentity(t *testing.T) {
	before := Transport{Key: "first-private-key", AccountAlias: "platform"}
	after := Transport{Key: "rotated-private-key", AccountAlias: "platform"}
	if before.Account() != after.Account() {
		t.Fatal("key rotation split the cost ledger")
	}
	if (Transport{Key: "one"}).Account() != (Transport{Key: "two"}).Account() {
		t.Fatal("default account changed with credentials")
	}
}

func TestSendOmitsUnsetSenderAndPreservesLocalIdentity(t *testing.T) {
	for _, line := range []string{"", "1000"} {
		t.Run("sender="+line, func(t *testing.T) {
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if !strings.HasSuffix(r.URL.Path, "/sms/send.json") {
					t.Fatal("unexpected endpoint")
				}
				if e := r.ParseForm(); e != nil {
					t.Fatal(e)
				}
				if r.Form.Has("sender") != (line != "") || r.Form.Get("sender") != line {
					t.Fatal("optional sender must be omitted", r.Form.Get("sender"))
				}
				if r.Form.Get("localid") != "17" || r.Form.Get("receptor") != "09123456001" || r.Form.Get("message") != "نوبت شما ثبت شد" {
					t.Fatal("message identity lost")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"return":{"status":200},"entries":[{"messageid":123,"status":1,"cost":300,"receptor":"09123456001"}]}`))}, nil
			})}
			got, e := (Transport{Key: "synthetic", Line: line, HTTP: client}).Send(context.Background(), 17, "09123456001", "نوبت شما ثبت شد")
			if e != nil || got.ID != 123 || got.State != "accepted" {
				t.Fatal(got, e)
			}
		})
	}
}
