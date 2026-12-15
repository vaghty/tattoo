"""Plan-only verification of migration identities and trusted compatibility evidence.

Never classifies SQL from keywords or runs migrations. Database inventory and
review evidence must be verified by the caller over independently trusted paths.
"""
from dataclasses import dataclass
import re


class MigrationGateError(ValueError):
    pass


CLASSES = frozenset({"additive", "blocking", "backfill", "contract", "exceptional"})


@dataclass(frozen=True)
class Migration:
    name: str
    checksum: str


@dataclass(frozen=True)
class Witness:
    migration: Migration
    classification: str
    previous_sha: str
    candidate_sha: str
    previous_verified: bool
    candidate_verified: bool
    evidence_id: str


def validate_history(entries):
    if not isinstance(entries, (tuple, list)):
        raise MigrationGateError("Expected ordered migration inventory")
    last = -1
    for m in entries:
        if (not isinstance(m, Migration) or not re.fullmatch(r"\d{3,5}_[a-z0-9_]+\.sql", m.name)
                or not re.fullmatch(r"sha256:[0-9a-f]{64}", m.checksum)):
            raise MigrationGateError("Invalid migration identity")
        number = int(m.name.split("_", 1)[0])
        if number <= last:
            raise MigrationGateError("Non-monotonic or duplicate migration number")
        last = number


def approved_pending(applied, candidate, witnesses, *, previous_sha, candidate_sha):
    """Return exact automatic candidates or fail before executing any SQL."""
    validate_history(applied)
    validate_history(candidate)
    if not all(isinstance(s, str) and re.fullmatch(r"[a-f0-9]{40}", s)
               for s in (previous_sha, candidate_sha)) or previous_sha == candidate_sha:
        raise MigrationGateError("Invalid release pair")
    if len(applied) > len(candidate) or tuple(applied) != tuple(candidate[:len(applied)]):
        raise MigrationGateError("Applied history is not the unchanged candidate prefix")
    pending = tuple(candidate[len(applied):])
    by_name = {}
    for w in witnesses:
        if (not isinstance(w, Witness) or not isinstance(w.migration, Migration)
                or w.classification not in CLASSES or w.migration.name in by_name):
            raise MigrationGateError("Invalid or duplicate compatibility witness")
        by_name[w.migration.name] = w
    if set(by_name) != {m.name for m in pending}:
        raise MigrationGateError("Witness set does not match pending migration set")
    for item in pending:
        w = by_name[item.name]
        if w.classification != "additive":
            raise MigrationGateError(f"Separate operator review required for {item.name}")
        if (w.migration != item or (w.previous_sha, w.candidate_sha) != (previous_sha, candidate_sha)
                or w.previous_verified is not True or w.candidate_verified is not True
                or not isinstance(w.evidence_id, str)
                or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._:-]{0,95}", w.evidence_id)):
            raise MigrationGateError(f"Missing exact two-release compatibility proof for {item.name}")
    return pending
