#!/usr/bin/env bash
# Builds "build/<arch>/Keyboard Overlay.app" so macOS lists it by name in
# System Settings → Privacy & Security → Input Monitoring.
#
#   ./scripts/bundle-macos.sh             # this Mac's architecture
#   ARCH=arm64 ./scripts/bundle-macos.sh  # Apple Silicon
#   ARCH=amd64 ./scripts/bundle-macos.sh  # Intel
#   ZIP=1 ...                             # also write build/KeyboardOverlay-<version>-macos-<chip>.zip
#
# Signing: uses SIGN_IDENTITY if set, otherwise the first "Apple Development" /
# "Developer ID Application" identity in your keychain, otherwise ad-hoc.
# With ad-hoc signing macOS forgets the Input Monitoring grant on every rebuild.
set -euo pipefail
cd "$(dirname "$0")/.."

BIN=keyboard-overlay
VERSION=$(cat VERSION)
ARCH="${ARCH:-$(go env GOARCH)}"
case "$ARCH" in
  arm64) CHIP=apple-silicon ;;
  amd64) CHIP=intel ;;
  *) echo "ARCH must be arm64 or amd64, not '$ARCH'"; exit 1 ;;
esac
OUT="build/$ARCH"
APP="$OUT/Keyboard Overlay.app"

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
# cgo: the macOS event tap is written against Apple's C APIs.
CGO_ENABLED=1 GOARCH="$ARCH" go build -trimpath -o "$APP/Contents/MacOS/$BIN" .
cp assets/AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>Keyboard Overlay</string>
  <key>CFBundleDisplayName</key><string>Keyboard Overlay</string>
  <key>CFBundleExecutable</key><string>$BIN</string>
  <key>CFBundleIdentifier</key><string>io.github.paulleephp.keyboard-overlay</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST

IDENTITY="${SIGN_IDENTITY:-$(security find-identity -v -p codesigning 2>/dev/null \
  | awk -F'"' '/Apple Development|Developer ID Application/ {print $2; exit}' || true)}"
codesign --force --sign "${IDENTITY:--}" "$APP"
echo "Built $APP v$VERSION for $CHIP (signed: ${IDENTITY:-ad-hoc})"

if [[ "${ZIP:-0}" == "1" ]]; then
  ZIPFILE="build/KeyboardOverlay-$VERSION-macos-$CHIP.zip"
  rm -f "$ZIPFILE"
  ditto -c -k --keepParent "$APP" "$ZIPFILE"
  echo "Packaged $ZIPFILE"
fi
