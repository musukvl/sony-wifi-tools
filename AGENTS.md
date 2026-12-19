# Releases

- Create a unique annotated Git tag for every release using semantic versioning, for example `v0.1.0`.
- Tag the exact commit to be released and push that tag to GitHub. The release workflow builds Linux archives and publishes the GitHub release from the tag.
- Never move or reuse a published release tag. The embedded CLI version must match the release tag.
- Run `go test ./...` and verify the release archives before tagging.
