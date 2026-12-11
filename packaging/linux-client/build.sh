#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
version="${VPN20_VERSION:-$(tr -d '\r\n' < VERSION)}"
arch="${1:-$(go env GOHOSTARCH)}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([+-][a-zA-Z0-9.-]+)?$ ]] || exit 1
[[ "$arch" == amd64 || "$arch" == arm64 ]] || exit 1
stage="dist/linux-client-$arch"
mkdir -p "$stage/licenses" dist/release
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$stage/vpn20-client" ./cmd/vpn20-client
cp LICENSE NOTICE "$stage/"
cp web/public/favicon.svg "$stage/vpn20.svg"
cp docs/multi-platform.md "$stage/INSTALL.md"
cp packaging/linux-client/{install.sh,uninstall.sh,vpn20-client.service,vpn20-client.desktop,vpn20-client-open} "$stage/"
chmod 0755 "$stage/vpn20-client" "$stage/install.sh" "$stage/uninstall.sh"
printf 'Corresponding source: https://github.com/lehuunghi/vpn/tree/%s\n' "$(git rev-parse HEAD)" > "$stage/SOURCE.txt"
while IFS='|' read -r module directory; do
  [[ -d "$directory" ]] || continue
  target="$stage/licenses/${module//\//_}"
  for file in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
    [[ -f "$file" ]] || continue
    mkdir -p "$target"; cp "$file" "$target/"
  done
done < <(go list -m -f '{{.Path}}|{{.Dir}}' all)
tar -C "$stage" --owner=0 --group=0 -czf "dist/release/VPN20-Client-$version-linux-$arch.tar.gz" vpn20-client vpn20-client-open install.sh uninstall.sh vpn20-client.service vpn20-client.desktop vpn20.svg LICENSE NOTICE SOURCE.txt INSTALL.md licenses
sha256sum "dist/release/VPN20-Client-$version-linux-$arch.tar.gz"
