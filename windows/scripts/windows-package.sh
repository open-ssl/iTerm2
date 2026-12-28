#!/bin/sh
# Cross-builds the Windows x64 terminal into dist-windows/ (run via `make windows`; frontend must be built).
#   iTerm2.exe / iTerm2-Setup.exe (needs makensis: brew install makensis) / iTerm2-windows-x64.zip (fallback)
set -eu
cd "$(dirname "$0")/.."
VERSION=${VERSION:-0.1.0}
OUT=dist-windows
rm -rf "$OUT"; mkdir -p "$OUT"
SYSO=resource_windows_amd64.syso
trap 'rm -f "$SYSO"' EXIT
MAJ=$(echo "$VERSION" | cut -d. -f1); MIN=$(echo "$VERSION" | cut -d. -f2); PAT=$(echo "$VERSION" | cut -d. -f3)
VI="$OUT/versioninfo.json"
printf '%s\n' \
  "{\"FixedFileInfo\":{\"FileVersion\":{\"Major\":$MAJ,\"Minor\":$MIN,\"Patch\":${PAT:-0},\"Build\":0},\"ProductVersion\":{\"Major\":$MAJ,\"Minor\":$MIN,\"Patch\":${PAT:-0},\"Build\":0}}," \
  "\"StringFileInfo\":{\"ProductName\":\"iTerm2\",\"FileDescription\":\"iTerm2 for Windows\",\"ProductVersion\":\"$VERSION\",\"FileVersion\":\"$VERSION\"}," \
  "\"IconPath\":\"$PWD/build/windows/icon.ico\",\"ManifestPath\":\"$PWD/build/windows/app.manifest\"}" > "$VI"
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1 -64 -o "$SYSO" "$VI" \
  || { echo "note: exe resources not embedded (goversioninfo failed)" >&2; rm -f "$SYSO"; }
rm -f "$VI"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath -ldflags="-w -s -H windowsgui" -o "$OUT/iTerm2.exe" .
cp build/windows/icon.ico "$OUT/icon.ico"
if command -v makensis >/dev/null; then
  makensis -V2 -DVERSION="$VERSION" -DSRCDIR="$PWD/$OUT" -DOUTFILE="$PWD/$OUT/iTerm2-Setup.exe" build/windows/installer.nsi >&2
  echo "$OUT/iTerm2-Setup.exe"
else
  echo "note: makensis not found (brew install makensis): producing a zip" >&2
  ( cd "$OUT" && zip -q iTerm2-windows-x64.zip iTerm2.exe )
  echo "$OUT/iTerm2-windows-x64.zip"
fi
