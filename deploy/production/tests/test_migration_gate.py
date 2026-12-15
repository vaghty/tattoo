from dataclasses import replace
import unittest

from migration_gate import Migration, MigrationGateError, Witness, approved_pending


class MigrationGateTests(unittest.TestCase):
    def setUp(self):
        self.applied = Migration("001_already_applied.sql", "sha256:" + "1" * 64)
        self.pending = Migration("002_additive.sql", "sha256:" + "2" * 64)
        self.old = "a" * 40
        self.new = "b" * 40
        self.witness = Witness(self.pending, "additive", self.old, self.new, True, True, "fixture")

    def verify(self, *, candidate=None, witnesses=None):
        return approved_pending([self.applied],
                                [self.applied, self.pending] if candidate is None else candidate,
                                [self.witness] if witnesses is None else witnesses,
                                previous_sha=self.old, candidate_sha=self.new)

    def test_exact_approved_addition_and_empty_plan(self):
        self.assertEqual(self.verify(), (self.pending,))
        self.assertEqual(self.verify(candidate=[self.applied], witnesses=[]), ())

    def test_applied_history_drift_and_out_of_order_rejected(self):
        for candidate in [[], [self.pending, self.applied],
                          [replace(self.applied, checksum="sha256:" + "3" * 64), self.pending]]:
            with self.subTest(candidate=candidate), self.assertRaises(MigrationGateError):
                self.verify(candidate=candidate)

    def test_nonautomatic_classes_blocked(self):
        for c in ("blocking", "backfill", "contract", "exceptional"):
            with self.subTest(c=c), self.assertRaisesRegex(MigrationGateError, "Separate"):
                self.verify(witnesses=[replace(self.witness, classification=c)])

    def test_proof_bound_to_checksum_and_both_releases(self):
        for w in [replace(self.witness, previous_verified=False),
                  replace(self.witness, candidate_verified=1),
                  replace(self.witness, previous_sha="f" * 40),
                  replace(self.witness, migration=replace(self.pending, checksum="sha256:" + "4" * 64))]:
            with self.subTest(w=w), self.assertRaisesRegex(MigrationGateError, "exact"):
                self.verify(witnesses=[w])

    def test_missing_duplicate_or_extraneous_witness_rejected(self):
        for witnesses in [[], [self.witness, self.witness],
                          [self.witness, replace(self.witness, migration=self.applied)]]:
            with self.subTest(witnesses=witnesses), self.assertRaises(MigrationGateError):
                self.verify(witnesses=witnesses)
