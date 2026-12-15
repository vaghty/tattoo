"""Plan reclamation of expired staged archives only. Not a deletion authority."""
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from pathlib import PurePosixPath
import re

SHA = re.compile(r"[0-9a-f]{40}")
DIGEST = re.compile(r"sha256:[0-9a-f]{64}")
ROOT = PurePosixPath("/var/lib/vaghty/releases/transfer-cache")
AGE = timedelta(days=7)
NAMES = {"pre", "post", "scheduled"}


@dataclass(frozen=True)
class Archive:
    path: str
    release: str
    digest: str
    modified_at: datetime
    allocated_bytes: int
    # Positive facts from the trusted inventory adapter, not guesses.
    verified_regular_project_file: bool
    referenced: bool
    last_recoverable_copy: bool


@dataclass(frozen=True)
class Inventory:
    observed_at: datetime
    active: str
    rollback: str
    pinned: tuple[str, ...]
    archives: tuple[Archive, ...]
    complete: bool
    release_committed: bool
    rollback_window_ended: bool


def _utc(value):
    if not isinstance(value, datetime) or value.tzinfo is None or value.utcoffset() != timedelta(0):
        raise ValueError("UTC timestamps required")
    return value


def _sha(value):
    if not isinstance(value, str) or not SHA.fullmatch(value):
        raise ValueError("expected full lowercase commit SHA")
    return value


def plan(inventory: Inventory, *, stage: str, now: datetime) -> dict:
    """Return a dry-run decision; caller must never treat it as an executable list.

    The caller must collect a complete snapshot while holding the host lock.
    This module does not stat paths, verify adapter claims or delete anything.
    """
    now = _utc(now)
    if stage not in NAMES or inventory.complete is not True:
        raise ValueError("unknown stage or incomplete inventory")
    age = now - _utc(inventory.observed_at)
    if not timedelta(0) <= age <= timedelta(seconds=60):
        raise ValueError("inventory stale or from the future")
    if type(inventory.pinned) is not tuple or type(inventory.archives) is not tuple:
        raise ValueError("expected immutable inventory collections")
    if any(type(x) is not bool for x in (inventory.release_committed, inventory.rollback_window_ended)):
        raise ValueError("invalid stage evidence")
    protected = {_sha(x) for x in (inventory.active, inventory.rollback, *inventory.pinned)}
    if inventory.active == inventory.rollback:
        raise ValueError("rollback identity must be distinct")
    seen_paths, digests = set(), set()
    rows = []
    for a in inventory.archives:
        if not isinstance(a, Archive):
            raise ValueError("invalid inventory member")
        _sha(a.release)
        if not isinstance(a.digest, str) or not DIGEST.fullmatch(a.digest):
            raise ValueError("invalid digest")
        expected = str(ROOT / a.release / (a.digest.removeprefix("sha256:") + ".oci.tar"))
        if a.path != expected:
            raise ValueError("path not exactly inside the archive allowlist")
        if a.path in seen_paths or a.digest in digests:
            raise ValueError("duplicate archive path or digest")
        seen_paths.add(a.path)
        digests.add(a.digest)
        if type(a.allocated_bytes) is not int or a.allocated_bytes < 0:
            raise ValueError("invalid allocated byte count")
        if any(type(x) is not bool for x in (a.verified_regular_project_file, a.referenced, a.last_recoverable_copy)):
            raise ValueError("invalid archive evidence")
        file_age = now - _utc(a.modified_at)
        if file_age < timedelta(0):
            raise ValueError("future archive timestamp")
        reason = next((label for blocked, label in (
            (not (inventory.release_committed and inventory.rollback_window_ended), "recovery-window-open"),
            (a.release in protected, "protected-release"),
            (not a.verified_regular_project_file, "file-not-verified"),
            (a.referenced, "referenced"),
            (a.last_recoverable_copy, "last-recoverable-copy"),
            (file_age < AGE, "not-expired"),
        ) if blocked), None)
        rows.append({"path": a.path, "eligible": reason is None, "reason": reason or "expired-unreferenced-archive",
                     "allocated_bytes": a.allocated_bytes})
    rows.sort(key=lambda row: row["path"])
    return {"dry_run": True, "stage": stage, "estimated_eligible_bytes": sum(
        row["allocated_bytes"] for row in rows if row["eligible"]), "archives": rows}
