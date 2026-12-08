# OpenINZONE

OpenINZONE is a native Linux controller and desktop companion for Sony INZONE headsets, earbuds, mice, and keyboards (forked from [`patyhank/linzone-hub`](https://github.com/patyhank/linzone-hub)).

It provides a dark Obsidian + Electric Violet Wails/Svelte GUI, a native Linux `StatusNotifierItem` system tray icon, a **KDE Plasma 6 Plasma widget**, a Go CLI (`inzone-cli` + headless flags on `openinzone`), multi-distro packaging, and an optional DKMS kernel module that exposes supported INZONE battery data through Linux `power_supply` for UPower integration.

> This project is community-built and is not affiliated with Sony.

<p align="center">
  <img src="assets/openinzone-live.png" alt="OpenINZONE Live view with Sony INZONE Buds battery rings, ANC cards, and audio sliders" width="48%" />
  <img src="assets/openinzone-settings.png" alt="OpenINZONE Settings view with close-to-tray, autostart, and Do Not Disturb bypass options" width="48%" />
</p>

## Features

- **Modern OpenINZONE Desktop UI**:
  - Live circular battery rings for INZONE Buds (Left / Right / Charging Case) and over-ear headsets/mice, with custom hardware silhouettes and charging indicators.
  - Tactile 2x2 Noise Control (ANC) switcher (`Noise canceling`, `Ambient`, `Custom`, `Off`), Ambient level slider, and Voice focus toggle.
  - Real-time Audio & Mix sliders (Headphone volume, Microphone volume, Sidetone, Game/Chat balance).
  - Multi-band EQ presets (`FLAT`, `BASS BOOST`, `MUSIC / VIDEO`, `FPS`, `CUSTOM`), Spatial / 360 Sound, Bluetooth, touch button assignments, and Mouse/KBM controls.
  - UI & tray translations for **English**, **Polish**, and **Traditional Chinese**.
- **System Tray, Autostart & Power Integration**:
  - Native D-Bus `StatusNotifierItem` tray icon with live battery tooltip, sleep/resume (`PrepareForSleep`) auto-refresh, and window visibility/focus sync.
  - Optional **Close to system tray** and **Launch automatically at login** (`~/.config/autostart/openinzone.desktop` starting `openinzone --tray`).
- **Battery Alerts (Do Not Disturb Bypass)**:
  - Desktop notifications at 50%, 25%, and 10% battery thresholds (excluding the charging case).
  - Optional **Bypass Do Not Disturb mode** (enabled by default) sends Freedesktop alerts with `Urgency=Critical` so battery warnings remain visible while DND is active.
- **KDE Plasma 6 Widget (`io.github.Arkanista.OpenINZONE`)**:
  - Compact panel bar (battery badges, active ANC pill, status, volume) and expandable popup with ANC switching and device info.
  - Zero-contention status bridge via `$XDG_RUNTIME_DIR/openinzone-status.json` and `$XDG_RUNTIME_DIR/openinzone.sock`, with automatic fallback to `openinzone --status-json` and kernel `/sys/class/power_supply/inzone_battery_*`.
- **Multi-Distro Packages & DKMS Kernel Driver**:
  - Prebuilt GitHub Release artifacts for **Arch Linux** (`.pkg.tar.zst` + DKMS), **Fedora** (`.rpm`), **Ubuntu / Linux Mint / Debian 13** (`.deb`), **AppImage**, **Flatpak**, and **KDE Plasma 6** (`.plasmoid`).

## Supported Hardware

Currently tested hardware:

- **INZONE Buds / GTW** (`054c:0ec2`): Left / Right / Charging Case battery, ANC/Ambient/Custom/Off, audio controls, touch assignments, DKMS `power_supply`, KDE Plasma widget.
- **INZONE H9 / H7 USB VCOM modes**:
  - `054c:0e53`
  - `054c:0e4c`
  - `054c:0e61`

The codebase also contains mappings for additional INZONE headset (`H5`, `H10`, `E9`, `H6 Air`), mouse (`Mouse-A`), and keyboard (`KBD-H75`) PIDs; untested models may require protocol tuning. Bootloader PIDs are intentionally excluded from the DKMS driver.

## Installation

Prebuilt packages for every release are published on [GitHub Releases](https://github.com/Arkanista/OpenINZONE/releases).

### Arch Linux / CachyOS / EndeavourOS

Install from GitHub Releases or build locally:

```bash
cd packaging/arch
makepkg -si
```

Build and install the optional DKMS battery kernel module (exposes `power_supply` nodes to UPower):

```bash
cd packaging/arch
makepkg -si -p PKGBUILD.dkms
sudo modprobe hid_inzone_battery
```

> `openinzone` declares `provides`, `conflicts`, and `replaces=('linzone-hub')`, so `pacman -U` cleanly replaces older `linzone-hub` installations.

### Ubuntu / Linux Mint / Debian 13 (`.deb`)

```bash
sudo apt install ./openinzone_*_amd64.deb
```

### Fedora (`.rpm`)

```bash
sudo dnf install ./openinzone-*.x86_64.rpm
```

### AppImage / Flatpak

- **AppImage**: `chmod +x OpenINZONE-*-x86_64.AppImage && ./OpenINZONE-*-x86_64.AppImage`
- **Flatpak**: `flatpak install --user OpenINZONE-*-x86_64.flatpak`

### KDE Plasma 6 Widget (`.plasmoid`)

Install or upgrade the Plasmoid package:

```bash
kpackagetool6 -t Plasma/Applet --install OpenINZONE-*-plasma6.plasmoid
# or to upgrade an existing install:
kpackagetool6 -t Plasma/Applet --upgrade packaging/plasmoid/io.github.Arkanista.OpenINZONE
```

Then right-click your KDE panel → **Add or Manage Widgets** → search **OpenINZONE**.

### Device Permissions (udev)

`.pkg.tar.zst`, `.deb`, and `.rpm` packages install [`packaging/linux/99-openinzone.rules`](packaging/linux/99-openinzone.rules) automatically. If needed (e.g. AppImage or source builds), reload rules manually or click **Repair udev permissions** inside the GUI:

```bash
sudo cp packaging/linux/99-openinzone.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --subsystem-match=hidraw
```

## Battery / UPower Integration

Desktop power applets read `/org/freedesktop/UPower/devices/`. For USB / 2.4 GHz INZONE devices, the optional DKMS module (`hid-inzone-battery-dkms`) creates Linux `power_supply` nodes under:

```text
/sys/class/power_supply/inzone_battery_*
```

These declare `Scope=Device` and are tagged via udev (`UPOWER_BATTERY_TYPE="headset"`) so UPower and KDE Plasma treat them as peripheral device batteries rather than laptop batteries. See [docs/UPower_Integration.md](docs/UPower_Integration.md) and [kernel/hid-inzone-battery-dkms/README.md](kernel/hid-inzone-battery-dkms/README.md).

## Build From Source

Requirements: Go (`1.25+`), Node.js / npm, Wails v3 CLI (for regenerating bindings), GTK 4, WebKitGTK 6.0, hidapi, and libusb development libraries.

```bash
npm --prefix frontend ci
npm --prefix frontend run check
npm --prefix frontend run build
go test -count=1 ./...
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o bin/openinzone
```

Or using `task`:

```bash
task check
task build
```

## CLI Usage

`openinzone` binary headless flags:

```bash
openinzone --tray              # Start minimized in the system tray
openinzone --version           # Print OpenINZONE version
openinzone --status-json       # Print schema-1 status JSON snapshot
openinzone --set-anc anc       # Switch ANC mode (anc | ambient | custom | off)
```

Developer probing CLI (`cmd/inzone-cli`):

```bash
go run ./cmd/inzone-cli list
go run ./cmd/inzone-cli info 0
go run ./cmd/inzone-cli serial-debug 0
```

## GitHub Actions & Packaging

[`.github/workflows/packages.yml`](.github/workflows/packages.yml) builds and verifies packages across every push to `main`, PRs, and `openinzone-v*` tags:

- Unit tests & Linux binary build (`ubuntu-latest`)
- Arch Linux `.pkg.tar.zst` (`openinzone` + `hid-inzone-battery-dkms`)
- Fedora `.rpm` (`fedora:latest`)
- `.deb` matrix (`ubuntu-24.04`, `ubuntu-26.04`, `ubuntu-26.10`, `mint-22.3`, `debian-13`)
- `x86_64` AppImage & Flatpak (`org.gnome.Platform` 47)
- KDE Plasma 6 `.plasmoid`
- Automated GitHub Release with `SHA256SUMS.txt` and `99-openinzone.rules`

## License

The userspace application, Plasma widget, packaging scripts, and documentation are licensed under the MIT License — see [LICENSE](LICENSE).

The DKMS kernel module under [`kernel/hid-inzone-battery-dkms/`](kernel/hid-inzone-battery-dkms/) is licensed as `GPL-2.0-only`, as indicated by its SPDX header and Arch package metadata.
