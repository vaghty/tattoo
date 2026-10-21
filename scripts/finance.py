#!/usr/bin/env python3
"""Explicit finance profiles. Never print environment values or invoke a shell."""
import os
from pathlib import Path
import shlex
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def environment(profile):
    if profile not in ('simulator', 'live'):
        raise ValueError('profile must be simulator or live')
    values = {}
    for line in (ROOT / '.env').read_text().splitlines():
        line = line.strip()
        if not line or line.startswith('#'):
            continue
        name, separator, value = line.removeprefix('export ').partition('=')
        if not separator or not name.strip().replace('_', '').isalnum():
            raise ValueError('invalid .env assignment')
        parsed = shlex.split(value, comments=True)
        if len(parsed) > 1:
            raise ValueError('quote .env values containing spaces')
        values[name.strip()] = parsed[0] if parsed else ''
    values.update(os.environ)
    db_port, redis_port = ('35432', '36379') if profile == 'simulator' else ('45432', '46379')
    values.update({
        'FINANCE_PROFILE': profile, 'FINANCE_DB_PORT': db_port, 'FINANCE_REDIS_PORT': redis_port,
        'DATABASE_URL': f'postgres://barbers_finance:local-finance-only@127.0.0.1:{db_port}/barbers_test?sslmode=disable',
        'REDIS_URL': f'redis://127.0.0.1:{redis_port}/0',
        'ADDR': '0.0.0.0:18082', 'STATIC_DIR': str(ROOT / 'web/out'),
        'TRUSTED_PROXY_CIDR': '',
    })
    if profile == 'simulator':
        values.update({
            'APP_ENV': 'test', 'SMS_PROVIDER': 'test', 'DEV_ALLOW_NETWORK': '1',
            'APP_ORIGIN': values.get('DEV_ORIGIN', 'http://localhost:3000'),
            'PAYMENT_PROVIDER': 'simulator',
            'AUTH_KEY_B64': 'YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=',
            'PAYMENTS_ENABLED': '1', 'REFUNDS_ENABLED': '1', 'PAYOUTS_ENABLED': '1', 'KYC_ENABLED': '1',
            'CAMPAIGNS_ENABLED': '0', 'SMS_CREDITS_ENABLED': '1',
        })
    else:
        values.update({'APP_ENV': 'development', 'PAYMENT_PROVIDER': 'vandar', 'SMS_PROVIDER': 'kavenegar', 'DEV_ALLOW_NETWORK': '0'})
        values['APP_ORIGIN'] = values.get('FINANCE_ORIGIN', values.get('APP_ORIGIN', ''))
    return values


def main():
    if len(sys.argv) < 3:
        raise ValueError('usage: finance.py simulator|live infra|dev|migrate|preflight|report|simulator-control ID STATE|reconcile KIND ID OPERATOR REASON')
    profile, action, *args = sys.argv[1:]
    env = environment(profile)
    if action == 'infra':
        command = ['docker', 'compose', '-f', str(ROOT / 'compose.finance.yaml'), 'up', '-d', '--wait']
        cwd = ROOT
    elif action == 'dev':
        command = [sys.executable, str(ROOT / 'scripts/dev.py'), 'backend', 'dev']
        cwd = ROOT
    else:
        command = ['go', 'run', '.', 'migrate'] if action == 'migrate' else ['go', 'run', '.', 'money', action, *args]
        cwd = ROOT / 'api'
    return subprocess.call(command, env=env, cwd=cwd)


if __name__ == '__main__':
    try:
        sys.exit(main())
    except (ValueError, OSError):
        # Parser exceptions may contain parts of secret values: never echo them.
        print('Finance command failed; check the profile, command and .env syntax.', file=sys.stderr)
        sys.exit(1)
