#!/usr/bin/env bash
# Recover at most one stateless replica per run, after repeated failed checks.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."
case "${1:-}" in --check-only|--repair) ;; *) exit 2 ;; esac
exec 9<> .release/deploy.lock
flock -n 9 || exit 0
state=.release/watchdog
mkdir -p -m 0700 "$state"
now=$(date +%s)
healthy() {
  local service="$1" port path host=vaghty.com
  case "$service" in
    manual-one) port=18260; path=/v1/ready ;;
    manual-two) port=18261; path=/v1/ready ;;
    manual-three) port=18262; path=/v1/ready ;;
    ink-edge-a|api-a) port=18080; path=/v1/ready ;;
    ink-edge-b|api-b) port=18081; path=/v1/ready ;;
    admin-a) port=18180; path=/ ;;
    admin-b) port=18181; path=/ ;;
    *) return 1 ;;
  esac
  if [[ "$service" == admin-* ]]; then host=admin.vaghty.com; fi
  curl -fsS -H "Host: $host" --noproxy '*' --max-time 3 -o /dev/null "http://127.0.0.1:$port$path"
}
for service in manual-one manual-two manual-three ink-edge-a ink-edge-b api-a api-b admin-a admin-b; do
  name="vaghty-barbers-$service-1"
  # Stopped, absent or intentionally superseded services require an operator.
  identity=$(timeout 5 docker inspect --format '{{index .Config.Labels "com.docker.compose.project"}}|{{index .Config.Labels "com.docker.compose.service"}}|{{.State.Status}}|{{.Id}}' "$name") || continue
  IFS='|' read -r project label status id <<< "$identity"
  [[ "$project" == vaghty-barbers && "$label" == "$service" && "$status" == running && "$id" =~ ^[a-f0-9]{64}$ ]] || continue
  if healthy "$service"; then
    [[ "$1" == --check-only ]] || printf '0\n' > "$state/$id.failures"
    continue
  fi
  echo "Readiness failed: $service" >&2
  [[ "$1" == --repair ]] || exit 1
  count=0
  [[ ! -f "$state/$id.failures" ]] || read -r count < "$state/$id.failures"
  printf '%d\n' "$((count+1))" > "$state/$id.failures"
  (( count+1 >= 3 )) || continue
  peer="${service%-*}-a"
  [[ "$peer" != "$service" ]] || peer="${service%-*}-b"
  case "$service" in
    manual-one) peer=manual-two ;;
    manual-two|manual-three) peer=manual-one ;;
  esac
  healthy "$peer" || continue
  last=0
  [[ ! -f "$state/last-restart" ]] || read -r last < "$state/last-restart"
  (( now-last >= 600 )) || continue
  printf '%s\n' "$now" > "$state/last-restart"
  timeout 60 docker restart -t 40 "$id" > /dev/null
  printf '0\n' > "$state/$id.failures"
  logger -t vaghty-watchdog "Restarted unhealthy $service after three failed checks"
  break
done
