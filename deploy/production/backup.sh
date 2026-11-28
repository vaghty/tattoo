#!/usr/bin/env bash
# Capture the existing production database without changing the live instance.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."

[[ $# = 1 && "$1" = /* && -d "$1" && ! -L "$1" && -O "$1" && "$(stat -c '%a' -- "$1")" = 700 ]] || {
  printf 'Usage: bash deploy/production/backup.sh /absolute/existing-mode-0700-directory\n' >&2
  exit 2
}
destination="$1"
source deploy/production/backup-crypto.sh

exec 9<> .release/deploy.lock
flock -w 120 9 || { printf 'Another production operation holds the release lock.\n' >&2; exit 1; }
container=vaghty-barbers-postgres-1
source_identity="$(timeout 10s docker inspect --format '{{.State.Running}}|{{index .Config.Labels "com.docker.compose.project"}}|{{range .Mounts}}{{if eq .Destination "/var/lib/postgresql/data"}}{{.Name}}{{end}}{{end}}' "$container")"
[[ "$source_identity" = 'true|vaghty-barbers|vaghty-barbers_postgres' ]] || {
  printf 'Production database container or storage does not match the verified source.\n' >&2
  exit 1
}
# Both releases use the same private admin configuration mount.
app=
for service in api-a api-b app; do
  candidate="vaghty-barbers-$service-1"
  identity="$(timeout 10s docker inspect --format '{{.State.Running}}|{{index .Config.Labels "com.docker.compose.project"}}|{{index .Config.Labels "com.docker.compose.service"}}' "$candidate" 2>/dev/null)" || continue
  if [[ "$identity" = "true|vaghty-barbers|$service" ]]; then
    app="$candidate"
    break
  fi
done
[[ -n "$app" ]] || { echo 'No running production API for configuration backup' >&2; exit 1; }
admin_mount="$(timeout 10s docker inspect --format '{{range .Mounts}}{{if eq .Destination "/run/vaghty-admin"}}{{.Source}}|{{.RW}}{{end}}{{end}}' "$app")"
[[ "$admin_mount" = "$PWD/secrets/admin|false" && -f .env && ! -L .env && -O .env && "$(stat -c '%a' -- .env)" = 600 ]] || {
  printf 'Runtime secret paths or permissions differ from the verified configuration.\n' >&2
  exit 1
}

stamp="$(date -u +%Y%m%dT%H%M%SZ)"
partial="$(mktemp -d "$destination/.backup-${stamp}-XXXXXX")"
files=(database.dump.gpg globals.sql.gpg app-env.gpg admin-config.tar.gpg)
trap 'for file in "${files[@]}" SHA256SUMS; do rm -f -- "$partial/$file"; done; rmdir -- "$partial"' EXIT
timeout 180s docker exec "$container" sh -ec 'exec pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom' |
  backup_gpg --cipher-algo AES256 --compress-algo none --symmetric --output "$partial/database.dump.gpg"
timeout 30s docker exec "$container" sh -ec 'exec pg_dumpall -U "$POSTGRES_USER" --globals-only' |
  backup_gpg --cipher-algo AES256 --symmetric --output "$partial/globals.sql.gpg"
backup_gpg --cipher-algo AES256 --symmetric --output "$partial/app-env.gpg" < .env
timeout 15s docker exec "$app" tar -C /run/vaghty-admin -cf - key database-url bootstrap.json |
  backup_gpg --cipher-algo AES256 --symmetric --output "$partial/admin-config.tar.gpg"

# Drain the rest of the input after pg_restore reads the catalog so GPG
# authenticates the complete stream.
backup_gpg --decrypt "$partial/database.dump.gpg" |
  timeout 30s docker exec -i "$container" sh -ec 'pg_restore --list; cat >/dev/null' > /dev/null
backup_gpg --decrypt "$partial/app-env.gpg" | cmp - .env
admin_entries="$(backup_gpg --decrypt "$partial/admin-config.tar.gpg" | tar -tf -)"
[[ "$admin_entries" = $'key\ndatabase-url\nbootstrap.json' ]] || {
  printf 'Encrypted admin configuration archive is incomplete.\n' >&2
  exit 1
}
(
  cd "$partial"
  sha256sum "${files[@]}" > SHA256SUMS
)
final="$destination/${partial##*/.}"
mv -T -- "$partial" "$final"
trap - EXIT
printf 'Encrypted local backup set saved in %s\n' "$final"
if [[ "$(realpath -- "$destination")" = "$PWD/.release/backups" ]]; then
  mkdir -p -m 700 .release/evidence/backup-drills
  evidence=".release/evidence/backup-drills/${final##*/}"
  bash deploy/production/restore-drill.sh "$final" > "$evidence.log"
  sha256sum < "$final/SHA256SUMS" > "$evidence.verified"
  metrics="$PWD/.release/backup-metrics"
  install -d -m 0755 "$metrics"
  sample="$(mktemp "$metrics/.last-success-XXXXXX")"
  printf 'vaghty_backup_last_verified_timestamp_seconds %s\n' "$(date +%s)" > "$sample"
  chmod 0644 "$sample"
  mv -T -- "$sample" "$metrics/backup.prom"
  python3 deploy/production/retain-backups.py
fi
