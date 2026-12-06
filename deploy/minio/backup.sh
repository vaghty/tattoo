#!/usr/bin/env bash
# Explicitly request a database and media backup, even without the runtime marker.
set -Eeuo pipefail
exec bash "$(dirname "$0")/../production/backup.sh" --with-media "$@"
