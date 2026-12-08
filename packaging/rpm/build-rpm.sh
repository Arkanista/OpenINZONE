#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-$REPO_ROOT/dist/rpm}"
PREBUILT_BIN="${2:-}"
mkdir -p "$OUT_DIR"
OUT_DIR="$(cd "$OUT_DIR" && pwd)"

VERSION="$(grep -E '^pkgver=' "$REPO_ROOT/packaging/arch/PKGBUILD" | cut -d= -f2 | tr -d '[:space:]')"
PKGREL="$(grep -E '^pkgrel=' "$REPO_ROOT/packaging/arch/PKGBUILD" | cut -d= -f2 | tr -d '[:space:]')"

TOPDIR="$(mktemp -d)"
trap 'rm -rf "$TOPDIR"' EXIT
mkdir -p "$TOPDIR"/{BUILD,BUILDROOT,RPMS,SOURCES,SPECS,SRPMS}

BIN_PATH="$PREBUILT_BIN"
if [ -z "$BIN_PATH" ]; then
    cd "$REPO_ROOT"
    if [ ! -d "$REPO_ROOT/frontend/node_modules" ]; then
        npm --prefix frontend ci
    fi
    npm --prefix frontend run build
    BIN_PATH="$TOPDIR/SOURCES/openinzone"
    go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o "$BIN_PATH"
fi

cat <<EOF > "$TOPDIR/SPECS/openinzone.spec"
%global debug_package %{nil}

Name:           openinzone
Version:        ${VERSION}
Release:        ${PKGREL}%{?dist}
Summary:        Linux GUI controller for Sony INZONE devices
License:        MIT
URL:            https://github.com/Arkanista/OpenINZONE

Requires:       gtk4
Requires:       webkitgtk6.0
Requires:       hidapi
Requires:       libusb1
Requires:       systemd-libs
Requires:       hicolor-icon-theme
Recommends:     upower libnotify

%description
OpenINZONE is an unofficial Linux controller for Sony INZONE headphones,
earbuds, mice, and keyboards, featuring battery monitoring, Noise Control (ANC),
EQ tuning, and desktop notifications.

%install
install -Dm 755 ${BIN_PATH} %{buildroot}%{_bindir}/openinzone
install -Dm 644 %{sourcedir}/packaging/linux/99-openinzone.rules %{buildroot}%{_prefix}/lib/udev/rules.d/99-openinzone.rules
install -Dm 644 %{sourcedir}/packaging/linux/openinzone.desktop %{buildroot}%{_datadir}/applications/openinzone.desktop
install -Dm 644 %{sourcedir}/assets/openinzone.svg %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/openinzone.svg
install -Dm 644 %{sourcedir}/frontend/public/inzone-assets/resources/app_notify_icon.png %{buildroot}%{_datadir}/icons/hicolor/64x64/apps/openinzone.png
install -Dm 644 %{sourcedir}/LICENSE %{buildroot}%{_defaultlicensedir}/%{name}/LICENSE
install -Dm 644 %{sourcedir}/README.md %{buildroot}%{_docdir}/%{name}/README.md

%post
udevadm control --reload-rules >/dev/null 2>&1 || :
udevadm trigger --subsystem-match=hidraw >/dev/null 2>&1 || :
update-desktop-database -q %{_datadir}/applications >/dev/null 2>&1 || :
gtk-update-icon-cache -f %{_datadir}/icons/hicolor >/dev/null 2>&1 || :

%postun
udevadm control --reload-rules >/dev/null 2>&1 || :
udevadm trigger --subsystem-match=hidraw >/dev/null 2>&1 || :
update-desktop-database -q %{_datadir}/applications >/dev/null 2>&1 || :
gtk-update-icon-cache -f %{_datadir}/icons/hicolor >/dev/null 2>&1 || :

%files
%license LICENSE
%doc README.md
%{_bindir}/openinzone
%{_prefix}/lib/udev/rules.d/99-openinzone.rules
%{_datadir}/applications/openinzone.desktop
%{_datadir}/icons/hicolor/scalable/apps/openinzone.svg
%{_datadir}/icons/hicolor/64x64/apps/openinzone.png
EOF

rpmbuild -bb \
    --define "_topdir $TOPDIR" \
    --define "sourcedir $REPO_ROOT" \
    "$TOPDIR/SPECS/openinzone.spec"

cp "$TOPDIR"/RPMS/*/*.rpm "$OUT_DIR/"
ls -la "$OUT_DIR"/*.rpm
