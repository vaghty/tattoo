#!/usr/bin/env python3
"""Read-only smoke checks against the exact same origin testers will use."""
import json
import sys
import urllib.error
import urllib.parse
import urllib.request


def check(origin):
    parsed = urllib.parse.urlsplit(origin)
    if parsed.scheme not in ('http', 'https') or not parsed.netloc or parsed.path or parsed.query or parsed.fragment or parsed.username:
        raise ValueError('Provide an exact HTTP(S) origin without a trailing slash')
    checks = [('/', 200), ('/login/', 200), ('/manifest.webmanifest', 200),
              ('/sw.js', 200), ('/offline.html', 200), ('/v1/health', 200),
              ('/v1/ready', 200), ('/v1/not-a-route', 404), ('/.env', 404),
              ('/not-a-route/', 404)]
    for path, expected in checks:
        try:
            response = urllib.request.urlopen(origin + path, timeout=15)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            body = response.read()
            assert response.status == expected, f'{path}: HTTP {response.status}, expected {expected}'
            if path.startswith('/v1/'):
                assert response.headers.get('Cache-Control') == 'no-store', f'{path}: private cache policy'
                data = json.loads(body)
                if path == '/v1/ready':
                    assert data.get('status') == 'ready', 'Dependencies not ready'
                    assert data.get('database', 'ready') == 'ready' and data.get('schema', 'ready') == 'ready', 'Database/schema not ready'
                if path == '/v1/health':
                    assert data == {'status': 'ok'}, 'Process not healthy'
                if expected == 404:
                    assert data['code'] == 'request.not_found', 'API 404 contract'
            elif path == '/manifest.webmanifest':
                manifest = json.loads(body)
                assert manifest['start_url'] == '/' and manifest['display'] == 'standalone'
            elif path in ('/', '/login/'):
                assert b'<html' in body and b'dir="rtl"' in body, 'Missing Persian app shell'
            elif path == '/sw.js':
                assert b'addEventListener' in body and b'/offline.html' in body, 'Missing worker'
            print(f'PASS {expected} {path}')
    print('Same-origin smoke checks passed. This does not test SMS delivery or real devices.')


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Usage: python3 scripts/smoke.py https://your-hostname')
    try:
        check(sys.argv[1])
    except (AssertionError, ValueError, OSError) as error:
        sys.exit(f'FAIL: {error}')
