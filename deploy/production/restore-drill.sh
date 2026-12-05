#!/usr/bin/env bash
# Rehearse a local backup without restoring onto the production data directory.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/../.."

[[ $# = 1 && -d "$1" && ! -L "$1" && -O "$1" && "$(stat -c '%a' -- "$1")" = 700 ]] || {
  printf 'Usage: bash deploy/production/restore-drill.sh /private/backup-directory\n' >&2
  exit 2
}
backup="$(realpath -- "$1")"
files=(database.dump globals.sql)
if [[ -e "$backup/database.dump.gpg" ]]; then
  source deploy/production/backup-crypto.sh
  files=(database.dump.gpg globals.sql.gpg app-env.gpg admin-config.tar.gpg)
fi
for file in "${files[@]}" SHA256SUMS; do
  [[ -f "$backup/$file" && ! -L "$backup/$file" && -O "$backup/$file" && "$(stat -c '%a' -- "$backup/$file")" = 600 ]] || {
    printf 'Backup set is missing a private regular file.\n' >&2
    exit 1
  }
done

if ! [[ /proc/self/fd/9 -ef .release/deploy.lock ]]; then
  exec 9<> .release/deploy.lock
fi
flock -n 9 || { printf 'Another production operation holds the release lock.\n' >&2; exit 1; }
(
  cd "$backup"
  sha256sum "${files[@]}" | cmp - SHA256SUMS
)

restore_source="$backup"
if [[ "${files[0]}" = database.dump.gpg ]]; then
  [[ "$(stat -f -c '%T' /dev/shm)" = tmpfs ]] || {
    printf 'Encrypted restore requires temporary memory-backed storage.\n' >&2
    exit 1
  }
  restore_source="$(mktemp -d /dev/shm/vaghty-restore-XXXXXX)"
  trap 'rm -f -- "$restore_source/database.dump" "$restore_source/globals.sql"; rmdir -- "$restore_source"' EXIT
  backup_gpg --decrypt --output "$restore_source/database.dump" "$backup/database.dump.gpg"
  backup_gpg --decrypt --output "$restore_source/globals.sql" "$backup/globals.sql.gpg"
  backup_gpg --decrypt "$backup/app-env.gpg" > /dev/null
  backup_gpg --decrypt "$backup/admin-config.tar.gpg" > /dev/null
fi

container_script="$(cat <<'RESTORE'
export PGHOST=/tmp
umask 077
tar -xf - -C /tmp
initdb -D /tmp/pg --auth=trust > /tmp/init.log 2>&1 || { echo 'Isolated initdb failed' >&2; exit 1; }
pg_ctl -D /tmp/pg -o '-c listen_addresses= -k /tmp' -l /tmp/postgres.log -w start >/dev/null
before=$(date +%s)
psql -X -v ON_ERROR_STOP=1 -d postgres -f /tmp/globals.sql > /tmp/globals.log 2>&1 ||
  { echo 'Isolated role restore failed' >&2; exit 1; }
createdb -O vaghty vaghty_restore
pg_restore --exit-on-error --single-transaction -d vaghty_restore /tmp/database.dump > /tmp/restore.log 2>&1 ||
  { echo 'Isolated database restore failed' >&2; exit 1; }
printf 'restore_seconds|%s\n' "$(( $(date +%s) - before ))"
psql -X -qAt -v ON_ERROR_STOP=1 -d vaghty_restore 2>/tmp/checks.log <<'SQL' || { echo 'Restored database integrity checks failed' >&2; exit 1; }
BEGIN READ ONLY;
SET LOCAL statement_timeout = '15s';
DO $check$
BEGIN
  IF (SELECT COALESCE(sum(balance),0) FROM money_accounts) <> 0 OR EXISTS (
    SELECT 1 FROM money_accounts a WHERE a.balance <> COALESCE((
      SELECT sum(CASE WHEN t.credit=a.id THEN t.amount ELSE -t.amount END)
      FROM money_transfers t WHERE t.credit=a.id OR t.debit=a.id
    ),0)
  ) THEN RAISE EXCEPTION 'Unbalanced restored journal'; END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_roles WHERE rolname='vaghty_admin_runtime'
    AND rolcanlogin AND NOT rolsuper AND NOT rolbypassrls
  ) OR NOT has_table_privilege('vaghty_admin_runtime','appointments','SELECT')
    OR NOT has_table_privilege('vaghty_admin_runtime','audit_entries','INSERT')
    OR NOT (SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid='appointments'::regclass)
  THEN RAISE EXCEPTION 'Unexpected restored admin privileges'; END IF;
END
$check$;
SELECT 'integrity', 'ledger-and-admin-role-pass';
SELECT 'counts', jsonb_build_object(
  'appointments',(SELECT count(*) FROM appointments),
  'businesses',(SELECT count(*) FROM businesses),
  'customers',(SELECT count(*) FROM customers),
  'providers',(SELECT count(*) FROM providers),
  'audit_entries',(SELECT count(*) FROM audit_entries),
  'auth_sessions',(SELECT count(*) FROM auth_sessions),
  'admin_staff',(SELECT count(*) FROM admin_staff),
  'admin_sessions',(SELECT count(*) FROM admin_sessions),
  'money_accounts',(SELECT count(*) FROM money_accounts),
  'money_transfers',(SELECT count(*) FROM money_transfers),
  'money_payments',(SELECT count(*) FROM money_payments),
  'money_outgoing',(SELECT count(*) FROM money_outgoing),
  'money_booking_lots',(SELECT count(*) FROM money_booking_lots),
  'money_statement_items',(SELECT count(*) FROM money_statement_items),
  'sms_notification_events',(SELECT count(*) FROM sms_notification_events));
SELECT 'media', count(*), COALESCE(sum(octet_length(data)),0),
       md5(COALESCE(string_agg(md5(data), '' ORDER BY id),''))
FROM shop_media;
SELECT CASE WHEN EXISTS (
  SELECT 1 FROM pg_attribute WHERE attrelid = to_regclass('shop_media')
  AND attname = 'object_key' AND NOT attisdropped
) THEN $sql$SELECT 'object_media', EXISTS (SELECT 1 FROM shop_media WHERE object_key IS NOT NULL)::int$sql$
  ELSE $sql$SELECT 'object_media', 0$sql$ END
\gexec
SELECT 'migration', name, checksum FROM schema_migrations ORDER BY name;
ROLLBACK;
SQL
RESTORE
)"

result="$(tar -C "$restore_source" -cf - database.dump globals.sql | timeout 120s docker run \
  --rm -i --pull never --network none --read-only --user postgres \
  --cap-drop ALL --security-opt no-new-privileges --cpus 0.5 --memory 512m --pids-limit 48 \
  --tmpfs /tmp:rw,nosuid,nodev,mode=1777,size=256m \
  --tmpfs /var/lib/postgresql/data:rw,nosuid,nodev,size=1m \
  --entrypoint sh sha256:3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac \
  -ec "$container_script")"
expected="$(sha256sum api/migrations/[0-9]*.sql |
  awk '{sub("api/migrations/","",$2); print "migration|" $2 "|" $1}')"
actual="$(printf '%s\n' "$result" | awk '/^migration[|]/')"
if [[ "$expected" != "$actual" ]]; then
  printf 'Restored migration ledger differs from this checkout.\n' >&2
  exit 1
fi
if [[ "${files[0]}" = database.dump.gpg ]]; then
  printf 'recovery_material|decryption-pass\n'
fi
printf '%s\n' "$result"
