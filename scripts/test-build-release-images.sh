#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
export EXPECTED_REVISION=$(git rev-parse HEAD)
export BUILD_LOG="$fixture/builds"
cat > "$fixture/docker" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
if [[ $1 == build ]]; then
  tree=$(tar -tf -)
  [[ "$tree" == *admin/Dockerfile* ]]
  echo "$*" >> "$BUILD_LOG"
else
  echo "${FAKE_REVISION:-$EXPECTED_REVISION}"
fi
FAKE
chmod +x "$fixture/docker"
export PATH="$fixture:$PATH"
scripts/build-release-images.sh HEAD
for spec in "Dockerfile -t vaghty-barbers" "admin/Dockerfile -t vaghty-barbers-admin"; do
  grep -Fx -- "build --build-arg RELEASE_ID=$EXPECTED_REVISION -f $spec:$EXPECTED_REVISION -" "$BUILD_LOG" >/dev/null
done
if FAKE_REVISION=wrong scripts/build-release-images.sh HEAD; then exit 1; fi
echo 'PASS both build commands and revision mismatch handling'
