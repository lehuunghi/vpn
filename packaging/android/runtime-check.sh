#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
mkdir -p artifacts
evidence="$PWD/artifacts"
collect() {
  timeout 10s adb logcat -d -b crash > "$evidence/android-crash.txt" 2>&1 || true
}
trap collect EXIT
pages=$(adb shell getconf PAGE_SIZE | tr -d '\r')
echo "Android runtime page size: $pages"
if [[ "${VPN20_EXPECT_PAGE_SIZE:-}" != "$pages" ]]; then
  echo 'Unexpected emulator page size' >&2
  exit 1
fi
cd android
bash gradlew --no-daemon -Pvpn20Abis=arm64-v8a,x86_64 connectedDebugAndroidTest
