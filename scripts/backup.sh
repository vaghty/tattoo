#!/usr/bin/env bash
# Consistent PostgreSQL archive, including DB-backed media. No secrets in output.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
destination="${1:?Usage: bash scripts/backup.sh /absolute/private/backup-directory}"
[[ "$destination" = /* ]] || { echo 'Use an absolute backup directory.' >&2; exit 2; }
mkdir -p "$destination"
compose_file="${BACKUP_COMPOSE_FILE:-compose.yaml}"
compose=(docker compose -f "$compose_file")
partial="$(mktemp "$destination/.barbers-XXXXXX")"
trap 'rm -f "$partial"' EXIT
"${compose[@]}" exec -T postgres sh -c 'exec pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom --no-owner --no-acl' > "$partial"
# Reject empty/corrupt archive headers before publishing the local backup.
"${compose[@]}" exec -T postgres pg_restore --list < "$partial" > /dev/null
final="$destination/barbers-$(date -u +%Y%m%dT%H%M%SZ)-${partial##*-}.dump"
mv "$partial" "$final"
printf 'Local database archive verified: %s\n' "$final"
printf 'Copy to encrypted off-host storage and rehearse restore before relying on it. Keep AUTH_KEY_B64 separately in secure escrow.\n'
