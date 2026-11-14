#!/usr/bin/env python3
"""Read-only smoke checks against the exact same origin testers will use."""
import json
import os
import socket
import sys
import urllib.error
import urllib.parse
import urllib.request


# This host's IPv6 egress is unreliable. Scope IPv4 selection to release probes;
# keep public hostnames and normal TLS certificate verification intact.
if os.environ.get('VAGHTY_SMOKE_IPV4') == '1':
    _lookup = socket.getaddrinfo
    def _ipv4(host, port, family=0, type=0, proto=0, flags=0):
        return _lookup(host, port, socket.AF_INET, type, proto, flags)
    socket.getaddrinfo = _ipv4


def open_url(url, timeout=15):
    request = urllib.request.Request(url, headers={'User-Agent': 'Vaghty-Release-Check/1.0'})
    return urllib.request.urlopen(request, timeout=timeout)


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
            response = open_url(origin + path, timeout=15)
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
