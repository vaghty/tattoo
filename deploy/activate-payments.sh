#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
export COMPOSE_FILE=compose.yaml:compose.server.yaml
mkdir -p .release/backups
exec 9>.release/deploy.lock
flock -n 9 || { echo 'Another deployment is running.' >&2; exit 1; }
docker compose --env-file .env.payment config --quiet
docker compose --env-file .env.payment run --rm --no-deps app /app/server money preflight
bash scripts/backup.sh "$PWD/.release/backups"
python3 - <<'PYTHON'
from pathlib import Path
import os,shutil,time
current=Path('.env');candidate=Path('.env.payment')
def read(p):return dict(line.split('=',1) for line in p.read_text().splitlines() if '=' in line and not line.lstrip().startswith('#'))
a,b=read(current),read(candidate)
for key in ('AUTH_KEY_B64','FINANCE_KEY_B64','POSTGRES_PASSWORD','APP_ORIGIN','APP_IMAGE'):
 if a.get(key)!=b.get(key):raise SystemExit('Unexpected candidate change: '+key)
if b.get('PAYMENTS_ENABLED')!='1' or b.get('REFUNDS_ENABLED')!='1' or b.get('PAYMENT_PROVIDER')!='vandar':raise SystemExit('Invalid payment candidate')
backup=Path('.env.before-payment-'+time.strftime('%Y%m%dT%H%M%S'))
shutil.copyfile(current,backup);os.chmod(backup,0o600)
fd=os.open('.env.activate',os.O_WRONLY|os.O_CREAT|os.O_TRUNC,0o600)
with os.fdopen(fd,'w') as f:f.write(candidate.read_text())
os.replace('.env.activate',current)
print('Private production payment configuration installed.')
PYTHON
docker compose up -d --no-build --wait --wait-timeout 90 app
docker compose up -d --no-build finance-maintenance
docker compose exec -T app /app/server money preflight
python3 scripts/smoke.py https://vaghty.com
python3 - <<'PYTHON'
import json,urllib.request
with urllib.request.urlopen('https://api.vaghty.com/v1/ready',timeout=15) as r:
 data=json.load(r)
 assert data['status']=='ready' and data['workers']['money']=='running',data
 print('Public API ready; finance worker running.')
PYTHON
