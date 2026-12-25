#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

python3 "$ROOT/scripts/make_icon.py"
(
  cd "$ROOT/windows"
  x86_64-w64-mingw32-windres -i app.rc -o "$ROOT/cmd/usb-resetter/rsrc_windows_amd64.syso"
)

mkdir -p "$ROOT/bin" /opt/cursor/artifacts
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o "$ROOT/bin/USB-Resetter.exe" ./cmd/usb-resetter
cp "$ROOT/bin/USB-Resetter.exe" /opt/cursor/artifacts/USB-Resetter.exe
ls -lh "$ROOT/bin/USB-Resetter.exe" /opt/cursor/artifacts/USB-Resetter.exe
