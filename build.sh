#!/usr/bin/env bash
# Cross-compiles BetterGoodbyeDPI.exe from Linux/macOS and packs the release zip in dist/.
# Requires Go, zip and network access.
#   VERSION=v1.0.1 bash build.sh
set -euo pipefail
cd "$(dirname "$0")"
VERSION="${VERSION:-dev}"
NUM="${VERSION#v}"; [[ "$NUM" =~ ^[0-9]+(\.[0-9]+)*$ ]] || NUM="0.0.0"
[[ -f payload/goodbyedpi.exe ]] || bash scripts/fetch-goodbyedpi.sh
go test ./internal/...
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --product-version "$NUM" --file-version "$NUM"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -X main.appVersion=${VERSION}" -o BetterGoodbyeDPI.exe .

DIR=dist/BetterGoodbyeDPI
rm -rf dist && mkdir -p "$DIR/goodbyedpi"
cp BetterGoodbyeDPI.exe LICENSE THIRD_PARTY_NOTICES.md "$DIR/"
cp payload/goodbyedpi.exe payload/WinDivert.dll payload/WinDivert64.sys "$DIR/goodbyedpi/"
cp -r payload/licenses "$DIR/licenses"
# Microsoft's signed loader: with this file on disk, go-webview2 does not unpack its own copy in memory.
install -m 644 "$(go list -m -f '{{.Dir}}' github.com/jchv/go-webview2)/webviewloader/sdk/x64/WebView2Loader.dll" "$DIR/"
(cd dist && zip -qrX "BetterGoodbyeDPI-${VERSION}.zip" BetterGoodbyeDPI)
echo "Built dist/BetterGoodbyeDPI-${VERSION}.zip"
