#!/usr/bin/env bash
# Downloads the official GoodbyeDPI release and copies the x86_64 files into payload/.
# The files are verified against pinned SHA-256 hashes; the build stops if they differ.
# Offline: GOODBYEDPI_ZIP=/path/to/goodbyedpi-0.2.3rc3-2.zip ./scripts/fetch-goodbyedpi.sh
set -euo pipefail

VERSION="0.2.3rc3"
ZIP="goodbyedpi-0.2.3rc3-2.zip"
URL="https://github.com/ValdikSS/GoodbyeDPI/releases/download/${VERSION}/${ZIP}"

declare -A SHA256=(
  [goodbyedpi.exe]=8d412b094bb9c137ff25ba9a794d1122ecc84bb776debff6c249723a13cc31cd
  [WinDivert.dll]=6110bfa44667405179c3e15e12af1b62037e447ed59b054b19042032995e6c7e
  [WinDivert64.sys]=e69b5ba3f0cd6cfb2983e442636e7f0b342b61b15264b0328317d4559c82cf50
)

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="$ROOT/payload"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if [[ -n "${GOODBYEDPI_ZIP:-}" ]]; then
  echo "Using local archive $GOODBYEDPI_ZIP"
  cp "$GOODBYEDPI_ZIP" "$TMP/$ZIP"
else
  echo "Downloading $URL"
  curl -fsSL "$URL" -o "$TMP/$ZIP"
fi
unzip -q "$TMP/$ZIP" -d "$TMP/x"

fail=0
for f in "${!SHA256[@]}"; do
  src="$(find "$TMP/x" -path "*x86_64/$f" | head -n1)"
  if [[ -z "$src" ]]; then echo "ERROR: $f not found in $ZIP"; fail=1; continue; fi
  got="$(sha256sum "$src" | cut -d' ' -f1)"
  if [[ "$got" != "${SHA256[$f]}" ]]; then
    echo "ERROR: SHA-256 mismatch for $f"
    echo "  expected ${SHA256[$f]}"
    echo "  got      $got"
    fail=1; continue
  fi
  cp "$src" "$DEST/$f"
  echo "OK  $f"
done
exit $fail
