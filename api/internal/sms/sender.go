package sms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrDelivery = errors.New("SMS delivery unavailable")

type Kavenegar struct {
	Key, Template string
	Client        *http.Client
}

func (s Kavenegar) Send(ctx context.Context, phone, code string) error {
	form := url.Values{"receptor": {"0" + strings.TrimPrefix(phone, "+98")}, "token": {code}, "template": {s.Template}, "type": {"sms"}}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.kavenegar.com/v1/"+url.PathEscape(s.Key)+"/verify/lookup.json", strings.NewReader(form.Encode()))
	if err != nil {
		return ErrDelivery
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, err := client.Do(req)
	if err != nil {
		return ErrDelivery
	}
	defer res.Body.Close()
	var body struct {
		Return struct {
			Status int `json:"status"`
		} `json:"return"`
		Entries []struct {
			ID     int64 `json:"messageid"`
			Status int   `json:"status"`
		} `json:"entries"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body) != nil || body.Return.Status != 200 || len(body.Entries) == 0 || body.Entries[0].ID <= 0 {
		return ErrDelivery
	}
	switch body.Entries[0].Status {
	case 1, 2, 4, 5, 10:
		return nil // API acceptance, not proof of handset delivery.
	default:
		return ErrDelivery
	}
}

type TestSender struct{}

func (TestSender) Send(context.Context, string, string) error { return nil }
