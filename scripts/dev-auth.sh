#!/usr/bin/env bash
# Explicit isolated local demo/test environment; never sends real SMS.
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose -f compose.test.yaml up -d --wait
if [[ ! -f web/out/login/index.html ]]; then
  (cd web && yarn build)
fi
printf 'Local test login: http://127.0.0.1:18080/login/\n'
printf 'SMS is simulated in this isolated environment; test code is 123456.\n'
exec bash scripts/test-server.sh
