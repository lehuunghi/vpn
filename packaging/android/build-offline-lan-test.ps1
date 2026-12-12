param([string]$Output="$PSScriptRoot/../../../artifacts/android-lan-test")
$ErrorActionPreference='Stop'
$root=(Resolve-Path "$PSScriptRoot/../..").Path
$out=[IO.Path]::GetFullPath($Output)
if(!(Test-Path "$root/android/app/libs/tailcat.aar")){throw 'Prepare the pinned native AAR using packaging/android/build.ps1 first'}
if(!$env:JAVA_HOME -or !$env:ANDROID_HOME){throw 'JAVA_HOME and ANDROID_HOME are required'}
New-Item -ItemType Directory -Force $out | Out-Null
# Never use the protected release key for this parallel-install TEST package.
foreach($key in @('VPN20_KEYSTORE','VPN20_STORE_PASSWORD','VPN20_KEY_PASSWORD','VPN20_KEY_ALIAS')){Remove-Item "Env:$key" -ErrorAction SilentlyContinue}
$env:GOPROXY='off';$env:GOSUMDB='off';$env:GOTOOLCHAIN='local'
Push-Location "$root/android"
try {
 & .\gradlew.bat --offline --no-daemon -Pvpn20TestApp=true testDebugUnitTest assembleDebug assembleDebugAndroidTest *> "$out/build.log"
 if($LASTEXITCODE){throw 'Offline Android TEST build failed; see build.log'}
 $apk=Join-Path $out 'VPN20-Client-1.5.4-TEST-LAN-android-arm64.apk'
 Copy-Item 'app/build/outputs/apk/debug/app-debug.apk' $apk -Force
 & "$env:ANDROID_HOME/build-tools/35.0.0/apksigner.bat" verify --verbose --print-certs $apk *> "$out/signature.txt"
 if($LASTEXITCODE){throw 'Debug TEST signature invalid'}
 & "$env:ANDROID_HOME/build-tools/35.0.0/zipalign.exe" -c -P 16 4 $apk
 if($LASTEXITCODE){throw 'APK ZIP alignment invalid'}
 & "$env:ANDROID_HOME/build-tools/35.0.0/aapt.exe" dump badging $apk > "$out/package.txt"
 $metadata=[IO.File]::ReadAllText("$out/package.txt")
 if($metadata -notmatch "name='vn.com.tn20.vpn20.test'" -or $metadata -notmatch "name='vn.com.tn20.vpn20.MainActivity'"){throw 'Parallel TEST package or launch activity incorrect'}
 & go run ../packaging/android/checkapk $apk
 if($LASTEXITCODE){throw 'Native ELF compatibility check failed'}
 Set-Location $root
 $sourceName='VPN20-Client-1.5.4-TEST-LAN-source.zip'
 & git archive --format=zip "--output=$out/$sourceName" HEAD
 if($LASTEXITCODE){throw 'Source archive failed'}
 $scope=@('android','packaging/android','docs/android-lan-recovery.md')
 $files=@(& git diff --name-only HEAD -- @scope)+@(& git ls-files --others --exclude-standard -- @scope)
 Add-Type -AssemblyName System.IO.Compression.FileSystem
 $zip=[IO.Compression.ZipFile]::Open("$out/$sourceName",[IO.Compression.ZipArchiveMode]::Update)
 try{
  foreach($file in $files | Sort-Object -Unique){
   if($entry=$zip.GetEntry($file)){$entry.Delete()}
   if(Test-Path -LiteralPath (Join-Path $root $file) -PathType Leaf){[IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,(Join-Path $root $file),$file)|Out-Null}
  }
 }finally{$zip.Dispose()}
 $hashes=foreach($name in @([IO.Path]::GetFileName($apk),$sourceName)){(Get-FileHash (Join-Path $out $name) -Algorithm SHA256).Hash.ToLowerInvariant()+'  '+$name}
 [IO.File]::WriteAllText("$out/SHA256SUMS-TEST.txt",($hashes -join "`n")+"`n",[Text.UTF8Encoding]::new($false))
 $hashes
}finally{Pop-Location}
