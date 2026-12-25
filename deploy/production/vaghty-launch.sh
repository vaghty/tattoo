#!/usr/bin/env bash
# One-time clean-data activation for the reviewed, locally built release.
# Retains the old database and volumes. No live commercial effects are enabled.
set -Eeuo pipefail
umask 077
ROOT=/home/navid/projects/barbers
SHA=628e03c7cc26b3519dbe2fc7ca2b8b2c5f58ee30
RELEASE_DIR=/home/navid/projects/vaghty-releases/f2e71cbe060c2a923858ef1c7358211ad149a2b9
BACKUP="$ROOT/.release/evidence/promotion-rtTVH0/backup/backup-20261225T132908Z-GL7976"
PG=vaghty-barbers-postgres-1
REDIS=vaghty-barbers-redis-1
APP_IMAGE="vaghty-barbers:$SHA"
ADMIN_IMAGE="vaghty-barbers-admin:$SHA"
STAMP=$(date -u +%Y%m%d%H%M%S)
FRESH="vaghty_launch_$STAMP"
ARCHIVE="vaghty_test_$STAMP"
PHASE=preflight
API=(manual-one manual-two manual-three)
ADMIN=(admin-a admin-b)
EDGES=(vaghty-barbers-ink-edge-a-1 vaghty-barbers-ink-edge-b-1)
OWNERS=(vaghty-owners-worker-1 vaghty-owners-finance-maintenance-1)
OLD=()
for service in "${API[@]}" "${ADMIN[@]}"; do OLD+=("vaghty-barbers-$service-1"); done
cd "$ROOT"
EVIDENCE=$(mktemp -d "$ROOT/.release/evidence/clean-launch-XXXXXX")
exec 9<> .release/deploy.lock
flock -n 9 || { echo 'Another release or backup owns the lock.' >&2; exit 1; }
pg() { docker exec "$PG" sh -ec 'exec psql -XqAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$@"' sh "$@"; }
finish() {
  rc=$?
  if (( rc != 0 )); then
    printf '\nSTOPPED: phase=%s; evidence=%s; fresh=%s; archive=%s\n' "$PHASE" "$EVIDENCE" "$FRESH" "$ARCHIVE" >&2
    if [[ "$PHASE" == fencing || "$PHASE" == archiving ]]; then
      # No replacement service has been created yet. Restore the original name
      # only if it is absent and the archived database is present.
      if [[ $(pg postgres -c "SELECT count(*) FROM pg_database WHERE datname='vaghty'") == 0 ]] &&
         [[ $(pg postgres -c "SELECT count(*) FROM pg_database WHERE datname='$ARCHIVE'") == 1 ]]; then
        pg postgres -c "ALTER DATABASE \"$ARCHIVE\" RENAME TO vaghty" || true
      fi
      if [[ $(pg postgres -c "SELECT oid FROM pg_database WHERE datname='vaghty'") == "${OLD_OID:-invalid}" ]]; then
        docker start "${OLD[@]}" "${EDGES[@]}" "${OWNERS[@]}" >/dev/null || true
        echo 'Attempted to restart original services on the original database; verify health.' >&2
      fi
    fi
    echo 'After database activation, do not restart old binaries or restore a dump over new writes.' >&2
  fi
}
trap finish EXIT

echo '===== VERIFY RELEASE, LIVE TOPOLOGY AND BACKUP ====='
test "$(git -C "$RELEASE_DIR" rev-parse HEAD)" = "$SHA"
test -z "$(git status --porcelain --untracked-files=no)"
test -z "$(git -C "$RELEASE_DIR" status --porcelain --untracked-files=no)"
for image in "$APP_IMAGE" "$ADMIN_IMAGE"; do
  test "$(docker image inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$image")" = "$SHA"
done
test "$(docker image inspect -f '{{.Id}}' "$APP_IMAGE")" = 'sha256:e3c5a8a614289ef269b04950106a307da63f5a3846f3f307f6e74febba440e33'
test "$(docker image inspect -f '{{.Id}}' "$ADMIN_IMAGE")" = 'sha256:fc19b54af3b09df98afc53b5c12e2d815fdfb790638d9d3d740a269c23ab08b7'
bash deploy/production/check.sh --read-only
(cd "$BACKUP" && sha256sum --strict -c SHA256SUMS && sha256sum --strict -c MEDIA-SHA256SUMS)
test -s "$ROOT/.release/evidence/promotion-rtTVH0/restore.log"
for c in "${OLD[@]}" "${EDGES[@]}" "${OWNERS[@]}"; do
  test "$(docker inspect -f '{{.State.Running}}' "$c")" = true
