$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '../..')
try {
    if (!$env:ANDROID_HOME -or !$env:JAVA_HOME) { throw 'Set ANDROID_HOME and JAVA_HOME (JDK 21).' }
    if (!$env:ANDROID_NDK_HOME) { $env:ANDROID_NDK_HOME = Join-Path $env:ANDROID_HOME 'ndk/27.2.12479018' }
    $env:GOBIN = Join-Path $PWD 'android/.native-bin'
    New-Item -ItemType Directory -Force $env:GOBIN,android/app/libs | Out-Null
    $env:PATH = "$env:JAVA_HOME\bin;$env:GOBIN;$env:PATH"
    & go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
    if ($LASTEXITCODE) { throw 'gomobile installation failed' }
    if ($env:ANDROID_NDK_HOME -match '\s') { throw 'gomobile requires an NDK path without spaces; set ANDROID_NDK_HOME to a suitable path.' }
    & gomobile bind -target=android/arm64 -androidapi=26 -o android/app/libs/tailcat.aar ./mobile
    if ($LASTEXITCODE) { throw 'Go Android AAR build failed' }
    Push-Location android
    try {
        $variant = if ($env:VPN20_KEYSTORE) { 'assembleRelease' } else { 'assembleDebug' }
        & ./gradlew.bat --no-daemon $variant
        if ($LASTEXITCODE) { throw 'APK build failed' }
    } finally { Pop-Location }
} finally { Pop-Location }
