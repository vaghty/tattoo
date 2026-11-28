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
[[ "$(sha256sum "$legacy" | cut -d' ' -f1)" == "$original" ]] || { echo 'Legacy site changed; review before switching.' >&2; exit 1; }
previous="$(readlink -e "$enabled")"
[[ "$previous" == "$legacy" || "$previous" == "$root"/pool.*/site.conf ]] || exit 1
probe() { curl -fsS --noproxy '*' --max-time 5 -o /dev/null "$@"; }
probe -H 'Host: vaghty.com' http://127.0.0.1:8080/v1/ready
probe -H 'Host: admin.vaghty.com' http://127.0.0.1:8081/
nginx -t
install -d -m 0755 "$root"
case "${1:-}" in
  promote)
    [[ "$previous" == "$legacy" ]] || { echo 'Pools already selected.' >&2; exit 1; }
    release="$(mktemp -d "$root/pool.XXXXXX")"
    bash render-upstreams.sh > "$release/upstreams.inc"
    install -m 0644 proxy.inc public-api.inc tls.inc "$release/"
    sed "s|/etc/nginx/vaghty-production/|$release/|g" site.conf > "$release/site.conf"
    cp -p "$legacy" "$release/previous-site.conf"
    target="$release/site.conf"
    ;;
  rollback) target="$legacy" ;;
  *) echo 'Usage: switch-pools.sh promote|rollback' >&2; exit 2 ;;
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
trap - ERR INT TERM
printf 'Active Nginx site: %s\n' "$target"
