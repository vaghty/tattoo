package geodiscovery

import (
	"errors"
	"math"
	"sort"
)

const maxNearbyCandidates = 1000

var ErrNearbyBounds = errors.New("invalid or unbounded nearby search")

// LocationDraft is not a public DTO. Callers must store confirmation only
// after an authorized and explicit owner decision for the current revision.
type LocationDraft struct {
	point              *Point
	revision, publicAt uint64
}

func (d LocationDraft) approved(wasPublished bool) (Point, bool) {
	if !wasPublished || d.revision == 0 || d.revision != d.publicAt || d.point == nil || !d.point.Valid() {
		return Point{}, false
	}
	return *d.point, true
}

type nearbyCandidate struct {
	id        string
	published bool
	location  LocationDraft
}

type nearbyHit struct {
	id             string
	point          Point
	distanceMeters float64
}

// nearestPublished is an in-memory reference for tests and a bounded fallback,
// not a full directory scan. The database phase must independently filter
// published/approved candidates with an index and defense-in-depth limits.
func nearestPublished(center Point, radiusMeters float64, limit int, candidates []nearbyCandidate) ([]nearbyHit, error) {
	if !center.Valid() || math.IsNaN(radiusMeters) || radiusMeters <= 0 ||
		radiusMeters > 50_000 || limit < 1 || limit > 30 || len(candidates) > maxNearbyCandidates {
		return nil, ErrNearbyBounds
	}
	hits := make([]nearbyHit, 0, len(candidates))
	for _, candidate := range candidates {
		point, ok := candidate.location.approved(candidate.published)
		if !ok || candidate.id == "" {
			continue
		}
		d, err := DistanceMeters(center, point)
		if err != nil {
			return nil, err
		}
		if d <= radiusMeters {
			hits = append(hits, nearbyHit{candidate.id, point, d})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].distanceMeters == hits[j].distanceMeters {
			return hits[i].id < hits[j].id
		}
		return hits[i].distanceMeters < hits[j].distanceMeters
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}
