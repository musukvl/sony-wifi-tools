#!/usr/bin/env bash
set -euo pipefail

version=${1:?Usage: scripts/build-release.sh vX.Y.Z [output-directory]}
out=${2:-dist}
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$ ]]; then
  printf 'Invalid version tag: %s\n' "$version" >&2
  exit 1
fi
mkdir -p "$out"
out=$(cd "$out" && pwd)
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$root"
for arch in amd64 arm64; do
  name="sony-wifi-tools_${version}_linux_${arch}"
  mkdir -p "$tmp/$name"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X main.version=$version" -o "$tmp/$name/swt" ./cmd/sony-wifi-tools
  cp README.md LICENSE "$tmp/$name/"
  tar -C "$tmp/$name" -czf "$out/$name.tar.gz" swt README.md LICENSE
done
(cd "$out" && sha256sum "sony-wifi-tools_${version}_linux_amd64.tar.gz" "sony-wifi-tools_${version}_linux_arm64.tar.gz" > "sony-wifi-tools_${version}_checksums.txt")
