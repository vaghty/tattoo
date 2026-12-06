"""Isolated tests for business queue aggregation output (no Docker required)."""
import importlib.util
import unittest
from pathlib import Path
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("collect_metrics", Path(__file__).with_name("collect-metrics.py"))
metrics = importlib.util.module_from_spec(spec)
spec.loader.exec_module(metrics)


class BusinessQueuesTests(unittest.TestCase):
    def test_fixed_labels_and_metrics_in_stable_order(self):
        rows = ("sms_notice|1|7200|2\npayment|1|930|1\noutgoing|0|0|0\n"
                "sms_event|0|0|0\ncampaign_recipient|3|8000|0\n")
        with patch.object(metrics, "docker", return_value=rows) as docker:
            lines = metrics.business_queues()
        self.assertEqual(len(lines), 15)
        self.assertEqual(lines[:3], [
            'vaghty_business_queue_pending{queue="payment"} 1',
            'vaghty_business_queue_oldest_pending_seconds{queue="payment"} 930',
            'vaghty_business_queue_review{queue="payment"} 1',
        ])
        self.assertIn('vaghty_business_queue_review{queue="sms_notice"} 2', lines)
        self.assertIn('vaghty_business_queue_pending{queue="outgoing"} 0', lines)
        self.assertIn("BEGIN READ ONLY;", docker.call_args.kwargs["stdin"])
        self.assertIn("statement_timeout = '2s'", docker.call_args.kwargs["stdin"])

    def test_rejects_bad_or_incomplete_rows(self):
        for rows in ("payment|0|0|0", "unknown|0|0|0", "payment|-1|0|0",
                     "payment|0|0|0\npayment|1|1|1", "payment|x|0|0", "payment|0"):
            with self.subTest(rows=rows), patch.object(metrics, "docker", return_value=rows):
                with self.assertRaises(ValueError):
                    metrics.business_queues()


if __name__ == "__main__":
    unittest.main()
