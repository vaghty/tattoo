#!/usr/bin/env python3
"""Offline preflight for an Iran place catalog, not a GIS or licensing audit.

Input is a GeoJSON FeatureCollection with a sources array and optional
coverage_benchmarks array. See the synthetic fixture for the schema. Dates are
Gregorian ISO YYYY-MM-DD. A license identifier and checksum are declarations;
this gate cannot check rights, hash the upstream source, or certify completeness.
Only 2D longitude/latitude coordinates are accepted. Polygon validation is
structural only, not topology, border accuracy, or authoritative assignment.
"""

import argparse
from collections import Counter, defaultdict
from datetime import date
import json
from pathlib import Path
import re
import stat
import sys
import unicodedata
from urllib.parse import urlsplit


MAX_BYTES = 32 * 1024 * 1024
MAX_FEATURES = 25_000
MAX_SOURCES = 200
MAX_ALIASES = 16
MAX_COORDINATES = 1_000_000
DEFAULT_MAX_AGE_DAYS = 5 * 366
FORMAT_VERSION = 1
LEVELS = ("province", "city", "district", "neighborhood")
PARENT_LEVELS = {
    "province": (),
    "city": ("province",),
    "district": ("city",),
    "neighborhood": ("city", "district"),
}
GEOMETRY_CLASSES = ("boundary", "label_only", "missing")
# A deliberately broad ingestion sanity envelope, NOT the border of Iran.
IRAN_ENVELOPE = (42, 23, 65, 42)  # west, south, east, north
DECLARED_LICENSES = {
    "ODbL-1.0", "CC0-1.0", "CC-BY-3.0", "CC-BY-4.0", "CC-BY-SA-3.0",
    "CC-BY-SA-4.0", "PDDL-1.0",
}
ID = re.compile(r"[a-z0-9][a-z0-9._:-]{0,95}\Z")
SHA256 = re.compile(r"[0-9a-f]{64}\Z")
ISO_DATE = re.compile(r"[0-9]{4}-[0-9]{2}-[0-9]{2}\Z")
PERSIAN_MAP = str.maketrans("يكﻯى٠١٢٣٤٥٦٧٨٩۰۱۲۳۴۵۶۷۸۹", "یکیی01234567890123456789")


class InvalidJSON(ValueError):
    pass


def strict_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise InvalidJSON("duplicate JSON object key")
        result[key] = value
    return result


def no_nonfinite(value):
    raise InvalidJSON("non-finite JSON number")


def is_id(value):
    return isinstance(value, str) and ID.fullmatch(value) is not None


def is_text(value, length=200):
    return (
        isinstance(value, str) and 0 < len(value) <= length and value == value.strip()
        and all(unicodedata.category(char)[0] != "C" or char in "\u200c\u200d" for char in value)
    )


def fa_name(value):
    return is_text(value) and any(
        "\u0600" <= char <= "\u08ff" and unicodedata.category(char).startswith("L")
        for char in value
    )


def normalize_name(value):
    normalized = unicodedata.normalize("NFKC", value).translate(PERSIAN_MAP).casefold()
    return " ".join(
        "".join(
            " " if char in "\u200c\u200d" or unicodedata.category(char)[0] == "P"
            else "" if char == "\u0640" or unicodedata.category(char)[0] == "M"
            else char
            for char in normalized
        ).split()
    )


def parse_date(value):
    if not isinstance(value, str) or ISO_DATE.fullmatch(value) is None:
        return None
    try:
        return date.fromisoformat(value)
    except ValueError:
        return None


def https_url(value):
    if not is_text(value, 2048) or any(char.isspace() for char in value):
        return False
    try:
        url = urlsplit(value)
        return bool(url.scheme == "https" and url.hostname and url.username is None and url.password is None)
    except ValueError:
        return False


def coordinate(value):
    if not isinstance(value, list) or len(value) != 2 or any(type(n) not in (int, float) for n in value):
        return False
    lon, lat = value
    return -180 <= lon <= 180 and -90 <= lat <= 90


