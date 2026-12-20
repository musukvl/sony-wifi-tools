# sony-wifi-tools

A command-line tool to list, download, and remove photos from a Sony camera over Wi-Fi. Built on [alpha2go](https://github.com/knallli/alpha2go). Tested against a Sony a6700 with PC Remote and Access Authentication.

## Installation

Download the Linux archive for your computer from [GitHub Releases](https://github.com/musukvl/sony-wifi-tools/releases): `linux_amd64` for x86-64 or `linux_arm64` for ARM64. Extract the archive, then install the `swt` executable:

```sh
tar -xzf sony-wifi-tools_VERSION_linux_ARCH.tar.gz
mkdir -p ~/.local/bin
install -m 755 swt ~/.local/bin/swt
```

Replace `VERSION` and `ARCH` with the downloaded archive's name. Add `~/.local/bin` to your `PATH` if needed. Release archives include a checksums file. Homebrew and Chocolatey packages are planned for later and are not available yet.

To build from source, install Go 1.26 or newer and run:

```sh
go build -buildvcs=false -o swt ./cmd/sony-wifi-tools
mkdir -p ~/.local/bin
install -m 755 swt ~/.local/bin/swt
```

### Local development installation

Build the current source and install it for your user:

```sh
./scripts/deploy-local.sh
```

This replaces `~/.local/bin/swt` with a development build. Ensure `~/.local/bin` is on your `PATH`. Pass a version such as `v0.2.0` as an optional argument to embed that version.

### Building and publishing a release

Build Linux x86-64 and ARM64 archives locally with Go 1.26 or newer:

```sh
./scripts/build-release.sh v0.2.0
```

The archives and checksums are written to `dist/`. To publish a release, first commit and push your branch, authenticate with the [GitHub CLI](https://cli.github.com/), then run:

```sh
./scripts/publish-release.sh v0.2.0
```

The script runs tests, rebuilds and checks the archives, creates and pushes an annotated version tag, and publishes the GitHub release. Release scripts do not install or replace the local executable. If publishing fails after the tag is pushed, rerun the command to continue from that tag.

## Quick Start

1. On the a6700, connect to the same Wi-Fi network as your computer:
   - **Menu → Network → Wi-Fi → Access Point Set.**: select your network.
   - **Menu → Network → Wi-Fi → Wi-Fi Connect**: set to **On**.
   - **Menu → Network → Cnct./PC Remote → PC Remote Function → PC Remote**: set to **On**.
   - Disconnect the camera from any smartphone app. See [Sony's PC Remote guide](https://helpguide.sony.net/ilc/2320/v1/en/contents/0903_pc_remote_function.html).

2. Create and fill the home config:

   ```sh
   swt config init
   swt config set SONY_CAMERA_HOST=192.168.50.219
   swt config set SONY_CAMERA_USER=your-camera-user
   swt config set SONY_CAMERA_FINGERPRINT=SHA256:your-camera-fingerprint
   ```

   Use your camera's IP address. Find its user, password, and fingerprint under **Menu → Network → Network Option → Access Authen. Info**. Edit `~/.config/sony-wifi-tools/config` to fill in `SONY_CAMERA_PASSWORD` without putting it in your shell history. Keep Access Authentication enabled.

3. Check the connection:

   ```sh
   swt check-connection
   ```

   A successful check confirms that the camera session and Sony handshake work. Then run `swt list` to see photos or `swt download ./photos` to download them.

```mermaid
flowchart LR
    A[Enable PC Remote] --> B[Create and fill config]
    B --> C[Check connection]
    C --> D[List or download photos]
```

### Config

`config init` creates `~/.config/sony-wifi-tools/config` with four empty keys: `SONY_CAMERA_HOST`, `SONY_CAMERA_USER`, `SONY_CAMERA_PASSWORD`, and `SONY_CAMERA_FINGERPRINT`. The file has owner-only permissions. The command does not overwrite an existing config.

`swt set KEY=VALUE` is an alias for `swt config set KEY=VALUE`. Connection commands read the password from config or the environment. The `set` command accepts a password, but command-line values may be visible in shell history and process listings.

#### Precedence (highest first)

1. CLI flags (`-host`, `-user`, `-fingerprint`)
2. `-config PATH` or `SONY_WIFI_TOOLS_CONFIG`
3. `~/.config/sony-wifi-tools/config`
4. `./.env` (optional, for local development)

For multiple cameras, keep named files under the same XDG directory and pass `-config`:

```sh
~/.config/sony-wifi-tools/config          # default
~/.config/sony-wifi-tools/a6700.env
~/.config/sony-wifi-tools/a7iv.env
```

### Commands

#### version

```sh
swt version
swt --version
```

Builds use embedded Go module version information when available, or `dev` otherwise. Set an explicit release version at build time:

```sh
go build -ldflags "-X main.version=1.0.0" -o swt ./cmd/sony-wifi-tools
```

#### check-connection

```sh
swt check-connection
```

This opens an authenticated camera session and completes the Sony handshake. It supports the same connection flags as `list`.

#### list

```sh
swt list
swt list -config ~/.config/sony-wifi-tools/a6700.env
```

Prints camera path, size, created time, and the planned local path prefix (`YYYY-MM-DD-<folder>/DSC….ARW`).

#### download

```sh
swt download ../photos/
```

- Copies RAW, JPEG, HEIF, TIFF, PNG, and DNG (not video).
- Keeps Sony file names (`DSC01309.ARW`).
- Places files under `YYYY-MM-DD-<folder>/`, e.g. `2026-12-16-100/`.
- If a local directory already matches that prefix (exact or with a `-suffix`, e.g. `2026-12-16-100-wedding`), the **first** sorted match is used.
- Skips files whose local size already matches the camera.
- Writes a sibling `.xmp` sidecar with original camera path, file name, size, and content/file IDs.
- Leaves an existing sidecar unchanged when a local file is skipped.
- Leaves originals on the camera.

Downloads go to a temp file, are size-checked, then renamed into place and size-checked again.

#### remove

Use the camera path from `swt list` or a unique filename. Preview the affected files with `--dry-run`.

```sh
swt remove DSC01309.ARW --dry-run
swt remove A:/DCIM/10061216/DSC01309.ARW
swt remove --all --slot 2 --dry-run
swt remove --all --slot 2
```

**Removal is immediate and does not check for local backups.** Sony deletes the whole shot, including both files in a RAW+JPEG pair. A repeated filename requires the full camera path.

`--all` applies only to the selected card slot (default 1). Videos are skipped. If a selected shot also contains non-image files, the command stops before deleting anything. If the camera rejects a deletion, earlier successful deletions remain in effect.

### Folder naming

Local folders use the content’s camera date and directory number: `2026-12-16-100`.

If a Sony Date Form folder name such as `10061216` must be parsed, the trailing year digit expands as:

| Digit | Year        |
|-------|-------------|
| 6–9   | 2026–2029   |
| 0–5   | 2030–2035   |

Prefer the content list timestamps when available.

### Notes

- Listing is the media catalogue reported by the camera, not a raw card filesystem walk.
- Incomplete downloads leave no final destination file (temp is removed).
- `-plain` disables Access Authentication encryption; do not turn auth off only for this tool.
