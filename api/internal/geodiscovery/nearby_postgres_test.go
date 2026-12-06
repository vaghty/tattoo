package geodiscovery

import (
	"context"
	"errors"
	"math"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func TestNearbyClosedGeometryEnvelope(t *testing.T) {
	const rad = math.Pi / 180
	for _, center := range []Point{{23, 42}, {35.72, 51.4}, {42, 65}} {
		for _, radius := range []float64{1, 1000, 50000} {
			s, w, n, e, err := nearbySearchBox(center, radius, 30)
			if err != nil {
				t.Fatal(err)
			}
			lat, lon, d := center.Latitude*rad, center.Longitude*rad, radius/earthRadiusMeters
			for i := range 360 {
				b := float64(i) * rad
				pLat := math.Asin(math.Sin(lat)*math.Cos(d) + math.Cos(lat)*math.Sin(d)*math.Cos(b))
				pLon := lon + math.Atan2(math.Sin(b)*math.Sin(d)*math.Cos(lat), math.Cos(d)-math.Sin(lat)*math.Sin(pLat))
				if pLat/rad < s || pLat/rad > n || pLon/rad < w || pLon/rad > e {
					t.Fatalf("envelope dropped %+v at %d°, radius %g", center, i, radius)
				}
			}
		}
	}
	for _, center := range []Point{{0, 0}, {42.001, 51.4}, {math.NaN(), 56}} {
		if _, _, _, _, err := nearbySearchBox(center, 100, 10); !errors.Is(err, ErrNearbyBounds) {
			t.Fatalf("unsupported center: %v", err)
		}
	}
}

func TestNearbyPostgresOnlyLiveConsent(t *testing.T) {
	s, db, owner, _, biz := pinFixture(t)
	ctx := context.Background()
	center := Point{Latitude: 35.72, Longitude: 51.4}
	publish := func(value bool) {
		t.Helper()
		if _, err := db.Exec(ctx, `UPDATE businesses SET published=$2 WHERE id=$1`, biz, value); err != nil {
			t.Fatal(err)
		}
	}
	mutate := func(change PinChange) {
		t.Helper()
		if _, err := s.Mutate(ctx, owner, biz, identity.NewID("key"), change); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(count int, radius float64) {
		t.Helper()
		got, err := s.FindNearby(ctx, center, radius, 10)
		if err != nil || len(got) != count {
			t.Fatalf("wanted %d pins, got %+v %v", count, got, err)
		}
		if count == 1 && (got[0].BusinessID != biz || got[0].Point != center || got[0].DistanceMeters != 0) {
			t.Fatalf("bad pin %+v", got[0])
		}
	}
	publish(true)
	mutate(PinChange{Action: "save", Point: &center})
	expect(0, 1000)
	status, err := s.Read(ctx, owner, biz)
	if err != nil {
		t.Fatal(err)
	}
	mutate(PinChange{Action: "approve", Expected: status.Revision, ExpectedPublication: status.PublicationEpoch})
	expect(1, 1000)
	approved, err := s.Read(ctx, owner, biz)
	if err != nil || !approved.Approved {
		t.Fatalf("approved: %+v %v", approved, err)
	}
	publish(false)
	expect(0, 1000)
	publish(true)
	expect(0, 1000)
	attempt := PinChange{Action: "approve", Expected: approved.Revision, ExpectedPublication: approved.PublicationEpoch}
	if _, err := s.Mutate(ctx, owner, biz, identity.NewID("key"), attempt); !errors.Is(err, ErrPinConflict) {
		t.Fatalf("accepted old publication epoch: %v", err)
	}
	fresh, err := s.Read(ctx, owner, biz)
	if err != nil || fresh.Approved || fresh.Revision != approved.Revision || fresh.PublicationEpoch <= approved.PublicationEpoch {
		t.Fatalf("republished owner state: %+v %v", fresh, err)
	}
	attempt.ExpectedPublication = fresh.PublicationEpoch
	mutate(attempt)
	expect(1, 1000)
	mutate(PinChange{Action: "revoke", Expected: fresh.Revision + 1})
	expect(0, 1000)
	// This corner is inside the conservative box but outside the circle.
	p := Point{Latitude: center.Latitude + 0.008, Longitude: center.Longitude + 0.010}
	mutate(PinChange{Action: "save", Expected: fresh.Revision + 2, Point: &p})
	mutate(PinChange{Action: "approve", Expected: fresh.Revision + 3, ExpectedPublication: fresh.PublicationEpoch})
	expect(0, 1000)
}

func TestNearbyPostgresFailsOnCandidateOverflow(t *testing.T) {
	s, db, _, _, _ := pinFixture(t)
	ctx := context.Background()
	start := identity.NewID("cluster")
	if _, err := db.Exec(ctx, `
		WITH owners AS (
		 INSERT INTO providers(public_id,phone_key,phone_cipher,name)
		 SELECT $1||n,convert_to($1||n,'UTF8'),convert_to($1||n,'UTF8'),'synthetic'
		 FROM generate_series(1,$2::integer) n RETURNING id,public_id
		), businesses_added AS (
		 INSERT INTO businesses(id,owner_id,document,published)
		 SELECT public_id,id,'{}',true FROM owners RETURNING id,geo_publication_epoch
		)
		INSERT INTO business_location_pins(business_id,revision,latitude,longitude,public_at,approved_publication_epoch)
		SELECT id,1,35.7,51.4,1,geo_publication_epoch FROM businesses_added
	`, start, maxNearbyCandidates+1); err != nil {
		t.Fatal(err)
	}
	if got, err := s.FindNearby(ctx, Point{35.7, 51.4}, 500, 10); !errors.Is(err, ErrNearbyBounds) || got != nil {
		t.Fatalf("overflow returned %d results with error %v", len(got), err)
	}
}
