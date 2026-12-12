#!/usr/bin/env bash
set -euo pipefail
[[ "${GITHUB_ACTIONS:-}" == true ]] || { echo 'Runtime fixture requires a disposable CI machine.' >&2; exit 1; }
cd "$(dirname "$0")/../.."
mkdir -p artifacts
evidence="$PWD/artifacts"
root="$PWD"
work="$RUNNER_TEMP/vpn20-android-fixture"
mkdir -p "$work"; chmod 700 "$work"
server_pid=''; echo_pid=''; fixture_aliases=()
collect() {
  timeout 10s adb logcat -d -s VPN20Throughput:I '*:S' > "$work/throughput.log" 2>/dev/null || true
  python3 - "$work/throughput.log" "$evidence/android-throughput.json" <<'PY'
import json,pathlib,sys
values=[]
for line in pathlib.Path(sys.argv[1]).read_text(errors='replace').splitlines():
    try:
        value=json.loads(line[line.index('{'):])
        if value.get('bytes_each_direction',0)>0 and value.get('elapsed_ms',0)>0: values.append(value)
    except (ValueError,TypeError): pass
pathlib.Path(sys.argv[2]).write_text(json.dumps(values[-1] if values else {'error':'measurement unavailable; inspect test results'}))
PY
  timeout 10s adb exec-out cat /data/local/tmp/vpn20-ui.png > "$evidence/android-ui.png" 2>/dev/null || true
  for theme in light dark large; do
    timeout 10s adb exec-out cat "/data/local/tmp/vpn20-cards-$theme.png" > "$evidence/android-cards-$theme.png" 2>/dev/null || true
  done
  for screen in options-menu background-settings; do
    timeout 10s adb exec-out cat "/data/local/tmp/vpn20-$screen.png" > "$evidence/android-$screen.png" 2>/dev/null || true
  done
  timeout 10s adb shell cmd power set-mode 0 >/dev/null 2>&1 || true
  timeout 10s adb shell dumpsys battery reset >/dev/null 2>&1 || true
  timeout 10s adb shell dumpsys deviceidle whitelist -vn.com.tn20.vpn20 >/dev/null 2>&1 || true
  timeout 10s adb logcat -d -b crash > "$evidence/android-crash.txt" 2>&1 || true
  if [[ -f "$work/cookies" ]]; then
    curl -fsS --max-time 3 -b "$work/cookies" http://127.0.0.1:51821/api/peers > "$work/peers-final.json" 2>/dev/null || true
    curl -fsS --max-time 3 -b "$work/cookies" http://127.0.0.1:51821/api/status > "$work/status-final.json" 2>/dev/null || true
    python3 - "$work" "$evidence/server-peer-counters.txt" <<'PY'
import json,pathlib,sys
try:
    d=pathlib.Path(sys.argv[1]); peers=json.loads((d/'peers-final.json').read_text()); status=json.loads((d/'status-final.json').read_text())
    summary={'backend':status.get('backend'), 'peers':[{'rx':p['live']['rx'],'tx':p['live']['tx'],'connected':p['live']['connected']} for p in peers]}
    pathlib.Path(sys.argv[2]).write_text(json.dumps(summary))
except (OSError,ValueError,KeyError): pass
PY
  fi
  if [[ -f "$work/server.log" ]]; then
    python3 - "$work/server.log" "$evidence/server-startup.txt" <<'PY'
import pathlib,re,sys
s=pathlib.Path(sys.argv[1]).read_text(errors='replace')[-10000:]
s=re.sub(r'tailcat://\S+','[redacted address]',s,flags=re.I)
s=re.sub(r'(?:nodekey|privkey|mkey):[a-z0-9]+','[redacted key]',s,flags=re.I)
s=re.sub(r'[A-Za-z0-9+/]{43}=','[redacted key]',s)
pathlib.Path(sys.argv[2]).write_text(s)
PY
  fi
  if [[ -f "$work/server.pid" ]]; then server_pid=$(cat "$work/server.pid"); fi
  if [[ "$server_pid" =~ ^[0-9]+$ && "$server_pid" -gt 1 ]] && [[ "$(sudo readlink "/proc/$server_pid/exe" 2>/dev/null || true)" == "$RUNNER_TEMP/vpn20-android-server" ]]; then sudo kill -TERM "$server_pid" 2>/dev/null || true; fi
  if [[ -f "$work/echo.pid" ]]; then
    echo_pid=$(cat "$work/echo.pid")
    if [[ "$echo_pid" =~ ^[0-9]+$ && "$echo_pid" -gt 1 ]] && [[ "$(sudo readlink "/proc/$echo_pid/cwd" 2>/dev/null || true)" == "$root" ]] && sudo ps -p "$echo_pid" -o args= | grep -q '^python3 packaging/android/echo-fixture.py$'; then sudo kill -TERM "$echo_pid" 2>/dev/null || true; fi
  fi
  for address in "${fixture_aliases[@]}"; do sudo ip address del "$address/32" dev lo || true; done
}
trap collect EXIT
pages=$(adb shell getconf PAGE_SIZE | tr -d '\r')
echo "Android runtime page size: $pages"
if [[ "${VPN20_EXPECT_PAGE_SIZE:-}" != "$pages" ]]; then
  echo 'Unexpected emulator page size' >&2
  exit 1
