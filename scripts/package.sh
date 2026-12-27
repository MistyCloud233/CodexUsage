#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist
if [[ "$1" == windows ]]; then
  for arch in amd64 arm64; do
    name=x64
    if [[ "$arch" == arm64 ]]; then name=arm64; fi
    go run github.com/akavel/rsrc@v0.10.2 -arch "$arch" -manifest assets/windows.manifest -ico assets/app.ico -o "rsrc_windows_$arch.syso"
    CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -buildvcs=false -trimpath -tags 'production,desktop' \
      -ldflags='-s -w -H=windowsgui' -o "dist/CodexUsage-Windows-$name.exe" .
  done
elif [[ "$1" == macos ]]; then
  # Keep temporary app bundles out of Spotlight and the application launcher.
  scratch=$(mktemp -d "${TMPDIR:-/tmp}/CodexUsage.XXXXXX")
  trap 'rm -rf "$scratch"' EXIT
  stage="$scratch/package.noindex"
  export MACOSX_DEPLOYMENT_TARGET=14.0
  export CGO_CFLAGS="-mmacosx-version-min=14.0"
  export CGO_LDFLAGS="-mmacosx-version-min=14.0"
  app="$stage/image/CodexUsage.app"
  mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
  for arch in arm64 amd64; do
    CGO_ENABLED=1 GOARCH="$arch" go build -buildvcs=false -trimpath -tags 'production,desktop' \
      -ldflags="-s -w -extldflags '-framework UniformTypeIdentifiers'" -o "$stage/$arch" .
  done
  lipo -create "$stage/arm64" "$stage/amd64" -output "$app/Contents/MacOS/CodexUsage"
  cp assets/app.icns web/NOTICE.txt "$app/Contents/Resources/"
  cp assets/Info.plist "$app/Contents/"
  codesign --force --sign - --timestamp=none "$app"
  codesign --verify --deep --strict "$app"
  ditto -c -k --keepParent --norsrc "$app" dist/CodexUsage-macOS-universal.zip
  ditto -x -k dist/CodexUsage-macOS-universal.zip "$stage/check"
  diff -qr "$app" "$stage/check/CodexUsage.app"
  ln -s /Applications "$stage/image/Applications"
  hdiutil create -ov -volname CodexUsage -format UDZO -srcfolder "$stage/image" dist/CodexUsage-macOS-universal.dmg
  hdiutil verify dist/CodexUsage-macOS-universal.dmg
else
  echo 'Choose macos or windows' >&2
  exit 1
fi
