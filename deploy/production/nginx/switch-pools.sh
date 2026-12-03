#!/usr/bin/env bash
# Run as the host operator after the candidate tests and local restore pass.
set -Eeuo pipefail
cd "$(dirname "$0")"
[[ $EUID == 0 ]] || { echo 'Host Nginx administration requires sudo.' >&2; exit 1; }
exec 9>/run/lock/vaghty-nginx.lock
flock -n 9 || exit 1
enabled=/etc/nginx/sites-enabled/vaghty
legacy=/etc/nginx/sites-available/vaghty
root=/etc/nginx/vaghty-releases
original=a1a442324292d34f985e94e7fbb89177bf0f0d5f6a0cba7f75e74743b061b799
previous="$(readlink -e "$enabled")"
[[ "$previous" == "$legacy" || "$previous" == "$root"/pool.*/site.conf ]] || exit 1
probe() { curl -fsS --noproxy '*' --max-time 5 -o /dev/null "$@"; }
mode="${1:-}"
case "$mode" in
  promote|rollback)
    [[ "$(sha256sum "$legacy" | cut -d' ' -f1)" == "$original" ]] || { echo 'Legacy site changed; review before switching.' >&2; exit 1; }
    probe -H 'Host: vaghty.com' http://127.0.0.1:8080/v1/ready
    probe -H 'Host: admin.vaghty.com' http://127.0.0.1:8081/
    ;;
  refresh) [[ "$previous" != "$legacy" ]] || { echo 'Refresh requires an active replica pool.' >&2; exit 1; } ;;
  *) echo 'Usage: switch-pools.sh promote|refresh|rollback' >&2; exit 2 ;;
esac
# Keep a previously enabled tenant vhost on ordinary refreshes. Removing it
# intentionally can strand retained-host receipts; follow the rollout runbook.
tenant_mode="${VAGHTY_TENANT_VHOST:-}"
if [[ -z "$tenant_mode" ]]; then
  tenant_mode=0
  if [[ -f "${previous%/*}/tenant-site.conf" && "$previous" != "$legacy" ]]; then tenant_mode=1; fi
fi
[[ "$tenant_mode" == 0 || "$tenant_mode" == 1 ]] || { echo 'VAGHTY_TENANT_VHOST must be 0 or 1.' >&2; exit 2; }
if [[ "$tenant_mode" == 1 && "$mode" != rollback ]]; then
  cert=/etc/letsencrypt/live/vaghty.com/fullchain.pem
  # The exact infrastructure names must keep working, not just the wildcard.
  openssl x509 -in "$cert" -noout -checkend 604800 >/dev/null
  openssl x509 -in "$cert" -noout -ext subjectAltName | tr ',' '\n' | sed 's/^[[:space:]]*//' | grep -Fxq 'DNS:*.vaghty.com' ||
    { echo 'Certificate requires a DNS SAN for *.vaghty.com.' >&2; exit 1; }
  for host in vaghty.com api.vaghty.com admin.vaghty.com www.vaghty.com tenant-certificate-probe.vaghty.com; do
    openssl x509 -in "$cert" -noout -checkhost "$host" | grep -Fxq "Hostname $host does match certificate" ||
      { echo "Certificate does not cover $host." >&2; exit 1; }
  done
fi
nginx -t
install -d -m 0755 "$root"
case "$mode" in
  promote|refresh)
    if [[ "$mode" == promote && "$previous" != "$legacy" ]]; then
      echo 'Pools already selected. Use refresh to update their configuration.' >&2
      exit 1
    fi
    release="$(mktemp -d "$root/pool.XXXXXX")"
    bash render-upstreams.sh > "$release/upstreams.inc"
    install -m 0644 proxy.inc public-api.inc tls.inc "$release/"
    sed "s|/etc/nginx/vaghty-production/|$release/|g" site.conf > "$release/site.conf"
    if [[ "$tenant_mode" == 1 ]]; then
      sed "s|/etc/nginx/vaghty-production/|$release/|g" tenant-site.conf > "$release/tenant-site.conf"
      printf '\ninclude %s/tenant-site.conf;\n' "$release" >> "$release/site.conf"
    fi
    cp -p "$legacy" "$release/previous-site.conf"
    target="$release/site.conf"
    ;;
  rollback) target="$legacy" ;;
esac
switch_to() {
  local tmp
  tmp="$(mktemp -d "$root/link.XXXXXX")"
  ln -s "$1" "$tmp/vaghty"
  mv -Tf "$tmp/vaghty" "$enabled"
  rmdir "$tmp"
}
restore() {
  trap - ERR INT TERM
  switch_to "$previous"
  nginx -t && systemctl reload nginx
  exit 1
}
trap restore ERR INT TERM
switch_to "$target"
nginx -t
systemctl reload nginx
for host in vaghty.com api.vaghty.com; do
  probe --resolve "$host:443:127.0.0.1" "https://$host/v1/ready"
done
probe --resolve admin.vaghty.com:443:127.0.0.1 https://admin.vaghty.com/
if [[ "$tenant_mode" == 1 && "$mode" != rollback ]]; then
  # An intentionally reserved hostname is outside the shop registry. Nginx
  # must terminate TLS and the Go boundary (not a default app shell) must 404.
  host=billing.vaghty.com
  code="$(curl -sS --noproxy '*' --max-time 5 --resolve "$host:443:127.0.0.1" \
    -o /dev/null -w '%{http_code}' "https://$host/")"
  [[ "$code" == 404 ]]
fi
trap - ERR INT TERM
printf 'Active Nginx site: %s\n' "$target"