def in_iran_envelope(value):
    west, south, east, north = IRAN_ENVELOPE
    return west <= value[0] <= east and south <= value[1] <= north


class Issues:
    def __init__(self):
        self.items = set()

    def add(self, path, code, message):
        self.items.add((path, code, message))

    def sorted(self):
        return [
            {"path": path, "code": code, "message": message}
            for path, code, message in sorted(self.items)
        ]


class GeometryCheck:
    def __init__(self):
        self.coordinates = 0

    def position(self, value):
        self.coordinates += 1
        if self.coordinates > MAX_COORDINATES:
            return "coordinate_limit", "catalog exceeds its total coordinate budget"
        if not coordinate(value):
            return "invalid_coordinates", "expected finite 2D WGS84 [longitude, latitude]"
        if not in_iran_envelope(value):
            return "outside_sanity_envelope", "outside the broad Iran sanity envelope; check longitude/latitude order"
        return None

    def polygon(self, rings):
        if not isinstance(rings, list) or not rings:
            return "invalid_polygon", "polygon requires at least one linear ring"
        for ring in rings:
            if not isinstance(ring, list) or len(ring) < 4:
                return "invalid_ring", "linear ring requires at least four positions"
            for value in ring:
                error = self.position(value)
                if error:
                    return error
            if ring[0] != ring[-1]:
                return "unclosed_ring", "first and last positions must match"
            if len({tuple(value) for value in ring[:-1]}) < 3:
                return "invalid_ring", "linear ring requires three distinct positions"
        return None

    def check(self, geometry):
        if geometry is None:
            return "missing", None
        if not isinstance(geometry, dict):
            return None, ("invalid_geometry", "geometry must be a GeoJSON object or null")
        kind, data = geometry.get("type"), geometry.get("coordinates")
        if kind == "Point":
            return "label_only", self.position(data)
        if kind == "Polygon":
            return "boundary", self.polygon(data)
        if kind == "MultiPolygon":
            if not isinstance(data, list) or not data:
                return None, ("invalid_multipolygon", "multipolygon requires at least one polygon")
            for polygon in data:
                error = self.polygon(polygon)
                if error:
                    return "boundary", error
            return "boundary", None
        return None, ("unsupported_geometry", "expected Point, Polygon, MultiPolygon, or null")


def validate_sources(raw, issues, as_of, max_age):
    valid, known = set(), set()
    if not isinstance(raw, list) or not raw or len(raw) > MAX_SOURCES:
        issues.add("sources", "source_limit", f"expected 1 to {MAX_SOURCES} source records")
        return valid, known
    duplicate = Counter(entry.get("id") for entry in raw if isinstance(entry, dict) and is_id(entry.get("id")))
    for index, entry in enumerate(raw):
        path = f"sources[{index}]"
        before = len(issues.items)
        if not isinstance(entry, dict) or not is_id(entry.get("id")):
            issues.add(path, "invalid_source_id", "source requires a stable ASCII id")
            continue
        key = entry["id"]
        known.add(key)
        if duplicate[key] > 1:
            issues.add(path, "duplicate_source_id", "source id is duplicated")
        for field in ("version", "publisher", "provenance"):
            if not is_text(entry.get(field), 500 if field == "provenance" else 120):
                issues.add(f"{path}.{field}", "missing_source_metadata", "expected a nonempty metadata value")
        if not https_url(entry.get("url")):
            issues.add(f"{path}.url", "invalid_source_url", "expected an HTTPS provenance URL without credentials")
        declared = entry.get("license")
        if not isinstance(declared, str) or declared not in DECLARED_LICENSES:
            issues.add(f"{path}.license", "unaccepted_license", "requires a recognized license declaration; manual review is still required")
        if not isinstance(entry.get("sha256"), str) or not SHA256.fullmatch(entry["sha256"]):
            issues.add(f"{path}.sha256", "invalid_checksum", "expected a lowercase SHA-256 digest")
        represented = parse_date(entry.get("represented_date"))
        retrieved = parse_date(entry.get("retrieved_date"))
        if represented is None or retrieved is None or not represented <= retrieved <= as_of:
            issues.add(path, "invalid_source_dates", "expected represented date <= retrieved date <= as-of date")
        elif (as_of - represented).days > max_age:
            issues.add(f"{path}.represented_date", "stale_source", "represented date is outside the configured freshness window")
        if len(issues.items) == before:
            valid.add(key)
    return valid, known


