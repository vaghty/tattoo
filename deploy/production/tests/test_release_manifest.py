import copy
import hashlib
import json
import unittest
from dataclasses import replace

from release_manifest import Approval, ManifestError, verify


def digest(c):
    return "sha256:" + c * 64


def fixture():
    app = "ghcr.io/vaghty/tattoo-app"
    admin = "ghcr.io/vaghty/tattoo-admin"
    commit, tree = "a" * 40, "b" * 40
    return {
        "version": 1, "release_id": commit, "commit": commit, "tree": tree,
        "workflow": {"run_id": 100, "attempt": 1}, "platform": "linux/amd64",
        "images": {"app": app + "@" + digest("c"), "admin": admin + "@" + digest("d")},
        "migrations": [{"name": "001_init.sql", "checksum": digest("e")},
                       {"name": "002_add.sql", "checksum": digest("f")}],
        "build_timestamp": "2026-10-25T18:24:31Z",
        "compatibility": {"minimum_controller_version": 1, "config_version": 2},
        "security": {"scan_status": "passed", "sbom_digest": digest("1"),
                     "provenance_digest": digest("2")},
    }, Approval("", commit, tree, 100, 1, app, admin, "linux/amd64", 1, 2)


def serialize(value):
    return json.dumps(value, separators=(",", ":")).encode()


def authenticate(raw, approval):
    return replace(approval, manifest_digest="sha256:" + hashlib.sha256(raw).hexdigest())


class ManifestTests(unittest.TestCase):
    def test_roundtrip(self):
        value, approval = fixture()
        raw = serialize(value)
        self.assertEqual(value, verify(raw, authenticate(raw, approval)))

    def test_untrusted_or_invalid_json(self):
        value, approval = fixture()
        raw = serialize(value)
        with self.assertRaisesRegex(ManifestError, "digest mismatch"):
            verify(raw + b" ", authenticate(raw, approval))
        for bad in (b'{"version":1,"version":1}', b'{"a":NaN}', b"\xff", b"[" * 1500):
            with self.subTest(bad=bad[:10]), self.assertRaises(ManifestError):
                verify(bad, authenticate(bad, approval))
        with self.assertRaisesRegex(ManifestError, "size"):
            verify(b"x" * (256 * 1024 + 1), approval)

    def test_fail_closed_cases(self):
        value, approval = fixture()
        cases = [
            ("version", True), ("tree", "0" * 40), ("commit", "0" * 40),
            ("release_id", "not-a-commit"), ("workflow", {"run_id": 100, "attempt": 2}),
            ("workflow", {"run_id": True, "attempt": 1}), ("platform", "windows/amd64"),
            ("images", {"app": approval.app_repository + ":latest", "admin": value["images"]["admin"]}),
            ("images", {"app": approval.admin_repository + "@" + digest("c"), "admin": value["images"]["admin"]}),
            ("images", {"app": value["images"]["app"], "admin": approval.admin_repository + "@" + digest("c")}),
            ("migrations", list(reversed(value["migrations"]))),
            ("migrations", [{"name": "../001_init.sql", "checksum": digest("a")}]),
            ("migrations", [{"name": "001_a.sql", "checksum": digest("a")}] * 2),
            ("build_timestamp", "2026-02-31T12:00:00Z"),
            ("compatibility", {"minimum_controller_version": 2, "config_version": 2}),
            ("security", dict(value["security"], scan_status="skipped")),
            ("unknown_field", 1),
        ]
        for key, substitute in cases:
            invalid = copy.deepcopy(value)
            invalid[key] = substitute
            raw = serialize(invalid)
            with self.subTest(key=key, substitute=substitute), self.assertRaises(ManifestError):
                verify(raw, authenticate(raw, approval))


if __name__ == "__main__":
    unittest.main()
