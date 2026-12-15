"""Atomic journal primitive, not a production deployment executor."""
from contextlib import contextmanager, suppress
from dataclasses import asdict, dataclass, fields, replace
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import stat


class JournalError(RuntimeError):
    """Stop until the actual host and durable state can be reconciled."""


FLOW = tuple("""LOCK_ACQUIRED PREFLIGHT CLEANUP_PRE ARTIFACTS_VERIFIED
BACKUP_VERIFIED MIGRATING CANDIDATE_STARTING CANDIDATE_VERIFYING CANDIDATE_READY
PROMOTING WORKER_HANDOFF STABILIZING COMMITTED DRAINING CLEANUP_POST SUCCEEDED""".split())
LEGAL = {a: {b, "RECOVERY_REQUIRED"} for a, b in zip(FLOW, FLOW[1:])}
for state in FLOW[:FLOW.index("PROMOTING")]:
    LEGAL[state].add("ABORTING")
for state in ("PROMOTING", "WORKER_HANDOFF", "STABILIZING"):
    LEGAL[state].add("ROLLING_BACK")
for state in ("COMMITTED", "DRAINING", "CLEANUP_POST"):
    LEGAL[state].add("MAINTENANCE_REQUIRED")
LEGAL["ABORTING"] = {"ABORTED", "RECOVERY_REQUIRED"}
LEGAL["ROLLING_BACK"] = {"ROLLED_BACK", "RECOVERY_REQUIRED"}
STARTABLE = frozenset({"IDLE", "ABORTED", "ROLLED_BACK", "SUCCEEDED"})
COMMITTED = frozenset({"COMMITTED", "DRAINING", "CLEANUP_POST", "SUCCEEDED",
                       "MAINTENANCE_REQUIRED"})
STATES = STARTABLE | COMMITTED | set(LEGAL) | {"RECOVERY_REQUIRED"}
SHA = re.compile(r"[0-9a-f]{40}")
TOKEN = re.compile(r"[A-Za-z0-9][A-Za-z0-9._:-]{0,95}")


@dataclass(frozen=True)
class Record:
    version: int
    generation: int
    transaction: str
    state: str
    previous_sha: str
    candidate_sha: str | None
    previous_color: str
    evidence: str

    def validate(self):
        def match(pattern, value):
            return isinstance(value, str) and pattern.fullmatch(value)
        if not (type(self.version) is int and self.version == 1
                and type(self.generation) is int and 0 <= self.generation < 2**63
                and match(TOKEN, self.transaction) and match(TOKEN, self.evidence)
                and isinstance(self.state, str) and self.state in STATES
                and self.previous_color in ("BLUE", "GREEN")
                and match(SHA, self.previous_sha)
                and ((self.state == "IDLE" and self.candidate_sha is None)
                     or (self.state != "IDLE" and match(SHA, self.candidate_sha)
                         and self.candidate_sha != self.previous_sha))):
            raise JournalError("Invalid journal record")
        return self

    def expected_live(self):
        """Return expected release/color only at an unambiguous checkpoint."""
        if self.state in COMMITTED:
            return self.candidate_sha, ("GREEN" if self.previous_color == "BLUE" else "BLUE")
        if self.state in STARTABLE:
            return self.previous_sha, self.previous_color
        raise JournalError("Unresolved transition; live evidence required")


def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise JournalError("Duplicate journal field")
        result[key] = value
    return result


def private_file(fd):
    inf = os.fstat(fd)
    if (inf.st_uid != os.geteuid() or inf.st_nlink != 1
            or not stat.S_ISREG(inf.st_mode) or stat.S_IMODE(inf.st_mode) != 0o600):
        raise JournalError("Unsafe state or lock file")


class Journal:
    def __init__(self, path: Path):
        self.path = Path(path)

    @contextmanager
    def _locked(self):
        lock = fd = None
        try:
            fd = os.open(self.path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
            info = os.fstat(fd)
            if info.st_uid != os.geteuid() or stat.S_IMODE(info.st_mode) != 0o700:
                raise JournalError("State directory must be owned and mode 0700")
            lock = os.open("deploy.lock", os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW | os.O_NONBLOCK,
                           0o600, dir_fd=fd)
            private_file(lock)
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError as exc:
                raise JournalError("Deploy lock is held") from exc
            yield fd
        except OSError as exc:
            raise JournalError("State I/O failed; reconcile durable state before retrying") from exc
        finally:
            if lock is not None:
                os.close(lock)
            if fd is not None:
                os.close(fd)

    @staticmethod
    def _read(root):
        try:
            fd = os.open("state.json", os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=root)
        except FileNotFoundError:
            return None
        with os.fdopen(fd, "rb") as f:
            private_file(f.fileno())
            raw = f.read(16385)
        if len(raw) > 16384:
            raise JournalError("Oversized journal")
        try:
            value = json.loads(raw, object_pairs_hook=unique)
            if not isinstance(value, dict) or set(value) != {f.name for f in fields(Record)}:
                raise ValueError("Unexpected fields")
            return Record(**value).validate()
        except (ValueError, KeyError, TypeError) as exc:
            raise JournalError("Invalid journal; refusing to replace it") from exc

    @staticmethod
    def _write(root, record):
        raw = json.dumps(asdict(record.validate()), sort_keys=True).encode() + b"\n"
        temp = "state.tmp." + secrets.token_hex(16)
        try:
            fd = os.open(temp, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600, dir_fd=root)
            with os.fdopen(fd, "wb") as file:
                file.write(raw)
                file.flush()
                os.fsync(file.fileno())
            os.replace(temp, "state.json", src_dir_fd=root, dst_dir_fd=root)
            os.fsync(root)
        finally:
            with suppress(FileNotFoundError):
                os.unlink(temp, dir_fd=root)
        return record

    @staticmethod
    def _expected(old, generation):
        if type(generation) is not int or old is None or old.generation != generation:
            raise JournalError("Missing or stale transaction generation")
        return old

    def initialize(self, sha, color, evidence):
        with self._locked() as root:
            if self._read(root) is not None:
                raise JournalError("Journal already exists")
            return self._write(root, Record(1, 0, "bootstrap", "IDLE", sha, None, color, evidence))

    def status(self):
        with self._locked() as root:
            old = self._read(root)
            if old is None:
                raise JournalError("No baseline has been initialized")
            return old

    def begin(self, generation, transaction, candidate_sha, evidence):
        with self._locked() as root:
            old = self._expected(self._read(root), generation)
            if old.state not in STARTABLE or old.transaction == transaction:
                raise JournalError("Release still unresolved or transaction repeated")
            sha, color = old.expected_live()
            return self._write(root, Record(1, generation + 1, transaction,
                                           FLOW[0], sha, candidate_sha, color, evidence))

    def advance(self, generation, target, evidence):
        with self._locked() as root:
            old = self._expected(self._read(root), generation)
            if not isinstance(target, str) or target not in LEGAL.get(old.state, set()):
                raise JournalError("Illegal deployment transition")
            return self._write(root, replace(old, generation=generation + 1,
                                             state=target, evidence=evidence))
