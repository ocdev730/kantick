#!/usr/bin/env bash
# Build the x86_64 Debian/Ubuntu .deb for current releases (GTK4 + WebKitGTK 6.0).
# Requirements:
#   sudo apt install golang gcc pkg-config libgtk-4-dev \
#     libwebkitgtk-6.0-dev nodejs npm dpkg-dev
#   CGO_ENABLED=0 go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

for cmd in wails3 dpkg-deb pkg-config; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "error: '$cmd' not found in PATH" >&2
    exit 1
  fi
done

VERSION="${VERSION:-$(sed -n 's/.*"productVersion"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' wails.json | head -n 1)}"
if [[ -z "$VERSION" ]]; then
  echo "error: could not read info.productVersion from wails.json" >&2
  exit 1
fi

if ! pkg-config --exists gtk4 || ! pkg-config --exists webkitgtk-6.0; then
  echo "error: install libgtk-4-dev libwebkitgtk-6.0-dev" >&2
  exit 1
fi

wails3 build

BIN="$ROOT/bin/KanTick"
if [[ ! -x "$BIN" ]]; then
  echo "error: expected binary not found at $BIN" >&2
  exit 1
fi

OUTDIR="$ROOT/build/deb"
PKG="$OUTDIR/kantick_${VERSION}_amd64"
rm -rf "$OUTDIR"
mkdir -p "$PKG/DEBIAN" \
  "$PKG/usr/bin" \
  "$PKG/usr/share/applications" \
  "$PKG/usr/share/icons/hicolor/scalable/apps" \
  "$PKG/usr/share/pixmaps" \
  "$PKG/usr/share/doc/kantick"

install -m 0755 "$BIN" "$PKG/usr/bin/KanTick"
install -m 0644 packaging/linux/com.kantick.app.desktop "$PKG/usr/share/applications/com.kantick.app.desktop"
install -m 0644 docs/icono.svg "$PKG/usr/share/icons/hicolor/scalable/apps/com.kantick.app.svg"
install -m 0644 build/appicon.png "$PKG/usr/share/pixmaps/com.kantick.app.png"
install -m 0644 LICENSE "$PKG/usr/share/doc/kantick/copyright"
install -m 0644 THIRD_PARTY_NOTICES.md "$PKG/usr/share/doc/kantick/THIRD_PARTY_NOTICES.md"

SIZE="$(du -sk "$PKG/usr" | cut -f1)"
sed \
  -e "s/@VERSION@/$VERSION/g" \
  -e "s/@INSTALLED_SIZE@/$SIZE/g" \
  packaging/debian/control.in > "$PKG/DEBIAN/control"
chmod 0644 "$PKG/DEBIAN/control"

dpkg-deb --build --root-owner-group "$PKG" "$OUTDIR/kantick_${VERSION}_amd64.deb"

echo
echo "DEB built: $OUTDIR/kantick_${VERSION}_amd64.deb (GTK4 + WebKitGTK 6.0)"