done
for edge in "${EDGES[@]}"; do
  for s in "${API[@]}"; do
    docker exec "$edge" grep -Fq "$s" /etc/nginx/ink.conf
  done
done
test "$(docker exec "$PG" sh -ec 'printf "%s" "$POSTGRES_DB"')" = vaghty
test "$(docker exec "$REDIS" redis-cli -n 1 DBSIZE)" = 0
OLD_OID=$(pg postgres -c "SELECT oid FROM pg_database WHERE datname='vaghty'")
test -n "$OLD_OID"

# Generate private Compose configurations from actual live service settings.
# Never print credentials or use docker compose config without -q.
python3 - "$EVIDENCE" "$ROOT" "$SHA" "$FRESH" <<'PY'
import json, os, re, subprocess, sys
from pathlib import Path
from urllib.parse import urlsplit, urlunsplit
out, root, sha, fresh = sys.argv[1:]
root = Path(root).resolve()
out = Path(out)

def docker(*args):
    return json.loads(subprocess.check_output(['docker', *args], text=True))

def envmap(items):
    return dict(x.split('=', 1) for x in (items or []) if '=' in x)

def escape(value):
    return value.replace('$', '$$')

projects = {'vaghty-barbers': {}, 'vaghty-owners': {}}
networks = {p: {} for p in projects}
ports = {'manual-one': 18260, 'manual-two': 18261, 'manual-three': 18262,
         'admin-a': 18180, 'admin-b': 18181}
# Inspect all live mounts together. Admit only exact reviewed additive
# monitoring changes; report every other conflict in one preflight.
changed = [root / os.fsdecode(x) for x in subprocess.check_output(
    ['git', '-C', str(root), 'diff', '--name-only', '-z', 'HEAD', sha]).split(b'\0') if x]
reviewed = {
    'deploy/monitoring/dashboard.json': (
        'grafana', '/var/lib/grafana/dashboards/vaghty.json',
        '89698efb23a59b7fa4100a5065de6d945c2da783',
        '3cc26eddc96cfaff44dd29e2824c6ad7dbc42718'),
    'deploy/monitoring/alerts.yaml': (
        'prometheus', None,
        '1108875a846c0b32486c337ea27047dc05531b85',
        '89a6080d12c964a5627682794570e0baf6686f47'),
}
blocked = set()
ids = subprocess.check_output(['docker', 'ps', '-q'], text=True).split()
if ids:
    for c in docker('inspect', *ids):
        for m in c.get('Mounts', []):
            if m['Type'] != 'bind': continue
            src = Path(m['Source']).resolve()
            if not src.is_relative_to(root): continue
            affected = [p for p in changed if p == src or src in p.parents]
            if not affected: continue
            rel = str(src.relative_to(root))
            rule = reviewed.get(rel)
            labels = c['Config']['Labels']
            if rule and not m['RW'] and labels.get('com.docker.compose.service') == rule[0] and (rule[1] is None or m['Destination'] == rule[1]) and affected == [src]:
                before = subprocess.check_output(['git','-C',str(root),'rev-parse','HEAD:'+rel],text=True).strip()
                after = subprocess.check_output(['git','-C',str(root),'rev-parse',sha+':'+rel],text=True).strip()
                actual = subprocess.check_output(['git','-C',str(root),'hash-object',str(src)],text=True).strip()
                if (before,after,actual) == (rule[2],rule[3],rule[2]):
                    (out/(src.name+'.before')).write_bytes(src.read_bytes())
                    print('PASS: reviewed additive monitoring update: '+rel)
                    continue
            blocked.add(str(src))
if blocked:
    raise SystemExit('Tracked live bind mount changes; review before launch:\n'+'\n'.join(sorted(blocked)))
print('PASS: all active tracked bind mounts reviewed')

