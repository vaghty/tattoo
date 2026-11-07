#!/usr/bin/env bash
set -euo pipefail
[[ "$EUID" == 0 ]] || { echo 'Run with sudo.' >&2; exit 1; }
python3 - <<'PYTHON'
import json, os, shutil, time
from pathlib import Path
p = Path('/etc/docker/daemon.json')
p.parent.mkdir(exist_ok=True)
config = json.loads(p.read_text()) if p.exists() else {}
if p.exists():
    shutil.copy2(p, str(p) + '.backup-' + time.strftime('%Y%m%dT%H%M%S'))
config['registry-mirrors'] = ['https://focker.ir']
tmp = p.with_suffix('.json.new')
tmp.write_text(json.dumps(config, indent=2) + '\n')
os.chmod(tmp, 0o644)
PYTHON
dockerd --validate --config-file /etc/docker/daemon.json.new
mv /etc/docker/daemon.json.new /etc/docker/daemon.json
systemctl restart docker
docker info --format '{{json .RegistryConfig.Mirrors}}'
