#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
: "${ANDROID_HOME:?Set ANDROID_HOME to an installed Android SDK}"
: "${JAVA_HOME:?Set JAVA_HOME to JDK 21}"
export ANDROID_NDK_HOME="${ANDROID_NDK_HOME:-$ANDROID_HOME/ndk/27.2.12479018}"
export GOBIN="$PWD/android/.native-bin"
mkdir -p "$GOBIN" android/app/libs
export PATH="$JAVA_HOME/bin:$GOBIN:$PATH"
go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
gomobile bind -target=android/arm64 -androidapi=26 \
  -ldflags='-linkmode=external -extldflags=-Wl,-z,max-page-size=16384' \
  -o android/app/libs/tailcat.aar ./mobile
cd android
if [[ -n "${VPN20_KEYSTORE:-}" ]]; then
  bash gradlew --no-daemon assembleRelease
else
  echo 'Building DEBUG-signed APK: no release keystore supplied.'
  bash gradlew --no-daemon assembleDebug
fi
variant=debug
[[ -z "${VPN20_KEYSTORE:-}" ]] || variant=release
go run ../packaging/android/checkapk "app/build/outputs/apk/$variant/app-$variant.apk"