fi
cd "$root/android"
# Set an attached, non-roaming modem state explicitly. Fresh emulator images
# can otherwise boot without an available cellular data network for handoff.
if [[ "${VPN20_ANDROID_SERVER_BACKEND:-kernel}" == relay ]]; then
  adb emu gsm data home > /dev/null
  adb shell svc data enable
fi
bash gradlew --no-daemon -Pvpn20Abis=arm64-v8a,x86_64 -Pandroid.testInstrumentationRunnerArguments.notAnnotation=androidx.test.filters.LargeTest connectedDebugAndroidTest
cp -R app/build/reports/androidTests "$evidence/android-startup-reports"
cd "$root"
for address in 192.168.200.1 198.18.200.1 198.18.200.53; do
  if ip -4 address show dev lo | grep -q "$address/"; then echo 'Fixture address already exists' >&2; exit 1; fi
done
for address in 192.168.200.1 198.18.200.1 198.18.200.53; do sudo ip address add "$address/32" dev lo; fixture_aliases+=("$address"); done
sudo sh -c 'echo $$ > "$1"; shift; exec env "$@"' _ "$work/echo.pid" PATH="$PATH" GITHUB_ACTIONS=true VPN20_ANDROID_SERVER_BACKEND="${VPN20_ANDROID_SERVER_BACKEND:-kernel}" VPN20_DNS_COUNTER_FILE="$evidence/server-dns-counters.txt" python3 packaging/android/echo-fixture.py > "$evidence/lan-fixture.txt" 2>&1 &
echo_pid=$!
sudo sh -c 'echo $$ > "$1"; shift; exec env "$@"' _ "$work/server.pid" \
  PATH="$RUNNER_TEMP:$PATH" \
  GITHUB_ACTIONS=true \
  VPN20_DATA_DIR="$work/data" VPN20_HTTP_LISTEN=127.0.0.1:51821 VPN20_SUBNET=10.254.248.0/24 \
  VPN20_TRANSPORT=tailcat VPN20_UPDATE_MODE=disabled "$RUNNER_TEMP/vpn20-android-server" > "$work/server.log" 2>&1 &
ready=false
for attempt in {1..120}; do
  if curl -fsS http://127.0.0.1:51821/api/health > /dev/null 2>&1; then ready=true; break; fi
  sleep 0.5
done
if [[ "$ready" != true ]]; then
  collect
  cat "$evidence/server-startup.txt" >&2
  echo 'Android fixture server did not start' >&2
  exit 1
fi
curl -fsS -c "$work/cookies" -H 'Content-Type: application/json' -d '{"username":"androidtest","password":"android-ci-test-only-password"}' http://127.0.0.1:51821/api/setup > /dev/null
curl -fsS -b "$work/cookies" http://127.0.0.1:51821/api/settings > "$work/settings.json"
python3 - "$work" <<'PY'
import json,pathlib,sys
d=pathlib.Path(sys.argv[1]);s=json.loads((d/'settings.json').read_text());s['clientRoutes']='10.254.248.0/24,192.168.200.1/32';s['dns']='198.18.200.53';(d/'settings.json').write_text(json.dumps(s))
PY
curl -fsS -b "$work/cookies" -X PUT -H 'Content-Type: application/json' --data-binary "@$work/settings.json" http://127.0.0.1:51821/api/settings > /dev/null
curl -fsS -b "$work/cookies" -H 'Content-Type: application/json' -d '{"name":"Android runtime"}' http://127.0.0.1:51821/api/tailcat/invites > "$work/invitation.json"
python3 - "$work" <<'PY'
import json,pathlib,sys
d=pathlib.Path(sys.argv[1]);(d/'invite.json').write_text(json.dumps(json.loads((d/'invitation.json').read_text())['invite']))
PY
adb push "$work/invite.json" /data/local/tmp/vpn20-invite.json > /dev/null
cd android
adb install -r lan-probe/build/outputs/apk/debug/lan-probe-debug.apk >/dev/null
adb shell settings put global private_dns_mode off
bash gradlew --no-daemon -Pvpn20Abis=arm64-v8a,x86_64 "-Pandroid.testInstrumentationRunnerArguments.serverBackend=${VPN20_ANDROID_SERVER_BACKEND:-kernel}" "-Pandroid.testInstrumentationRunnerArguments.allowMissingCellular=${VPN20_ALLOW_MISSING_CELLULAR:-false}" '-Pandroid.testInstrumentationRunnerArguments.class=vn.com.tn20.vpn20.StartupTest#tailcatEnrollmentAndEncryptedLAN' :app:connectedDebugAndroidTest
python3 - "$evidence/server-dns-counters.txt" <<'PY'
import json,sys
assert json.load(open(sys.argv[1]))['fixtureQueries'] >= 1, 'Default application DNS bypassed the VPN DNS fixture'
print('Verified application DNS through VPN/server')
PY
for attempt in {1..20}; do
  curl -fsS -b "$work/cookies" http://127.0.0.1:51821/api/peers > "$work/peers.json"
  if python3 - "$work/peers.json" <<'PY'
import json,sys
peers=json.load(open(sys.argv[1]))
assert len(peers)==1, 'Expected one enrolled Android peer'
live=peers[0]['live']
if min(live['rx'],live['tx']) < 60000: sys.exit(1)
print('Verified encrypted WireGuard traffic: rx=%d tx=%d bytes' % (live['rx'],live['tx']))
PY
  then exit 0; fi
  sleep 0.5
done
echo 'LAN echo did not produce expected encrypted peer byte counters' >&2
exit 1
