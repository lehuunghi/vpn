#!/usr/bin/env bash
set -euo pipefail
[[ $(id -u) == 0 && $(uname -s) == Linux ]] || { echo 'Run with sudo on Linux.' >&2; exit 1; }
for tool in systemctl ip; do command -v "$tool" >/dev/null || { echo "Install required command: $tool" >&2; exit 1; }; done
root="$(cd "$(dirname "$0")" && pwd)"
[[ -f "$root/vpn20-client" && -f "$root/vpn20-client.service" ]] || { echo 'Run install.sh inside the extracted VPN20 Client package.' >&2; exit 1; }
"$root/vpn20-client" version
install -d -m 0700 /var/lib/vpn20-client
systemctl stop vpn20-client.service 2>/dev/null || true
if [[ -f /usr/local/bin/vpn20-client ]]; then cp -p /usr/local/bin/vpn20-client /usr/local/bin/vpn20-client.previous; fi
install -m 0755 "$root/vpn20-client" /usr/local/bin/vpn20-client.new
mv /usr/local/bin/vpn20-client.new /usr/local/bin/vpn20-client
install -m 0755 "$root/vpn20-client-open" /usr/local/bin/vpn20-client-open
install -m 0644 "$root/vpn20-client.service" /etc/systemd/system/vpn20-client.service
install -d -m 0755 /usr/local/share/applications
install -m 0644 "$root/vpn20-client.desktop" /usr/local/share/applications/vpn20-client.desktop
install -d -m 0755 /usr/local/share/icons/hicolor/scalable/apps
install -m 0644 "$root/vpn20.svg" /usr/local/share/icons/hicolor/scalable/apps/vpn20.svg
systemctl daemon-reload
systemctl enable --now vpn20-client.service
for ((i=0;i<15;i++)); do
  if /usr/local/bin/vpn20-client status >/dev/null 2>&1; then
    echo 'VPN20 Client installed. Open VPN20 Client from Applications, or run: sudo vpn20-client ui'
    echo 'Internet mode requires systemd-resolved and resolvectl. Data in /var/lib/vpn20-client is retained on upgrade.'
    exit 0
  fi
  sleep 1
done
echo 'Client did not become ready. Inspect: journalctl -u vpn20-client. Data has been retained.' >&2
if [[ -f /usr/local/bin/vpn20-client.previous ]]; then systemctl stop vpn20-client; cp -p /usr/local/bin/vpn20-client.previous /usr/local/bin/vpn20-client; systemctl start vpn20-client; fi
exit 1
