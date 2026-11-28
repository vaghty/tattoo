#!/usr/bin/env bash
# Read-only checks for the existing production deployment.
set -Eeuo pipefail
cd "$(dirname "$0")/../.."
[[ $# = 1 && "$1" = --read-only ]] || {
  printf 'Usage: bash deploy/production/check.sh --read-only\n' >&2
  exit 2
}

postgres=vaghty-barbers-postgres-1
identity="$(timeout 10s docker inspect --format '{{.State.Running}}|{{index .Config.Labels "com.docker.compose.project"}}|{{range .Mounts}}{{if eq .Destination "/var/lib/postgresql/data"}}{{.Name}}{{end}}{{end}}' "$postgres")"
[[ "$identity" = 'true|vaghty-barbers|vaghty-barbers_postgres' ]] || {
  printf 'Production PostgreSQL container or volume differs from inventory.\n' >&2
  exit 1
}

for service in app admin finance-maintenance postgres redis; do
  timeout 10s docker inspect --format '{{.Name}}|{{.State.Status}}|{{.Image}}|{{index .Config.Labels "org.opencontainers.image.revision"}}' "vaghty-barbers-$service-1"
done

database="$(timeout 15s docker exec -i "$postgres" sh -ec 'exec psql -XqAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<'SQL'
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL statement_timeout = '8s';
SET LOCAL lock_timeout = '1s';
SELECT 'postgres', current_setting('server_version'), pg_database_size(current_database()), current_setting('max_connections');
SELECT 'migration', name, checksum FROM schema_migrations ORDER BY name;
-- Operator-approved test refund, identified by the digest of its original ID.
-- A changed state or new vendor reference requires a fresh decision.
WITH unresolved AS (
  SELECT kind='refund' AND amount=50000 AND state='submitting'
         AND NULLIF(external_id,'') IS NULL
         AND encode(sha256(convert_to(id,'UTF8')),'hex')='4ac9ec86e1ffde226ec312f6933fb0240c4a9fe3d3aff3ea1049162b48fa2ada' AS approved_test
  FROM money_outgoing WHERE state IN ('submitting','pending')
)
SELECT 'outgoing_unresolved', count(*) FROM unresolved WHERE approved_test IS NOT TRUE
UNION ALL SELECT 'operator_test_refund', count(*) FROM unresolved WHERE approved_test;
SELECT 'payment_in_flight', count(*) FROM money_payments WHERE state IN ('requesting','verifying');
ROLLBACK;
SQL
)"
expected="$(sha256sum api/migrations/[0-9]*.sql |
  awk '{sub("api/migrations/","",$2); print "migration|" $2 "|" $1}')"
actual="$(printf '%s\n' "$database" | awk '/^migration[|]/')"
if [[ "$expected" != "$actual" ]]; then
  printf 'Production migration ledger differs from this checkout.\n' >&2
  exit 1
fi
printf 'Verified migration checksums: %s\n' "$(printf '%s\n' "$actual" | wc -l)"
printf '%s\n' "$database" | awk '!/^migration[|]/'

for host_path in vaghty.com/v1/ready api.vaghty.com/v1/ready admin.vaghty.com/; do
  host="${host_path%%/*}"
  curl --noproxy '*' --fail --silent --show-error --max-time 8 \
    --resolve "$host:443:127.0.0.1" --output /dev/null "https://$host_path"
  printf 'Origin HTTPS passed: %s\n' "$host_path"
done

if printf '%s\n' "$database" | awk -F'|' '/^(outgoing_unresolved|payment_in_flight)[|]/ && $2>0 { blocked=1 } END { exit !blocked }'; then
  printf 'Handoff gate blocked by unresolved finance activity.\n' >&2
  exit 1
fi
printf 'Read-only checks passed. Cutover requires the remaining release gates.\n'
