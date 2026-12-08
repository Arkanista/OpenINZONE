#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-$REPO_ROOT/dist/appimage}"
PREBUILT_BIN="${2:-}"
mkdir -p "$OUT_DIR"
OUT_DIR="$(cd "$OUT_DIR" && pwd)"

VERSION="$(grep -E '^pkgver=' "$REPO_ROOT/packaging/arch/PKGBUILD" | cut -d= -f2 | tr -d '[:space:]')"
ARCH="${ARCH:-x86_64}"
OUT_APPIMAGE="$OUT_DIR/OpenINZONE-${VERSION}-${ARCH}.AppImage"

WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

BIN_PATH="$PREBUILT_BIN"
if [ -z "$BIN_PATH" ]; then
    cd "$REPO_ROOT"
    if [ ! -d "$REPO_ROOT/frontend/node_modules" ]; then
        npm --prefix frontend ci
    fi
    npm --prefix frontend run build
    BIN_PATH="$WORK_DIR/openinzone"
    go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o "$BIN_PATH"
fi

echo "==> Assembling AppDir..."
APPDIR="$WORK_DIR/AppDir"
mkdir -p \
    "$APPDIR/usr/bin" \
    "$APPDIR/usr/lib" \
    "$APPDIR/usr/share/applications" \
    "$APPDIR/usr/share/icons/hicolor/scalable/apps" \
    "$APPDIR/usr/share/icons/hicolor/64x64/apps"

install -m 755 "$BIN_PATH" "$APPDIR/usr/bin/openinzone"

# Bundle hidapi-hidraw shared library if present so distros without it preinstalled work cleanly
for so in /usr/lib/libhidapi-hidraw.so* /usr/lib/x86_64-linux-gnu/libhidapi-hidraw.so*; do
    if [ -e "$so" ]; then
        cp -av "$so" "$APPDIR/usr/lib/"
    fi
done

install -m 644 "$REPO_ROOT/packaging/linux/openinzone.desktop" "$APPDIR/openinzone.desktop"
install -m 644 "$REPO_ROOT/packaging/linux/openinzone.desktop" "$APPDIR/usr/share/applications/openinzone.desktop"
install -m 644 "$REPO_ROOT/assets/openinzone.svg" "$APPDIR/openinzone.svg"
install -m 644 "$REPO_ROOT/assets/openinzone.svg" "$APPDIR/.DirIcon"
install -m 644 "$REPO_ROOT/assets/openinzone.svg" "$APPDIR/usr/share/icons/hicolor/scalable/apps/openinzone.svg"
install -m 644 "$REPO_ROOT/frontend/public/inzone-assets/resources/app_notify_icon.png" "$APPDIR/usr/share/icons/hicolor/64x64/apps/openinzone.png"
install -m 644 "$REPO_ROOT/packaging/linux/99-openinzone.rules" "$APPDIR/99-openinzone.rules"

cat <<'EOF' > "$APPDIR/AppRun"
#!/usr/bin/env sh
SELF_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
export APPDIR="$SELF_DIR"
export LD_LIBRARY_PATH="$SELF_DIR/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec "$SELF_DIR/usr/bin/openinzone" "$@"
EOF
chmod 755 "$APPDIR/AppRun"

echo "==> Downloading appimagetool (${ARCH})..."
TOOL_BIN="$WORK_DIR/appimagetool-${ARCH}.AppImage"
wget -q -O "$TOOL_BIN" "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-${ARCH}.AppImage"
chmod +x "$TOOL_BIN"

(
    cd "$WORK_DIR"
    "$TOOL_BIN" --appimage-extract >/dev/null
    ARCH="$ARCH" "$WORK_DIR/squashfs-root/AppRun" "$APPDIR" "$OUT_APPIMAGE"
)

chmod +x "$OUT_APPIMAGE"
echo "==> Smoke-testing $OUT_APPIMAGE (--version)..."
"$OUT_APPIMAGE" --appimage-extract-and-run --version
echo "Built $OUT_APPIMAGE"