fresh_url = None
for project, names in [('vaghty-barbers', list(ports)), ('vaghty-owners', ['worker'])]:
    for name in names:
        c = docker('inspect', f'{project}-{name}-1')[0]
        cfg, host = c['Config'], c['HostConfig']
        labels = cfg['Labels']
        assert labels['com.docker.compose.project'] == project
        assert labels['com.docker.compose.service'] == name
        is_admin = name.startswith('admin-')
        is_worker = name == 'worker'
        old_image = docker('image', 'inspect', c['Image'])[0]['Config']
        env = envmap(cfg['Env'])
        defaults = envmap(old_image.get('Env'))
        env = {k:v for k,v in env.items() if defaults.get(k) != v}
        if not is_admin:
            assert env['APP_ENV'] == 'production' and env['APP_ORIGIN'] == 'https://vaghty.com'
            db = urlsplit(env['DATABASE_URL'])
            assert db.path == '/vaghty' and db.hostname == 'postgres' and db.username == 'vaghty'
            if name == 'manual-one':
                fresh_url = urlunsplit(db._replace(path='/'+fresh))
            redis = urlsplit(env['REDIS_URL'])
            assert redis.hostname == 'redis' and redis.path in ('', '/0', '/')
            env['REDIS_URL'] = urlunsplit(redis._replace(path='/1'))
            env['APP_WORKERS_ENABLED'] = '1' if is_worker else '0'
            env['ADMIN_ENABLED'] = '0' if is_worker else '1'
            for k in ('PAYMENTS_ENABLED','PRO_SUBSCRIPTION_SALES_ENABLED','PRO_SUBSCRIPTION_24_MONTH_ENABLED',
                      'REFUNDS_ENABLED','PAYOUTS_ENABLED','KYC_ENABLED','SMS_CREDITS_ENABLED','CAMPAIGNS_ENABLED',
                      'FCM_PUSH_ENABLED','TRANSACTIONAL_SMS_ENABLED','BOOKING_SMS_ENABLED','SMS_CALLBACK_ENABLED'):
                env[k] = '0'
            env['PAYMENT_PROVIDER'] = 'none'
            env['FCM_PUSH_NOT_BEFORE_UTC'] = ''
            for k in ('VANDAR_API_KEY','VANDAR_ACCESS_TOKEN','VANDAR_REFRESH_TOKEN','VANDAR_BUSINESS','VANDAR_REFUND_AMOUNT_UNIT'):
                env[k] = ''
            attrs = env.get('OTEL_RESOURCE_ATTRIBUTES', '')
            env['OTEL_RESOURCE_ATTRIBUTES'] = re.sub(r'service\.version=[^,]*', 'service.version='+sha, attrs)
        image = f'vaghty-barbers-admin:{sha}' if is_admin else f'vaghty-barbers:{sha}'
        image_id = docker('image', 'inspect', image)[0]['Id']
        svc = {'image': image_id, 'pull_policy': 'never', 'init': True,
               'read_only': True, 'cap_drop': ['ALL'], 'security_opt': ['no-new-privileges:true'],
               'restart': 'unless-stopped', 'stop_grace_period': '40s',
               'mem_limit': '128m' if is_admin else ('384m' if is_worker else '512m'),
               'cpus': 0.25 if is_admin else (0.5 if is_worker else 0.75),
               'pids_limit': 64 if is_admin else (96 if is_worker else 128),
               'tmpfs': ['/tmp:uid=101,gid=101,mode=1700,size=16m' if is_admin else '/tmp:size=32m,mode=1777'],
               'logging': {'driver':'local','options':{'max-size':'10m','max-file':'3'}},
               'environment': {k:escape(v) for k,v in env.items()}, 'networks': {}}
        for n in c['NetworkSettings']['Networks']:
            key = next((k for k,v in networks[project].items() if v['name']==n), None)
            if key is None:
                key='net'+str(len(networks[project]))
                networks[project][key]={'external':True,'name':n}
            svc['networks'][key]={'aliases':[name]}
        mounts = []
        for m in c['Mounts']:
            assert m['Type'] == 'bind' and not m['RW'], 'Unexpected service storage; refuse to change it'
            mounts.append({'type':'bind','source':m['Source'],'target':m['Destination'],
                           'read_only':True,'bind':{'create_host_path':False}})
        if mounts: svc['volumes']=mounts
        if not is_admin: svc['command']=['/app/server','worker' if is_worker else 'serve']
        if not is_worker:
            assert host['PortBindings']['8080/tcp'] == [{'HostIp':'127.0.0.1','HostPort':str(ports[name])}]
            svc['ports']=[f'127.0.0.1:{ports[name]}:8080']
            svc['healthcheck']={'test':['CMD','wget','-q','-O','/dev/null','http://127.0.0.1:8080/'+('' if is_admin else 'v1/ready')],
                                'interval':'10s','timeout':'4s','retries':5}
        projects[project][name]=svc
assert fresh_url and '\n' not in fresh_url and '\r' not in fresh_url
(out/'migrate.env').write_text('DATABASE_URL='+fresh_url+'\nDB_POOL_MAX_CONNS=1\nGOMAXPROCS=1\n')
for p, services in projects.items():
    (out/(p+'.json')).write_text(json.dumps({'name':p,'services':services,'networks':networks[p]},indent=2))
