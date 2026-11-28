#!/usr/bin/env bash
set -Eeuo pipefail

for port in 18080 18081; do
  curl --noproxy '*' --fail --silent --show-error --max-time 5 \
    --header 'Host: vaghty.com' --output /dev/null "http://127.0.0.1:$port/v1/ready"
done
for port in 18180 18181; do
  curl --noproxy '*' --fail --silent --show-error --max-time 5 \
    --header 'Host: admin.vaghty.com' --output /dev/null "http://127.0.0.1:$port/"
done

cat <<'NGINX'
upstream vaghty_api {
    server 127.0.0.1:18080 max_fails=1 fail_timeout=10s;
    server 127.0.0.1:18081 max_fails=1 fail_timeout=10s;
    keepalive 16;
}
upstream vaghty_admin_static {
    server 127.0.0.1:18180 max_fails=1 fail_timeout=10s;
    server 127.0.0.1:18181 max_fails=1 fail_timeout=10s;
    keepalive 8;
}
NGINX
