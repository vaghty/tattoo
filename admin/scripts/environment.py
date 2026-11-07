"""Private local-admin setup. No shell evaluation, secret output or app servers."""
import base64
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import stat
import subprocess
from urllib.parse import quote

ROOT = Path(__file__).resolve().parents[2]
KEYS = ('ADMIN_ENABLED', 'ADMIN_ORIGIN', 'ADMIN_ALLOWED_CIDRS', 'ADMIN_KEY_FILE',
        'ADMIN_BOOTSTRAP_USERNAME', 'ADMIN_BOOTSTRAP_PASSWORD', 'ADMIN_BOOTSTRAP_NAME',
        'ADMIN_BOOTSTRAP_OPERATOR', 'ADMIN_BOOTSTRAP_TOTP_SECRET', 'ADMIN_DEV_DATABASE_PASSWORD',
        'ADMIN_DEV_BOOTSTRAP')


def parse(text):
    result = {}
    for line in text.splitlines():
        match = re.match(r'^\s*(?:export\s+)?(ADMIN_[A-Z0-9_]+)\s*=\s*(.*?)\s*$', line)
        if not match or match[1] not in KEYS:
            continue
        key, raw = match.groups()
        if key in result:
            raise ValueError('Duplicate admin configuration variable; check the private .env')
        if raw.startswith('"'):
            try:
                value = json.loads(raw)
            except ValueError:
                raise ValueError('Invalid quoted admin configuration; use literal dotenv values') from None
        elif raw.startswith("'") and raw.endswith("'"):
            value = raw[1:-1]
        else:
            value = raw.split(' #', 1)[0].strip()
        if not isinstance(value, str) or '\n' in value or '\r' in value or '\x00' in value:
            raise ValueError('Admin configuration values must be single-line strings')
        result[key] = value
    return result


def private_file(path):
    info = path.lstat()
    if not stat.S_ISREG(info.st_mode) or info.st_mode & 0o077 or info.st_size > 1024 * 1024:
        raise ValueError('Admin setup requires a private regular .env (mode 0600)')


def read(root=ROOT):
    path = root / '.env'
    if not path.exists():
        return {}
    private_file(path)
    return parse(path.read_text())


def setup(root=ROOT):
    path = root / '.env'
    if path.exists():
        private_file(path)
    # Append only missing ADMIN_* settings, preserving all existing application
    # and vendor credentials byte-for-byte. The file lock serializes setup runs.
    descriptor = os.open(path, os.O_RDWR | os.O_CREAT | os.O_APPEND | os.O_NOFOLLOW, 0o600)
    with os.fdopen(descriptor, 'a+') as output:
        fcntl.flock(output, fcntl.LOCK_EX)
        output.seek(0)
        before = output.read()
        current = parse(before)
        directory = root / 'admin' / 'secrets'
        directory.mkdir(mode=0o700, parents=True, exist_ok=True)
        key_path = Path(current.get('ADMIN_KEY_FILE', 'admin/secrets/admin-key'))
        if not key_path.is_absolute():
            key_path = root / key_path
        if key_path.exists():
            private_file(key_path)
            try:
                if len(base64.b64decode(key_path.read_text().strip(), validate=True)) != 32:
                    raise ValueError()
            except ValueError:
                raise ValueError('Existing admin key is invalid; it was not replaced') from None
        else:
            if 'ADMIN_KEY_FILE' in current:
                raise ValueError('Configured admin key is missing; restore it instead of rotating it')
            with os.fdopen(os.open(key_path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), 'w') as key:
                key.write(base64.b64encode(secrets.token_bytes(32)).decode() + '\n')
        defaults = {
            'ADMIN_DEV_BOOTSTRAP': '1', 'ADMIN_ENABLED': '1',
            'ADMIN_ORIGIN': 'http://localhost:3001',
            'ADMIN_ALLOWED_CIDRS': '127.0.0.1/32,::1/128',
            'ADMIN_KEY_FILE': 'admin/secrets/admin-key',
            'ADMIN_BOOTSTRAP_USERNAME': 'admin',
            'ADMIN_BOOTSTRAP_PASSWORD': secrets.token_urlsafe(24),
            'ADMIN_BOOTSTRAP_TOTP_SECRET': base64.b32encode(secrets.token_bytes(20)).decode(),
            'ADMIN_BOOTSTRAP_NAME': 'مدیر وقتی',
            'ADMIN_BOOTSTRAP_OPERATOR': 'local-founder',
            'ADMIN_DEV_DATABASE_PASSWORD': secrets.token_urlsafe(24),
        }
        additions = {key: value for key, value in defaults.items() if key not in current}
        if additions:
            output.write(('\n' if before and not before.endswith('\n') else '') +
                         '\n# Private local admin credentials; never commit or use in production.\n')
            for key, value in additions.items():
                output.write(f'{key}={json.dumps(value, ensure_ascii=False)}\n')
            output.flush()
            os.fsync(output.fileno())
    return bool(additions)


