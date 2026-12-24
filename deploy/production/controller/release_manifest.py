"""Offline v1 release manifest validation. Trust anchors are independently supplied."""
from __future__ import annotations

import hashlib
import hmac
import json
import re
from dataclasses import dataclass
from datetime import datetime
from typing import Any

MAX_BYTES = 256 * 1024
HEX40 = r"[0-9a-f]{40}"
DIGEST = r"sha256:[0-9a-f]{64}"
REPOSITORY = r"[a-z0-9]+(?:[.-][a-z0-9]+)+(?:/[a-z0-9]+(?:[._-][a-z0-9]+)*)+"


class ManifestError(ValueError):
    """Malformed or unauthorized artifact manifest."""


@dataclass(frozen=True)
class Approval:
    manifest_digest: str
    commit: str
    tree: str
    workflow_run_id: int
    workflow_run_attempt: int
    app_repository: str
    admin_repository: str
    platform: str
    controller_version: int
    config_version: int


def require(condition: bool, label: str) -> None:
    if not condition:
        raise ManifestError(label)


def pattern(value: Any, regex: str, label: str) -> None:
    require(type(value) is str and re.fullmatch(regex, value) is not None, label)


def integer(value: Any, label: str) -> None:
    require(type(value) is int and 1 <= value <= 2**53 - 1, label)


def fields(value: Any, expected: str, label: str) -> None:
    require(type(value) is dict and value.keys() == set(expected.split()), label)


def unique_pairs(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    result: dict[str, Any] = {}
    for key, value in pairs:
        require(key not in result, "duplicate JSON key")
        result[key] = value
    return result


def reject_constant(_: str) -> Any:
    raise ManifestError("nonfinite JSON value")


def verify(raw: bytes, approved: Approval) -> dict[str, Any]:
    """Fail closed against a trusted expected digest and exact approved run.

    Does not authenticate the approval source, pull OCI blobs, verify attestations,
    or decide migration safety. Do not construct Approval from the input manifest.
    """
    require(type(raw) is bytes and 0 < len(raw) <= MAX_BYTES, "manifest size")
    pattern(approved.manifest_digest, DIGEST, "approval digest")
    actual = "sha256:" + hashlib.sha256(raw).hexdigest()
    require(hmac.compare_digest(actual, approved.manifest_digest), "manifest digest mismatch")
    pattern(approved.commit, HEX40, "approved commit")
    pattern(approved.tree, HEX40, "approved tree")
    integer(approved.workflow_run_id, "approved workflow run ID")
    integer(approved.workflow_run_attempt, "approved workflow attempt")
    integer(approved.controller_version, "controller version")
    integer(approved.config_version, "host config version")
    try:
        m = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_pairs,
                       parse_constant=reject_constant)
    except (ValueError, RecursionError) as exc:
        raise ManifestError("invalid manifest JSON") from exc
    fields(m, "version release_id commit tree workflow platform images migrations "
              "build_timestamp compatibility security", "invalid manifest fields")
    require(type(m["version"]) is int and m["version"] == 1, "schema version")
    pattern(m["commit"], HEX40, "commit")
    pattern(m["tree"], HEX40, "tree")
    require(m["commit"] == approved.commit and m["tree"] == approved.tree, "source identity mismatch")
    require(m["release_id"] == m["commit"], "release ID must be full commit")
    fields(m["workflow"], "run_id attempt", "workflow binding fields")
    integer(m["workflow"]["run_id"], "workflow run ID")
    integer(m["workflow"]["attempt"], "workflow attempt")
    require(m["workflow"] == {"run_id": approved.workflow_run_id,
                              "attempt": approved.workflow_run_attempt}, "workflow evidence mismatch")
    require(m["platform"] in ("linux/amd64", "linux/arm64") and
            m["platform"] == approved.platform, "unsupported or unexpected platform")
    fields(m["images"], "app admin", "image pair fields")
    digests = []
    for role, repo in (("app", approved.app_repository), ("admin", approved.admin_repository)):
        pattern(repo, REPOSITORY, "approved normalized repository")
        image = m["images"][role]
        pattern(image, re.escape(repo) + "@" + DIGEST, "expected immutable " + role + " image")
        digests.append(image.rsplit("@", 1)[1])
    require(approved.app_repository != approved.admin_repository and
            len(set(digests)) == 2, "app/admin images must be distinct")
    require(type(m["migrations"]) is list and len(m["migrations"]) <= 99999, "migration list")
    last = -1
    for migration in m["migrations"]:
        fields(migration, "name checksum", "migration fields")
        pattern(migration["name"], r"[0-9]{3,5}_[a-z0-9_]+\.sql", "migration name")
        pattern(migration["checksum"], DIGEST, "migration checksum")
        number = int(migration["name"].split("_", 1)[0])
        require(number > last, "migrations must be strictly ordered with unique numbers")
        last = number
    timestamp = m["build_timestamp"]
    pattern(timestamp, r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z", "UTC build timestamp")
    try:
        datetime.fromisoformat(timestamp[:-1] + "+00:00")
    except ValueError as exc:
        raise ManifestError("invalid calendar timestamp") from exc
    compat = m["compatibility"]
    fields(compat, "minimum_controller_version config_version", "compatibility fields")
    integer(compat["minimum_controller_version"], "minimum controller version")
    integer(compat["config_version"], "config version")
    require(compat["minimum_controller_version"] <= approved.controller_version and
            compat["config_version"] == approved.config_version, "controller or config incompatible")
    fields(m["security"], "scan_status sbom_digest provenance_digest", "security fields")
    require(m["security"]["scan_status"] == "passed", "security scan not passed")
    for key in ("sbom_digest", "provenance_digest"):
        pattern(m["security"][key], DIGEST, key)
    return m
