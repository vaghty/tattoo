package subscription

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestRialWireFormatIsExactDecimalString(t *testing.T) {
	for _, want := range []Rial{0, 3300000, 9007199254740993, math.MaxInt64} {
		b, err := json.Marshal(want)
		if err != nil || string(b) != `"`+want.String()+`"` {
			t.Fatalf("marshal %s: %s, %v", want, b, err)
		}
		var got Rial
		if err := json.Unmarshal(b, &got); err != nil || got != want {
			t.Fatalf("round trip %s: %s, %v", want, got, err)
		}
	}
	for _, raw := range []string{`0`, `3300000`, `null`, `true`, `""`, `"01"`, `"-1"`, `"+1"`, `"1.0"`, `"1e3"`, `" 1"`, `"۱"`, `"9223372036854775808"`} {
		t.Run(raw, func(t *testing.T) {
			got := Rial(99)
			if err := json.Unmarshal([]byte(raw), &got); !errors.Is(err, ErrAmount) || got != 99 {
				t.Fatalf("accepted invalid amount %s: %s, %v", raw, got, err)
			}
		})
	}
	if _, err := json.Marshal(Rial(-1)); !errors.Is(err, ErrAmount) {
		t.Fatalf("negative Rial serialized: %v", err)
	}
}

func TestTomanConversionRejectsOverflowAndRounding(t *testing.T) {
	for _, toman := range []int64{0, 330000, 990000, 1980000, 3960000, math.MaxInt64 / 10} {
		r, err := FromToman(toman)
		if err != nil {
			t.Fatal(err)
		}
		back, err := r.Toman()
		if err != nil || back != toman {
			t.Fatalf("Toman round trip %d: %d, %v", toman, back, err)
		}
	}
	for _, toman := range []int64{-1, math.MaxInt64/10 + 1, math.MaxInt64} {
		if _, err := FromToman(toman); !errors.Is(err, ErrAmount) {
			t.Fatalf("accepted overflow/negative %d: %v", toman, err)
		}
	}
	for _, r := range []Rial{-10, 1, 19} {
		if _, err := r.Toman(); !errors.Is(err, ErrAmount) {
			t.Fatalf("rounded Rial %s: %v", r, err)
		}
	}
}
