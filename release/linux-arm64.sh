#!/usr/bin/env bash
set -euo pipefail

tag=''
case "$#:${1:-snapshot}" in
  0:snapshot|1:snapshot)
    args=(--snapshot --single-target --clean)
    ;;
  2:tag-check)
    tag=$2
    if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$ ]]; then
      echo 'Use a v-prefixed release tag such as v1.2.3 or v1.2.3-rc.1.' >&2
      exit 1
    fi
    args=(--single-target --clean)
    ;;
  *)
    printf 'Usage: %s [snapshot | tag-check vX.Y.Z]\n' "$0" >&2
    exit 2
    ;;
esac

repo=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
if [[ -n "$tag" ]]; then
  tagged_commit=$(git -C "$repo" rev-parse --verify "refs/tags/${tag}^{commit}")
  if [[ $(git -C "$repo" rev-parse HEAD) != "$tagged_commit" ]]; then
    printf 'Check out %s before running tag-check.\n' "$tag" >&2
    exit 1
  fi
fi

module_cache=$(go env GOMODCACHE)
output_dir="$repo/dist-linux-arm64"
mkdir -p "$module_cache" "$output_dir"
image=go-cam-inventory-linux-arm64:local

docker build --platform linux/arm64 --tag "$image" "$repo/release"
docker run --rm --platform linux/arm64 \
  --user "$(id -u):$(id -g)" \
  --env HOME=/tmp \
  --env "GORELEASER_CURRENT_TAG=$tag" \
  --mount "type=bind,source=$repo,target=/workspace,readonly" \
  --mount "type=bind,source=$module_cache,target=/go/pkg/mod" \
  --mount "type=bind,source=$output_dir,target=/artifacts" \
  "$image" sh -ec '
    git config --global --add safe.directory /workspace
    pkg-config --modversion libcurl
    cp .goreleaser.yml /tmp/goreleaser.yml
    printf "\ndist: /tmp/inventory-build\n" >> /tmp/goreleaser.yml
    exec goreleaser build --config /tmp/goreleaser.yml --output /artifacts/go-cam-inventory "$@"
  ' sh "${args[@]}"