def validate_features(raw, sources, known_sources, issues):
    records, by_id, invalid = [], {}, set()
    geometry = GeometryCheck()
    if not isinstance(raw, list) or not raw or len(raw) > MAX_FEATURES:
        issues.add("features", "feature_limit", f"expected 1 to {MAX_FEATURES} features")
        return records, by_id, invalid
    ids = Counter(row.get("id") for row in raw if isinstance(row, dict) and is_id(row.get("id")))
    for index, row in enumerate(raw):
        path = f"features[{index}]"
        before = len(issues.items)
        record = {"index": index, "id": None, "path": path, "parent": None, "level": None,
                  "geometry_class": None, "names": (), "origin": None}
        records.append(record)
        if not isinstance(row, dict) or row.get("type") != "Feature" or not is_id(row.get("id")):
            issues.add(path, "invalid_feature", "expected a GeoJSON Feature with a stable ASCII id")
            invalid.add(index)
            continue
        key = row["id"]
        record["id"] = key
        if ids[key] != 1:
            issues.add(path, "duplicate_feature_id", "feature id is duplicated")
        else:
            by_id[key] = record
        props = row.get("properties")
        if not isinstance(props, dict):
            issues.add(f"{path}.properties", "invalid_properties", "expected a properties object")
            invalid.add(index)
            continue
        level, parent = props.get("level"), props.get("parent_id")
        if isinstance(level, str) and level in LEVELS:
            record["level"] = level
        else:
            issues.add(f"{path}.properties.level", "unknown_level", "level must be province, city, district, or neighborhood")
        if parent is None and level == "province":
            if "parent_id" not in props:
                issues.add(f"{path}.properties.parent_id", "missing_parent_field", "province parent_id must be explicitly null")
        elif is_id(parent):
            record["parent"] = parent
        else:
            issues.add(f"{path}.properties.parent_id", "invalid_parent", "record requires a stable parent id")
        name, aliases = props.get("name_fa"), props.get("aliases", [])
        if not fa_name(name):
            issues.add(f"{path}.properties.name_fa", "invalid_persian_name", "expected a nonempty name containing Persian-script letters")
        else:
            record["names"] = (normalize_name(name),)
        if not isinstance(aliases, list) or len(aliases) > MAX_ALIASES or not all(fa_name(alias) for alias in aliases):
            issues.add(f"{path}.properties.aliases", "invalid_aliases", f"expected up to {MAX_ALIASES} Persian-script aliases")
        else:
            # Alternate spellings on the same feature may normalize identically.
            record["names"] += tuple(normalize_name(alias) for alias in aliases)
        source, origin = props.get("source_id"), props.get("source_feature_id")
        if not is_id(source) or source not in sources:
            code = "quarantined_source" if is_id(source) and source in known_sources else "unknown_source"
            issues.add(f"{path}.properties.source_id", code, "feature must reference a source that passes preflight")
        if not is_text(origin, 160):
            issues.add(f"{path}.properties.source_feature_id", "missing_source_feature_id", "source record identifier is required")
        elif is_id(source):
            record["origin"] = (source, origin)
        if "quarantine_reason" in props:
            issues.add(path, "source_quarantine", "feature is explicitly quarantined by its producer")
        if "geometry" not in row:
            issues.add(f"{path}.geometry", "missing_geometry_field", "use null explicitly when geometry is unavailable")
        else:
            record["geometry_class"], error = geometry.check(row["geometry"])
            if error:
                issues.add(f"{path}.geometry", *error)
        if len(issues.items) != before:
            invalid.add(index)
    return records, by_id, invalid


