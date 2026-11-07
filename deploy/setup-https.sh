#!/usr/bin/env bash
set -euo pipefail
[[ "$EUID" == 0 ]] || { echo 'Run with sudo.' >&2; exit 1; }
cd "$(dirname "$0")/.."
email="${1:-}"
contact=(--register-unsafely-without-email)
if [[ -n "$email" ]]; then
  [[ "$email" == *@* ]] || { echo 'Invalid email address.' >&2; exit 1; }
  contact=(--email "$email")
fi
apt-get update
apt-get install -y certbot
install -m 0755 deploy/certbot-ipv4.py /usr/local/sbin/vaghty-certbot
install -d -m 0755 /var/www/letsencrypt
if [[ -f /etc/nginx/sites-available/vaghty ]]; then
    cp -a /etc/nginx/sites-available/vaghty "/etc/nginx/sites-available/vaghty.backup-$(date -u +%Y%m%dT%H%M%S)"
fi
install -m 0644 deploy/nginx-http.conf /etc/nginx/sites-available/vaghty
ln -sfn /etc/nginx/sites-available/vaghty /etc/nginx/sites-enabled/vaghty
nginx -t
systemctl reload nginx
/usr/local/sbin/vaghty-certbot certonly -v --webroot -w /var/www/letsencrypt --cert-name vaghty.com \
  -d vaghty.com -d api.vaghty.com -d admin.vaghty.com -d www.vaghty.com \
  "${contact[@]}" --agree-tos --non-interactive --keep-until-expiring
install -m 0644 deploy/nginx-https.conf /etc/nginx/sites-available/vaghty
nginx -t
systemctl reload nginx
install -d -m 0755 /etc/letsencrypt/renewal-hooks/deploy
printf '%s\n' '#!/bin/sh' 'nginx -t && systemctl reload nginx' > /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh
chmod 0755 /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh
install -d -m 0755 /etc/systemd/system/certbot.service.d
cat > /etc/systemd/system/certbot.service.d/vaghty-ipv4.conf <<'EOF'
[Service]
ExecStart=
ExecStart=/usr/local/sbin/vaghty-certbot -q renew
EOF
systemctl daemon-reload
systemctl enable --now certbot.timer
/usr/local/sbin/vaghty-certbot renew --dry-run
