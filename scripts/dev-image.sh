#!/bin/sh
set -eu
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(dirname -- "$script_dir")
case "${1:-gin}" in
  gin|wails) ;;
  *) echo 'usage: scripts/dev-image.sh [gin|wails]' >&2; exit 2 ;;
esac
docker build --build-arg APT_MIRROR="${APT_MIRROR:-}" --build-arg NPM_REGISTRY="${NPM_REGISTRY:-https://registry.npmjs.org}" --build-arg NODE_DOWNLOAD_BASE="${NODE_DOWNLOAD_BASE:-https://nodejs.org/dist}" -t pi-loop-dev:go1.26.11-node22.21.1 -f "$root/environments/Dockerfile" "$root/environments"
if [ "${1:-gin}" = wails ]; then
  docker build -t pi-loop-dev-wails:go1.26.11-node22.21.1 -f "$root/environments/Dockerfile.wails" "$root/environments"
fi
