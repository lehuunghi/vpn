#!/bin/bash
set -euo pipefail
[[ ${GITHUB_ACTIONS:-} == true && $(id -u) == 0 && $(uname -s) == Darwin ]] || { echo 'Disposable macOS CI only.' >&2; exit 1; }
[[ ! -e '/Library/Application Support/VPN20' && ! -e '/Library/Application Support/VPN20Client' ]] || { echo 'Refusing existing VPN20 data.' >&2; exit 1; }
client="$1"; server="$2"
cleanup(){ bash packaging/macos/uninstall.sh client; bash packaging/macos/uninstall.sh server; }
trap cleanup EXIT
installer -pkg "$server" -target /
/usr/local/bin/vpn20 healthcheck
touch '/Library/Application Support/VPN20/upgrade-marker'
installer -pkg "$server" -target /
test -f '/Library/Application Support/VPN20/upgrade-marker'
installer -pkg "$client" -target /
/usr/local/bin/vpn20-client status >/dev/null
touch '/Library/Application Support/VPN20Client/upgrade-marker'
if [[ -n ${VPN20_INSTALLED_TEST_BIN:-} ]]; then
  GITHUB_ACTIONS=true VPN20_UNIX_INSTALLED_TEST=1 VPN20_CLIENT_TEST_BINARY=/usr/local/bin/vpn20-client "$VPN20_INSTALLED_TEST_BIN" -test.v -test.timeout=4m -test.run '^TestUnixInstalledClientTraffic$'
fi
installer -pkg "$client" -target /
test -f '/Library/Application Support/VPN20Client/upgrade-marker'
/usr/local/bin/vpn20-client status >/dev/null
cleanup
test -d '/Library/Application Support/VPN20'
test -d '/Library/Application Support/VPN20Client'
echo 'PASS: macOS Client/Server pkg, launchd, upgrade, uninstall with data retention'
