<p align="center">
  <img src="assets/icon.png" width="128" alt="Keyboard Overlay icon">
</p>

<h1 align="center">Keyboard Overlay</h1>

<p align="center">
  An on-screen keyboard that lights up the keys you press, for streaming, screencasts and tutorials.<br>
  Native, lightweight and open source. Styled after the OBS <i>Input Overlay</i> plugin.
</p>

<p align="center">
  <img src="docs/screenshot.png" width="860" alt="Keyboard Overlay showing the full keyboard with outlined, slanted keys">
</p>

## Features

- **Full keyboard without numpad.** Esc, F1–F12, number row, letters, symbols, Tab, Caps Lock,
  both Shifts, Ctrl, Option, Command, fn, Space, Insert/Home/PgUp/Delete/End/PgDn and arrow keys.
- **Left and right modifiers** light up separately.
- **Shift-aware labels.** Hold Shift and the number and symbol keys show `! @ # $ % ^ & * ( ) _ + { } | : " < > ?`.
- **Clean outlined style.** White outlined, slanted keys with bold italic labels. Pressed keys fill white.
- **Customizable** from the right-click menu: background (Black / Transparent / Green screen),
  size, show or hide the function row, navigation keys and arrow keys, always-on-top.
  Settings are kept between launches.
- **Native and small.** Written in Go with [Ebitengine](https://ebitengine.org) and GPU rendered.

## Privacy

This app reads your keystrokes in order to display them, so here is exactly what it does with them:

- Keys are kept **in memory only**, as "is this key currently held down?", and are cleared as soon as you release them.
- **Nothing is written to disk.** The only saved file is your display settings.
- **No network access.** The app never connects to anything.

The capture code is short and easy to audit: [`internal/input/tap_darwin.go`](internal/input/tap_darwin.go)
and [`tap_darwin.c`](internal/input/tap_darwin.c).

## Install (macOS)

1. Download the latest zip for your Mac from
   [Releases](https://github.com/paulleephp/keyboard-overlay/releases) and unzip it.
   - `KeyboardOverlay-<version>-macos-apple-silicon.zip` for M1/M2/M3/M4 Macs
   - `KeyboardOverlay-<version>-macos-intel.zip` for Intel Macs

   Not sure which? Apple menu → **About This Mac**: "Chip: Apple M…" means Apple Silicon.
2. Move **Keyboard Overlay.app** to your Applications folder.
3. **First launch:** the app isn't notarized by Apple, so macOS blocks a normal double-click.
   Right-click the app → **Open** → **Open**. If macOS still refuses, go to
   System Settings → Privacy & Security and click **Open Anyway**, or run:
   ```sh
   xattr -dr com.apple.quarantine "/Applications/Keyboard Overlay.app"
   ```
4. **Grant Input Monitoring.** macOS asks the first time. Enable **Keyboard Overlay** in
   System Settings → Privacy & Security → Input Monitoring. The overlay starts working
   within a second, with no restart needed.

## Build from source (macOS)

Requires [Go](https://go.dev/dl/) and the Xcode Command Line Tools (`xcode-select --install`).

```sh
git clone https://github.com/paulleephp/keyboard-overlay.git
cd keyboard-overlay
```

| Command | What it does |
|---|---|
| `go run .` | Builds and runs the overlay straight from the terminal (use this while developing) |
| `./scripts/bundle-macos.sh` | Builds `build/<arch>/Keyboard Overlay.app` for this Mac |
| `ARCH=arm64 ./scripts/bundle-macos.sh` | Builds for Apple Silicon (`build/arm64/`) |
| `ARCH=amd64 ./scripts/bundle-macos.sh` | Builds for Intel (`build/amd64/`) |
| `ZIP=1 ./scripts/bundle-macos.sh` | Also writes `build/KeyboardOverlay-<version>-macos-<chip>.zip` |
| `./scripts/check.sh` | Runs every check: formatting, `go vet`, staticcheck, 100-column limit and tests |
| `go test ./...` | Runs the tests only |

Then open the app, e.g. `open "build/arm64/Keyboard Overlay.app"` on Apple Silicon.
`bundle-macos.sh` also accepts `SIGN_IDENTITY="…"` to sign with a specific certificate.

### Development: use `go run .`

When started from a terminal, macOS checks the **terminal's** Input Monitoring permission
(iTerm, Terminal, …), not the overlay's. Grant your terminal once and every rebuild works
immediately.

The `.app`, by contrast, has its own permission, and an unsigned rebuild invalidates it
(see Troubleshooting). Use the `.app` when you want to check what release users will see.

## Usage

- **Move:** drag anywhere on the overlay.
- **Settings and Quit:** right-click the overlay.
- **OBS:** add a *macOS Screen Capture* source → *Window* → "Keyboard Overlay".
  - With the **Black** background, add a *Luma Key* filter to remove the black.
  - Or use the **Green screen** background with a *Chroma Key* filter.

## Troubleshooting

**"Grant Input Monitoring permission" keeps showing although it's enabled.**
macOS ties the permission to the app's code signature. Builds without a signing certificate get a new
signature on every rebuild, so an old grant stops applying even though the switch still shows "on". Reset it and grant again:

```sh
tccutil reset ListenEvent io.github.paulleephp.keyboard-overlay
open "/Applications/Keyboard Overlay.app"
```

To avoid this while developing, use `go run .` (see [Development](#development-use-go-run-)).
Or add your Apple ID in Xcode → Settings → Accounts to get a free "Apple Development"
certificate. `bundle-macos.sh` uses it automatically, and the grant then survives rebuilds.

**The permission prompt appears, but Keyboard Overlay isn't listed under Input Monitoring.**
System Settings often doesn't refresh that list while it's open.

1. Quit System Settings (⌘Q), reopen it, and check Input Monitoring again.
2. If it's still missing, add it manually:
   - Click **+** under the list.
   - Press **⌘⇧G** and enter the app's path (e.g. `/Applications/Keyboard Overlay.app`).
   - Click **Open** and make sure its switch is on.

Make sure you launched the `.app` (not the raw binary from a terminal), or macOS will ask on behalf of your terminal instead.

**Brightness and volume keys don't light F1/F2/F10–F12.**
Known limitation. In the default "media key" mode those keys don't send regular key events.
Hold **fn** while pressing them, or enable *Use F1, F2, etc. keys as standard function keys* in Keyboard settings.

**Keys don't light up while typing a password.**
This is intentional on macOS' part: *Secure Input* hides keystrokes from all apps while a password field is focused.

## Linux (experimental)

A Linux backend exists ([`internal/input/evdev_linux.go`](internal/input/evdev_linux.go)). It reads keyboards directly
through evdev, so it works on both X11 and Wayland, and needs your user in the `input` group.
**It hasn't been tested yet.** Contributions and bug reports are welcome.

```sh
sudo apt install libgl1-mesa-dev xorg-dev   # build dependencies (Debian/Ubuntu)
sudo usermod -aG input $USER   # then log out and back in
go run .
```

## Project layout

| Path | Purpose |
|---|---|
| `main.go` | Entry point: loads settings, starts key capture, opens the overlay |
| `internal/keys/` | `key.go` key list · `codes.go` macOS/Linux key codes · `labels.go` key text · `layout.go` positions |
| `internal/input/` | `state.go` held keys shared with the UI · `tap_darwin.*` macOS event tap · `modifiers_darwin.go` left/right modifiers · `evdev_linux.go` Linux reader |
| `internal/overlay/` | Ebitengine window: `app.go` main loop · `keyboard.go` keys · `shapes.go` slanted outlines · `menu*.go` right-click menu · `notice.go` · `fade.go` · `style.go` sizes and colours |
| `internal/settings/` | Saved preferences (JSON) |
| `assets/` | Font and icon, embedded into the binary by `assets.go` |
| `scripts/` | `check.sh` all code checks · `bundle-macos.sh` builds the `.app` · `make-icon.swift` regenerates the icon |
| `docs/` | Screenshot used in this README |
| `archived/` | The earlier Rust version, kept for reference |

Tests sit next to the code they test (`*_test.go`).

## Contributing

Code is formatted with **gofmt**, linted with **go vet** and [**staticcheck**](https://staticcheck.dev)
(all checks on, see `staticcheck.conf`), and lines are kept to 100 columns.
staticcheck's version is pinned in `go.mod`, so `go tool staticcheck` needs no separate install.
Editor settings are in `.editorconfig`.

```sh
git config core.hooksPath .githooks   # once per clone: blocks commits that fail the checks
gofmt -w .                            # format everything
go tool staticcheck ./...             # lint
./scripts/check.sh                    # format check, vet, staticcheck, line width, tests
```

CI runs the same script on every push.

## Releasing

Bump the number in `VERSION` and commit. Then either:

**Automatically (GitHub Actions):** push a matching tag.

```sh
git tag v0.1.0 && git push origin v0.1.0
```

The release workflow builds the Apple Silicon and Intel apps and publishes them with auto-generated notes.

**Manually (from your Mac):** build the zip and upload it with the
[GitHub CLI](https://cli.github.com).

```sh
ARCH=arm64 ZIP=1 ./scripts/bundle-macos.sh
ARCH=amd64 ZIP=1 ./scripts/bundle-macos.sh
gh release create v0.1.0 build/KeyboardOverlay-0.1.0-macos-*.zip --generate-notes
```

## Credits

Key labels use **[Barlow](https://github.com/jpt/barlow)** (Condensed Bold Italic) by
Jeremy Tribby and the Barlow Project Authors, licensed under the
[SIL Open Font License 1.1](assets/OFL.txt). Thank you for making it freely available.

Inspired by [Input Overlay](https://obsproject.com/forum/resources/input-overlay.552/) for OBS.

## License

[MIT](LICENSE). The bundled font is under the [SIL OFL 1.1](assets/OFL.txt).