# Confirm required enrollment fields exist without printing private values.
# The API will still validate the credential file itself at startup.
bootstrap = subprocess.check_output(['docker','exec','vaghty-barbers-manual-one-1','cat','/run/vaghty-admin/bootstrap.json'])
data=json.loads(bootstrap)
assert all(isinstance(data.get(k),str) and data[k] for k in ('username','password','totp_secret','name','operator','reason')), 'Admin bootstrap file is incomplete'
print('PASS: private runtime configuration generated')
PY

MAIN=(docker compose --env-file /dev/null -p vaghty-barbers -f "$EVIDENCE/vaghty-barbers.json")
WORK=(docker compose --env-file /dev/null -p vaghty-owners -f "$EVIDENCE/vaghty-owners.json")
"${MAIN[@]}" config -q
"${WORK[@]}" config -q
# Preserve exact generated runtime configuration in encrypted recovery evidence.
source deploy/production/backup-crypto.sh
tar -C "$EVIDENCE" -cf - vaghty-barbers.json vaghty-owners.json |
  backup_gpg --cipher-algo AES256 --symmetric --output "$EVIDENCE/runtime-config.tar.gpg"
backup_gpg --decrypt "$EVIDENCE/runtime-config.tar.gpg" | tar -tf - >/dev/null

echo '===== PREPARE EMPTY DATABASE (OLD SITE STILL RUNNING) ====='
PHASE=preparing
docker exec "$PG" sh -ec 'exec createdb -U "$POSTGRES_USER" -O "$POSTGRES_USER" -T template0 "$1"' sh "$FRESH"
docker run --rm --pull never --network vaghty-barbers_default --cpus 0.5 --memory 256m \
  --read-only --cap-drop ALL --security-opt no-new-privileges --env-file "$EVIDENCE/migrate.env" \
  "$APP_IMAGE" /app/server migrate
rm -f -- "$EVIDENCE/migrate.env"

# Reapply existing explicit object ACLs, not an unrestricted grant or new role.
# All old migration objects exist in the fresh database; do not copy any data.
docker exec -i "$PG" sh -s -- "$FRESH" <<'SQLACL'
set -eu
umask 077
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --schema-only -Fc -f "$tmp/schema"
pg_restore -l "$tmp/schema" | awk '($4=="ACL" && $6!="DATABASE") || ($4=="DEFAULT" && $5=="ACL")' > "$tmp/acl"
test -s "$tmp/acl"
pg_restore --exit-on-error --single-transaction --use-list="$tmp/acl" -U "$POSTGRES_USER" -d "$1" "$tmp/schema"
SQLACL
pg "$FRESH" -c 'SELECT name,checksum FROM schema_migrations ORDER BY name' | sort > "$EVIDENCE/migrations.actual"
(cd "$RELEASE_DIR"; sha256sum api/migrations/[0-9]*.sql | awk '{sub("api/migrations/","",$2); print $2 "|" $1}' | sort) > "$EVIDENCE/migrations.expected"
diff -u "$EVIDENCE/migrations.expected" "$EVIDENCE/migrations.actual"
test "$(wc -l < "$EVIDENCE/migrations.actual")" -eq 88
test "$(pg "$FRESH" -c 'SELECT count(*) FROM businesses')" = 0
test "$(pg "$FRESH" -c 'SELECT count(*) FROM money_payments')" = 0
test "$(pg "$FRESH" -c "SELECT count(*) FROM pg_roles WHERE rolname='vaghty_admin_runtime' AND NOT rolsuper AND NOT rolbypassrls")" = 1
test "$(pg "$FRESH" -c "SELECT has_table_privilege('vaghty_admin_runtime','admin_staff','INSERT') AND has_table_privilege('vaghty_admin_runtime','appointments','SELECT') AND has_table_privilege('vaghty_admin_runtime','audit_entries','INSERT')")" = t
# Do not deploy into a database role weaker than the currently proven admin boundary.
test "$(pg "$FRESH" -c "SELECT count(*)=10 AND bool_and(c.relrowsecurity AND c.relforcerowsecurity AND NOT pg_has_role('vaghty_admin_runtime',c.relowner,'USAGE')) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname IN ('businesses','providers','customers','appointments','shop_events','sms_notices','sms_notification_events','money_payments','money_outgoing','business_subdomains')")" = t

echo 'PASS: fresh database, all 88 migrations and existing admin privileges'
# No live financial activity should be in flight as cutover begins.
bash deploy/production/check.sh --read-only

