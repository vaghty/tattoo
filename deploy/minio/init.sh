#!/bin/sh
set -eu
umask 077
bucket="${MEDIA_S3_BUCKET:?}"
case "$bucket" in
  *[!a-z0-9.-]*|'') exit 2 ;;
esac

IFS= read -r root_user </run/media/root-user
IFS= read -r root_password </run/media/root-password
mcli alias set storage http://minio:9000 "$root_user" "$root_password" >/dev/null
mcli mb --ignore-existing "storage/$bucket"
mcli anonymous set none "storage/$bucket"

apply_policy() {
  name="$1" file="$2"
  {
    IFS= read -r user
    IFS= read -r password
  } <"$file"
  test -n "$user" && test -n "$password"
  mcli admin policy create storage "$name" "/tmp/$name.json"
  mcli admin user add storage "$user" "$password" >/dev/null
  info="$(mcli admin user info storage "$user")"
  case "$info" in
    *"PolicyName: $name"*) ;;
    *) mcli admin policy attach storage "$name" --user "$user" >/dev/null ;;
  esac
}

cat >/tmp/media-app.json <<POLICY
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["s3:GetObject","s3:PutObject"],"Resource":["arn:aws:s3:::$bucket/provider/v1/*"]}]}
POLICY
cat >/tmp/media-maintenance.json <<POLICY
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["s3:GetObject","s3:DeleteObject"],"Resource":["arn:aws:s3:::$bucket/provider/v1/*"]},{"Effect":"Allow","Action":["s3:ListBucket"],"Resource":["arn:aws:s3:::$bucket"],"Condition":{"StringLike":{"s3:prefix":["provider/v1/*"]}}}]}
POLICY
apply_policy media-app /run/media/app
apply_policy media-maintenance /run/media/maintenance