def validate_hierarchy(records, by_id, invalid, issues):
    by_name, by_origin = defaultdict(list), defaultdict(list)
    for record in records:
        level, parent, index, path = (record[k] for k in ("level", "parent", "index", "path"))
        if level and (parent is not None or level != "province"):
            if parent not in by_id:
                invalid.add(index)
                issues.add(path, "unknown_parent", "parent feature is missing or has a duplicated id")
            elif by_id[parent]["level"] not in PARENT_LEVELS[level]:
                invalid.add(index)
                issues.add(path, "invalid_parent_level", "parent level is not allowed for this feature")
        if level:
            for name in set(record["names"]):
                by_name[(parent, level, name)].append(record)
        if record["origin"]:
            by_origin[record["origin"]].append(record)

    for groups, code, message in (
        (by_name.values(), "duplicate_sibling_name", "normalized name or alias collides with a sibling"),
        (by_origin.values(), "duplicate_source_feature", "source record appears more than once"),
    ):
        for group in groups:
            if len(group) > 1:
                for record in group:
                    invalid.add(record["index"])
                    issues.add(record["path"], code, message)

    # Walk each parent edge at most once; report cycles even when level checks
    # already rejected them. Use an iterative walk for hostile/deep input.
    seen = set()
    for feature_id in by_id:
        trail, at = [], {}
        while feature_id in by_id and feature_id not in seen:
            if feature_id in at:
                for member in trail[at[feature_id]:]:
                    record = by_id[member]
                    invalid.add(record["index"])
                    issues.add(record["path"], "parent_cycle", "feature is part of a parent cycle")
                break
            at[feature_id] = len(trail)
            trail.append(feature_id)
            feature_id = by_id[feature_id]["parent"]
        seen.update(trail)

    children = defaultdict(list)
    for record in records:
        if record["parent"] in by_id:
            children[by_id[record["parent"]]["index"]].append(record)
    stack = list(invalid)
    while stack:
        for record in children[stack.pop()]:
            index = record["index"]
            if index not in invalid:
                invalid.add(index)
                stack.append(index)
                issues.add(record["path"], "quarantined_parent", "ancestor did not pass preflight")


def coverage(raw, sources, records, by_id, invalid, issues):
    cities = {
        record["id"]: dict.fromkeys(GEOMETRY_CLASSES, 0)
        for record in records if record["level"] == "city" and record["index"] not in invalid
    }
    benchmark = {}
    if not isinstance(raw, list) or len(raw) > MAX_FEATURES:
        issues.add("coverage_benchmarks", "invalid_benchmarks", "expected a bounded array of coverage benchmarks")
        raw = []
    benchmark_ids = Counter(entry.get("city_id") for entry in raw if isinstance(entry, dict) and is_id(entry.get("city_id")))
    for index, entry in enumerate(raw):
        path = f"coverage_benchmarks[{index}]"
        if not isinstance(entry, dict) or not is_id(entry.get("city_id")) or entry["city_id"] not in cities:
            issues.add(path, "unknown_benchmark_city", "benchmark must reference a valid city")
            continue
        city, count, source = entry["city_id"], entry.get("expected_neighborhoods"), entry.get("source_id")
        if benchmark_ids[city] > 1 or type(count) is not int or not 0 <= count <= MAX_FEATURES or not is_id(source) or source not in sources:
            issues.add(path, "invalid_benchmark", "expected a unique city, bounded nonnegative count, and valid source reference")
            continue
        benchmark[city] = (count, source)
    for record in records:
        if record["level"] != "neighborhood" or record["index"] in invalid:
            continue
        parent = by_id[record["parent"]]
        city = parent["parent"] if parent["level"] == "district" else parent["id"]
        cities[city][record["geometry_class"]] += 1
    for city, counts in sorted(cities.items()):
        total = sum(counts.values())
        expected, source = benchmark.get(city, (None, None))
        yield {
            "city_id": city,
            "accepted": total,
            **counts,
            "benchmark_expected_neighborhoods": expected,
            "benchmark_source_id": source,
            "coverage_status": (
                "unknown" if expected is None else "count_mismatch" if total != expected
                else "count_agrees_only"
            ),
        }


