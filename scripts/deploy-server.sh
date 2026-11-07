#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
export COMPOSE_FILE=compose.yaml:compose.server.yaml
image="${1:?Usage: bash scripts/deploy-server.sh immutable-image-tag}"
mkdir -p .release/backups
exec 9>.release/deploy.lock
flock -n 9 || { echo 'Another release is in progress.' >&2; exit 1; }
docker image inspect "$image" >/dev/null
export APP_IMAGE="$image"
docker compose config --quiet
docker compose up -d --wait postgres redis
bash scripts/backup.sh "$PWD/.release/backups"
bash scripts/release.sh "$image"
docker compose up -d --no-build admin
if python3 -c 'from pathlib import Path; v=dict(l.split("=",1) for l in Path(".env").read_text().splitlines() if "=" in l and not l.lstrip().startswith("#")); raise SystemExit(0 if v.get("VANDAR_API_KEY") else 1)'; then
  docker compose up -d --no-build finance-maintenance
fi
python3 - "$image" <<'PYTHON'
from pathlib import Path
import os,sys
p=Path('.env')
lines=p.read_text().splitlines()
lines=[('APP_IMAGE='+sys.argv[1]) if line.startswith('APP_IMAGE=') else line for line in lines]
tmp=p.with_name('.env.release')
fd=os.open(tmp,os.O_WRONLY|os.O_CREAT|os.O_TRUNC,0o600)
with os.fdopen(fd,'w') as f:f.write('\n'.join(lines)+'\n')
os.replace(tmp,p)
PYTHON
python3 scripts/smoke.py https://vaghty.com
python3 - <<'PYTHON'
import urllib.request
for url in ['https://api.vaghty.com/v1/health','https://api.vaghty.com/v1/ready','https://admin.vaghty.com/','https://www.vaghty.com/']:
 with urllib.request.urlopen(url,timeout=15) as r:
  assert r.status==200,(url,r.status)
  print('PASS',r.status,url)
PYTHON
