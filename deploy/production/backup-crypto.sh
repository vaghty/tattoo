# Sourced by backup.sh and restore-drill.sh from the repository root.
backup_key="$PWD/.release/recovery/backup.key"
backup_gpg_home="$PWD/.release/recovery/gnupg"
[[ -f "$backup_key" && ! -L "$backup_key" && -O "$backup_key" && "$(stat -c '%a' -- "$backup_key")" = 600 &&
   -d "$backup_gpg_home" && ! -L "$backup_gpg_home" && -O "$backup_gpg_home" && "$(stat -c '%a' -- "$backup_gpg_home")" = 700 ]] || {
  printf 'The local backup encryption key and GPG directory must be private.\n' >&2
  exit 1
}

backup_gpg() {
  timeout 180s gpg --homedir "$backup_gpg_home" --batch --no-tty --pinentry-mode loopback \
    --no-symkey-cache --passphrase-file "$backup_key" "$@"
}
