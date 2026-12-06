import importlib.util
import json
from pathlib import Path
import unittest

here = Path(__file__).parent
spec = importlib.util.spec_from_file_location('validate_ledger', here / 'verify-ledger.py')
validator = importlib.util.module_from_spec(spec)
spec.loader.exec_module(validator)

class TestLedger(unittest.TestCase):
    def setUp(self):
        self.plan = (here / 'VAGHTY_ANDROID_AGENT_IMPLEMENTATION_PLAN.md').read_bytes()
        self.ledger = json.loads((here / 'state.json').read_text())

    def test_exact_plan_closes_all_scenario_ranges(self):
        self.assertEqual(len(self.ledger['tasks']), 59)
        self.assertEqual(len(self.ledger['tasks']['Q02']['required_tests']), 30)
        self.assertEqual(validator.validate(self.ledger, self.plan), [])

    def test_range_endpoints_do_not_replace_intermediate_scenarios(self):
        self.ledger['tasks']['Q02']['required_tests'] = ['T01', 'T30']
        self.assertIn('Q02: required scenarios disagree with plan', validator.validate(self.ledger, self.plan))

    def test_missing_dependency_cannot_be_bypassed(self):
        self.ledger['tasks']['A02']['status'] = 'ready'
        self.assertIn('A02: accepted prerequisites missing', validator.validate(self.ledger, self.plan))

    def test_self_review_does_not_accept_a_task(self):
        self.ledger['tasks']['A01'].update(status='accepted', authors=['ARCH-1'], approved_by=['ARCH-1'])
        self.assertIn('A01: absent or self approval', validator.validate(self.ledger, self.plan))

    def test_gate_requires_evidence_and_prerequisite_tasks(self):
        self.ledger['release_gates']['G0']['status'] = 'passed'
        errors = validator.validate(self.ledger, self.plan)
        self.assertIn('G0: missing verification or approval', errors)
        self.assertIn('G0: A01–A05 are not all accepted', errors)

    def test_plan_bytes_must_match(self):
        self.assertIn('plan hash does not match ledger', validator.validate(self.ledger, self.plan + b'x'))

if __name__ == '__main__':
    unittest.main()
