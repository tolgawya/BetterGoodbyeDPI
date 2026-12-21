#!/usr/bin/env bash
# Cross-compiles BetterGoodbyeDPI.exe from Linux/macOS. Requires Go and network access.
#   VERSION=v1.0.0 ./build.sh
set -euo pipefail
cd "$(dirname "$0")"
VERSION="${VERSION:-dev}"
NUM="${VERSION#v}"; [[ "$NUM" =~ ^[0-9]+(\.[0-9]+)*$ ]] || NUM="0.0.0"
[[ -f payload/goodbyedpi.exe ]] || bash scripts/fetch-goodbyedpi.sh
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --product-version "$NUM" --file-version "$NUM"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -s -w -X main.appVersion=${VERSION}" -o BetterGoodbyeDPI.exe .
echo "Built BetterGoodbyeDPI.exe ($VERSION)"
