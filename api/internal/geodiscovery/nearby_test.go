package geodiscovery

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestNearbyOnlyOwnerApprovedPublishedCurrentPins(t *testing.T) {
	center := Point{35.6892, 51.389}
	close := Point{35.693, 51.389}
	far := Point{35.82, 51.389}

	input := []nearbyCandidate{
		{"b", true, LocationDraft{&close, 2, 2}},
		{"a", true, LocationDraft{&close, 9, 9}},
		{"published-nearer-but-unconfirmed", true, LocationDraft{&center, 4, 0}},
		{"moved-and-not-reapproved", true, LocationDraft{&center, 4, 3}},
		{"unpublished", false, LocationDraft{&center, 4, 4}},
		{"out-of-radius", true, LocationDraft{&far, 1, 1}},
		{"no-point", true, LocationDraft{nil, 2, 2}},
	}
	d, err := DistanceMeters(center, close)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := nearestPublished(center, d, 2, input)
	want := []nearbyHit{{"a", close, d}, {"b", close, d}}
	if err != nil || !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v (%v), want %+v", hits, err, want)
	}
	hits, err = nearestPublished(center, d, 1, input)
	if err != nil || len(hits) != 1 || hits[0].id != "a" {
		t.Fatalf("limit or deterministic tie failed: %+v (%v)", hits, err)
	}
	hits, err = nearestPublished(center, d-1, 1, input)
	if err != nil || len(hits) != 0 {
		t.Fatalf("cannot leak out-of-radius markers: %+v (%v)", hits, err)
	}
}

func TestNearbyBoundsAndNoSentinelCoordinate(t *testing.T) {
	origin := Point{}
	point, ok := (LocationDraft{&origin, 4, 4}).approved(true)
	if !ok || point != origin {
		t.Fatal("valid coordinates cannot be used as an absence sentinel")
	}
	for _, spec := range []struct {
		radius float64
		limit  int
		amount int
	}{{math.NaN(), 1, 0}, {0, 1, 0}, {-1, 1, 0}, {50001, 1, 0},
		{100, 0, 0}, {100, 31, 0}, {100, 1, maxNearbyCandidates + 1}} {
		if _, err := nearestPublished(origin, spec.radius, spec.limit, make([]nearbyCandidate, spec.amount)); !errors.Is(err, ErrNearbyBounds) {
			t.Fatalf("accepted invalid bounds %+v (%v)", spec, err)
		}
	}
}
