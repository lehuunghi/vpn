#!/usr/bin/env bash
set -euo pipefail
[[ $(id -u) == 0 && $(uname -s) == Linux ]] || { echo 'Run with sudo on Linux.' >&2; exit 1; }
systemctl disable --now vpn20-client.service 2>/dev/null || true
rm -f /etc/systemd/system/vpn20-client.service /usr/local/share/applications/vpn20-client.desktop /usr/local/bin/vpn20-client /usr/local/bin/vpn20-client-open
systemctl daemon-reload
rm -f /usr/local/share/icons/hicolor/scalable/apps/vpn20.svg
echo 'VPN20 Client removed. Profiles and keys are retained in /var/lib/vpn20-client.'
