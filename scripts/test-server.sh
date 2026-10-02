#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../api"
# Isolated test-only defaults; never read deployment .env or DATABASE_URL.
export DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable'
export REDIS_URL='redis://127.0.0.1:16379/0'
export ADDR='127.0.0.1:18080'
export STATIC_DIR='../web/out'
export APP_ENV=test APP_ORIGIN=http://127.0.0.1:18080 SMS_PROVIDER=test
export AUTH_KEY_B64=YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=
go build -o /tmp/barbers-e2e-server .
/tmp/barbers-e2e-server migrate
exec /tmp/barbers-e2e-server
