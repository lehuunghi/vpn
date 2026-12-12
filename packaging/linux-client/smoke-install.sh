#!/usr/bin/env bash
set -euo pipefail
[[ ${GITHUB_ACTIONS:-} == true && $(id -u) == 0 ]] || { echo 'Disposable CI only.' >&2; exit 1; }
[[ ! -e /var/lib/vpn20-client && ! -e /usr/local/bin/vpn20-client ]] || { echo 'Refusing existing installation.' >&2; exit 1; }
archive="$(realpath "$1")"
work="$(mktemp -d)"
tar -xzf "$archive" -C "$work"
trap 'bash "$work/uninstall.sh"' EXIT
bash "$work/install.sh"
systemctl is-active --quiet vpn20-client
touch /var/lib/vpn20-client/upgrade-marker
bash "$work/install.sh"
test -f /var/lib/vpn20-client/upgrade-marker
/usr/local/bin/vpn20-client status >/dev/null
if [[ -n ${VPN20_INSTALLED_TEST_BIN:-} ]]; then
  GITHUB_ACTIONS=true VPN20_UNIX_INSTALLED_TEST=1 VPN20_CLIENT_TEST_BINARY=/usr/local/bin/vpn20-client "$VPN20_INSTALLED_TEST_BIN" -test.v -test.timeout=4m -test.run '^TestUnixInstalledClientTraffic$'
fi
sha256sum /var/lib/vpn20-client/{vault.key,profiles.enc} > "$work/vault-before.txt"
bash "$work/install.sh"
test -f /var/lib/vpn20-client/upgrade-marker
/usr/local/bin/vpn20-client status >/dev/null
sha256sum /var/lib/vpn20-client/{vault.key,profiles.enc} > "$work/vault-after.txt"
cmp "$work/vault-before.txt" "$work/vault-after.txt"
bash "$work/uninstall.sh"
test -d /var/lib/vpn20-client
echo 'PASS: Linux Client install, service, upgrade, uninstall with data retention'
