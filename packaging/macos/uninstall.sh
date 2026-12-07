#!/bin/bash
set -euo pipefail
[[ $(id -u) == 0 && $(uname -s) == Darwin ]] || { echo 'Run with sudo on macOS.' >&2; exit 1; }
case "${1:-}" in client) binary=vpn20-client; name='VPN20 Client';; server) binary=vpn20; name='VPN20 Server';; *) echo 'uninstall.sh client|server' >&2; exit 1;; esac
label="com.tn20.vpn20.$1"
/bin/launchctl bootout "system/$label" 2>/dev/null || true
rm -f "/Library/LaunchDaemons/$label.plist" "/usr/local/bin/$binary"
target="/Applications/$name.app"
[[ "$target" == '/Applications/VPN20 Client.app' || "$target" == '/Applications/VPN20 Server.app' ]] || exit 1
rm -rf "$target"
echo 'VPN20 removed. Profiles, server data and keys in /Library/Application Support are retained.'
