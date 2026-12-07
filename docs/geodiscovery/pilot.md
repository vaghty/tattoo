# Geo Discovery: Tehran pilot and nationwide data plan

Source for this preparation is exact dev b7e59107. This branch does not
expose or collect real user positions. Existing business publication,
public profiles, tenant boundaries, address text and non-map search remain
unchanged. Web/PWA is the first consumer; the native Android application
has separate build, app-link and on-device gates.

## Stack and permissions

Use the current Go API and PostgreSQL. Local package inventory contains no
PostGIS extension and production availability was not checked. Standalone
Go reference math is now verified using synthetic points, not used as
authorization, routing ETA, or a spatial DB query. Pilot the indexed
spatial option on an isolated database: PostGIS geography, spheroidal distance in
meters and stable ID as tie-breaker. Use a separate spheroidal reference
and tolerance; the Go spherical approximation is not exact parity.
Treat (0,0) as a valid coordinate, not as missing state; pin publication
and territorial suitability are separate decisions. Approve extension
packaging, restored backup checks and measured representative EXPLAIN
before any production migration. Keep text discovery readable without a
map, a region catalogue or device location.

Only an owner's explicit publication action can expose their storefront
point. Separate an authenticated draft pin from an approved public
location. No automatic import/precise geocode of existing addresses;
home-based owners can decline exact point, keep area-only display, and
revoke confirmed location. Geolocation is optional and user-initiated,
never continuous. Existing permissions policy cannot be relaxed silently.
Use manual search centre first; one-shot customer position only with
permission and never in URL, browser disk, shared cache, analytics or
request logs. Do not send customer coordinates to a third-party tile or
search service. Tile coordinates reveal the approximate viewport too;
only first-party tiles may follow a precise device-centred map. Radius, viewport, request count and result size bounded.
Return only published, opted-in business locations, not provider/session
coordinates or a private company's address.

Only after first-party hosting or a separately accepted tile provider
and CSP worker strategy pass, lazy-switch list/map using MapLibre.
Keep Persian RTL, safe area, scroll and keyboard list fallback. Capped
viewport requests and clustered pins; labels first at low zoom, shape
when verified, no map engine on cold list pages. Distances are straight
line, not ETA. Synced map/list selection and empty/denied/offline states
must preserve normal booking navigation.

## Geography and validation