def validate(document, as_of, max_age):
    issues = Issues()
    report = {
        "format_version": FORMAT_VERSION,
        "as_of": as_of.isoformat(),
        "max_source_age_days": max_age,
        "geometry_validation": "syntax_bounds_and_ring_structure_only",
        "completeness_validation": "counts_only_not_an_inventory_or_topology_match",
        "accepted_source_count": 0,
        "accepted_feature_count": 0,
        "quarantined_feature_count": 0,
        "quarantined_features": [],
        "by_level": {},
        "city_neighborhood_coverage": [],
    }
    if not isinstance(document, dict) or document.get("type") != "FeatureCollection":
        issues.add("$", "invalid_catalog", "expected a GeoJSON FeatureCollection with a source registry")
    else:
        sources, known = validate_sources(document.get("sources"), issues, as_of, max_age)
        records, by_id, invalid = validate_features(document.get("features"), sources, known, issues)
        validate_hierarchy(records, by_id, invalid, issues)
        accepted = [record for record in records if record["index"] not in invalid]
        report.update(
            accepted_source_count=len(sources),
            accepted_feature_count=len(accepted),
            quarantined_feature_count=len(invalid),
            quarantined_features=[
                {"id": record["id"], "index": record["index"]}
                for record in records if record["index"] in invalid
            ],
            by_level={
                level: {
                    kind: sum(record["level"] == level and record["geometry_class"] == kind for record in accepted)
                    for kind in GEOMETRY_CLASSES
                }
                for level in LEVELS
            },
            city_neighborhood_coverage=list(coverage(
                document.get("coverage_benchmarks", []), sources, records, by_id, invalid, issues,
            )),
        )
    report["issues"] = issues.sorted()
    # The exit code gates preflight only. Catalogs may deliberately start with
    # partial coverage; the explicit per-city counts cannot certify readiness.
    report["ok"] = not report["issues"]
    return report


def load_catalog(path):
    info = path.stat()
    if not stat.S_ISREG(info.st_mode) or info.st_size > MAX_BYTES:
        raise InvalidJSON("input must be a regular file within the byte limit")
    with path.open("rb") as stream:
        raw = stream.read(MAX_BYTES + 1)
    if len(raw) > MAX_BYTES:
        raise InvalidJSON("input exceeds the byte limit")
    return json.loads(raw.decode("utf-8"), object_pairs_hook=strict_object, parse_constant=no_nonfinite)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("catalog", type=Path)
    parser.add_argument("--as-of", required=True, help="authoritative report date, YYYY-MM-DD")
    parser.add_argument("--max-source-age-days", type=int, default=DEFAULT_MAX_AGE_DAYS)
    args = parser.parse_args(argv)
    as_of = parse_date(args.as_of)
    if as_of is None or args.max_source_age_days < 0:
        parser.error("use a valid YYYY-MM-DD as-of date and a nonnegative freshness window")
    try:
        report = validate(load_catalog(args.catalog), as_of, args.max_source_age_days)
    except (OSError, UnicodeError, ValueError, RecursionError):
        report = {
            "format_version": FORMAT_VERSION, "as_of": as_of.isoformat(), "ok": False,
            "issues": [{"path": "$", "code": "unreadable_catalog",
                        "message": "catalog is unreadable, invalid UTF-8/JSON, or outside input limits"}],
        }
    print(json.dumps(report, ensure_ascii=False, sort_keys=True, indent=2))
    return 0 if report["ok"] else 1


if __name__ == "__main__":
    sys.exit(main())
