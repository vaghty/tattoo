import unittest
from dataclasses import replace
from datetime import datetime, timedelta, timezone
from storage_plan import Archive, Inventory, ROOT, plan

NOW = datetime(2026, 12, 15, tzinfo=timezone.utc)

def archive(release='3'*40, digest='a'*64, **opts):
    args = dict(path=str(ROOT / release / (digest + '.oci.tar')), release=release,
                digest='sha256:'+digest, modified_at=NOW-timedelta(days=8), allocated_bytes=512,
                verified_regular_project_file=True, referenced=False, last_recoverable_copy=False)
    return Archive(**(args | opts))

def inv(*items, **opts):
    return Inventory(**(dict(observed_at=NOW, active='1'*40, rollback='2'*40, pinned=('4'*40,),
                              archives=items, complete=True, release_committed=True,
                              rollback_window_ended=True) | opts))

class PlannerTest(unittest.TestCase):
    def get(self, *items, stage='pre', **opts):
        return plan(inv(*items, **opts), stage=stage, now=NOW)

    def test_expired_archives_deterministic(self):
        a,b = archive(), archive('5'*40, 'b'*64, allocated_bytes=24)
        for stage in ['pre','post','scheduled']:
            self.assertTrue(self.get(a,b,stage=stage)['dry_run'])
            self.assertEqual(self.get(a,b,stage=stage), self.get(b,a,stage=stage))
            self.assertEqual(self.get(a,b,stage=stage)['estimated_eligible_bytes'], 536)

    def test_protect_releases(self):
        for char in '124':
            self.assertEqual(self.get(archive(char*40))['archives'][0]['reason'], 'protected-release')

    def test_protect_file_and_recovery_evidence(self):
        for kwargs,reason in [({'referenced': True}, 'referenced'), ({'last_recoverable_copy': True}, 'last-recoverable-copy'),
                              ({'verified_regular_project_file': False}, 'file-not-verified'),
                              ({'modified_at': NOW-timedelta(days=1)}, 'not-expired')]:
            result = self.get(archive(**kwargs))
            self.assertEqual(result['estimated_eligible_bytes'], 0)
            self.assertEqual(result['archives'][0]['reason'], reason)

    def test_keep_open_window_all_stages(self):
        for stage in ['pre','post','scheduled']:
            for flags in [{'rollback_window_ended':False}, {'release_committed':False}]:
                self.assertEqual(self.get(archive(),stage=stage,**flags)['estimated_eligible_bytes'], 0)

    def test_reject_foreign_paths(self):
        for path in ['/var/lib/docker/volumes/postgres/_data', '/var/lib/vaghty/releases/backups/foo', str(ROOT/'../foo'),
                     str(ROOT).replace('/releases/', '//releases/')]:
            with self.assertRaises(ValueError):
                self.get(archive(path=path))

    def test_reject_bad_evidence(self):
        for a in [archive(allocated_bytes=True), archive(allocated_bytes=-1),
                  archive(verified_regular_project_file='true'), archive(modified_at=NOW+timedelta(days=1))]:
            with self.assertRaises(ValueError):
                self.get(a)
        for flags in [{'complete':False}, {'active':'latest'}, {'rollback':'1'*40},
                      {'observed_at': NOW-timedelta(seconds=61)}, {'observed_at':NOW.replace(tzinfo=None)}]:
            with self.assertRaises(ValueError):
                self.get(archive(), **flags)
        with self.assertRaises(ValueError):
            self.get(archive(), stage='other')

    def test_reject_duplicate_paths_and_digests(self):
        for items in [(archive(), archive()), (archive(), archive('5'*40))]:
            with self.assertRaises(ValueError):
                self.get(*items)

if __name__ == '__main__':
    unittest.main()
