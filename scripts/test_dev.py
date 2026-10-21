"""Launcher checks using fake app processes/HTTP; never start application servers."""
from contextlib import nullcontext
import importlib.util
import io
import json
from pathlib import Path
import signal
import subprocess
import tempfile
import threading
import unittest
from unittest.mock import MagicMock, patch

spec = importlib.util.spec_from_file_location('dev', Path(__file__).with_name('dev.py'))
dev = importlib.util.module_from_spec(spec)
spec.loader.exec_module(dev)


class FakeChild:
    def __init__(self, name, stopped):
        self.name = name
        self.returncode = None
        self.stdout = io.StringIO(f'{name} streaming log\n')
        self.stopped = stopped

    def poll(self):
        return self.returncode

    def terminate(self):
        self.stopped.append(self.name)
        self.returncode = 0

    def wait(self, timeout=None):
        return self.returncode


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

    def test_duplicate_supervisor_preserves_original_record(self):
        with tempfile.TemporaryDirectory() as directory:
            state = Path(directory)
            with patch.object(dev, 'STATE', state), patch.object(dev, 'check_port'):
                with dev.claim('admin'):
                    record = (state / 'admin.json').read_text()
                    with self.assertRaisesRegex(RuntimeError, 'already running'):
                        with dev.claim('admin'):
                            self.fail('duplicate supervisor acquired the lock')
                    self.assertEqual((state / 'admin.json').read_text(), record)
                self.assertFalse((state / 'admin.json').exists())

    def test_port_conflict_fails_without_signalling_any_process(self):
        with patch.object(dev.socket, 'socket') as socket, patch.object(dev.os, 'kill') as kill:
            socket.return_value.__enter__.return_value.bind.side_effect = OSError('occupied')
            with self.assertRaisesRegex(RuntimeError, 'port 3001.*no existing process was killed'):
                dev.check_port('admin')
            kill.assert_not_called()

    def test_preflight_refuses_existing_individual_app(self):
        with tempfile.TemporaryDirectory() as directory:
            with patch.object(dev, 'STATE', Path(directory)), patch.object(dev, 'check_port'), patch.object(dev.subprocess, 'Popen') as launch:
                with dev.claim('frontend'):
                    with self.assertRaisesRegex(RuntimeError, 'frontend is already running'):
                        dev.preflight()
                launch.assert_not_called()

    def test_admin_command_uses_own_app_and_shared_backend_without_auth_bypass(self):
        env = {'ADMIN_API_ORIGIN': 'http://127.0.0.1:19000'}
        command, directory = dev.frontend_command('admin', env)
        self.assertEqual(directory, dev.ROOT / 'admin')
        self.assertEqual(command, ['yarn', 'dev', '--hostname', '0.0.0.0', '--port', '3001', '--webpack'])
        self.assertEqual(env, {'ADMIN_API_ORIGIN': 'http://127.0.0.1:19000', 'ADMIN_DEV': '1'})
        default = {}
        dev.frontend_command('admin', default)
        self.assertEqual(default['ADMIN_API_ORIGIN'], 'http://127.0.0.1:18082')

    def test_existing_frontend_fixture_configuration_is_preserved(self):
        env = {'NEXT_PUBLIC_PUSH_MODE': 'off'}
        command, directory = dev.frontend_command('frontend', env)
        self.assertEqual(directory, dev.ROOT / 'web')
        self.assertEqual(command[-3:], ['--port', '3000', '--webpack'])
        self.assertEqual(env, {'NEXT_PUBLIC_PUSH_MODE': 'off', 'BARBERS_DEV': '1'})

    def test_sigint_and_sigterm_request_cooperative_shutdown_and_restore_handlers(self):
        for sig in (signal.SIGINT, signal.SIGTERM):
            old = signal.getsignal(sig)
            with dev.shutdown_signals() as stopping:
                self.assertFalse(stopping.is_set())
                signal.getsignal(sig)(sig, None)
                self.assertTrue(stopping.is_set())
            self.assertEqual(signal.getsignal(sig), old)

    def test_readiness_requires_backend_schema_ready_not_just_http_200(self):
        with patch.object(dev.http.client, 'HTTPConnection') as connection:
            response = connection.return_value.getresponse.return_value
            response.status = 200
            response.read.return_value = b'{"status":"not_ready"}'
            self.assertFalse(dev.ready('backend'))
            connection.assert_called_with('127.0.0.1', 18082, timeout=1)
            connection.return_value.request.assert_called_with('GET', '/v1/ready', headers={'Host': '127.0.0.1:18082'})
            response.read.return_value = b'{"status":"ready"}'
            self.assertTrue(dev.ready('backend'))
            response.status = 503
            self.assertFalse(dev.ready('backend'))
            response.status = 200
            response.read.return_value = b'not JSON'
            self.assertFalse(dev.ready('backend'))
            response.read.return_value = b'null'
            self.assertFalse(dev.ready('backend'))
            self.assertTrue(dev.ready('admin'))
            connection.return_value.close.assert_called()

    def test_wait_ready_checks_all_children_and_reports_timeout(self):
        child = FakeChild('backend', [])
        children = [('backend', child, None)]
        with patch.object(dev, 'ready', return_value=False), patch.object(dev.time, 'monotonic', side_effect=[0, 240]):
            with self.assertRaisesRegex(RuntimeError, 'backend was not ready.*DEV_START_TIMEOUT'):
                dev.wait_ready('backend', children, threading.Event(), 240)
        child.returncode = 1
        with patch.object(dev, 'ready') as ready:
            with self.assertRaisesRegex(RuntimeError, 'backend exited with status 1'):
                dev.wait_ready('frontend', children, threading.Event(), 240)
            ready.assert_not_called()

    def test_wait_ready_returns_promptly_after_interrupt(self):
        stopping = threading.Event()
        stopping.set()
        with patch.object(dev, 'ready') as ready:
            self.assertFalse(dev.wait_ready('backend', [], stopping, 240))
            ready.assert_not_called()

    def test_all_apps_start_in_readiness_order_and_stream_then_stop_in_reverse(self):
        self.check_app_lifecycle()

    def test_startup_failure_cleans_only_the_children_started_by_this_invocation(self):
        self.check_app_lifecycle(fail=True)

    def check_app_lifecycle(self, fail=False):
        started, stopped = [], []
        ready_order = []
        stopping = threading.Event()
        output = io.StringIO()
        unrelated = FakeChild('unrelated', stopped)

        def launch(command, **kwargs):
            name = command[-2]
            self.assertEqual(command[-1], 'dev')
            self.assertTrue(kwargs['start_new_session'])
            self.assertEqual(kwargs['stderr'], subprocess.STDOUT)
            self.assertEqual(kwargs['env']['NO_COLOR'], '1')
            self.assertNotIn('FORCE_COLOR', kwargs['env'])
            self.assertEqual(ready_order, started)
            started.append(name)
            return FakeChild(name, stopped)

        def wait(name, children, event, timeout):
            self.assertIs(event, stopping)
            self.assertEqual([item[0] for item in children], started)
            if fail and name == 'frontend':
                raise RuntimeError('frontend readiness failed')
            ready_order.append(name)
            if name == 'admin':
                stopping.set()  # Simulates Ctrl+C after startup, without real apps.
            return True

        with tempfile.TemporaryDirectory() as directory:
            state = Path(directory)
            console = dev.Console(output)
            with patch.object(dev, 'STATE', state), patch.object(dev, 'check_port') as port, patch.object(dev, 'shutdown_signals', return_value=nullcontext(stopping)), patch.object(dev, 'Console', return_value=console), patch.object(dev.subprocess, 'Popen', side_effect=launch), patch.object(dev, 'wait_ready', side_effect=wait):
                if fail:
                    with self.assertRaisesRegex(RuntimeError, 'frontend readiness failed'):
                        dev.run_all()
                else:
                    dev.run_all()
                self.assertEqual([call.args[0] for call in port.call_args_list], ['backend', 'frontend', 'admin'])
            self.assertFalse((state / 'app.json').exists())
        expected = ['backend', 'frontend'] if fail else ['backend', 'frontend', 'admin']
        self.assertEqual(started, expected)
        self.assertEqual(stopped, list(reversed(expected)))
        self.assertIsNone(unrelated.returncode)
        for name in expected:
            self.assertIn(f'{name:8} | {name} streaming log', dev.Console.ANSI.sub('', output.getvalue()))
        if not fail:
            self.assertIn('http://localhost:3001', output.getvalue())
            self.assertIn('All apps ready', output.getvalue())

    def test_preflight_failure_starts_no_processes(self):
        with tempfile.TemporaryDirectory() as directory:
            with patch.object(dev, 'STATE', Path(directory)), patch.object(dev, 'preflight', side_effect=RuntimeError('port 3001 occupied')), patch.object(dev.subprocess, 'Popen') as launch:
                with self.assertRaisesRegex(RuntimeError, 'port 3001 occupied'):
                    dev.run_all()
                launch.assert_not_called()
                self.assertFalse((Path(directory) / 'app.json').exists())

    def test_logs_have_atomic_labels_color_in_terminal_and_plain_redirected_output(self):
        output = io.StringIO()
        with patch.dict(dev.os.environ, {}, clear=True):
            console = dev.Console(output)
            console.write('backend', '\033[31mfirst\033[0m\nsecond')
            self.assertNotIn('\033', output.getvalue())
            for line in output.getvalue().splitlines():
                self.assertRegex(line, r'^\d{2}:\d{2}:\d{2} backend  \| (first|second)$')
        with patch.dict(dev.os.environ, {'FORCE_COLOR': '1'}, clear=True):
            console = dev.Console(io.StringIO())
            console.write('admin', 'ready')
            self.assertIn('\033[1;33madmin', console.stream.getvalue())
        with patch.dict(dev.os.environ, {'NO_COLOR': '', 'FORCE_COLOR': '1'}, clear=True):
            self.assertFalse(dev.Console(io.StringIO()).color)

    def test_shutdown_waits_for_every_owned_supervisor_even_if_one_times_out(self):
        stopped = []
        backend = FakeChild('backend', stopped)
        admin = FakeChild('admin', stopped)
        admin.wait = MagicMock(side_effect=subprocess.TimeoutExpired('admin', 20))
        reader = MagicMock()
        with self.assertRaisesRegex(RuntimeError, 'Shutdown timed out for admin'):
            dev.stop_owned([('backend', backend, reader), ('admin', admin, reader)], dev.Console(io.StringIO()))
        self.assertEqual(stopped, ['admin', 'backend'])
        self.assertEqual(reader.join.call_count, 2)

    def test_invalid_timeout_is_rejected_before_starting_processes(self):
        for value in ('0', '-1', 'nan', 'inf', '1801', 'not a number'):
            with self.subTest(value=value), patch.dict(dev.os.environ, {'DEV_START_TIMEOUT': value}), patch.object(dev.subprocess, 'Popen') as launch:
                with self.assertRaises(ValueError):
                    dev.run_all()
                launch.assert_not_called()

    def test_make_routes_commands_and_rejects_ambiguous_selectors(self):
        for goals, expected in ((['admin', 'dev'], 'admin dev'), (['admin', 'kill'], 'admin kill'),
                                (['app'], 'app dev'), (['app', 'dev'], 'app dev'),
                                (['app', 'kill'], 'app kill'), (['app-kill'], 'app kill')):
            with self.subTest(goals=goals):
                result = subprocess.run(['make', '-n', '-f', str(dev.ROOT / 'Makefile'), *goals], capture_output=True, text=True)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertIn(f'scripts/dev.py" {expected}', result.stdout)
                self.assertEqual(result.stdout.count('scripts/dev.py'), 1)
        result = subprocess.run(['make', '-n', '-f', str(dev.ROOT / 'Makefile'), 'admin', 'frontend', 'dev'], capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Select one app', result.stderr)


if __name__ == '__main__':
    unittest.main()
