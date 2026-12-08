#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 3 ]; then
    echo "Usage: $0 <distro-tag> [output-dir] [prebuilt-bin]" >&2
    exit 1
fi

DISTRO_TAG="$1"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${2:-$REPO_ROOT/dist/deb}"
PREBUILT_BIN="${3:-}"
mkdir -p "$OUT_DIR"
OUT_DIR="$(cd "$OUT_DIR" && pwd)"

VERSION="$(grep -E '^pkgver=' "$REPO_ROOT/packaging/arch/PKGBUILD" | cut -d= -f2 | tr -d '[:space:]')"
PKGREL="$(grep -E '^pkgrel=' "$REPO_ROOT/packaging/arch/PKGBUILD" | cut -d= -f2 | tr -d '[:space:]')"
ARCH="$(dpkg --print-architecture 2>/dev/null || echo amd64)"
PKG_VERSION="${VERSION}-${PKGREL}~${DISTRO_TAG}"
DEB_NAME="openinzone_${PKG_VERSION}_${ARCH}.deb"

STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

BIN_PATH="$PREBUILT_BIN"
if [ -z "$BIN_PATH" ]; then
    cd "$REPO_ROOT"
    if [ ! -d "$REPO_ROOT/frontend/node_modules" ]; then
        npm --prefix frontend ci
    fi
    npm --prefix frontend run build
    BIN_PATH="$STAGE_DIR/openinzone"
    go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o "$BIN_PATH"
fi

PKG_ROOT="$STAGE_DIR/openinzone"
mkdir -p \
    "$PKG_ROOT/DEBIAN" \
    "$PKG_ROOT/usr/bin" \
    "$PKG_ROOT/usr/lib/udev/rules.d" \
    "$PKG_ROOT/usr/share/applications" \
    "$PKG_ROOT/usr/share/icons/hicolor/scalable/apps" \
    "$PKG_ROOT/usr/share/icons/hicolor/64x64/apps" \
    "$PKG_ROOT/usr/share/doc/openinzone"

install -m 755 "$BIN_PATH" "$PKG_ROOT/usr/bin/openinzone"
install -m 644 "$REPO_ROOT/packaging/linux/99-openinzone.rules" "$PKG_ROOT/usr/lib/udev/rules.d/99-openinzone.rules"
install -m 644 "$REPO_ROOT/packaging/linux/openinzone.desktop" "$PKG_ROOT/usr/share/applications/openinzone.desktop"
install -m 644 "$REPO_ROOT/assets/openinzone.svg" "$PKG_ROOT/usr/share/icons/hicolor/scalable/apps/openinzone.svg"
install -m 644 "$REPO_ROOT/frontend/public/inzone-assets/resources/app_notify_icon.png" "$PKG_ROOT/usr/share/icons/hicolor/64x64/apps/openinzone.png"
install -m 644 "$REPO_ROOT/LICENSE" "$PKG_ROOT/usr/share/doc/openinzone/copyright"
install -m 644 "$REPO_ROOT/README.md" "$PKG_ROOT/usr/share/doc/openinzone/README.md"

cat <<EOF > "$PKG_ROOT/DEBIAN/control"
Package: openinzone
Version: ${PKG_VERSION}
Section: sound
Priority: optional
Architecture: ${ARCH}
Maintainer: Arkanista <68946052+Arkanista@users.noreply.github.com>
Homepage: https://github.com/Arkanista/OpenINZONE
Depends: libgtk-4-1, libwebkitgtk-6.0-4, libhidapi-hidraw0, libusb-1.0-0, libudev1
Recommends: upower, libnotify-bin
Replaces: linzone-hub
Conflicts: linzone-hub
Description: Linux GUI controller for Sony INZONE devices
 OpenINZONE monitors Sony INZONE headset, earbud, and charging case battery
 levels, switches Noise Canceling / Ambient / Custom modes, configures EQ and
 spatial sound settings, and exposes a status bridge for desktop widgets.
EOF

cat <<'EOF' > "$PKG_ROOT/DEBIAN/postinst"
#!/bin/sh
set -e
if [ "$1" = "configure" ]; then
    if command -v udevadm >/dev/null 2>&1; then
        udevadm control --reload-rules >/dev/null 2>&1 || true
        udevadm trigger --subsystem-match=hidraw >/dev/null 2>&1 || true
    fi
    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database -q /usr/share/applications >/dev/null 2>&1 || true
    fi
    if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f /usr/share/icons/hicolor >/dev/null 2>&1 || true
    fi
fi
exit 0
EOF
chmod 755 "$PKG_ROOT/DEBIAN/postinst"

cat <<'EOF' > "$PKG_ROOT/DEBIAN/postrm"
#!/bin/sh
set -e
if [ "$1" = "remove" ] || [ "$1" = "purge" ]; then
    if command -v udevadm >/dev/null 2>&1; then
        udevadm control --reload-rules >/dev/null 2>&1 || true
        udevadm trigger --subsystem-match=hidraw >/dev/null 2>&1 || true
    fi
    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database -q /usr/share/applications >/dev/null 2>&1 || true
    fi
    if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f /usr/share/icons/hicolor >/dev/null 2>&1 || true
    fi
fi
exit 0
EOF
chmod 755 "$PKG_ROOT/DEBIAN/postrm"

dpkg-deb --build --root-owner-group "$PKG_ROOT" "$OUT_DIR/$DEB_NAME"
echo "Built $OUT_DIR/$DEB_NAME"
