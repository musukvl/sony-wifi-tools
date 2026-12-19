# sony-wifi-tools

List and dump stills from a Sony camera over Wi-Fi. Built on [alpha2go](https://github.com/knallli/alpha2go). Tested against a Sony a6700 with PC Remote and Access Authentication.

## Install

```sh
go build -buildvcs=false -o sony-wifi-tools ./cmd/sony-wifi-tools
```

## Config

Credentials live under your home directory (similar to Azure CLI profiles), not in the project tree.

Create `~/.config/sony-wifi-tools/config`:

```dotenv
SONY_CAMERA_HOST=192.168.50.219
SONY_CAMERA_USER=your-camera-user
SONY_CAMERA_PASSWORD=your-camera-password
SONY_CAMERA_FINGERPRINT=SHA256:your-camera-fingerprint
```

```sh
chmod 600 ~/.config/sony-wifi-tools/config
```

Find user, password and fingerprint on the camera under **Network → Network Option → Access Authen. Info**.

### Precedence (highest first)

1. CLI flags (`-host`, `-user`, `-fingerprint`)
2. `-config PATH` or `SONY_WIFI_TOOLS_CONFIG`
3. `~/.config/sony-wifi-tools/config`
4. `./.env` (optional, for local development)

Password is never accepted as a CLI flag; only via config/env.

For multiple cameras, keep named files under the same XDG directory and pass `-config`:

```sh
~/.config/sony-wifi-tools/config          # default
~/.config/sony-wifi-tools/a6700.env
~/.config/sony-wifi-tools/a7iv.env
```

## Camera setup

Connect the camera and computer to the same Wi-Fi. Enable **Wi-Fi Connect** and **PC Remote**. Disconnect smartphone apps. See [Sony's PC Remote guide](https://helpguide.sony.net/ilc/2320/v1/en/contents/0903_pc_remote_function.html).

## Commands

### list

```sh
./sony-wifi-tools list
./sony-wifi-tools list -config ~/.config/sony-wifi-tools/a6700.env
```

Prints camera path, size, created time, and the planned local path prefix (`YYYY-MM-DD-<folder>/DSC….ARW`).

### dump

```sh
./sony-wifi-tools dump ../photos/
./sony-wifi-tools dump ../photos/ -r
```

- Copies RAW, JPEG, HEIF, TIFF, PNG, and DNG (not video).
- Keeps Sony file names (`DSC01309.ARW`).
- Places files under `YYYY-MM-DD-<folder>/`, e.g. `2026-12-16-100/`.
- If a local directory already matches that prefix (exact or with a `-suffix`, e.g. `2026-12-16-100-wedding`), the **first** sorted match is used.
- Skips files whose local size already matches the camera.
- Writes a sibling `.xmp` sidecar with original camera path, file name, size, and content/file IDs.
- `-r` deletes each **shot** from the camera (`SonyDeleteContent`) only after **all** stills of that content are present locally with matching sizes. RAW+JPEG pairs are deleted together.

Downloads go to a temp file, are size-checked, then renamed into place and size-checked again.

## Folder naming

Local folders use the content’s camera date and directory number: `2026-12-16-100`.

If a Sony Date Form folder name such as `10061216` must be parsed, the trailing year digit expands as:

| Digit | Year        |
|-------|-------------|
| 6–9   | 2026–2029   |
| 0–5   | 2030–2035   |

Prefer the content list timestamps when available.

## Notes

- Listing is the media catalogue reported by the camera, not a raw card filesystem walk.
- Incomplete downloads leave no final destination file (temp is removed).
- `-plain` disables Access Authentication encryption; do not turn auth off only for this tool.
