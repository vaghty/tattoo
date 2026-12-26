package subscription

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type providerPreviewFixture struct {
	raw []byte
	err error
}

func (p providerPreviewFixture) QueryRow(context.Context, string, ...any) pgx.Row { return p }
func (p providerPreviewFixture) Scan(dest ...any) error {
	if p.err != nil {
		return p.err
	}
	*(dest[0].(*[]byte)) = p.raw
	return nil
}
func TestCommercialProviderPreviewStrictDecoder(t *testing.T) {
	base := `{"state":"quoted","as_of":"2026-12-26T12:00:00Z","offer":{"id":"pro-annual","revision":1,"base_variant":"pro-annual-r1","variant":"pro-annual-r1","epoch":"dynamic-pro-v1","plan":"pro","months":12,"base_rial":"60000000","payable_rial":"60000000","name":"پرو","description":"","recommended":true,"promotion_id":null,"promotion_revision":null,"promotion_kind":null,"promotion_discount_value":null,"promotion_label":null,"promotion_starts_at":null,"promotion_ends_at":null}}`
	read := func(raw string) (CommercialProviderPreview, error) {
		return ReadCommercialProviderPreview(t.Context(), providerPreviewFixture{raw: []byte(raw)}, "fixture-session", strings.Repeat("a", 64), "pro-annual", 10)
	}
	out, e := read(base)
	if e != nil || out.Offer == nil || out.SalesAvailable || out.Offer.PriceRial != 60000000 {
		t.Fatal(out, e)
	}
	validPromo := strings.Replace(base, `"variant":"pro-annual-r1"`, `"variant":"promo-winter-r1"`, 1)
	validPromo = strings.Replace(validPromo, `"payable_rial":"60000000"`, `"payable_rial":"3000000"`, 1)
	validPromo = strings.Replace(validPromo, `"promotion_id":null,"promotion_revision":null,"promotion_kind":null,"promotion_discount_value":null,"promotion_label":null,"promotion_starts_at":null,"promotion_ends_at":null`, `"promotion_id":"winter","promotion_revision":1,"promotion_kind":"fixed_price","promotion_discount_value":"3000000","promotion_label":"جشنواره","promotion_starts_at":"2026-12-26T11:00:00Z","promotion_ends_at":"2026-12-26T13:00:00Z"`, 1)
	out, e = read(validPromo)
	if e != nil || out.Offer == nil || out.Offer.PriceRial != 3000000 || out.Offer.PromotionLabel != "جشنواره" || out.SalesAvailable {
		t.Fatal(out, e)
	}
	for _, x := range []string{"null", "{}", `{"state":"closed","as_of":"2026-12-26T12:00:00Z","offer":{}}`,
		strings.Replace(base, `"state":"quoted"`, `"state":"quoted","state":"quoted"`, 1),
		strings.Replace(base, `"name":"پرو"`, `"name":null`, 1),
		strings.Replace(base, `"epoch":"dynamic-pro-v1"`, `"epoch":"legacy"`, 1),
		strings.Replace(base, `"payable_rial":"60000000"`, `"payable_rial":"03000000"`, 1),
		strings.Replace(base, `"payable_rial":"60000000"`, `"payable_rial":"3000000"`, 1),
		strings.Replace(base, `"variant":"pro-annual-r1"`, `"variant":"pro-annual-r2"`, 1),
		strings.Replace(validPromo, `"promotion_label":"جشنواره"`, `"promotion_label":null`, 1),
		strings.Replace(validPromo, `"promotion_starts_at":"2026-12-26T11:00:00Z"`, `"promotion_starts_at":"2026-12-26T12:30:00Z"`, 1),
		strings.Replace(validPromo, `"promotion_ends_at":"2026-12-26T13:00:00Z"`, `"promotion_ends_at":"2026-12-26T12:00:00Z"`, 1),
		strings.Replace(validPromo, `"payable_rial":"3000000"`, `"payable_rial":"3000010"`, 1),
	} {
		if out, e = read(x); !errors.Is(e, ErrCommercialProviderPreview) || out.Offer != nil {
			t.Fatal("invalid provider projection accepted", x, out, e)
		}
	}
	if out, e = read(`{"state":"closed","as_of":"2026-12-26T12:00:00Z","offer":null}`); e != nil || out.State != "closed" || out.Offer != nil || out.SalesAvailable {
		t.Fatal(out, e)
	}
	if _, e = ReadCommercialProviderPreview(t.Context(), providerPreviewFixture{err: pgx.ErrNoRows}, "fixture-session", strings.Repeat("a", 64), "pro-annual", 10); !errors.Is(e, ErrCommercialProviderPreview) {
		t.Fatal(e)
	}
}