echo '===== FENCE OLD OWNERS AND APPLICATION TRAFFIC ====='
PHASE=fencing
docker stop -t 85 "${OWNERS[@]}" >/dev/null
for c in "${OWNERS[@]}"; do
  test "$(docker inspect -f '{{.State.Status}}' "$c")" = exited
  test "$(docker inspect -f '{{.State.ExitCode}}' "$c")" != 137
done
docker stop -t 40 "${EDGES[@]}" "${OLD[@]}" >/dev/null
test "$(pg postgres -c "SELECT count(*) FROM pg_stat_activity WHERE datname='vaghty'")" = 0

echo '===== ACTIVATE EMPTY DATABASE, RETAIN TEST DATABASE ====='
PHASE=archiving
pg postgres -c "ALTER DATABASE vaghty RENAME TO \"$ARCHIVE\""
pg postgres -c "ALTER DATABASE \"$FRESH\" RENAME TO vaghty"
PHASE=activated
pg postgres -c "ALTER DATABASE \"$ARCHIVE\" WITH ALLOW_CONNECTIONS false"
test "$(pg vaghty -c 'SELECT count(*) FROM schema_migrations')" = 88

# Only these stateless service names are recreated. No stateful service or
# network is removed, and the original ingress configuration is unchanged.
echo '===== START NEW API AND ADMIN REPLICAS ====='
PHASE=replacing
"${MAIN[@]}" up -d --no-deps --no-build --pull never --wait --wait-timeout 120 "${API[@]}" "${ADMIN[@]}"
for p in 18260 18261 18262; do
  curl -fsS --noproxy '*' --max-time 8 -H 'Host: vaghty.com' "http://127.0.0.1:$p/v1/ready" | python3 -c 'import json,sys; v=json.load(sys.stdin); assert all(v.get(k)=="ready" for k in ("status","database","schema","cache"))'
done
for p in 18180 18181; do curl -fsS --noproxy '*' --max-time 8 -H 'Host: admin.vaghty.com' -o /dev/null "http://127.0.0.1:$p/"; done

echo '===== START SINGLE NEW WORKER ====='
"${WORK[@]}" up -d --no-deps --no-build --pull never --wait --wait-timeout 90 worker
sleep 5
test "$(docker inspect -f '{{.State.Status}} {{.RestartCount}}' vaghty-owners-worker-1)" = 'running 0'
test "$(docker inspect -f '{{.State.Status}}' vaghty-owners-finance-maintenance-1)" = exited
for c in "${OLD[@]}" vaghty-owners-worker-1; do
  test "$(docker inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$c")" = "$SHA"
done

# Backup/restore checks in this checkout must now use the 88-migration release.
git checkout --detach --no-overwrite-ignore "$SHA"

echo '===== RESTORE EXISTING INGRESS AND VERIFY ORIGIN ====='
PHASE=public
# Re-start nginx so its upstream DNS resolves the newly recreated services.
docker start "${EDGES[@]}" >/dev/null
for p in 18080 18081; do
  curl -fsS --retry 5 --retry-connrefused --retry-delay 2 --noproxy '*' --max-time 8 -H 'Host: vaghty.com' "http://127.0.0.1:$p/v1/ready" >/dev/null
done
bash deploy/production/check.sh --read-only
for host in vaghty.com api.vaghty.com; do
  curl -fsS --noproxy '*' --max-time 8 --resolve "$host:443:127.0.0.1" "https://$host/v1/ready"
  printf '\n'
done
curl -fsS --noproxy '*' --max-time 8 --resolve admin.vaghty.com:443:127.0.0.1 -o /dev/null https://admin.vaghty.com/
PHASE=complete
for host in vaghty.com api.vaghty.com; do
  if curl -fsS --noproxy '*' --max-time 10 -o /dev/null "https://$host/v1/ready"; then
    echo "Public DNS/TLS probe passed: $host"
  else
    echo "WARNING: public DNS/TLS probe failed for $host; verify Cloudflare externally. Origin passed." >&2
  fi
done
printf 'RELEASE_SHA=%s\nARCHIVED_TEST_DB=%s\nRUNTIME_CONFIG=%s\nCOMMERCIAL_SERVICES=disabled\n' "$SHA" "$ARCHIVE" "$EVIDENCE" > "$EVIDENCE/launch-result.txt"
printf '\nCLEAN LAUNCH COMPLETE (public origin smoke passed; commercial activation not performed)\n'
cat "$EVIDENCE/launch-result.txt"
docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}' --filter name=vaghty
free -h
