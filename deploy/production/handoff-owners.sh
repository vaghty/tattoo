#!/usr/bin/env bash
# Transfer background ownership after host ingress selects the new pools.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."
[[ $# == 2 && -f "$2" && ! -L "$2" ]] || { echo 'Usage: handoff-owners.sh promote|rollback release-images.env' >&2; exit 2; }
mode="$1"
images="$2"
exec 9<> .release/deploy.lock
flock -n 9 || exit 1
compose=(docker compose -p vaghty-owners --env-file .env --env-file "$images" -f deploy/production/compose.yaml -f deploy/production/owners-network.yaml)
legacy=(vaghty-barbers-app-1 vaghty-barbers-finance-maintenance-1)
new=(vaghty-owners-worker-1 vaghty-owners-finance-maintenance-1)
state() { timeout 10 docker inspect --format '{{.State.Status}}' "$1"; }
stop_owner() {
  local name="$1"
  case "$(state "$name")" in
    exited|created) return ;;
    running) timeout 95 docker stop -t 85 "$name" >/dev/null ;;
    *) echo "Unexpected owner state: $name" >&2; return 1 ;;
  esac
  [[ "$(state "$name")" == exited ]] || return 1
  [[ "$(docker inspect --format '{{.State.ExitCode}}' "$name")" != 137 ]] || { echo "Forced owner shutdown: $name; inspect reconciliation before restart" >&2; return 1; }
}
case "$mode" in
  promote)
    [[ "$(readlink /etc/nginx/sites-enabled/vaghty)" == /etc/nginx/vaghty-releases/pool.*/site.conf ]]
    bash deploy/production/check.sh --read-only
    bash deploy/production/nginx/render-upstreams.sh >/dev/null
    for name in "${legacy[@]}"; do [[ "$(state "$name")" == running ]]; done
    # Create without starting so image, networks and commands are resolved first.
    "${compose[@]}" create --no-recreate --pull never worker finance-maintenance
    expected="$(sed -n 's/^PRODUCTION_RELEASE_SHA=//p' "$images")"
    [[ "$expected" =~ ^[0-9a-f]{40}$ && "$expected" != 352f02e3e037fc2f7c6ef056d4963e5d8eea57d6 ]]
    for name in "${new[@]}"; do
      case "$(state "$name")" in created|exited) ;; *) exit 1 ;; esac
      [[ "$(docker inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$name")" == "$expected" ]]
    done
    for name in "${legacy[@]}"; do stop_owner "$name"; done
    "${compose[@]}" start worker finance-maintenance
    for attempt in 1 2 3; do
      sleep 5
      for name in "${new[@]}"; do
        [[ "$(docker inspect --format '{{.State.Status}} {{.RestartCount}}' "$name")" == 'running 0' ]]
      done
    done
    ;;
  rollback)
    for name in "${new[@]}"; do stop_owner "$name"; done
    for name in "${legacy[@]}"; do timeout 35 docker start "$name" >/dev/null; done
    for attempt in {1..20}; do
      if curl -fsS --max-time 3 --output /dev/null http://127.0.0.1:8080/v1/ready; then exit 0; fi
      sleep 1
    done
    exit 1
    ;;
  *) exit 2 ;;
esac
