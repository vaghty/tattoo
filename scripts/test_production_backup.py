"""Run the production backup orchestration with isolated Docker/GPG fixtures."""

import hashlib
import importlib.util
import io
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
BACKUP = Path("deploy/production/backup.sh")
RETENTION = Path("deploy/production/retain-backups.py")
ENCRYPTED = ["database.dump.gpg", "globals.sql.gpg", "app-env.gpg", "admin-config.tar.gpg"]

DOCKER = r"""#!/usr/bin/env python3
import os
import pathlib
import sys
a = sys.argv[1:]
if a[0] == "inspect":
    fmt, name = a[2:]
    if "var/lib/postgresql/data" in fmt:
        print("true|vaghty-barbers|vaghty-barbers_postgres")
    elif "/run/vaghty-admin" in fmt:
        print(str(pathlib.Path.cwd() / "secrets/admin") + "|false")
    elif "/run/vaghty-media/app" in fmt:
        print("healthy|vaghty-barbers|api-a|false")
    else:
        print("true|vaghty-barbers|api-a")
elif a[0] == "exec":
    command = " ".join(a)
    if "exec psql" in command:
        sys.stdin.buffer.read()
        print(os.environ.get("TEST_OBJECT_ROWS", "f"))
    elif "pg_restore --list" in command:
        sys.stdin.buffer.read()
    elif "pg_dump" in command:
        print("postgres fixture")
    elif "server media export" in command:
        sys.stdout.buffer.write(pathlib.Path("media-fixture.tar").read_bytes())
        sys.exit(int(os.environ.get("TEST_EXPORT_EXIT", "0")))
    elif "tar -C" in command:
        sys.stdout.buffer.write(pathlib.Path("admin-fixture.tar").read_bytes())
    else:
        sys.exit(2)
else:
    sys.exit(3)
"""

CRYPTO = r"""backup_gpg() {
  local output= infile=
  while (( $# )); do
    case "$1" in
      --output) output="$2"; shift ;;
      --cipher-algo|--compress-algo) shift ;;
      --*) ;;
      *) infile="$1" ;;
    esac
    shift
  done
  if [[ -n "$output" ]]; then cat > "$output"; else cat -- "$infile"; fi
}
"""

RESTORE = r"""#!/usr/bin/env bash
set -euo pipefail
[[ -d "$1" && "${1##*/}" = .backup-* ]]
printf 'object_media|%s\n' "${TEST_RESTORED_OBJECT_ROWS:-0}"
"""


def fixture_tar(filename, names):
    with tarfile.open(filename, "w") as archive:
        for name in names:
            content = ("fixture " + name).encode()
            header = tarfile.TarInfo(name)
            header.size = len(content)
            archive.addfile(header, io.BytesIO(content))


class BackupTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name).resolve()
        target = self.root / BACKUP
        target.parent.mkdir(parents=True)
        shutil.copyfile(ROOT / BACKUP, target)
        (target.parent / "backup-crypto.sh").write_text(CRYPTO)
        (target.parent / "restore-drill.sh").write_text(RESTORE)
        (target.parent / "retain-backups.py").write_text(
            "from pathlib import Path\nimport sys\nPath('rotation-called').write_text(sys.argv[1])\n"
        )
        self.backups = self.root / ".release/backups"
        self.backups.mkdir(parents=True, mode=0o700)
        self.metrics = self.root / ".release/backup-metrics"
        (self.root / ".env").touch(mode=0o600)
        bin_dir = self.root / "fake-bin"
        bin_dir.mkdir()
        (bin_dir / "docker").write_text(DOCKER)
        (bin_dir / "docker").chmod(0o700)
        self.env = dict(os.environ, PATH=str(bin_dir) + os.pathsep + os.environ["PATH"])
        fixture_tar(self.root / "admin-fixture.tar", ["key", "database-url", "bootstrap.json"])
        fixture_tar(self.root / "media-fixture.tar", ["object"])

    def run_backup(self, *args, **extra_env):
        return subprocess.run(
            ["bash", str(BACKUP), *args, str(self.backups)],
            cwd=self.root, env=self.env | extra_env, capture_output=True, text=True, timeout=15
        )

    def assert_pair(self):
        pairs = list(self.backups.iterdir())
        self.assertEqual(len(pairs), 1)
        self.assertTrue(pairs[0].name.startswith("backup-"))
        self.assertEqual(set(p.name for p in pairs[0].iterdir()),
                         {*ENCRYPTED, "SHA256SUMS", "media.tar.gpg", "MEDIA-SHA256SUMS"})
        self.assertTrue((self.metrics / "backup-media.prom").is_file())
        self.assertTrue((self.metrics / "backup.prom").is_file())
        self.assertEqual((self.root / "rotation-called").read_text(), "paired")
        evidence = self.root / ".release/evidence/backup-drills"
        self.assertTrue((evidence / (pairs[0].name + ".verified")).is_file())
        self.assertTrue((evidence / (pairs[0].name + ".media-verified")).is_file())

    def test_auto_without_media_preserves_database_only(self):
        result = self.run_backup()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.metrics / "backup.prom").is_file())
        self.assertFalse((self.metrics / "backup-media.prom").exists())
        self.assertEqual((self.root / "rotation-called").read_text(), "database")

    def test_auto_uses_pair_for_existing_objects_even_without_marker(self):
        result = self.run_backup(TEST_OBJECT_ROWS="t")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assert_pair()

    def test_auto_uses_pair_if_dump_contains_first_object(self):
        result = self.run_backup(TEST_RESTORED_OBJECT_ROWS="1")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assert_pair()

    def test_failed_export_never_publishes_set_refreshes_success_or_rotates(self):
        self.metrics.mkdir()
        for name in ("backup.prom", "backup-media.prom"):
            (self.metrics / name).write_text("last known good")
        keep = self.backups / "backup-20261201T000000Z-FIX123"
        keep.mkdir()
        marker = self.root / ".release/media-runtime/runtime.env"
        marker.parent.mkdir()
        marker.touch()
        result = self.run_backup(TEST_EXPORT_EXIT="1")
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(list(self.backups.iterdir()), [keep])
        for name in ("backup.prom", "backup-media.prom"):
            self.assertEqual((self.metrics / name).read_text(), "last known good")
        self.assertIn("vaghty_backup_media_required 1", (self.metrics / "backup-media-mode.prom").read_text())
        self.assertFalse((self.root / "rotation-called").exists())


class RetentionTests(unittest.TestCase):
    def test_pairs_and_db_only_rotate_independently(self):
        spec = importlib.util.spec_from_file_location("retention", ROOT / RETENTION)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            backups = root / "backups"
            backups.mkdir()
            evidence = root / "evidence/backup-drills"
            evidence.mkdir(parents=True)
            (evidence.parent / "backup-retention-enabled").touch()

            def create(day, paired):
                archive = backups / f"backup-202612{day:02d}T010101Z-{'PAIR00' if paired else 'DBONLY'}"
                archive.mkdir()
                manifests = {"SHA256SUMS": (ENCRYPTED, ".verified")}
                if paired:
                    manifests["MEDIA-SHA256SUMS"] = (["media.tar.gpg"], ".media-verified")
                for manifest, (files, extension) in manifests.items():
                    lines = []
                    for name in files:
                        content = name.encode()
                        (archive / name).write_bytes(content)
                        lines.append(f"{hashlib.sha256(content).hexdigest()}  {name}\n")
                    checksum = "".join(lines).encode()
                    (archive / manifest).write_bytes(checksum)
                    checksum_hash = hashlib.sha256(checksum).hexdigest()
                    (evidence / (archive.name + extension)).write_text(checksum_hash + "  -\n")
                return archive

            db_only = [create(day, False) for day in range(1, 5)]
            paired = [create(day, True) for day in range(1, 5)]
            module.rotate(root, "database")
            self.assertFalse(db_only[0].exists())
            self.assertTrue(all(path.exists() for path in db_only[1:] + paired))
            receipt = evidence / (paired[-1].name + ".media-verified")
            usable = receipt.read_text()
            receipt.unlink()
            module.rotate(root, "paired")
            self.assertTrue(all(path.exists() for path in paired))
            receipt.write_text(usable)
            module.rotate(root, "paired")
            self.assertFalse(paired[0].exists())
            self.assertTrue(all(path.exists() for path in db_only[1:] + paired[1:]))


if __name__ == "__main__":
    unittest.main()
