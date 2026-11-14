#!/usr/bin/env bash
# One versioned image contains matching frontend/API. Run on the target host.
set -euo pipefail
cd "$(dirname "$0")/.."
image="${1:?Usage: scripts/release.sh immutable-image-tag [--rollback]}"
mode="${2:-release}"
[[ "$mode" == release || "$mode" == --rollback ]] || { echo 'Unknown release mode' >&2; exit 2; }
[[ "$image" =~ ^[a-zA-Z0-9][a-zA-Z0-9._/:@-]+$ ]] || { echo 'Invalid image reference' >&2; exit 2; }
[[ "$image" != *:latest && "$image" != *:local ]] || { echo 'Use a unique version tag or digest' >&2; exit 2; }
docker image inspect "$image" >/dev/null
target_id="$(docker image inspect --format '{{.Id}}' "$image")"
export APP_IMAGE="$image"
docker compose up -d --wait postgres redis
if [[ "$mode" == release ]]; then
  docker compose run --rm --no-deps app /app/server migrate
  if [[ -f secrets/admin-role.sql ]]; then bash scripts/provision-admin-db.sh; fi
fi
# Rollback restores an image only; it never reverses data or migrations.
docker compose up -d --no-build --wait --wait-timeout 90 app
container="$(docker compose ps -q app)"
running_id="$(docker inspect --format '{{.Image}}' "$container")"
[[ "$running_id" == "$target_id" ]] || { echo 'Running image differs from requested release' >&2; exit 1; }
docker compose exec -T app wget -q -O /dev/null http://127.0.0.1:8080/v1/ready
# The server orchestrator defers these markers until public acceptance succeeds.
case "${RELEASE_RECORD:-1}" in
  1)
    mkdir -p .release
    [[ ! -f .release/current ]] || cp .release/current .release/previous
    printf '%s\n' "$image" > .release/current.pending
    mv .release/current.pending .release/current
    ;;
  0) ;;
  *) echo 'RELEASE_RECORD must be 0 or 1' >&2; exit 2 ;;
esac
printf 'Healthy image: %s\n' "$image"
printf 'Public HTTPS acceptance is still required before promotion.\n'
