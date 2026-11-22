#!/usr/bin/env bash
# Promote only backward-compatible migrations. Rollback never reverses schema/data.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/.."
export COMPOSE_FILE=compose.yaml:compose.server.yaml
image="${1:?Usage: bash scripts/deploy-server.sh immutable-image-tag [immutable-admin-image]}"
[[ "$image" =~ ^[a-zA-Z0-9][a-zA-Z0-9._/:@-]+$ && "$image" != *:latest && "$image" != *:local ]] || { echo 'Use an immutable image tag or digest.' >&2; exit 2; }
admin_image="${2:-}"
if [[ -n "$admin_image" ]]; then
  [[ "$admin_image" =~ ^[a-zA-Z0-9][a-zA-Z0-9._/:@-]+$ && "$admin_image" != *:latest && "$admin_image" != *:local ]] || { echo 'Use an immutable admin image.' >&2; exit 2; }
  target_admin_id="$(docker image inspect --format '{{.Id}}' "$admin_image")"
  export ADMIN_IMAGE="$admin_image"
fi
mkdir -p .release/backups
exec 9>.release/deploy.lock
flock -n 9 || { echo 'Another release is in progress.' >&2; exit 1; }
docker image inspect "$image" >/dev/null
previous_container="$(docker compose ps -q app)"
previous_image=""
if [[ -n "$previous_container" ]]; then
  previous_image="$(docker inspect --format '{{.Image}}' "$previous_container")"
fi
if [[ -n "${ROLLBACK_APP_IMAGE:-}" ]]; then
  docker image inspect "$ROLLBACK_APP_IMAGE" >/dev/null
  previous_image="$(docker image inspect --format '{{.Id}}' "$ROLLBACK_APP_IMAGE")"
fi
previous_admin_container="$(docker compose ps -q admin)"
previous_admin_image=""
if [[ -n "$previous_admin_container" ]]; then
  previous_admin_image="$(docker inspect --format '{{.Image}}' "$previous_admin_container")"
fi
maintenance_was_running=0
[[ -z "$(docker compose ps -q finance-maintenance)" ]] || maintenance_was_running=1
runtime_changed=0
env_changed=0
env_backup="$(mktemp .release/.env-before-release-XXXXXX)"
cp .env "$env_backup"
cleanup() { rm -f "$env_backup" .release/current.pending .env.release; }
rollback() {
  local status="$1"
  trap - ERR INT TERM
  set +e
  if [[ "${ROLLBACK_DISABLE_ADMIN:-0}" == 1 ]]; then export ADMIN_ENABLED=0; fi
  if (( runtime_changed )); then
    # Fence candidate workers before restoring the last compatible runtime.
    docker compose stop finance-maintenance
    if [[ -n "$previous_image" ]]; then
      export APP_IMAGE="$previous_image"
      if ! docker compose up -d --no-build --wait --wait-timeout 90 app; then
        echo 'ROLLBACK FAILED: operator intervention is required.' >&2
      fi
      if (( maintenance_was_running )); then
        docker compose up -d --no-build finance-maintenance || echo 'Maintenance rollback needs operator attention.' >&2
      fi
    else
      docker compose stop app
      echo 'Initial deployment failed; candidate stopped, no previous image existed.' >&2
    fi
  fi
  if (( runtime_changed )) && [[ -n "$admin_image" ]]; then
    if [[ -n "$previous_admin_image" ]]; then
      ADMIN_IMAGE="$previous_admin_image" docker compose up -d --no-build admin || echo 'Admin rollback needs operator attention.' >&2
    else
      docker compose stop admin
    fi
  fi
  if (( env_changed )); then
    cp "$env_backup" .env.release && mv .env.release .env
  fi
  if [[ "${ROLLBACK_DISABLE_ADMIN:-0}" == 1 ]]; then
    python3 - <<'PYTHON'
from pathlib import Path
p=Path('.env')
lines=[line for line in p.read_text().splitlines() if not line.startswith('ADMIN_ENABLED=')]
lines.append('ADMIN_ENABLED=0')
p.write_text('\n'.join(lines)+'\n')
PYTHON
  fi
  echo 'Release failed. Promotion markers were not advanced; migrations/data were not reversed.' >&2
  exit "$status"
}
trap cleanup EXIT
trap 'rollback $?' ERR
trap 'rollback 130' INT
trap 'rollback 143' TERM
export APP_IMAGE="$image"
docker compose config --quiet
docker compose up -d --wait postgres redis
bash scripts/backup.sh "$PWD/.release/backups"
# Stop both old worker owners before compatible migrations/candidate startup.
runtime_changed=1
docker compose stop finance-maintenance app
RELEASE_RECORD=0 bash scripts/release.sh "$image"
docker compose up -d --no-build admin
if [[ -n "$admin_image" ]]; then
  admin_container="$(docker compose ps -q admin)"
  running_admin_id="$(docker inspect --format '{{.Image}}' "$admin_container")"
  if [[ "$running_admin_id" != "$target_admin_id" ]]; then
    echo 'Running admin image differs from requested release' >&2
    rollback 1
  fi
fi
maintenance_needed="$maintenance_was_running"
if python3 -c 'from pathlib import Path; v=dict(l.split("=",1) for l in Path(".env").read_text().splitlines() if "=" in l and not l.lstrip().startswith("#")); raise SystemExit(0 if v.get("VANDAR_API_KEY") else 1)'; then
  maintenance_needed=1
fi
if (( maintenance_needed )); then
  docker compose up -d --no-build finance-maintenance
fi
export VAGHTY_SMOKE_IPV4=1
python3 scripts/smoke.py https://vaghty.com
python3 - <<'PYTHON'
from scripts.smoke import open_url
for url in ['https://api.vaghty.com/v1/health','https://api.vaghty.com/v1/ready','https://admin.vaghty.com/','https://www.vaghty.com/']:
    with open_url(url,timeout=15) as r:
        assert r.status==200,(url,r.status)
        print('PASS',r.status,url)
PYTHON
# Promotion files change only after public acceptance. Preserve other secret values.
python3 - "$image" "$admin_image" <<'PYTHON'
from pathlib import Path
import os,sys
p=Path('.env')
lines=p.read_text().splitlines()
found=False
for index,line in enumerate(lines):
    if line.startswith('APP_IMAGE='):
        lines[index]='APP_IMAGE='+sys.argv[1]
        found=True
if not found:
    lines.append('APP_IMAGE='+sys.argv[1])
if sys.argv[2]:
    lines=[line for line in lines if not line.startswith('ADMIN_IMAGE=')]
    lines.append('ADMIN_IMAGE='+sys.argv[2])
fd=os.open('.env.release',os.O_WRONLY|os.O_CREAT|os.O_TRUNC,0o600)
with os.fdopen(fd,'w') as f:
    f.write('\n'.join(lines)+'\n')
    f.flush()
    os.fsync(f.fileno())
PYTHON
env_changed=1
mv .env.release .env
printf '%s\n' "$image" > .release/current.pending
if [[ -n "${ROLLBACK_APP_IMAGE:-}" ]]; then
  printf '%s\n' "$ROLLBACK_APP_IMAGE" > .release/previous
else
  [[ ! -f .release/current ]] || cp .release/current .release/previous
fi
mv .release/current.pending .release/current
trap - ERR INT TERM
printf 'Promoted verified image: %s\n' "$image"
