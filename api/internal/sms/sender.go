package sms

import (
	"context"
	"errors"
	"net/http"
)

var ErrDelivery = errors.New("SMS delivery unavailable")

type Kavenegar struct {
	Key, Template string
	AccountAlias  string
	Client        *http.Client
	Control       *Control
}

func (s Kavenegar) Send(ctx context.Context, phone, code string) error {
	t := Transport{Key: s.Key, HTTP: s.Client, Control: s.Control, Purpose: "otp", AccountAlias: s.AccountAlias}
	d, e := t.Lookup(ctx, phone, code, s.Template)
	if e != nil || d.State != "accepted" && d.State != "delivered" {
		return ErrDelivery
	}
	if s.Control != nil {
		if e = s.Control.Observe(ctx, t.Account(), "otp", d); e != nil {
			return ErrDelivery
		}
	}
	return nil
}

type TestSender struct{}

func (TestSender) Send(context.Context, string, string) error { return nil }
