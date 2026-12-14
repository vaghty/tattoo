#!/usr/bin/env bash
# Capture the existing production database without changing the live instance.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."

mode=auto
explicit_database=0
case "${1:-}" in
  --with-media) mode=paired; shift ;;
  --database-only) mode=database; explicit_database=1; shift ;;
esac
[[ $# = 1 && "$1" = /* && -d "$1" && ! -L "$1" && -O "$1" && "$(stat -c '%a' -- "$1")" = 700 ]] || {
  printf 'Usage: bash deploy/production/backup.sh [--with-media|--database-only] /absolute/existing-mode-0700-directory\n' >&2
  exit 2
}
destination="$(realpath -- "$1")"
source deploy/production/backup-crypto.sh

exec 9<> .release/deploy.lock
flock -w 120 9 || { printf 'Another production operation holds the release lock.\n' >&2; exit 1; }
container=vaghty-barbers-postgres-1
source_identity="$(timeout 10s docker inspect --format '{{.State.Running}}|{{index .Config.Labels "com.docker.compose.project"}}|{{range .Mounts}}{{if eq .Destination "/var/lib/postgresql/data"}}{{.Name}}{{end}}{{end}}' "$container")"
[[ "$source_identity" = 'true|vaghty-barbers|vaghty-barbers_postgres' ]] || {
  printf 'Production database container or storage does not match the verified source.\n' >&2
  exit 1
}
# Do not rely solely on deployment configuration: older rows may still
# reference the bucket even after the media overlay is disabled.
if [[ "$mode" = auto ]]; then
  if [[ -e .release/media-runtime/runtime.env || -L .release/media-runtime/runtime.env ]]; then
    mode=paired
  else
    object_rows="$(timeout 20s docker exec -i "$container" sh -ec 'exec psql -XqAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<'SQL'
BEGIN READ ONLY;
SELECT CASE WHEN EXISTS (
  SELECT 1 FROM pg_attribute WHERE attrelid = to_regclass('shop_media')
  AND attname = 'object_key' AND NOT attisdropped
) THEN 'SELECT EXISTS (SELECT 1 FROM shop_media WHERE object_key IS NOT NULL)'
  ELSE 'SELECT false' END
\gexec
ROLLBACK;
SQL
)"
    case "$object_rows" in
      t) mode=paired ;;
      f) mode=database ;;
      *) printf 'Could not establish whether the backup requires object media.\n' >&2; exit 1 ;;
    esac
  fi
  publish_mode=1
elif [[ "$mode" = paired ]]; then
  publish_mode=1
fi

standard=0
metrics="$PWD/.release/backup-metrics"
if [[ "$destination" = "$PWD/.release/backups" ]]; then
  standard=1
  install -d -m 0755 "$metrics"
fi
publish_metric() {
  local metric_file="$1" metric_name="$2" metric_value="$3" sample
  sample="$(mktemp "$metrics/.backup-sample-XXXXXX")"
  printf '%s %s\n' "$metric_name" "$metric_value" > "$sample"
  chmod 0644 "$sample"
  mv -T -- "$sample" "$metrics/$metric_file"
}
if [[ "$standard" = 1 && "${publish_mode:-0}" = 1 ]]; then
  media_required=0
  [[ "$mode" != paired ]] || media_required=1
  publish_metric backup-media-mode.prom vaghty_backup_media_required "$media_required"
fi

# Both releases use the same private admin configuration mount.
app=
for service in manual-one manual-two manual-three retry-one retry-two retry-three api-a api-b app; do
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
trap 'for file in "${files[@]}" SHA256SUMS media.tar.gpg MEDIA-SHA256SUMS; do rm -f -- "$partial/$file"; done; rmdir -- "$partial"' EXIT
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
if [[ "$standard" = 1 ]]; then
  mkdir -p -m 700 .release/evidence/backup-drills
  evidence=".release/evidence/backup-drills/${final##*/}"
  bash deploy/production/restore-drill.sh "$partial" > "$evidence.log"
fi
# Catch the first object written between the source preflight and the dump.
if [[ "$standard" = 1 && "$mode" = database && "$explicit_database" = 0 ]]; then
  if grep -qx 'object_media|1' "$evidence.log"; then
    mode=paired
    publish_metric backup-media-mode.prom vaghty_backup_media_required 1
  elif ! grep -qx 'object_media|0' "$evidence.log"; then
    echo 'Restore did not report whether archived rows depend on the media bucket' >&2
    exit 1
  fi
fi

# Keep the release lock from the DB dump through media export and finalization.
# The export verifies each object and includes retained objects needed by the dump.
if [[ "$mode" = paired ]]; then
  media_api=
  for service in manual-one manual-two manual-three retry-one retry-two retry-three api-a api-b app; do
    candidate="vaghty-barbers-$service-1"
    identity="$(timeout 10s docker inspect --format '{{.State.Health.Status}}|{{index .Config.Labels "com.docker.compose.project"}}|{{index .Config.Labels "com.docker.compose.service"}}|{{range .Mounts}}{{if eq .Destination "/run/vaghty-media/app"}}{{.RW}}{{end}}{{end}}' "$candidate" 2>/dev/null)" || continue
    if [[ "$identity" = "healthy|vaghty-barbers|$service|false" ]]; then
      media_api="$candidate"
      break
    fi
  done
  [[ -n "$media_api" ]] || { echo 'No healthy production media API for paired backup' >&2; exit 1; }
  timeout 30m docker exec "$media_api" /app/server media export |
    backup_gpg --cipher-algo AES256 --compress-algo none --symmetric --output "$partial/media.tar.gpg"
  backup_gpg --decrypt "$partial/media.tar.gpg" | tar --ignore-zeros -tf - >/dev/null
  (cd "$partial" && sha256sum media.tar.gpg > MEDIA-SHA256SUMS && sha256sum --strict -c MEDIA-SHA256SUMS >/dev/null)
fi

mv -T -- "$partial" "$final"
trap - EXIT
if [[ "$standard" = 1 ]]; then
  sha256sum < "$final/SHA256SUMS" > "$evidence.verified"
  now="$(date +%s)"
  if [[ "$mode" = paired ]]; then
    sha256sum < "$final/MEDIA-SHA256SUMS" > "$evidence.media-verified"
    publish_metric backup-media.prom vaghty_backup_media_last_verified_timestamp_seconds "$now"
  fi
  publish_metric backup.prom vaghty_backup_last_verified_timestamp_seconds "$now"
  python3 deploy/production/retain-backups.py "$mode"
fi
printf 'Encrypted local backup set saved in %s\n' "$final"
if [[ "$mode" = paired ]]; then
  printf 'Encrypted media archive saved in %s/media.tar.gpg\n' "$final"
fi
