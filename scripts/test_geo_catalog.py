"""Synthetic coverage for the offline geographic catalog preflight."""

from copy import deepcopy
from datetime import date
import io
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch
from contextlib import redirect_stdout

import validate_geo_catalog as validator


FIXTURE = Path(__file__).resolve().parents[1] / "docs/geodiscovery/fixtures/synthetic-catalog.geojson"
AS_OF = date(2026, 12, 6)


class GeographicCatalogTest(unittest.TestCase):
    def setUp(self):
        self.catalog = validator.load_catalog(FIXTURE)

    def report(self, max_source_age=366):
        return validator.validate(self.catalog, AS_OF, max_source_age)

    def codes(self):
        return {issue["code"] for issue in self.report()["issues"]}

    def feature(self, key):
        return next(row for row in self.catalog["features"] if row["id"] == key)

    def test_valid_hierarchy_with_geometry_classes_and_unknown_denominator(self):
        report = self.report()
        self.assertTrue(report["ok"], report["issues"])
        self.assertEqual(report["accepted_feature_count"], 7)
        self.assertEqual(report["accepted_source_count"], 1)
        self.assertEqual(report["by_level"]["neighborhood"], {"boundary": 1, "label_only": 1, "missing": 1})
        known, unknown = report["city_neighborhood_coverage"]
        self.assertEqual(known["benchmark_expected_neighborhoods"], 3)
        self.assertEqual(known["coverage_status"], "count_agrees_only")
        self.assertEqual(unknown["coverage_status"], "unknown")
        self.assertIsNone(unknown["benchmark_expected_neighborhoods"])
        self.assertIsNone(unknown["benchmark_source_id"])

    def test_count_mismatch_not_a_completeness_claim(self):
        self.catalog["coverage_benchmarks"][0]["expected_neighborhoods"] = 4
        report = self.report()
        self.assertTrue(report["ok"])
        self.assertEqual(report["city_neighborhood_coverage"][0]["coverage_status"], "count_mismatch")

    def test_no_license_and_stale_source_quarantine_all_dependents(self):
        self.catalog["sources"][0]["represented_date"] = "1900-01-01"
        self.catalog["sources"][0].pop("license")
        report = self.report()
        self.assertFalse(report["ok"])
        self.assertEqual(report["accepted_feature_count"], 0)
        self.assertEqual(report["quarantined_feature_count"], 7)
        self.assertTrue({"unaccepted_license", "stale_source", "quarantined_source"} <= self.codes())

    def test_invalid_source_metadata(self):
        source = self.catalog["sources"][0]
        source["url"] = "https://fixture:password@geo-fixture.example.invalid"
        source["represented_date"] = "2026-02-30"
        source["sha256"] = "n/a"
        source["provenance"] = "\u202e"
        self.assertTrue({"invalid_source_url", "invalid_source_dates", "invalid_checksum", "missing_source_metadata"} <= self.codes())

    def test_detects_cyclic_parents_and_quarantines_descendants(self):
        self.feature("test-province")["properties"]["parent_id"] = "test-district"
        report = self.report()
        self.assertEqual(report["quarantined_feature_count"], 7)
        self.assertTrue({"parent_cycle", "invalid_parent_level", "quarantined_parent"} <= self.codes())

    def test_duplicate_normalized_sibling_name_or_alias(self):
        alternate = deepcopy(self.feature("test-label"))
        alternate["id"] = "alternate"
        alternate["properties"].update(name_fa="عنوان دیگر", aliases=["كوی دوم"], source_feature_id="alt")
        self.catalog["features"].append(alternate)
        self.assertEqual(self.report()["quarantined_feature_count"], 2)
        self.assertIn("duplicate_sibling_name", self.codes())

    def test_same_source_record_and_same_id_are_not_silently_adopted(self):
        record = deepcopy(self.feature("test-label"))
        self.catalog["features"].append(record)
        self.assertTrue({"duplicate_source_feature", "duplicate_feature_id"} <= self.codes())
        self.assertEqual(self.report()["quarantined_feature_count"], 2)

    def test_rejects_unclosed_ring_and_coordinates_in_wrong_order(self):
        boundary = self.feature("test-boundary")
        boundary["geometry"]["coordinates"][0][-1] = [51.4, 35.65]
        self.feature("test-label")["geometry"]["coordinates"] = [35.7, 51.6]
        self.assertTrue({"unclosed_ring", "outside_sanity_envelope"} <= self.codes())
        self.assertEqual(self.report()["quarantined_feature_count"], 2)

    def test_structural_multipolygon_and_source_quarantine(self):
        boundary = self.feature("test-boundary")
        boundary["geometry"]["coordinates"] = [boundary["geometry"]["coordinates"]]
        boundary["geometry"]["type"] = "MultiPolygon"
        self.assertTrue(self.report()["ok"])
        boundary["properties"]["quarantine_reason"] = "ambiguous boundary after independent review"
        self.assertIn("source_quarantine", self.codes())

    def test_invalid_geometry_and_missing_geometry_stay_distinct(self):
        self.feature("test-boundary")["geometry"] = {"type": "LineString", "coordinates": [[51.6, 35.7], [51.2, 35.4]]}
        self.feature("test-label")["geometry"]["coordinates"] = [True, 35.7]
        self.assertTrue({"unsupported_geometry", "invalid_coordinates"} <= self.codes())
        self.assertEqual(self.report()["by_level"]["neighborhood"]["missing"], 1)

    def test_respects_input_and_geometry_budgets(self):
        with patch.object(validator, "MAX_BYTES", 32):
            with self.assertRaises(validator.InvalidJSON):
                validator.load_catalog(FIXTURE)
        with patch.object(validator, "MAX_FEATURES", 4):
            self.assertIn("feature_limit", self.codes())
        with patch.object(validator, "MAX_COORDINATES", 4):
            self.assertIn("coordinate_limit", self.codes())

    def test_deterministic_cli_and_fails_closed_for_invalid_json(self):
        results = []
        for _ in range(2):
            out = io.StringIO()
            with redirect_stdout(out):
                self.assertEqual(validator.main([str(FIXTURE), "--as-of", AS_OF.isoformat()]), 0)
            results.append(out.getvalue())
        self.assertEqual(results[0], results[1])
        with TemporaryDirectory() as tmp:
            path = Path(tmp) / "bad.json"
            for value in ('{"type":"FeatureCollection","type":"duplicate"}', '{"coordinates":[NaN,35]}'):
                path.write_text(value, encoding="utf-8")
                out = io.StringIO()
                with redirect_stdout(out):
                    self.assertEqual(validator.main([str(path), "--as-of", AS_OF.isoformat()]), 1)
                self.assertEqual(json.loads(out.getvalue())["issues"][0]["code"], "unreadable_catalog")


if __name__ == "__main__":
    unittest.main()
