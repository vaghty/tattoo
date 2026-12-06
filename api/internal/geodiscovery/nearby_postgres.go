package geodiscovery

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5"
)

// nearbySearchBox is a conservative spherical envelope within the pilot's
// broad numeric bounds, not a city or Iran boundary. Those bounds ensure no
// poles or dateline splitting. Distance filtering still uses the exact sphere.
func nearbySearchBox(center Point, radius float64, limit int) (south, west, north, east float64, err error) {
	if !center.Valid() || center.Latitude < 23 || center.Latitude > 42 ||
		center.Longitude < 42 || center.Longitude > 65 ||
		math.IsNaN(radius) || radius <= 0 || radius > 50_000 || limit < 1 || limit > 30 {
		err = ErrNearbyBounds
		return
	}
	const deg = 180 / math.Pi
	const outward = 1e-8
	angularRadius := radius / earthRadiusMeters
	latitudeDelta := angularRadius*deg + outward
	longitudeDelta := math.Asin(math.Sin(angularRadius)/math.Cos(center.Latitude/deg))*deg + outward
	return center.Latitude - latitudeDelta, center.Longitude - longitudeDelta,
		center.Latitude + latitudeDelta, center.Longitude + longitudeDelta, nil
}

// NearbyPin is the minimal opted-in discovery projection. Coordinates of an
// owner draft or search centre never leave this store method.
type NearbyPin struct {
	BusinessID     string
	Point          Point
	DistanceMeters float64
}

const nearbyCandidateSQL = `
		SELECT p.business_id,p.latitude,p.longitude,p.revision
		FROM business_location_pins p JOIN businesses b ON b.id=p.business_id
		WHERE b.published AND p.public_at=p.revision AND p.latitude IS NOT NULL
		  AND p.approved_publication_epoch IS NOT NULL
		  AND p.approved_publication_epoch=b.geo_publication_epoch
		  AND p.longitude BETWEEN $1::float8 AND $3::float8
		  AND p.latitude BETWEEN $2::float8 AND $4::float8
		LIMIT $5
	`

// FindNearby is an internal, no-HTTP candidate. If the enclosing box is too
// dense to rank exactly within the candidate budget, fail rather than truncate.
func (s PinStore) FindNearby(ctx context.Context, center Point, radius float64, limit int) ([]NearbyPin, error) {
	south, west, north, east, err := nearbySearchBox(center, radius, limit)
	if err != nil {
		return nil, err
	}
	var candidates []nearbyCandidate
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','geo_directory',true)`); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, nearbyCandidateSQL, west, south, east, north, maxNearbyCandidates+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c nearbyCandidate
		var point Point
		if err := rows.Scan(&c.id, &point.Latitude, &point.Longitude, &c.location.revision); err != nil {
			return nil, err
		}
		c.location.point, c.location.publicAt, c.published = &point, c.location.revision, true
		candidates = append(candidates, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	ranked, err := nearestPublished(center, radius, limit, candidates)
	if err != nil {
		return nil, err
	}
	out := make([]NearbyPin, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, NearbyPin{BusinessID: item.id, Point: item.point, DistanceMeters: item.distanceMeters})
	}
	return out, nil
}
