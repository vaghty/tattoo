package campaign

import (
	"context"
	"net/http"
	"vaghty.com/barbers/internal/sms"
)

type Delivery = sms.Delivery

func Segments(text string) int { return sms.Segments(text) }

type Sender interface {
	Send(context.Context, int64, string, string) (Delivery, error)
	Status(context.Context, int64, int64) (Delivery, error)
}
type Kavenegar struct {
	Key, Line    string
	AccountAlias string
	Client       *http.Client
	Control      *sms.Control
}

func (k Kavenegar) Transport() sms.Transport {
	return sms.Transport{Key: k.Key, Line: k.Line, HTTP: k.Client, Control: k.Control, Purpose: "campaign", AccountAlias: k.AccountAlias}
}
func (k Kavenegar) Send(ctx context.Context, id int64, phone, text string) (Delivery, error) {
	return k.Transport().Send(ctx, id, phone, text)
}
func (k Kavenegar) Status(ctx context.Context, local, external int64) (Delivery, error) {
	return k.Transport().Status(ctx, local, external)
}
func (k Kavenegar) Batch(ctx context.Context, m []sms.Message) (map[int64]Delivery, error) {
	return k.Transport().Batch(ctx, m)
}
