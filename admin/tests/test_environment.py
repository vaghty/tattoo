"""Local setup tests use temporary files and mocked Docker, with no app servers."""
import importlib.util
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('environment', Path(__file__).resolve().parents[1] / 'scripts/environment.py')
environment = importlib.util.module_from_spec(spec)
spec.loader.exec_module(environment)


class EnvironmentTests(unittest.TestCase):
    @unittest.skipUnless(os.environ.get('ADMIN_TEST_DOCKER') == '1', 'requires disposable test database only')
    def test_runtime_role_sql_against_isolated_postgres(self):
        password = 'isolated_admin_runtime_password_2026'
        command = ['docker', 'compose', '-f', str(environment.ROOT / 'compose.test.yaml'), 'exec', '-T', 'postgres', 'psql', '-U', 'barbers_test', '-d', 'barbers_test', '-v', 'ON_ERROR_STOP=1', '-At']
        result = environment.subprocess.run(command, input=environment.development_role_sql(password), text=True, capture_output=True, timeout=15)
        self.assertEqual(result.returncode, 0, 'restricted runtime grants failed')
        query = "SET ROLE vaghty_admin_dev; SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname=current_user; SELECT count(*) FROM admin_staff; SELECT count(*) FROM command_results; INSERT INTO admin_login_attempts(username_key,ip_key) VALUES('\\x01','\\x02');"
        check = environment.subprocess.run(command, input=query, text=True, capture_output=True, timeout=15)
        self.assertEqual(check.returncode, 0, 'runtime cannot use required admin tables')
        self.assertIn('f', check.stdout.splitlines())
        denied = environment.subprocess.run(command, input='SET ROLE vaghty_admin_dev; TRUNCATE admin_staff;', text=True, capture_output=True, timeout=15)
        self.assertNotEqual(denied.returncode, 0)

    def test_setup_preserves_existing_secrets_and_is_idempotent(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            path = root / '.env'
            path.write_text('EXISTING_VENDOR_KEY=private-fixture\n# existing settings\n')
            path.chmod(0o600)
            self.assertTrue(environment.setup(root))
            initial = path.read_text()
            values = environment.read(root)
            self.assertTrue(initial.startswith('EXISTING_VENDOR_KEY=private-fixture\n# existing settings\n'))
            self.assertEqual(values['ADMIN_BOOTSTRAP_USERNAME'], 'admin')
            self.assertGreaterEqual(len(values['ADMIN_BOOTSTRAP_PASSWORD']), 32)
            self.assertEqual(len(values['ADMIN_BOOTSTRAP_TOTP_SECRET']), 32)
            self.assertFalse(environment.setup(root))
            self.assertEqual(path.read_text(), initial)
            key = root / values['ADMIN_KEY_FILE']
            self.assertEqual(key.stat().st_mode & 0o777, 0o600)
            self.assertNotEqual(values['ADMIN_BOOTSTRAP_PASSWORD'], values['ADMIN_DEV_DATABASE_PASSWORD'])
            env = {}
            self.assertTrue(environment.load_development(env, root))
            self.assertEqual(env['ADMIN_ORIGIN'], 'http://localhost:3001')
            self.assertIn('vaghty_admin_dev', env['ADMIN_DATABASE_URL'])
            self.assertNotIn('EXISTING_VENDOR_KEY', env)
            other = {'FINANCE_PROFILE': 'live'}
            self.assertFalse(environment.load_development(other, root))
            self.assertEqual(other, {'FINANCE_PROFILE': 'live'})
            key.unlink()
            with self.assertRaisesRegex(ValueError, 'restore it'):
                environment.setup(root)

    def test_world_readable_file_and_symlink_are_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            path = root / '.env'
            path.write_text('ADMIN_ENABLED=1')
            path.chmod(0o644)
            with self.assertRaisesRegex(ValueError, 'private regular'):
                environment.setup(root)
            path.chmod(0o600)
            target = root / 'target'
            path.rename(target)
            path.symlink_to(target)
            with self.assertRaises(ValueError):
                environment.setup(root)

    def test_docker_password_uses_stdin_and_output_never_reveals_sql(self):
        password = 'Only_a_test_database_password_9283'
        with patch.object(environment.subprocess, 'run') as run:
            run.return_value.returncode = 0
            environment.grant_development_database(['docker', 'compose'], {'ADMIN_DEV_DATABASE_PASSWORD': password})
            args, kwargs = run.call_args
            self.assertNotIn(password, str(args))
            self.assertIn(password, kwargs['input'])
            self.assertIn("tablename='command_results'", kwargs['input'])
            self.assertIn('NOSUPERUSER', kwargs['input'])
            self.assertIn('NOBYPASSRLS', kwargs['input'])
            self.assertTrue(kwargs['capture_output'])
            run.return_value.returncode = 1
            run.return_value.stderr = password
            with self.assertRaisesRegex(RuntimeError, 'no credentials were printed') as caught:
                environment.grant_development_database(['docker', 'compose'], {'ADMIN_DEV_DATABASE_PASSWORD': password})
            self.assertNotIn(password, str(caught.exception))

    def test_dotenv_is_data_not_shell_code(self):
        values = environment.parse('OTHER=$(echo unsafe)\nADMIN_BOOTSTRAP_PASSWORD="literal$(do-not-execute)"\n')
        self.assertEqual(values, {'ADMIN_BOOTSTRAP_PASSWORD': 'literal$(do-not-execute)'})
        with self.assertRaisesRegex(ValueError, 'Duplicate'):
            environment.parse('ADMIN_ENABLED=1\nADMIN_ENABLED=0')
        with self.assertRaises(ValueError):
            environment.parse('ADMIN_BOOTSTRAP_PASSWORD='+json.dumps('bad\nvalue'))


if __name__ == '__main__':
    unittest.main()
