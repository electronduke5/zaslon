#!/bin/bash
# Builds dist/Zaslon.app (Apple Silicon + Intel), dist/Zaslon-macos.zip and dist/Zaslon-macos.dmg.
# The zip is what install.sh and the built-in updater download; the dmg is for the website's download button.
# Signed ad-hoc: free, and enough for install.sh, which downloads without the quarantine flag.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
VERSION="${VERSION#v}"
APP=dist/Zaslon.app
rm -rf "$APP" dist/Zaslon-macos.zip dist/Zaslon-macos.dmg build/mac
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources" build/mac

for arch in arm64 amd64; do
  carch=$([ $arch = amd64 ] && echo x86_64 || echo arm64)
  # The panel window (WebKit) has C++ parts, so both compilers get the target arch.
  CC="clang -arch $carch" CXX="clang++ -arch $carch" CGO_CXXFLAGS="-Wno-deprecated-literal-operator" \
  CGO_ENABLED=1 GOOS=darwin GOARCH=$arch MACOSX_DEPLOYMENT_TARGET=13.0 \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o build/mac/zaslon-$arch ./cmd/zaslon
done
lipo -create build/mac/zaslon-arm64 build/mac/zaslon-amd64 -output "$APP/Contents/MacOS/zaslon"

go run ./tools/mkicons build/icons
iconutil -c icns build/icons/Zaslon.iconset -o "$APP/Contents/Resources/Zaslon.icns"

cat > "$APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>Zaslon</string>
  <key>CFBundleDisplayName</key><string>Zaslon</string>
  <key>CFBundleIdentifier</key><string>dev.local.zaslon</string>
  <key>CFBundleExecutable</key><string>zaslon</string>
  <key>CFBundleIconFile</key><string>Zaslon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHumanReadableCopyright</key><string>Fork of Kordon © Efimov Dev, GPL-3.0</string>
</dict>
</plist>
EOF

codesign --force --deep --sign - "$APP"
(cd dist && ditto -c -k --keepParent Zaslon.app Zaslon-macos.zip)

# Disk image: the app next to a link to /Applications on a background with an arrow
# (scripts/dmg). dmgbuild writes the window layout itself, without driving Finder.
# The layout remembers the volume's mount path, so another "Zaslon" volume must not
# be mounted: this one would land on "/Volumes/Zaslon 1" and lose its background.
if [ -e /Volumes/Zaslon ]; then
  echo "eject /Volumes/Zaslon first: the disk image is laid out at that path" >&2
  exit 1
fi
[ -x build/dmgvenv/bin/dmgbuild ] || {
  python3 -m venv build/dmgvenv
  build/dmgvenv/bin/pip install -q --disable-pip-version-check dmgbuild==1.6.5
}
build/dmgvenv/bin/dmgbuild -s scripts/dmg/settings.py -D app="$APP" Zaslon dist/Zaslon-macos.dmg
echo "built $APP ($VERSION)"
