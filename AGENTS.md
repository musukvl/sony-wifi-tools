# Releases

- Use a unique annotated Git tag for every release using semantic versioning, for example `v0.1.0`.
- Commit and push the exact release commit, then run `scripts/publish-release.sh vX.Y.Z` locally. The script runs tests, builds and verifies Linux archives, creates and pushes the tag, and publishes the GitHub release.
- Never move or reuse a published release tag. The embedded CLI version must match the release tag.
- Build candidate archives without publishing with `scripts/build-release.sh vX.Y.Z`.
