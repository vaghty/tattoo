"""Focused tests for source watching and safe PID-based shutdown."""
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('dev', Path(__file__).with_name('dev.py'))
dev = importlib.util.module_from_spec(spec)
spec.loader.exec_module(dev)


class DevTests(unittest.TestCase):
    def test_watcher_tracks_add_change_delete_and_ignores_binary(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            api = root / 'api'
            api.mkdir()
            with patch.object(dev, 'ROOT', root):
                self.assertEqual(dev.snapshot(), {})
                source = api / 'main.go'
                source.write_text('package main')
                first = dev.snapshot()
                self.assertIn(str(source), first)
                source.write_text('package main\nfunc main() {}')
                self.assertNotEqual(dev.snapshot(), first)
                source.unlink()
                (api / 'server').write_bytes(b'binary')
                self.assertEqual(dev.snapshot(), {})
                (api / 'migration.sql').write_text('SELECT 1;')
                self.assertEqual(len(dev.snapshot()), 1)

    def test_stale_pid_does_not_signal_unrelated_process(self):
        with tempfile.TemporaryDirectory() as directory:
            state = Path(directory)
            record = state / 'backend.json'
            record.write_text(json.dumps({'pid': 123, 'start': 'old'}))
            with patch.object(dev, 'STATE', state), patch.object(dev, 'identity', return_value='new'), patch.object(dev.os, 'kill') as kill:
                dev.stop('backend')
                kill.assert_not_called()
                self.assertFalse(record.exists())

    def test_missing_pid_is_safe(self):
        with tempfile.TemporaryDirectory() as directory:
            with patch.object(dev, 'STATE', Path(directory)), patch.object(dev.os, 'kill') as kill:
                dev.stop('frontend')
                kill.assert_not_called()


if __name__ == '__main__':
    unittest.main()
