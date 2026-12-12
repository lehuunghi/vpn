#!/bin/bash
set -euo pipefail
[[ $(id -u) == 0 && $(uname -s) == Darwin ]] || { echo 'Run with sudo on macOS.' >&2; exit 1; }
role="${1:-client}"
case "$role" in
client) binary=vpn20-client; label=com.tn20.vpn20.client; data='/Library/Application Support/VPN20Client'; app='VPN20 Client';;
server) binary=vpn20; label=com.tn20.vpn20.server; data='/Library/Application Support/VPN20'; app='VPN20 Server';;
*) echo 'Usage: sudo ./install.sh client|server' >&2; exit 1;;
esac
root="$(cd "$(dirname "$0")" && pwd)"
[[ -f "$root/$binary" && -f "$root/$label.plist" ]] || { echo 'Incomplete macOS package.' >&2; exit 1; }
"$root/$binary" version
/usr/bin/plutil -lint "$root/$label.plist"
/bin/launchctl bootout "system/$label" 2>/dev/null || true
/usr/bin/install -d -m 0755 /usr/local/bin
/usr/bin/install -d -m 0700 "$data"
if [[ -f "/usr/local/bin/$binary" ]]; then /bin/cp -p "/usr/local/bin/$binary" "/usr/local/bin/$binary.previous"; fi
/usr/bin/install -m 0755 "$root/$binary" "/usr/local/bin/$binary.new"
/bin/mv "/usr/local/bin/$binary.new" "/usr/local/bin/$binary"
/usr/bin/install -o root -g wheel -m 0644 "$root/$label.plist" "/Library/LaunchDaemons/$label.plist"
/bin/launchctl bootstrap system "/Library/LaunchDaemons/$label.plist"
/usr/bin/ditto "$root/$app.app" "/Applications/$app.app"
for ((i=0;i<20;i++)); do
  if [[ "$role" == client ]]; then
    if /usr/local/bin/vpn20-client status >/dev/null 2>&1; then echo "Installed $app. Open /Applications/$app.app"; exit 0; fi
  elif /usr/local/bin/vpn20 healthcheck >/dev/null 2>&1; then echo "Installed $app. Open http://127.0.0.1:51821"; exit 0
  fi
  sleep 1
done
echo "Service failed readiness check. Inspect /Library/Logs/VPN20${role}.log. Existing data is retained." >&2
if [[ -f "/usr/local/bin/$binary.previous" ]]; then
 /bin/launchctl bootout "system/$label" 2>/dev/null || true
 /bin/cp -p "/usr/local/bin/$binary.previous" "/usr/local/bin/$binary"
 /bin/launchctl bootstrap system "/Library/LaunchDaemons/$label.plist"
fi
exit 1
