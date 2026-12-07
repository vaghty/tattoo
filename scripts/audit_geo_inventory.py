#!/usr/bin/env python3
"""Compare a valid catalog to a separately pinned municipal ID crosswalk.

This offline check measures identity and structural geometry presence, not legal
rights, topology, or completeness beyond the independent roster's scope.
"""

import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import stat
import sys

import validate_geo_catalog as preflight


INVENTORY_VERSION = 1
INVENTORY_BYTES = 4 * 1024 * 1024


def load_inventory(path, sha256):
    info = path.stat()
    if not stat.S_ISREG(info.st_mode) or info.st_size > INVENTORY_BYTES:
        raise ValueError("roster must be a regular file within the byte limit")
    with path.open("rb") as stream:
        raw = stream.read(INVENTORY_BYTES + 1)
    if len(raw) > INVENTORY_BYTES or hashlib.sha256(raw).hexdigest() != sha256:
        raise ValueError("roster does not match the reviewed SHA-256")
    return json.loads(
        raw.decode("utf-8"), object_pairs_hook=preflight.strict_object,
        parse_constant=preflight.no_nonfinite,
    )


def roster(inventory, as_of, max_age):
    """Return canonical city to canonical neighborhood IDs after schema checks."""
    if not isinstance(inventory, dict) or type(inventory.get("version")) is not int or inventory["version"] != INVENTORY_VERSION:
        raise ValueError("unsupported roster version")
    issues = preflight.Issues()
    sources, _ = preflight.validate_sources([inventory.get("source")], issues, as_of, max_age)
    if not sources or issues.items:
        raise ValueError("invalid or stale roster source metadata")
    cities = inventory.get("cities")
    if not isinstance(cities, list) or not cities or len(cities) > preflight.MAX_FEATURES:
        raise ValueError("expected a bounded nonempty roster of cities")
    expected = {}
    seen = set()
    for city in cities:
        if not isinstance(city, dict) or not preflight.is_id(city.get("city_id")):
            raise ValueError("invalid roster city ID")
        city_id = city["city_id"]
        ids = city.get("neighborhood_ids")
        if city_id in expected or not isinstance(ids, list) or not ids or len(ids) > preflight.MAX_FEATURES:
            raise ValueError("duplicate city or invalid city roster")
        group = set()
        for key in ids:
            if not preflight.is_id(key) or key in seen:
                raise ValueError("invalid or duplicate roster neighborhood ID")
            seen.add(key)
            if len(seen) > preflight.MAX_FEATURES:
                raise ValueError("roster exceeds total ID budget")
            group.add(key)
        expected[city_id] = group
    if seen.intersection(expected):
        raise ValueError("roster city and neighborhood IDs must not overlap")
    return expected


def compare(document, inventory, as_of, max_age):
    expected = roster(inventory, as_of, max_age)
    catalog = preflight.validate(document, as_of, max_age)
    if not catalog["ok"]:
        return {"ok": False, "status": "catalog_preflight_failed", "issues": catalog["issues"], "cities": [], "release_ready": False}

    by_id = {feature["id"]: feature for feature in document["features"]}
    present = {key for key, feature in by_id.items() if feature["properties"]["level"] == "city"}
    matches = defaultdict(dict)
    for key, feature in by_id.items():
        props = feature["properties"]
        if props["level"] != "neighborhood":
            continue
        parent = by_id[props["parent_id"]]
        city_id = parent["properties"]["parent_id"] if parent["properties"]["level"] == "district" else parent["id"]
        geometry = feature["geometry"]
        matches[city_id][key] = (
            "missing" if geometry is None else "label_only" if geometry["type"] == "Point" else "boundary"
        )

    rows = []
    statuses = set()
    for city in sorted(present.union(expected)):
        actual = matches[city]
        wanted = expected.get(city, set())
        missing, extra = sorted(wanted - actual.keys()), sorted(actual.keys() - wanted)
        shared = wanted.intersection(actual)
        label_only = sorted(key for key in shared if actual[key] == "label_only")
        no_geometry = sorted(key for key in shared if actual[key] == "missing")
        if city not in present:
            status = "city_missing"
        elif city not in expected:
            status = "inventory_unknown"
        elif missing or extra:
            status = "identity_mismatch"
        elif label_only or no_geometry:
            status = "boundary_missing"
        else:
            status = "structural_match_only"
        statuses.add(status)
        rows.append({
            "city_id": city,
            "status": status,
            "expected_count": len(wanted) if city in expected else None,
            "catalog_count": len(actual),
            "missing_ids": missing,
            "unexpected_ids": extra if city in expected else None,
            "expected_label_only_ids": label_only,
            "expected_no_geometry_ids": no_geometry,
        })

    matched = statuses == {"structural_match_only"}
    return {
        "ok": matched,
        "status": "structural_match_only" if matched else "gap_detected",
        "scope": "listed_cities_and_catalog_cities_only",
        "release_ready": False,
        "cities": rows,
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("catalog", type=Path)
    parser.add_argument("inventory", type=Path)
    parser.add_argument("--inventory-sha256", required=True, help="SHA-256 pinned outside the atlas release")
    parser.add_argument("--as-of", required=True)
    parser.add_argument("--max-source-age-days", type=int, default=preflight.DEFAULT_MAX_AGE_DAYS)
    args = parser.parse_args(argv)
    as_of = preflight.parse_date(args.as_of)
    if as_of is None or args.max_source_age_days < 0 or not preflight.SHA256.fullmatch(args.inventory_sha256):
        parser.error("use an ISO date, nonnegative age and lowercase SHA-256")
    try:
        inventory = load_inventory(args.inventory, args.inventory_sha256)
        report = compare(preflight.load_catalog(args.catalog), inventory, as_of, args.max_source_age_days)
    except (OSError, UnicodeError, ValueError, RecursionError):
        report = {"ok": False, "status": "input_not_verified", "cities": []}
    report.update(
        as_of=as_of.isoformat(), inventory_sha256=args.inventory_sha256,
        inventory_version=INVENTORY_VERSION, release_ready=False,
    )
    print(json.dumps(report, ensure_ascii=False, sort_keys=True, indent=2))
    return 0 if report["ok"] else 1


if __name__ == "__main__":
    sys.exit(main())
