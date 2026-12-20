#!/usr/bin/env bash
set -euo pipefail

version=${1:?Usage: scripts/publish-release.sh vX.Y.Z}
if [[ $# -ne 1 || ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$ ]]; then
  printf 'Usage: %s vX.Y.Z\n' "$0" >&2
  exit 1
fi
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"

if [[ -n $(git status --porcelain --untracked-files=normal) ]]; then
  printf 'Commit all changes before releasing.\n' >&2
  exit 1
fi
branch=$(git symbolic-ref --quiet --short HEAD) || { printf 'Check out a branch before releasing.\n' >&2; exit 1; }
head_commit=$(git rev-parse HEAD)
remote_commit=$(git ls-remote --heads origin "refs/heads/$branch" | awk 'NR == 1 {print $1}')
if [[ "$remote_commit" != "$head_commit" ]]; then
  printf 'Push the current branch to origin before releasing.\n' >&2
  exit 1
fi
gh auth status >/dev/null
if gh release view "$version" >/dev/null 2>&1; then
  printf 'Release %s already exists.\n' "$version" >&2
  exit 1
fi
if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
  if [[ $(git rev-parse "refs/tags/$version^{}") != "$head_commit" ]]; then
    printf 'Local tag %s points to another commit.\n' "$version" >&2
    exit 1
  fi
  if [[ $(git cat-file -t "refs/tags/$version") != tag ]]; then
    printf 'Local tag %s must be annotated.\n' "$version" >&2
    exit 1
  fi
fi
remote_tag=$(git ls-remote --tags origin "refs/tags/$version" "refs/tags/$version^{}")
if [[ -n "$remote_tag" ]]; then
  remote_tag_commit=$(printf '%s\n' "$remote_tag" | awk -v ref="refs/tags/$version^{}" '$2 == ref {print $1}')
  if [[ "$remote_tag_commit" != "$head_commit" ]]; then
    printf 'Remote tag %s is not an annotated tag for this commit.\n' "$version" >&2
    exit 1
  fi
fi

go test ./...
./scripts/build-release.sh "$version"
(cd dist && sha256sum -c "sony-wifi-tools_${version}_checksums.txt")
if ! git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
  git tag -a "$version" -m "Release $version"
fi
if [[ -z "$remote_tag" ]]; then
  git push origin "refs/tags/$version"
fi
args=()
if [[ "$version" == *-* ]]; then args+=(--prerelease); fi
gh release create "$version" \
  "dist/sony-wifi-tools_${version}_linux_amd64.tar.gz" \
  "dist/sony-wifi-tools_${version}_linux_arm64.tar.gz" \
  "dist/sony-wifi-tools_${version}_checksums.txt" \
  --verify-tag --generate-notes "${args[@]}"
