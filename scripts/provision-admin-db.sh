#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Private role credentials are generated once and never printed or copied into images.
[[ -f secrets/admin-role.sql ]] || { echo 'Private admin role configuration missing.' >&2; exit 1; }
docker compose exec -T postgres sh -c 'exec psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < secrets/admin-role.sql >/dev/null
docker compose exec -T postgres sh -c 'exec psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < api/internal/admin/testdata/production-grants.sql >/dev/null
printf 'Dedicated admin role and explicit grants verified.\n'
