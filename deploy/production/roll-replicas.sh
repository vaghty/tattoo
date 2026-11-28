#!/usr/bin/env bash
# Replace one stateless replica at a time using an immutable, matched image pair.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."
[[ $# == 2 ]] || { echo 'Usage: roll-replicas.sh full-SHA release-image-file' >&2; exit 2; }
sha="$1"; output="$2"
[[ "$sha" =~ ^[0-9a-f]{40}$ && "$output" == .release/evidence/candidate/*.env && ! -L "$output" ]] || exit 2
exec 9<> .release/deploy.lock
flock -w 5 9
bash deploy/production/check.sh --read-only
temp="$(mktemp .release/evidence/candidate/.images-XXXXXX)"
trap 'rm -f -- "$temp"' EXIT
for family in app admin; do
  tag="vaghty-barbers:$sha"
  [[ "$family" == app ]] || tag="vaghty-barbers-admin:$sha"
  read -r id label < <(timeout 8 docker image inspect --format '{{.Id}} {{index .Config.Labels "org.opencontainers.image.revision"}}' "$tag")
  [[ "$label" == "$sha" && "$id" =~ ^sha256:[0-9a-f]{64}$ ]] || exit 1
  printf 'PRODUCTION_%s_IMAGE_ID=%s\n' "${family^^}" "${id#sha256:}" >> "$temp"
done
printf 'PRODUCTION_RELEASE_SHA=%s\nPRODUCTION_OTEL_ENDPOINT=http://alloy:4318\nADMIN_MONITORING_ENABLED=true\n' "$sha" >> "$temp"
mv -T -- "$temp" "$output"
compose=(docker compose --env-file .env)
media_runtime=.release/media-runtime/runtime.env
if [[ -f "$media_runtime" ]]; then
  # Read the active object store settings first so the new image pair wins.
  compose+=(--env-file "$media_runtime")
fi
compose+=(--env-file "$output" -f deploy/production/compose.yaml)
if [[ -f "$media_runtime" ]]; then
  compose+=(-f deploy/minio/api-overlay.yaml)
fi
# The original binary starts HTTP via its default command with workers disabled.
if [[ "$sha" == 352f02e3e037fc2f7c6ef056d4963e5d8eea57d6 ]]; then
  compose+=(-f .release/evidence/candidate/legacy-command.yaml)
fi
for service in api-a api-b admin-a admin-b; do
  case "$service" in
    api-a) peer=http://127.0.0.1:18081/v1/ready ;;
    api-b) peer=http://127.0.0.1:18080/v1/ready ;;
    admin-a) peer=http://127.0.0.1:18181/ ;;
    admin-b) peer=http://127.0.0.1:18180/ ;;
  esac
  curl -fsS --max-time 4 --noproxy '*' -o /dev/null "$peer"
  "${compose[@]}" up -d --no-deps --no-build --pull never --wait --wait-timeout 90 "$service"
done
python3 deploy/production/verify-replicas.py
python3 deploy/production/nginx/verify-nginx.py --candidates
