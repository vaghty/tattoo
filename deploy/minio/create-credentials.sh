#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
[[ $# == 1 ]] || { printf 'Usage: %s credential-directory\n' "$0" >&2; exit 2; }
# A new directory prevents accidental replacement of live credentials.
mkdir -m 0700 -- "$1"
cd "$1"
printf 'media-admin-%s\n' "$(openssl rand -hex 10)" > root-user
openssl rand -hex 32 > root-password
printf 'media-app-%s\n%s\n' "$(openssl rand -hex 10)" "$(openssl rand -hex 32)" > app
printf 'media-ops-%s\n%s\n' "$(openssl rand -hex 10)" "$(openssl rand -hex 32)" > maintenance
# The 0700 directory protects host access. Containers bind individual files
# and run under an unprivileged UID that needs to read their own credentials.
chmod 0644 root-user root-password app maintenance
