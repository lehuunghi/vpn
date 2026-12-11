#!/bin/bash
set -euo pipefail
[[ $(uname -s) == Darwin ]] || { echo 'Build .pkg on macOS.' >&2; exit 1; }
cd "$(dirname "$0")/../.."
version="${VPN20_VERSION:-$(tr -d '\r\n' < VERSION)}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
arch="$(go env GOHOSTARCH)"
case "$arch" in amd64) label=intel;; arm64) label=arm64;; *) exit 1;; esac
mkdir -p dist/release
source packaging/licenses.sh
for role in client server; do
  if [[ "$role" == client ]]; then binary=vpn20-client; name='VPN20 Client'; title=Client; symbol=main.version; else binary=vpn20; name='VPN20 Server'; title=Server; symbol=github.com/lehuunghi/vpn/internal/engine.Version; fi
  stage="$PWD/dist/macos-$role-$arch"
  root="$stage/root"; scripts="$stage/scripts"
  mkdir -p "$root/usr/local/bin" "$root/Library/LaunchDaemons" "$root/Applications/$name.app/Contents/MacOS" "$root/usr/local/share/doc/vpn20-$role" "$scripts"
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X $symbol=$version" -o "$root/usr/local/bin/$binary" "./cmd/$binary"
  install -m 0644 "packaging/macos/com.tn20.vpn20.$role.plist" "$root/Library/LaunchDaemons/"
  install -m 0755 "packaging/macos/$role-launcher" "$root/Applications/$name.app/Contents/MacOS/VPN20"
  resources="$root/Applications/$name.app/Contents/Resources"
  icons="$stage/VPN20.iconset"
  mkdir -p "$resources" "$icons"
  for size in 16 32 128 256 512; do
    sips -z "$size" "$size" web/public/icon-512.png --out "$icons/icon_${size}x${size}.png" >/dev/null
    double=$((size*2))
    sips -z "$double" "$double" web/public/icon-512.png --out "$icons/icon_${size}x${size}@2x.png" >/dev/null
  done
  iconutil -c icns "$icons" -o "$resources/VPN20.icns"
  cat > "$root/Applications/$name.app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleExecutable</key><string>VPN20</string><key>CFBundleIconFile</key><string>VPN20.icns</string><key>CFBundleIdentifier</key><string>com.tn20.vpn20.$role.launcher</string><key>CFBundleName</key><string>$name</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>$version</string><key>CFBundleVersion</key><string>$version</string></dict></plist>
EOF
  cp LICENSE NOTICE docs/multi-platform.md "$root/usr/local/share/doc/vpn20-$role/"
  copy_vpn20_licenses "$root/usr/local/share/doc/vpn20-$role/licenses"
  printf 'Corresponding source: https://github.com/lehuunghi/vpn/tree/%s\n' "$(git rev-parse HEAD)" > "$root/usr/local/share/doc/vpn20-$role/SOURCE.txt"
  install -m 0755 packaging/macos/uninstall.sh "$root/usr/local/share/doc/vpn20-$role/uninstall.sh"
  for script in preinstall postinstall; do
    { printf '#!/bin/bash\nset -euo pipefail\nrole=%s\n' "$role"; cat "packaging/macos/pkg-$script.sh"; } > "$scripts/$script"
    chmod 0755 "$scripts/$script"
  done
  output="dist/release/VPN20-$title-$version-macos-$label.pkg"
  if [[ -n ${VPN20_MACOS_APPLICATION_IDENTITY:-} ]]; then
    codesign --force --options runtime --timestamp --sign "$VPN20_MACOS_APPLICATION_IDENTITY" "$root/usr/local/bin/$binary"
    codesign --force --timestamp --sign "$VPN20_MACOS_APPLICATION_IDENTITY" "$root/Applications/$name.app"
  fi
  pkgbuild --root "$root" --scripts "$scripts" --identifier "com.tn20.vpn20.$role.installer" --version "$version" --install-location / "$output"
  if [[ -n ${VPN20_MACOS_INSTALLER_IDENTITY:-} ]]; then
    productsign --sign "$VPN20_MACOS_INSTALLER_IDENTITY" "$output" "$output.signed"
    mv "$output.signed" "$output"
  fi
  shasum -a 256 "$output"
done
