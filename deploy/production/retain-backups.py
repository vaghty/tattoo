"""Rotate known production backups under the release lock held by backup.sh."""

import hashlib
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2] / ".release"
SETS = re.compile(r"backup-\d{8}T\d{6}Z-[a-zA-Z0-9]{6}")
DUMPS = re.compile(r"barbers-\d{8}T\d{6}Z-[a-zA-Z0-9]{6}\.dump")
ENCRYPTED = ["database.dump.gpg", "globals.sql.gpg", "app-env.gpg", "admin-config.tar.gpg"]


def verified(directory, files):
    entries = sorted(directory.iterdir())
    if any(p.is_symlink() or not p.is_file() for p in entries):
        return False
    if {p.name for p in entries} != {*files, "SHA256SUMS"}:
        return False
    checks = []
    for name in files:
        with (directory / name).open("rb") as source:
            checks.append(f"{hashlib.file_digest(source, 'sha256').hexdigest()}  {name}\n")
    return "".join(checks) == (directory / "SHA256SUMS").read_text()


def rotate(root):
    directory = root / "backups"
    checkpoint = root / "evidence" / "backup-retention-enabled"
    if not checkpoint.is_file() or checkpoint.is_symlink():
        print("Retention deferred pending verified cutover and rollback checkpoint.")
        return
    sets = sorted(p for p in directory.iterdir() if SETS.fullmatch(p.name))
    if len(sets) < 3:
        return
    for p in sets:
        if p.is_symlink() or not p.is_dir():
            raise ValueError("Unexpected backup directory type")
        files = ENCRYPTED if (p / ENCRYPTED[0]).exists() else ["database.dump", "globals.sql"]
        if not verified(p, files) or (p in sets[-3:] and files != ENCRYPTED):
            raise ValueError("Backup membership or checksum verification failed")
    for p in sets[-3:]:
        receipt = root / "evidence" / "backup-drills" / (p.name + ".verified")
        if not receipt.exists():
            print("Retention deferred until three encrypted restores have passed.")
            return
        digest = hashlib.sha256((p / "SHA256SUMS").read_bytes()).hexdigest()
        if receipt.read_text() != digest + "  -\n":
            raise ValueError("Backup restore receipt mismatch")
    for p in sets[:-3]:
        p = p.rename(directory / (".retired-" + p.name))
        for member in p.iterdir():
            member.unlink()
        p.rmdir()
    for p in directory.iterdir():
        if DUMPS.fullmatch(p.name) and p.name[8:24] < sets[-3].name[7:23] and p.is_file() and not p.is_symlink():
            p.unlink()


if __name__ == "__main__":
    rotate(ROOT)
