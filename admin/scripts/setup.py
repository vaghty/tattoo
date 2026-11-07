#!/usr/bin/env python3
"""Prepare private default credentials; do not start apps, connect or send SMS."""
from environment import setup

if __name__ == '__main__':
    try:
        changed = setup()
        print('Initial admin configuration created in the private root .env.' if changed else 'Existing admin configuration preserved.')
        print('Read ADMIN_BOOTSTRAP_USERNAME / PASSWORD there. Enroll ADMIN_BOOTSTRAP_TOTP_SECRET in your authenticator.')
        print('Then run make app and open http://localhost:3001. Credentials are never printed.')
    except (ValueError, OSError) as error:
        raise SystemExit(f'Admin setup failed: {error}') from None
