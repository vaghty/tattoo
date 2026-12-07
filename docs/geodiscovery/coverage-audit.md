# Neighborhood coverage · independent roster gate

Checked 2026-12-07. The repository has an offline structural/geographic
presence audit; it has no verified Tehran roster, licensed municipal polygon
release, nationwide city inventory or loaded public atlas. No point, tile,
shape export, production configuration or database was changed by this step.

## Primary source screening

| Source | Verified reading | Decision |
|---|---|---|
| [Tehran municipal data](https://data.tehran.ir/) and [municipal map](https://map.tehran.ir/) | Both endpoints were inaccessible to the research reader on this check. Map display alone would not establish geometry reuse rights. | No name denominator, file, stable local IDs, publish date, or reuse terms verified. Do not copy polygons or assert all Tehran neighborhoods. |
| [geoBoundaries IRN ADM1 metadata](https://www.geoboundaries.org/api/current/gbOpen/IRN/ADM1/) | Identifies IRN-ADM1-17685810; reports **33 units** and **2017** as the represented year. The recent build date does not refresh the boundary vintage. Compare against [the PCGN first-order reference PDF](https://assets.publishing.service.gov.uk/media/6968c9343f43dfed1544b093/Iran_Toponymic_Factfile.pdf), which lists 31 provinces. | Do not treat 33 as the province denominator or silently drop two units. Confirm what the extra records represent and reconcile IDs with current authoritative names and actual geometry. Default five-year preflight would reject a 2017 represented date regardless of release date. |
| [geoBoundaries IRN ADM4 metadata](https://www.geoboundaries.org/api/current/gbOpen/IRN/ADM4/) | Names this level Dehestan (rural districts), 2021 represented, with an OSM-derived source and CC BY-SA 2.0 on the metadata. | **Not municipal neighborhoods.** Keep off the neighborhood layer; do not infer rights from the distributor label without reviewing underlying source terms. |
| [National Cartographic Center report via UNGEGN](https://unstats.un.org/unsd/ungegn/sessions/4th_session_2025/documents/GEGN.2_2025_170_CRP170_item4b.pdf) | This is an official geographic name standardization report, not a byte-pinned, licensed municipal polygon inventory. | Useful authority lead for names and stable IDs; not a redistribution approval. |
| [Geofabrik Iran extract](https://download.geofabrik.de/asia/iran.html) and [OSM license](https://www.openstreetmap.org/copyright) | Publisher provides a regional OSM extract and names ODbL 1.0; this is a raw extract, not a list that asserts official neighborhood completeness. | Candidate for a separately attributed map layer or source inventory comparison after review. Distinguish point labels from boundaries. No imports yet. [OSMF standard raster tiles](https://operations.osmfoundation.org/policies/tiles/) are a separate policy; no bulk caching/offline packs from that service. |

## Run before promoting a pilot atlas

1. Obtain the municipality's authoritative versioned area list, IDs, represented date,
   pilot footprint and approved reuse terms. Separately obtain the same-region
   polygons and their reuse terms. Preserve the originals and both digests. Resolve
   ambiguous IDs, splits, retired areas and boundary versions before calling anything
   official. Province, county, city, municipal district and neighborhood are different
   concepts. Keep OSM derivatives separate from business pin data.
2. Build an independent reviewer-approved crosswalk from municipality IDs into stable
   catalog IDs. Keep the upstream-to-catalog crosswalk and review record, never
   create a denominator by copying IDs out of the atlas under review. Produce a small
   JSON roster: `{"version":1,"source":{...},"cities":[{"city_id":"city-id",
   "neighborhood_ids":["stable-hood-id"]}]}`. The roster source uses the existing
   provenance schema: ID, version, publisher, URL, provenance, recognized license
   declaration, original source SHA-256, represented date and retrieved date.
   Pin the separate **reviewed roster file SHA-256** outside the atlas release.
3. Run:
   ```sh
   python3 scripts/validate_geo_catalog.py pilot.geojson --as-of YYYY-MM-DD
   python3 scripts/audit_geo_inventory.py pilot.geojson approved-roster.json \
       --inventory-sha256 "$REVIEWED_ROSTER_SHA256" --as-of YYYY-MM-DD
   python3 -m unittest discover -s scripts -p 'test_geo*.py' -v
   ```
   Counts from the first check cannot substitute for identities. The second reports
   cities missing from the catalog, cities without a roster, wrong or missing IDs,
   text/point-only entries and missing geometry. Its success is only a structural
   match for the union of cities in the two supplied files; it cannot detect a city
   omitted from both. When checking many cities, select explicit release scopes
   rather than pretending a neighborhood result proves province or national coverage.
4. Separately verify valid topology, maximal gaps/overlaps, containment in the actual
   reviewed parent, duplicate geometry, shared borders, multipolygons and holes, and
   sample place identities with an independent reviewer. A structurally valid but
   wrong polygon passes this particular script by design. Provide a usable list when
   topology or licensing is unknown and show the actual pilot coverage in the UI;
   the audit never reports release-ready. Import only into an approved staging target
   after the remaining GIS/license gates. No route registration or rollout is part
   of this work.

## Verified locally

20 synthetic unit tests (existing 12 + eight inventory tests) passed without
network or database. New tests include equal counts with wrong IDs,
wrong-city assignments, a whole missing city, a city without a benchmark,
label-only/missing geometry, stale or invalid source declarations, duplicate IDs
and JSON keys, size/pin mismatch and deterministic output. Inputs are
fictional, not real municipal data. No production tests ran.
