package subscription

import (
	"context"
	"github.com/jackc/pgx/v5"
	"strings"
	"testing"
)

type publicClockFixture struct {
	visible bool
	raw     string
}

func (f publicClockFixture) QueryRow(context.Context, string, ...any) pgx.Row { return f }
func (f publicClockFixture) Scan(dest ...any) error {
	*(dest[0].(*bool)) = f.visible
	*(dest[1].(*[]byte)) = []byte(f.raw)
	return nil
}
func TestCommercialPublicProjectionClockEnvelope(t *testing.T) {
	base := `{"as_of":"2026-12-26T12:00:00Z","next_known_change_at":"2026-12-26T13:00:00Z","rows":[{"id":"basic-free","revision":1,"variant":"basic-free-r1","plan":"basic","months":0,"base_rial":"0","payable_rial":"0","name":"پایه","description":"","recommended":false,"promotion_label":"","promotion_ends_at":null},{"id":"pro-monthly","revision":1,"variant":"promo-fixture-r1","plan":"pro","months":1,"base_rial":"9900000","payable_rial":"7000000","name":"پرو","description":"","recommended":false,"promotion_label":"تخفیف","promotion_ends_at":"2026-12-26T13:00:00Z"}]}`
	read := func(visible bool, s string) (bool, CommercialPublicCatalogue, error) {
		return ReadCommercialPublicProjection(t.Context(), publicClockFixture{visible, s}, 10)
	}
	v, out, e := read(true, base)
	if e != nil || !v || out.AsOf == nil || out.NextKnownChangeAt == nil || !out.NextKnownChangeAt.Equal(*out.Terms[1].PromotionEndsAt) {
		t.Fatal(v, out, e)
	}
	for _, x := range []struct{ name, raw string }{
		{"past boundary", strings.Replace(base, `"next_known_change_at":"2026-12-26T13:00:00Z"`, `"next_known_change_at":"2026-12-26T11:00:00Z"`, 1)},
		{"equal boundary", strings.Replace(base, `"next_known_change_at":"2026-12-26T13:00:00Z"`, `"next_known_change_at":"2026-12-26T12:00:00Z"`, 1)},
		{"later than promo", strings.Replace(base, `"next_known_change_at":"2026-12-26T13:00:00Z"`, `"next_known_change_at":"2026-12-26T14:00:00Z"`, 1)},
		{"missing boundary", strings.Replace(base, `"next_known_change_at":"2026-12-26T13:00:00Z",`, "", 1)},
		{"null boundary with promo", strings.Replace(base, `"next_known_change_at":"2026-12-26T13:00:00Z"`, `"next_known_change_at":null`, 1)},
		{"expired promo", strings.Replace(base, `"promotion_ends_at":"2026-12-26T13:00:00Z"`, `"promotion_ends_at":"2026-12-26T11:00:00Z"`, 1)},
		{"duplicate envelope", strings.Replace(base, `"rows":[`, `"as_of":"2026-12-26T12:00:00Z","rows":[`, 1)},
		{"duplicate row", strings.Replace(base, `"id":"pro-monthly"`, `"id":"pro-monthly","id":"pro-monthly"`, 1)},
		{"null asof", strings.Replace(base, `"as_of":"2026-12-26T12:00:00Z"`, `"as_of":null`, 1)},
	} {
		t.Run(x.name, func(t *testing.T) {
			if v, _, e := read(true, x.raw); e == nil || v {
				t.Fatal("bad envelope accepted")
			}
		})
	}
	disabled := `{"as_of":"2026-12-26T12:00:00Z","next_known_change_at":null,"rows":[]}`
	if v, out, e := read(false, disabled); e != nil || v || out.AsOf != nil || out.NextKnownChangeAt != nil {
		t.Fatal("disabled", v, out, e)
	}
	if _, _, e := read(false, strings.Replace(disabled, `"next_known_change_at":null`, `"next_known_change_at":"2026-12-26T13:00:00Z"`, 1)); e == nil {
		t.Fatal("disabled future leakage")
	}
	if _, _, e := read(false, base); e == nil {
		t.Fatal("disabled terms leakage")
	}
}
