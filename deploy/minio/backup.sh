#!/usr/bin/env bash
# Run from the production checkout, using its existing encrypted DB backup.
set -Eeuo pipefail
umask 077
[[ $# == 1 && "$1" = /* ]] || { echo "Usage: $0 /absolute/backup-directory" >&2; exit 2; }
source deploy/production/backup-crypto.sh
result="$(bash deploy/production/backup.sh "$1")"
printf '%s\n' "$result"
backup="$(sed -n 's/^Encrypted local backup set saved in //p' <<< "$result")"
[[ "$backup" == "$1"/backup-* && -d "$backup" && ! -L "$backup" ]] || exit 1

exec 9<> .release/deploy.lock
flock -w 120 9
partial="$(mktemp "$backup/.media-XXXXXX")"
trap 'rm -f -- "$partial"' EXIT
api=
for name in vaghty-barbers-api-a-1 vaghty-barbers-api-b-1; do
  health="$(docker inspect --format '{{.State.Health.Status}}' "$name" 2>/dev/null)" || continue
  if [[ "$health" = healthy ]]; then api="$name"; break; fi
done
[[ -n "$api" ]] || { echo 'No healthy production media API for backup' >&2; exit 1; }
timeout 30m docker exec "$api" /app/server media export |
  backup_gpg --yes --cipher-algo AES256 --compress-algo none --symmetric --output "$partial"
# Authenticate the encrypted stream and verify that the archive is readable.
backup_gpg --decrypt "$partial" | tar --ignore-zeros -tf - >/dev/null
mv -T "$partial" "$backup/media.tar.gpg"
(cd "$backup" && sha256sum media.tar.gpg > MEDIA-SHA256SUMS)
printf 'Encrypted media archive saved in %s/media.tar.gpg\n' "$backup"
