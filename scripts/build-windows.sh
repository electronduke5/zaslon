#!/bin/bash
# Builds dist/zaslon-windows-amd64.exe and -arm64.exe with the icon and a DPI-aware manifest.
# No cgo on Windows, so this cross-compiles from macOS or Linux.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
VERSION="${VERSION#v}"
mkdir -p dist
go run ./tools/mkicons build/icons

# go-winres writes rsrc_windows_*.syso next to main.go; the Go linker picks them up.
WINVER="$(echo "$VERSION" | grep -Eo '^[0-9]+(\.[0-9]+){0,3}' || echo 0.0.0)"
(cd cmd/zaslon && go run github.com/tc-hib/go-winres@v0.3.3 simply \
  --icon ../../build/icons/icon-256.png --manifest gui \
  --product-name Zaslon --file-description "Zaslon - kill switch for apps" \
  --copyright "GPL-3.0, a fork of Kordon by Efimov Dev" --original-filename zaslon.exe \
  --product-version "$WINVER" --file-version "$WINVER" --arch amd64,arm64)

for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=windows GOARCH=$arch \
    go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$VERSION" \
    -o dist/zaslon-windows-$arch.exe ./cmd/zaslon
done
rm -f cmd/zaslon/rsrc_windows_*.syso
echo "built dist/zaslon-windows-{amd64,arm64}.exe ($VERSION)"
