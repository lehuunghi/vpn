param(
 [string]$Version=(Get-Content "$PSScriptRoot/../../VERSION" -Raw).Trim(),
 [string]$InnoCompiler=$env:VPN20_ISCC,
 [switch]$BuildOnly
)
$ErrorActionPreference='Stop'
Set-StrictMode -Version Latest
if($Version -notmatch '^\d+\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?$'){throw 'Invalid version'}
$root=(Resolve-Path "$PSScriptRoot/../..").Path
Push-Location $root
try {
 & "$PSScriptRoot/prepare-signing.ps1" -Required:($env:VPN20_REQUIRE_SIGNING -eq 'true')
 $stage=Join-Path $root 'dist/windows-setups';$out=Join-Path $root 'dist/release'
 $downloads=Join-Path $stage 'downloads';$server=Join-Path $stage 'server';$client=Join-Path $stage 'client'
 New-Item -ItemType Directory -Force $downloads,$server,$client,$out | Out-Null
 function Fetch([string]$Url,[string]$Path,[string]$Hash){
  if(!(Test-Path -LiteralPath $Path)){Invoke-WebRequest $Url -OutFile $Path}
  if((Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash -ne $Hash){throw "Checksum mismatch: $Path"}
 }
 Fetch 'https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip' "$downloads/wireguard-nt-1.1.zip" 'DCEB30A9BC4BE48CCE0F74160FC88A585A2C2627366E8F846FC6658F9038DACE'
 Fetch 'https://www.wintun.net/builds/wintun-0.14.1.zip' "$downloads/wintun-0.14.1.zip" '07C256185D6EE3652E09FA55C0B673E2624B565E02C4B9091C79CA7D2F24EF51'
 Fetch 'https://download.wireguard.com/windows-client/wireguard-amd64-1.1.1.msi' "$downloads/wireguard-amd64-1.1.1.msi" '7BFED60AD61B785C914B38B61555A975488E1D3EC472DBFB2FCDF498FCA75242'
 Expand-Archive "$downloads/wireguard-nt-1.1.zip" "$downloads/wireguard-nt" -Force
 Expand-Archive "$downloads/wintun-0.14.1.zip" "$downloads/wintun" -Force
 function SignedWireGuard([string]$Path){
  $sig=Get-AuthenticodeSignature -LiteralPath $Path
  if($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'WireGuard'){throw "Official WireGuard signature invalid: $Path"}
 }
 $nt=@(Get-ChildItem "$downloads/wireguard-nt" -Recurse -Filter wireguard.dll | Where-Object {$_.Directory.Name -eq 'amd64'})
 $wt=@(Get-ChildItem "$downloads/wintun" -Recurse -Filter wintun.dll | Where-Object {$_.Directory.Name -eq 'amd64'})
 if($nt.Count -ne 1 -or $wt.Count -ne 1){throw 'Driver architecture missing'}
 SignedWireGuard $nt[0].FullName;SignedWireGuard $wt[0].FullName
 Copy-Item -Force -LiteralPath $nt[0].FullName -Destination "$server/wireguard.dll"
 Copy-Item -Force -LiteralPath $wt[0].FullName -Destination "$server/wintun.dll"
 SignedWireGuard "$downloads/wireguard-amd64-1.1.1.msi"
 $runtime=[IO.Path]::GetFullPath((Join-Path $downloads 'wireguard-runtime'))
 if(!(Test-Path "$runtime/WireGuard/wireguard.exe")){
  $msiSource=(Resolve-Path -LiteralPath "$downloads/wireguard-amd64-1.1.1.msi").Path
  $p=Start-Process -FilePath "$env:WINDIR/System32/msiexec.exe" -ArgumentList '/a',('"'+$msiSource+'"'),'/qn','/norestart',('TARGETDIR="'+$runtime+'"') -WindowStyle Hidden -Wait -PassThru
  if($p.ExitCode -notin @(0,3010)){throw "WireGuard administrative extraction failed: $($p.ExitCode)"}
 }
 New-Item -ItemType Directory -Force "$client/WireGuard" | Out-Null
 foreach($name in @('wireguard.exe','wg.exe')){SignedWireGuard "$runtime/WireGuard/$name";Copy-Item -Force "$runtime/WireGuard/$name" "$client/WireGuard/$name"}
 if(!$InnoCompiler){$InnoCompiler="${env:ProgramFiles(x86)}/Inno Setup 6/ISCC.exe"}
 if(!(Test-Path -LiteralPath $InnoCompiler)){throw 'Set VPN20_ISCC / -InnoCompiler to Inno Setup 6.7.4 ISCC.exe.'}
 Push-Location web
 try {
  if($env:VPN20_NPM_CLI){& node $env:VPN20_NPM_CLI ci --ignore-scripts --no-audit --no-fund;if($LASTEXITCODE){throw 'npm ci failed'};& node $env:VPN20_NPM_CLI run build}
  else {& npm ci --ignore-scripts --no-audit --no-fund;if($LASTEXITCODE){throw 'npm ci failed'};& npm run build}
  if($LASTEXITCODE){throw 'Web build failed'}
 }finally{Pop-Location}
 $env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
 & go vet ./...;if($LASTEXITCODE){throw 'Go vet failed'}
 & go test -count=1 ./...;if($LASTEXITCODE){throw 'Go tests failed'}
 if(!$BuildOnly){
  $env:VPN20_DRIVER_DLL="$server/wireguard.dll";$env:VPN20_WINTUN_DLL="$server/wintun.dll";$env:VPN20_WINDOWS_INTEGRATION='1'
  try{& go test -count=1 -v -timeout 5m ./internal/wg -run '^Test(WindowsNativeTunnel|RelayEncryptedTraffic)$';if($LASTEXITCODE){throw 'Native Windows driver and LAN forwarding tests failed'}}finally{Remove-Item Env:VPN20_WINDOWS_INTEGRATION -ErrorAction SilentlyContinue}
 }
 & go build -trimpath -ldflags "-s -w -X github.com/lehuunghi/vpn/internal/engine.Version=$Version" -o "$server/vpn20.exe" ./cmd/vpn20
 if($LASTEXITCODE){throw 'Server build failed'}
 & go build -trimpath -ldflags "-s -w -X main.version=$Version" -o "$client/vpn20-client.exe" ./cmd/vpn20-client
 if($LASTEXITCODE){throw 'Client build failed'}
 & go build -trimpath -ldflags "-s -w -H=windowsgui -X main.buildLabel=$Version" -o "$client/vpn20-client-ui.exe" ./cmd/vpn20-client-ui
 if($LASTEXITCODE){throw 'Client GUI launcher build failed'}
 Copy-Item -Force cmd/vpn20-client-ui/client.manifest "$client/vpn20-client-ui.exe.manifest"
 foreach($dest in @($server,$client)){
  Copy-Item -Force LICENSE,NOTICE $dest;Copy-Item -Force web/public/favicon.ico "$dest/vpn20.ico"
  New-Item -ItemType Directory -Force "$dest/licenses" | Out-Null
  & go list -m -f '{{.Path}}|{{.Dir}}' all | ForEach-Object {
   $parts=$_ -split '\|',2
   if($parts.Count -eq 2 -and $parts[1]){
    $texts=@(Get-ChildItem -LiteralPath $parts[1] -File | Where-Object {$_.Name -match '^(LICENSE|COPYING|NOTICE|AUTHORS|PATENTS|COPYRIGHT)'})
    if($texts.Count){$target=Join-Path "$dest/licenses" ($parts[0] -replace '[^a-zA-Z0-9_.-]','_');New-Item -ItemType Directory -Force $target|Out-Null;$texts|ForEach-Object{Copy-Item -Force -LiteralPath $_.FullName -Destination $target}}
   }
  }
  "Source: https://github.com/lehuunghi/vpn/tree/$(git rev-parse HEAD)" | Set-Content "$dest/SOURCE.txt" -Encoding UTF8
 }
 Get-ChildItem web/node_modules -Recurse -Filter package.json | ForEach-Object {
  $pkg=Get-Content -LiteralPath $_.FullName -Raw | ConvertFrom-Json
  if($pkg.PSObject.Properties['name'] -and $pkg.PSObject.Properties['version']){
   $texts=@(Get-ChildItem -LiteralPath $_.Directory.FullName -File | Where-Object {$_.Name -match '^(LICENSE|COPYING|NOTICE|COPYRIGHT)'})
   if($texts.Count){$target=Join-Path "$server/licenses" (('npm_'+$pkg.name+'_'+$pkg.version) -replace '[^a-zA-Z0-9_.-]','_');New-Item -ItemType Directory -Force $target|Out-Null;$texts|ForEach-Object{Copy-Item -Force -LiteralPath $_.FullName -Destination $target}}
  }
 }
 foreach($driver in @('wireguard-nt','wintun')){
  $target="$server/licenses/$driver";New-Item -ItemType Directory -Force $target|Out-Null
  Get-ChildItem "$downloads/$driver" -Recurse -File | Where-Object {$_.Name -match '^(LICENSE|COPYING|NOTICE)'} | ForEach-Object {Copy-Item -Force -LiteralPath $_.FullName -Destination $target}
 }
 Copy-Item -Force packaging/windows/config.example.json "$server/config.example.json"
 Copy-Item -Force docs/windows-installers.md "$server/README-Windows.md"
 Copy-Item -Force docs/windows.md "$server/Advanced-Windows.md"
 Copy-Item -Force docs/tailcat.md "$server/Tailcat.md"
 $helper=[IO.File]::ReadAllText((Join-Path $root 'internal/server/peer_access.ps1')).Replace('__VPN20_SUBNET__','10.8.0.0/24')
 [IO.File]::WriteAllText("$server/Enable-VPN20-PeerAccess.ps1",$helper,[Text.UTF8Encoding]::new($true))
 Copy-Item -Force packaging/windows-client/HUONG-DAN.txt "$client/HUONG-DAN.txt"
 Get-ChildItem -LiteralPath $server,$client -Recurse -File | ForEach-Object { $_.IsReadOnly=$false }
 # The native GUI has no PowerShell script dependency. Remove a stale staged
 # script from an earlier build rather than including it in the new installer.
 if(Test-Path -LiteralPath "$client/VPN20-Client.ps1"){Remove-Item -LiteralPath "$client/VPN20-Client.ps1" -Force}
 $serverArgs=@("/DVersion=$Version",'/DArchitecture=x64','/DTailcatBuild=1',"/DSourceDir=$server","/DOutputDir=$out")
 $clientArgs=@("/DVersion=$Version","/DSourceDir=$client","/DOutputDir=$out")
 if($env:VPN20_SIGN_CERTIFICATE_THUMBPRINT){
  foreach($binary in @("$server/vpn20.exe","$client/vpn20-client.exe","$client/vpn20-client-ui.exe")) {
   & "$PSScriptRoot/sign.ps1" -Path $binary
  }
  $sign='/Svpn20sign=powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File $q'+"$PSScriptRoot/sign.ps1"+'$q -Path $f'
  $serverArgs+=@('/DSignedBuild=1',$sign);$clientArgs+=@('/DSignedBuild=1',$sign)
 }
 & $InnoCompiler @serverArgs "$PSScriptRoot/vpn20.iss";if($LASTEXITCODE){throw 'Server installer failed'}
 & $InnoCompiler @clientArgs "$root/packaging/windows-client/vpn20-client.iss";if($LASTEXITCODE){throw 'Client installer failed'}
 if($env:VPN20_SIGN_CERTIFICATE_THUMBPRINT){
  foreach($name in @("VPN20-Server-$Version-windows-x64-setup.exe","VPN20-Client-$Version-windows-x64-setup.exe")) {
   $signature=Get-AuthenticodeSignature -LiteralPath (Join-Path $out $name)
   if($signature.Status -ne 'Valid' -or !$signature.TimeStamperCertificate -or $signature.SignerCertificate.Thumbprint -ne $env:VPN20_SIGN_CERTIFICATE_THUMBPRINT){throw "Installer publisher/timestamp verification failed: $name"}
  }
 }
 Get-ChildItem $out -Filter "*$Version*setup.exe" | ForEach-Object {Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256}
}finally{Pop-Location}
