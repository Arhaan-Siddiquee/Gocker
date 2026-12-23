#!/usr/bin/env bash
set -euo pipefail
os=$(go env GOOS)
arch=$(go env GOARCH)
v=${VERSION:-0.1.0-dev}
[[ "$v" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-z0-9.]+)?$ ]]
mkdir -p out dist
stem="gocker-desktop-$os-$arch"
cli="gocker-$os-$arch"
ld="-s -w -X github.com/Arhaan-Siddiquee/Gocker/internal/engine.Version=$v"
tags=desktop,production
ext=''
case "$os" in
  linux) tags+=,webkit2_41 ;;
  windows) ext=.exe ;;
  darwin)
    export MACOSX_DEPLOYMENT_TARGET=12.0
    export CGO_LDFLAGS="-framework UniformTypeIdentifiers"
    ;;
  *) exit 1 ;;
esac
go build -trimpath -ldflags "$ld" -o "out/gocker$ext" ./cmd/gocker
cp "out/gocker$ext" "dist/$cli$ext"
if [[ "$os" = windows ]]; then ld+=" -H windowsgui"; fi
go build -trimpath -tags "$tags" -ldflags "$ld" -o "out/gocker-desktop$ext" .
test "$(out/gocker$ext version | tr -d '\r')" = "$v"
case "$os" in
  linux)
    d=$(mktemp -d)
    trap 'rm -rf "$d"' EXIT
    mkdir -p "$d/DEBIAN" "$d/usr/share/applications" "$d/usr/share/icons/hicolor/scalable/apps"
    install -Dm755 out/gocker "$d/usr/bin/gocker"
    install -Dm755 out/gocker-desktop "$d/usr/bin/gocker-desktop"
    install -m644 shared/mark.svg "$d/usr/share/icons/hicolor/scalable/apps/gocker.svg"
    cat >"$d/DEBIAN/control" <<EOF
Package: gocker-desktop
Version: $(echo "$v" | tr - "~")
Architecture: $arch
Maintainer: Gocker <85843373+Arhaan-Siddiquee@users.noreply.github.com>
Depends: libwebkit2gtk-4.1-0, libgtk-3-0, podman (>= 4.9), uidmap, slirp4netns, dbus-user-session
Recommends: fuse-overlayfs, gnome-keyring
Description: Local rootless container manager with a desktop interface and CLI
EOF
    cat >"$d/usr/share/applications/gocker.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Gocker Desktop
Icon=gocker
Exec=/usr/bin/gocker-desktop
Categories=Development;System;
Terminal=false
EOF
    dpkg-deb --root-owner-group --build "$d" "dist/$stem.deb"
    dpkg-deb --info "dist/$stem.deb"
    ;;
  windows)
    powershell.exe -NoProfile -Command "Compress-Archive -Force -Path out/gocker.exe,out/gocker-desktop.exe -DestinationPath dist/$stem.zip"
    ;;
  darwin)
    app="out/Gocker Desktop.app"
    mkdir -p "$app/Contents/MacOS"
    cp out/gocker out/gocker-desktop "$app/Contents/MacOS/"
    cat > "$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>gocker-desktop</string>
<key>CFBundleIdentifier</key><string>io.github.arhaan-siddiquee.gocker</string>
<key>CFBundleName</key><string>Gocker Desktop</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>${v%%-*}</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
EOF
    plutil -lint "$app/Contents/Info.plist"
    codesign --force --deep --sign - "$app"
    codesign --verify --deep --strict "$app"
    ditto -c -k --keepParent "$app" "dist/$stem.zip"
    ;;
esac
