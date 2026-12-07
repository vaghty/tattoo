"""Tests use fictional atlas data and a separately pinned fictional ID roster."""

from contextlib import redirect_stdout
from copy import deepcopy
from datetime import date
import hashlib
import io
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import audit_geo_inventory as audit
import validate_geo_catalog as validator


FIXTURE = Path(__file__).resolve().parents[1] / "docs/geodiscovery/fixtures/synthetic-catalog.geojson"
AS_OF = date(2026, 12, 7)


class GeoInventoryTest(unittest.TestCase):
    def setUp(self):
        self.catalog = validator.load_catalog(FIXTURE)
        source = deepcopy(self.catalog["sources"][0])
        source.update(id="independent-fixture", url="https://geo-fixture.example.invalid/roster",
                      provenance="Separately constructed synthetic inventory", sha256="1" * 64)
        self.roster = {
            "version": 1, "source": source, "cities": [
                {"city_id": "test-city", "neighborhood_ids": ["test-boundary", "test-label", "test-no-geometry"]},
            ],
        }

    def report(self):
        return audit.compare(self.catalog, self.roster, AS_OF, 366)

    def feature(self, key):
        return next(feature for feature in self.catalog["features"] if feature["id"] == key)

    def keep_one_city(self):
        self.catalog["features"].remove(self.feature("without-benchmark"))

    def test_exact_identity_without_polygons_is_not_boundary_coverage(self):
        self.keep_one_city()
        result = self.report()
        row = result["cities"][0]
        self.assertEqual(row["status"], "boundary_missing")
        self.assertEqual(row["expected_label_only_ids"], ["test-label"])
        self.assertEqual(row["expected_no_geometry_ids"], ["test-no-geometry"])
        self.assertFalse(result["ok"])
        self.assertFalse(result["release_ready"])

    def test_same_count_with_wrong_id_exposes_both_gaps(self):
        self.roster["cities"][0]["neighborhood_ids"][1] = "test-different"
        self.assertEqual(validator.validate(self.catalog, AS_OF, 366)["city_neighborhood_coverage"][0]["coverage_status"],
                         "count_agrees_only")
        row = self.report()["cities"][0]
        self.assertEqual(row["expected_count"], row["catalog_count"])
        self.assertEqual(row["status"], "identity_mismatch")
        self.assertEqual(row["missing_ids"], ["test-different"])
        self.assertEqual(row["unexpected_ids"], ["test-label"])

    def test_mapped_to_wrong_city_is_missing_in_expected_city(self):
        self.feature("test-label")["properties"]["parent_id"] = "without-benchmark"
        self.roster["cities"].append({"city_id": "without-benchmark", "neighborhood_ids": ["other-label"]})
        a, b = self.report()["cities"]
        self.assertEqual(a["missing_ids"], ["test-label"])
        self.assertEqual(b["unexpected_ids"], ["test-label"])
        self.assertEqual(b["missing_ids"], ["other-label"])

    def test_city_omission_and_unknown_remain_distinct(self):
        self.roster["cities"].append({"city_id": "absent-city", "neighborhood_ids": ["absent-neighborhood"]})
        cities = {row["city_id"]: row for row in self.report()["cities"]}
        self.assertEqual(cities["absent-city"]["status"], "city_missing")
        self.assertEqual(cities["absent-city"]["missing_ids"], ["absent-neighborhood"])
        self.assertEqual(cities["without-benchmark"]["status"], "inventory_unknown")
        self.assertIsNone(cities["without-benchmark"]["expected_count"])
        self.assertIsNone(cities["without-benchmark"]["unexpected_ids"])

    def test_structural_match_does_not_claim_topology_or_release(self):
        self.keep_one_city()
        geometry = self.feature("test-boundary")["geometry"]
        self.feature("test-label")["geometry"] = deepcopy(geometry)
        self.feature("test-no-geometry")["geometry"] = deepcopy(geometry)
        # Repeated geometry keeps this intentionally non-topological fixture honest.
        result = self.report()
        self.assertTrue(result["ok"])
        self.assertEqual(result["status"], "structural_match_only")
        self.assertFalse(result["release_ready"])

    def test_rejects_duplicate_partial_and_excess_roster_inputs(self):
        raw = self.roster["cities"][0]["neighborhood_ids"]
        for invalid in [[], ["a", "a"], ["test-city"], [{"id": "a"}]]:
            with self.subTest(ids=invalid):
                self.roster["cities"][0]["neighborhood_ids"] = invalid
                with self.assertRaises(ValueError):
                    self.report()
        self.roster["cities"][0]["neighborhood_ids"] = raw
        self.roster["cities"].append({"city_id": "second", "neighborhood_ids": ["test-label"]})
        with self.assertRaises(ValueError):
            self.report()
        self.roster["cities"][1]["neighborhood_ids"] = ["second-hood"]
        with patch.object(validator, "MAX_FEATURES", 3):
            with self.assertRaises(ValueError):
                self.report()

    def test_rejects_unlicensed_or_stale_roster_and_invalid_atlas(self):
        self.feature("test-boundary")["properties"]["quarantine_reason"] = "fixture"
        result = self.report()
        self.assertEqual(result["status"], "catalog_preflight_failed")
        self.assertEqual(result["cities"], [])
        self.assertFalse(result["release_ready"])
        represented = self.roster["source"]["represented_date"]
        self.roster["source"]["represented_date"] = "1900-01-01"
        with self.assertRaises(ValueError):
            self.report()
        self.roster["source"]["represented_date"] = represented
        self.roster["source"]["license"] = "unknown"
        with self.assertRaises(ValueError):
            self.report()

    def test_cli_rejects_pin_drift_duplicate_json_and_oversize(self):
        with TemporaryDirectory() as tmp:
            path = Path(tmp) / "roster.json"
            content = json.dumps(self.roster).encode()
            pin = hashlib.sha256(content).hexdigest()
            path.write_bytes(content)
            args = [str(FIXTURE), str(path), "--as-of", AS_OF.isoformat(), "--inventory-sha256"]

            def run(digest):
                output = io.StringIO()
                with redirect_stdout(output):
                    rc = audit.main([*args, digest])
                return rc, json.loads(output.getvalue())

            rc, report = run(pin)
            self.assertEqual(rc, 1)
            self.assertEqual(report["status"], "gap_detected")
            self.assertEqual(report, run(pin)[1])
            self.assertEqual(run("0" * 64)[1]["status"], "input_not_verified")
            with patch.object(audit, "INVENTORY_BYTES", 10):
                self.assertEqual(run(pin)[1]["status"], "input_not_verified")
            malformed = b'{"version":1,"version":2}'
            path.write_bytes(malformed)
            self.assertEqual(run(hashlib.sha256(malformed).hexdigest())[1]["status"], "input_not_verified")


if __name__ == "__main__":
    unittest.main()
