param([string]$Version='1.7.0-preview.1')
$ErrorActionPreference='Stop'
if($Version -notmatch '^\d+\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?$'){throw 'Invalid version'}
$repo=(Resolve-Path "$PSScriptRoot/..").Path
Push-Location $repo
$oldGOOS=$env:GOOS;$oldGOARCH=$env:GOARCH;$oldCGO=$env:CGO_ENABLED
try {
 $env:CGO_ENABLED='0'
 $out=Join-Path $repo 'dist/release';New-Item -ItemType Directory -Force $out | Out-Null
 $licenses=Join-Path $repo 'dist/unix-licenses';New-Item -ItemType Directory -Force $licenses | Out-Null
 & go list -m -f '{{.Path}}|{{.Dir}}' all | ForEach-Object {
  $parts=$_ -split '\|',2
  if($parts.Count -eq 2 -and (Test-Path -LiteralPath $parts[1])){
   $target=Join-Path $licenses ($parts[0] -replace '[^a-zA-Z0-9_.-]','_')
   Get-ChildItem -LiteralPath $parts[1] -File | Where-Object {$_.Name -match '^(LICENSE|COPYING|NOTICE)' -and $_.Extension -ne '.go'} | ForEach-Object {
    New-Item -ItemType Directory -Force $target | Out-Null;Copy-Item -LiteralPath $_.FullName -Destination $target -Force
   }
  }
 }
 foreach($platform in @('linux','darwin')){foreach($arch in @('amd64','arm64')){foreach($role in @('Client','Server')){
  $env:GOOS=$platform;$env:GOARCH=$arch
  $name="VPN20-$role-$Version-$platform-$arch"
  $stage=Join-Path $repo "dist/unix/$name";New-Item -ItemType Directory -Force $stage | Out-Null
  $binary=if($role -eq 'Client'){'vpn20-client'}else{'vpn20'}
  $symbol=if($role -eq 'Client'){'main.version'}else{'github.com/lehuunghi/vpn/internal/engine.Version'}
  & go build -trimpath -ldflags "-s -w -X $symbol=$Version" -o "$stage/$binary" "./cmd/$binary"
  if($LASTEXITCODE){throw "Build failed: $name"}
  Copy-Item LICENSE,NOTICE "$stage/" -Force
  New-Item -ItemType Directory -Force "$stage/licenses" | Out-Null
  Get-ChildItem -LiteralPath $licenses | ForEach-Object {Copy-Item -LiteralPath $_.FullName -Destination "$stage/licenses" -Recurse -Force}
  [IO.File]::WriteAllText("$stage/SOURCE.txt","Corresponding source: VPN20-Source-$Version.tar.gz supplied alongside this package. Includes local changes; do not substitute an older GitHub release.",[Text.UTF8Encoding]::new($false))
  Copy-Item docs/multi-platform.md "$stage/INSTALL.md" -Force
  if($platform -eq 'linux'){
   if($role -eq 'Client'){Copy-Item packaging/linux-client/* "$stage/" -Force}else{Copy-Item packaging/linux/install.sh,packaging/linux/vpn20.service "$stage/" -Force}
  }else{
   $lower=$role.ToLowerInvariant();Copy-Item packaging/macos/install.sh,"packaging/macos/com.tn20.vpn20.$lower.plist" "$stage/" -Force
   $app=Join-Path $stage "VPN20 $role.app/Contents";New-Item -ItemType Directory -Force "$app/MacOS" | Out-Null
   Copy-Item "packaging/macos/$lower-launcher" "$app/MacOS/VPN20" -Force
   $plist='<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleExecutable</key><string>VPN20</string><key>CFBundleIdentifier</key><string>com.tn20.vpn20.'+$lower+'.launcher</string><key>CFBundleName</key><string>VPN20 '+$role+'</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>1.7.0</string></dict></plist>'
   [IO.File]::WriteAllText("$app/Info.plist",$plist,[Text.UTF8Encoding]::new($false))
  }
  # Windows tar preserves filesystem mode as non-executable. Installers use
  # install -m 0755; the extraction instructions also chmod the entry points.
  $entries=@(Get-ChildItem -LiteralPath $stage -Name)
  & tar -czf "$out/$name.tar.gz" -C $stage @entries
  if($LASTEXITCODE){throw "Archive failed: $name"}
  Write-Output "Built $name"
 }}}
 Get-ChildItem $out -Filter "*-$Version-*.tar.gz" | ForEach-Object { $hash=(Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant();"$hash  $($_.Name)" } | Set-Content -Encoding ascii "$out/SHA256SUMS-unix-$Version.txt"
}finally{$env:GOOS=$oldGOOS;$env:GOARCH=$oldGOARCH;$env:CGO_ENABLED=$oldCGO;Pop-Location}
