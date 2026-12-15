from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "controller"))
from journal import FLOW, Journal, JournalError


class JournalTests(unittest.TestCase):
    def setUp(self):
        t = tempfile.TemporaryDirectory()
        self.addCleanup(t.cleanup)
        self.root = Path(t.name)
        self.j = Journal(self.root)
        self.a, self.b = "a" * 40, "b" * 40
        self.j.initialize(self.a, "BLUE", "baseline")

    def go(self, wanted):
        r = self.j.begin(0, "txn", self.b, "fixture")
        for state in FLOW[1:]:
            r = self.j.advance(r.generation, state, "fixture")
            if state == wanted:
                return r
        raise AssertionError(wanted)

    def test_committed_color_and_next_generation(self):
        r = self.go("SUCCEEDED")
        self.assertEqual(self.j.status(), r)
        self.assertEqual(r.expected_live(), (self.b, "GREEN"))
        nxt = self.j.begin(r.generation, "txn-2", "c" * 40, "fixture")
        self.assertEqual(nxt.previous_color, "GREEN")

    def test_pre_promotion_abort(self):
        p = self.go("MIGRATING")
        a = self.j.advance(p.generation, "ABORTING", "migration-failed")
        b = self.j.advance(a.generation, "ABORTED", "origin-healthy")
        self.assertEqual(b.expected_live(), (self.a, "BLUE"))

    def test_promotion_rollback_stays_failed(self):
        p = self.go("PROMOTING")
        with self.assertRaises(JournalError):
            p.expected_live()
        r = self.j.advance(p.generation, "ROLLING_BACK", "failed")
        with self.assertRaises(JournalError):
            self.j.advance(r.generation, "SUCCEEDED", "invalid")
        self.assertEqual(self.j.advance(r.generation, "ROLLED_BACK",
                                       "restored").expected_live(), (self.a, "BLUE"))

    def test_failed_cleanup_cannot_rollback_healthy_release(self):
        p = self.go("CLEANUP_POST")
        with self.assertRaises(JournalError):
            self.j.advance(p.generation, "ROLLING_BACK", "invalid")
        r = self.j.advance(p.generation, "MAINTENANCE_REQUIRED", "cleanup-failed")
        self.assertEqual(r.expected_live(), (self.b, "GREEN"))
        with self.assertRaises(JournalError):
            self.j.begin(r.generation, "new", "c" * 40, "bad")

    def test_stale_and_concurrent_operations(self):
        p = self.go("PREFLIGHT")
        with self.assertRaises(JournalError):
            self.j.advance(0, "CLEANUP_PRE", "stale")
        with self.assertRaises(JournalError):
            self.j.advance(p.generation, "PROMOTING", "skip")
        with self.j._locked():
            with self.assertRaisesRegex(JournalError, "lock is held"):
                Journal(self.root).status()

    def test_interrupted_replace_keeps_old_generation(self):
        old = self.j.status()
        with patch("journal.os.replace", side_effect=OSError("injected")):
            with self.assertRaises(JournalError):
                self.j.begin(0, "txn", self.b, "fixture")
        self.assertEqual(self.j.status(), old)
        self.assertFalse(list(self.root.glob("state.tmp.*")))

    def test_corruption_and_symlink_fail_closed(self):
        p = self.root / "state.json"
        p.write_text('{"version":1,"version":1}')
        with self.assertRaisesRegex(JournalError, "Duplicate"):
            self.j.initialize(self.a, "BLUE", "fixture")
        p.rename(self.root / "previous")
        p.symlink_to(self.root / "previous")
        with self.assertRaises(JournalError):
            self.j.status()

    def test_recovery_required_is_not_startable(self):
        p = self.go("WORKER_HANDOFF")
        r = self.j.advance(p.generation, "RECOVERY_REQUIRED", "owner-uncertain")
        with self.assertRaises(JournalError):
            self.j.begin(r.generation, "new", "c" * 40, "bad")


if __name__ == "__main__":
    unittest.main()
