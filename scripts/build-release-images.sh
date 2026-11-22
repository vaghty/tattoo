#!/usr/bin/env bash
# Build both deployable artifacts from the same committed tree.
set -euo pipefail
cd "$(dirname "$0")/.."
revision=$(git rev-parse --verify "${1:-HEAD}^{commit}")
registry_args=()
if [[ -n "${REGISTRY_PREFIX:-}" ]]; then
  registry_args=(--build-arg "REGISTRY_PREFIX=$REGISTRY_PREFIX")
fi
for component in app admin; do
  dockerfile=Dockerfile
  tag="vaghty-barbers:$revision"
  if [[ $component == admin ]]; then
    dockerfile=admin/Dockerfile
    tag="vaghty-barbers-admin:$revision"
  fi
  git archive --format=tar "$revision" | docker build \
    "${registry_args[@]}" --build-arg "RELEASE_ID=$revision" -f "$dockerfile" -t "$tag" -
  actual=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$tag")
  [[ $actual == "$revision" ]] || { echo "Revision mismatch for $tag" >&2; exit 1; }
done