- Ministry/statistics division IDs for provinces/cities and municipal
  region/neighborhood IDs are different levels. The
  [National Cartographic Center](https://ncc.gov.ir/uploads/1/2025/Jul/07/%D9%86%D8%B4%D8%B1%DB%8C%D9%87%20%D8%B4%D9%85%D8%A7%D8%B1%D9%87%20122.pdf#page=25)
  publication names 31 provinces. That is not neighborhood polygon
  coverage or a reusable shape license.
- Current official municipal Tehran neighborhood boundary version, rights
  and denominator could not be verified. Third-party shape counts conflict;
  do not label them official or complete. Independent versioned reference
  and reuse terms are a release gate. In other cities, keep boundaries
  marked verified / available partial / label-only / unknown per evidence.
- [Geofabrik Iran](https://download.geofabrik.de/asia/iran.html) offers repeatable
  OSM extracts. Keep source/version/hash and [ODbL attribution/terms](https://www.openstreetmap.org/copyright)
  next to mapped data. Do not bulk download community tiles or depend on
  them for production/offline operation. [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
  makes that service separate from the open data.
- Display points only as label marks. Never derive an official neighborhood
  polygon or definite pin membership from a label or centroid. Keep raw
  source names, stable IDs, aliases, parentage, geometry, effective date,
  exact license provenance and quarantine status. Publish counts of valid
  polygons, label-only, unmatched and quarantined per city; when no
  reference denominator exists, coverage is unknown.

## Acceptance and rollout

1. Reproduce distance ordering and loaded files before database and UI work.
   Isolated core accepted: finite WGS84 bounds, same-point, ordinary radius,
   dateline and antipode; two top-level Go race tests and five subtests,
   Go vet at geodiscovery. No map data, permission or runtime behavior tested.
2. Run offline catalogue structural/manifest gate on source with verified
   rights; independent polygon topology and known-point checks remain
   separate. Compare known streets and province hierarchy; no false
   assignment on intersecting labels, borders or invalid shape.
3. Isolated DB: opt-in + publication together, owner mutations consent and
   no-store, revoke visibility, verify duplicate coordinates/ties,
   edge-of-radius equality, precise distances against reference fixtures,
   stable pagination, query plan, high-volume and stale response controls.
4. Integration: permission denied / GPS disabled, manual area; tile outage
   and WebGL loss; map/list/RTL/touch and private tenant boundaries; no
   new eager JS or need to contact an outside host on ordinary Discover.
5. Tehran limited cohort then licensed city batches after validation.
   Require real Iran carrier and device checks, source rights, production
   approval and map/data rollback; no release without them. Don't store
   customer location or wipe storefront data during rollback.

Offline validator verification: 12 synthetic tests passed (no source
downloads/imports). A fictional catalog with 7 rows reports one city as
one polygon, one label-only and one missing, and another no-denominator
city as unknown coverage. Mechanically accepted metadata is not evidence
of licensing permission, geometry topology, or completeness.

Nearby policy reference added after the initial checkpoint: four top-level
Go race tests and five named subtests pass. Synthetic candidates prove
published + explicitly approved current revision, revoked/moved/null pin
exclusion, deterministic equal-distance order, exact inclusion at the
radius boundary, and capped inputs/results. This in-memory reference is
not the indexed production SQL query; no callers, coordinates, GPS or
browser map were enabled.

Extension-free pilot proof: reviewed fixture postgres-spatial-fixture.sql ran
on a fresh local PostgreSQL 17 database using 20,007 synthetic records and
rolled back. The default planner chose the partial built-in point GiST
index, returned both expected visible candidates (including one exactly
on the box edge) and excluded draft/moved/unpublished/outside candidates.
This is selection in an axis-aligned bounding box, **not geodesic distance,
real geography, a production load benchmark, or an active extension**.
For a limited pilot, an explicitly bounded box/filter can produce SQL
candidates for exact post-filter/ranking, preserving no-extension rollout.
Prove geographic envelope containment, maximum candidate admission and
agreed accuracy before adopting it; use approved PostGIS once available for
authoritative boundary membership and spheroidal national distance.

## Private pin storage checkpoint

Provisional migration 065 is additive (064 remains reserved for Favorites).
Only the authenticated provider's workspace can read its own saved draft or
mutate it. PostgreSQL RLS uses existing provider scope; the Go boundary also
checks ownership explicitly, including on idempotent replay. Moving a pin
invalidates consent, revoke advances its version, and removal clears both
coordinates but preserves the version tombstone. Every state change is
versioned; approval is explicit and requires a published workspace.
Idempotent results contain only revision and approval, never coordinates.
Approval is not public visibility: there is no public projection or feature
flag/client in this checkpoint. Before public routing, define unpublish and
republish consent semantics and refuse stale cached results after revoke.
Removal does not imply immediate deletion from existing database backups.

Disposable PostgreSQL integration exercises the store under a synthetic
non-superuser, NOBYPASSRLS application role including unscoped reads,
other providers, revoked/moved/removed drafts, failed stale approval,
one winning concurrent edit, and idempotent replay. No production role or
grants were changed or verified. The first run exposed that this table
must use the existing workspace RLS scope; the fixture then checked replay
as equivalent JSON (PostgreSQL JSONB does not preserve key order).

## Bounded nearby database checkpoint

Provisional 066 is additive; no previous migration edited or production
database accessed. A workspace publication generation changes on unpublish
and re-publish, including staff edits using the same table. A pin cannot
reappear when a workspace is re-published until the owner confirms the current
publication generation and pin revision. Revoke removes a pin from subsequent
reads, not from already delivered responses. Any future API and client must
avoid storing shared caches and discard stale in-flight view responses.

A private internal read-only Store method sets the directory scope inside its
transaction, queries only currently opted-in and published locations, and
rechecks that visibility in the query independent of policy. The spherical
box is conservative for its limited numeric pilot domain; it is not a map
boundary. It admits at most 1,000 candidates, rejecting denser boxes instead
of returning a truncated ranking. Exact sphere distance then excludes box
corners, sorts deterministically, and returns at most 30. Tests in a synthetic
non-BYPASSRLS role cover draft hiding, approve, unpublish, failed stale
approval after re-publish, fresh approval, revoke, box-corner rejection and
candidate overflow. Pure checks exercise 3,240 boundary bearings. This is
not a production query-plan assurance: verify index use under the deployed
role, dense-box latency and SQL cancellation before adding any HTTP route.
No map, tiles, actual coordinates, geolocation requests, or polygons enabled.

## Query plan under the restricted role

An exact-query comparison used 20,003 synthetic pins (two opted-in hits, one
hidden draft at the same point, and 20,000 outside). PostgreSQL 17 applied the
geometric filter as a true GiST bound under the fixture administrator, but
not under the application role: naming an index in the plan did not imply
a useful index condition. Without a geometric bound the restricted fixture
touched about 80,000 shared blocks, with 38–40 ms in two warm local runs.
Using inclusive numeric latitude/longitude comparisons let the restricted
role apply both bounds inside the index, while preserving unchanged RLS,
the sphere post-filter and the same two hits. The comparative fixture saw 19
buffer hits, not a production workload result. Migration 067 replaces the
now-unused expression index with the numeric index; the exact candidate
test asserts the range conditions, not just the index name or wall time.
Measure representative city-density and pooled prepared plans separately.

## Nearby HTTP preparation (not mounted)

A same-origin, apex-only read-only POST adapter is prepared and unit-tested
through a fixture mux. It is not registered, has no feature switch enabled,
and has no client caller. Missing trusted admission refuses access; the
draft requires a configured shared rate limiter before route integration.
The request has a 1 KiB JSON cap, no query-string inputs, a deadline, and
bounded radius/count. Responses are no-store, do not echo the search centre,
and suppress internal errors. App-level telemetry records only the route
template, not the coordinates. Browser permission prompts, client storage,
proxy/request-body logging policy and any vendor transit remain separate
release gates and were not altered or inferred here.

## Nearby admission preparation (not enabled)

The draft rate adapter uses the existing shared PostgreSQL booking-preview
counter with a dedicated geo namespace and keyed digests, not stored raw
addresses. It limits a canonical IPv4 peer or IPv6 /64 to 12 requests in each
fixed minute; invalid/untrusted-to-resolve peer input fails closed. It does
not accept coordinates or change the booking budget. Use existing trusted
proxy extraction, not arbitrary forwarding headers. Keep the route disabled:
real proxy behavior, shared-network fairness, edge/global limits, catalogue
and field latency are still unverified; fixed-window limits may admit two
small bursts at a boundary. No new schema or running service was added.
