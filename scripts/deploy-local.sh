#!/usr/bin/env bash
set -euo pipefail

version=${1:-dev}
if [[ $# -gt 1 || ( "$version" != dev && ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$ ) ]]; then
  printf 'Usage: %s [vX.Y.Z]\n' "$0" >&2
  exit 1
fi
host_os=$(go env GOHOSTOS)
host_arch=$(go env GOHOSTARCH)
if [[ "$host_os" != linux ]]; then
  printf 'Local deployment requires Linux (detected %s).\n' "$host_os" >&2
  exit 1
fi
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$root"
CGO_ENABLED=0 GOOS="$host_os" GOARCH="$host_arch" go build -trimpath -buildvcs=false \
  -ldflags "-s -w -X main.version=$version" -o "$tmp/swt" ./cmd/sony-wifi-tools
mkdir -p "$HOME/.local/bin"
install -m 755 "$tmp/swt" "$HOME/.local/bin/swt"
printf 'Installed swt %s to %s/.local/bin/swt\n' "$version" "$HOME"
