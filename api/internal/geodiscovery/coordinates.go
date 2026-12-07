// Package geodiscovery provides the location-validation and geometric reference
// operations shared by a future map picker and nearby directory. It does not
// persist positions, grant permission to publish them, or calculate travel time.
package geodiscovery

import (
	"errors"
	"math"
)

const earthRadiusMeters = 6371008.8

var ErrCoordinates = errors.New("invalid WGS84 coordinates")

// Point uses named fields to avoid accidentally exchanging longitude and
// latitude. GeoJSON serialization belongs in the transport adapter.
type Point struct {
	Latitude  float64
	Longitude float64
}

func (p Point) Valid() bool {
	// Range comparisons also reject nonfinite values, including NaN.
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180
}

// DistanceMeters returns great-circle distance on a mean-radius sphere,
// suitable for checking orders of magnitude and geometric UI, not driving
// routes or an exact WGS84 ellipsoidal database reference.
func DistanceMeters(a, b Point) (float64, error) {
	if !a.Valid() || !b.Valid() {
		return 0, ErrCoordinates
	}
	const radians = math.Pi / 180
	dLat := (b.Latitude - a.Latitude) * radians
	dLon := math.Remainder(b.Longitude-a.Longitude, 360) * radians
	h := math.Pow(math.Sin(dLat/2), 2) +
		math.Cos(a.Latitude*radians)*math.Cos(b.Latitude*radians)*math.Pow(math.Sin(dLon/2), 2)
	// Floating-point arithmetic can place an antipodal result just outside
	// the valid domain even though both coordinate pairs are valid.
	h = math.Min(1, math.Max(0, h))
	return 2 * earthRadiusMeters * math.Atan2(math.Sqrt(h), math.Sqrt(1-h)), nil
}
