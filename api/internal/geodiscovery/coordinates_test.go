package geodiscovery

import (
	"errors"
	"math"
	"testing"
)

func TestPointValidation(t *testing.T) {
	for _, p := range []Point{{}, {35.6892, 51.3890}, {90, 180}, {-90, -180}} {
		if !p.Valid() {
			t.Errorf("valid rejected: %+v", p)
		}
	}
	for _, p := range []Point{{90.0001, 0}, {-90.0001, 0}, {0, 180.0001}, {0, -180.0001},
		{math.NaN(), 0}, {0, math.NaN()}, {math.Inf(1), 0}, {0, math.Inf(-1)}} {
		if p.Valid() {
			t.Errorf("invalid accepted: %+v", p)
		}
		if _, err := DistanceMeters(Point{}, p); !errors.Is(err, ErrCoordinates) {
			t.Errorf("invalid distance error: %v", err)
		}
	}
}

func TestDistanceMeters(t *testing.T) {
	for _, tc := range []struct {
		name      string
		a, b      Point
		low, high float64
	}{
		{"same", Point{35.6892, 51.389}, Point{35.6892, 51.389}, 0, 0},
		{"earth-arc-one-degree", Point{0, 0}, Point{0, 1}, 111194, 111196},
		{"nearby", Point{35.6892, 51.3890}, Point{35.6992, 51.3890}, 1111, 1113},
		{"antipodal", Point{0, 0}, Point{0, 180}, 20015113, 20015116},
		{"dateline", Point{0, 179.99}, Point{0, -179.99}, 2223, 2225},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := DistanceMeters(tc.a, tc.b)
			if err != nil || math.IsNaN(d) || d < tc.low || d > tc.high {
				t.Fatalf("got %v m (%v); want [%v, %v]", d, err, tc.low, tc.high)
			}
			reverse, err := DistanceMeters(tc.b, tc.a)
			if err != nil || d != reverse {
				t.Fatalf("asymmetric distance: %v versus %v (%v)", d, reverse, err)
			}
		})
	}
}