def load_development(env, root=ROOT):
    values = read(root)
    if values.get('ADMIN_DEV_BOOTSTRAP') != '1' or env.get('FINANCE_PROFILE'):
        return False
    if values.get('ADMIN_ORIGIN') != 'http://localhost:3001':
        raise ValueError('Local admin setup requires http://localhost:3001; use the deployment runbook for other origins')
    for key in KEYS:
        if key in values:
            env.setdefault(key, values[key])
    key = Path(env['ADMIN_KEY_FILE'])
    env['ADMIN_KEY_FILE'] = str(key if key.is_absolute() else root / key)
    env['TRUSTED_PROXY_CIDR'] = '127.0.0.1/32'
    password = env.get('ADMIN_DEV_DATABASE_PASSWORD', '')
    if len(password) < 24 or not re.fullmatch(r'[a-zA-Z0-9_-]+', password):
        raise ValueError('Local admin database credential is missing or invalid')
    env['ADMIN_DATABASE_URL'] = f'postgres://vaghty_admin_dev:{quote(password, safe="")}@127.0.0.1:25432/barbers_test?sslmode=disable'
    return True


def development_role_sql(password):
    if not re.fullmatch(r'[a-zA-Z0-9_-]{24,128}', password):
        raise ValueError('Invalid local admin database credential')
    # The restricted alphabet above makes the only interpolated value safe.
    # Credentials travel through stdin, never process arguments or printed SQL.
    return f"""DO $bootstrap$ BEGIN
IF NOT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='vaghty_admin_dev') THEN
 CREATE ROLE vaghty_admin_dev LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS PASSWORD '{password}';
END IF;
END $bootstrap$;
GRANT CONNECT ON DATABASE barbers_test TO vaghty_admin_dev;
GRANT USAGE ON SCHEMA public TO vaghty_admin_dev;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO vaghty_admin_dev;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO vaghty_admin_dev;
DO $grants$ DECLARE t record; BEGIN
FOR t IN SELECT tablename FROM pg_tables WHERE schemaname='public' AND (left(tablename,6)='admin_' OR tablename='command_results') LOOP
 EXECUTE format('GRANT INSERT, UPDATE ON TABLE public.%I TO vaghty_admin_dev',t.tablename);
END LOOP;
END $grants$;
GRANT INSERT ON audit_entries TO vaghty_admin_dev;
"""


def grant_development_database(compose, env, root=ROOT):
    """One local runtime role; migration owner and production configuration stay intact."""
    sql = development_role_sql(env['ADMIN_DEV_DATABASE_PASSWORD'])
    result = subprocess.run(compose + ['exec', '-T', 'postgres', 'psql', '-U', 'barbers_dev', '-d', 'barbers_test', '-v', 'ON_ERROR_STOP=1'],
                            input=sql, text=True, capture_output=True, cwd=root, timeout=15)
    if result.returncode:
        raise RuntimeError('Local admin database-role setup failed; no credentials were printed')
