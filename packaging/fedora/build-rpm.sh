#!/usr/bin/env bash
# Build the x86_64 Fedora RPM on a Fedora/Linux host.
# Requirements:
#   sudo dnf install golang gcc pkgconf-pkg-config gtk3-devel \
#     webkit2gtk4.1-devel nodejs npm rpm-build
#   go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

for cmd in wails rpmbuild; do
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

# Fedora's current webkit2gtk4.1 requires the webkit2_41 build tag.
wails build -tags webkit2_41 -platform linux/amd64 -o KanTick

BIN="$ROOT/build/bin/KanTick"
if [[ ! -x "$BIN" ]]; then
  echo "error: expected binary not found at $BIN" >&2
  exit 1
fi

TOPDIR="$ROOT/build/rpm"
rm -rf "$TOPDIR"
mkdir -p "$TOPDIR"/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

install -m 0755 "$BIN" "$TOPDIR/SOURCES/KanTick"
install -m 0644 packaging/linux/KanTick.desktop "$TOPDIR/SOURCES/KanTick.desktop"
install -m 0644 docs/icono.svg "$TOPDIR/SOURCES/KanTick.svg"
install -m 0644 build/appicon.png "$TOPDIR/SOURCES/KanTick.png"
install -m 0644 LICENSE "$TOPDIR/SOURCES/LICENSE"
install -m 0644 THIRD_PARTY_NOTICES.md "$TOPDIR/SOURCES/THIRD_PARTY_NOTICES.md"
install -m 0644 packaging/fedora/kantick.spec "$TOPDIR/SPECS/kantick.spec"

rpmbuild --define "_topdir $TOPDIR" --define "kantick_version $VERSION" \
  -bb "$TOPDIR/SPECS/kantick.spec"

echo
echo "RPM built under $TOPDIR/RPMS/x86_64/"
