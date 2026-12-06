"""Rotate known production backups under the release lock held by backup.sh."""

import hashlib
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2] / ".release"
SETS = re.compile(r"backup-\d{8}T\d{6}Z-[a-zA-Z0-9]{6}")
DUMPS = re.compile(r"barbers-\d{8}T\d{6}Z-[a-zA-Z0-9]{6}\.dump")
ENCRYPTED = ["database.dump.gpg", "globals.sql.gpg", "app-env.gpg", "admin-config.tar.gpg"]


def verified(directory, files, extra=()):
    entries = sorted(directory.iterdir())
    if any(p.is_symlink() or not p.is_file() for p in entries):
        return False
    if {p.name for p in entries} != {*files, "SHA256SUMS", *extra}:
        return False
    checks = []
    for name in files:
        with (directory / name).open("rb") as source:
            checks.append(f"{hashlib.file_digest(source, 'sha256').hexdigest()}  {name}\n")
    return "".join(checks) == (directory / "SHA256SUMS").read_text()


def digest_line(path):
    with path.open("rb") as source:
        return hashlib.file_digest(source, "sha256").hexdigest()


MEDIA = {"media.tar.gpg", "MEDIA-SHA256SUMS"}


def verified_media(directory):
    archive = directory / "media.tar.gpg"
    checksums = directory / "MEDIA-SHA256SUMS"
    return (all(p.is_file() and not p.is_symlink() for p in (archive, checksums)) and
            checksums.read_text() == digest_line(archive) + "  media.tar.gpg\n")


def rotate(root, mode="database"):
    if mode not in {"database", "paired"}:
        raise ValueError("Invalid backup retention mode")
    directory = root / "backups"
    checkpoint = root / "evidence" / "backup-retention-enabled"
    if not checkpoint.is_file() or checkpoint.is_symlink():
        print("Retention deferred pending verified cutover and rollback checkpoint.")
        return
    sets = []
    for p in sorted(directory.iterdir()):
        if not SETS.fullmatch(p.name):
            continue
        if p.is_symlink() or not p.is_dir():
            raise ValueError("Unexpected backup directory type")
        has_media = any(member.name in MEDIA for member in p.iterdir())
        if has_media == (mode == "paired"):
            sets.append(p)
    if len(sets) < 3:
        return
    for p in sets:
        files = ENCRYPTED if (p / ENCRYPTED[0]).exists() else ["database.dump", "globals.sql"]
        if not verified(p, files, extra=MEDIA if mode == "paired" else ()) or (
            (mode == "paired" and (files != ENCRYPTED or not verified_media(p))) or
            (p in sets[-3:] and files != ENCRYPTED)
        ):
            raise ValueError("Backup membership or checksum verification failed")
    for p in sets[-3:]:
        manifests = [("SHA256SUMS", ".verified")]
        if mode == "paired":
            manifests.append(("MEDIA-SHA256SUMS", ".media-verified"))
        for manifest, suffix in manifests:
            receipt = root / "evidence" / "backup-drills" / (p.name + suffix)
            if receipt.is_symlink() or not receipt.is_file():
                print("Retention deferred until three backups of this type are verified.")
                return
            if receipt.read_text() != digest_line(p / manifest) + "  -\n":
                raise ValueError("Backup verification receipt mismatch")
    for p in sets[:-3]:
        p = p.rename(directory / (".retired-" + p.name))
        for member in p.iterdir():
            member.unlink()
        p.rmdir()
    if mode == "database":
        for p in directory.iterdir():
            if DUMPS.fullmatch(p.name) and p.name[8:24] < sets[-3].name[7:23] and p.is_file() and not p.is_symlink():
                p.unlink()


if __name__ == "__main__":
    rotate(ROOT, *sys.argv[1:])
