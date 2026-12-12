param(
 [string]$CachedStage="$PSScriptRoot/../../dist/windows-setups/client",
 [string]$Output="$PSScriptRoot/../../../artifacts/client-154-test",
 [Parameter(Mandatory)][string]$InnoCompiler,
 [string]$Version='1.5.4-test'
)
$ErrorActionPreference='Stop'
if($Version -notmatch '^\d+\.\d+\.\d+-test$'){throw 'Only explicitly labelled TEST builds are supported'}
$root=(Resolve-Path "$PSScriptRoot/../..").Path
$cached=(Resolve-Path -LiteralPath $CachedStage).Path
$out=[IO.Path]::GetFullPath($Output)
New-Item -ItemType Directory -Force $out | Out-Null
$stage=Join-Path $out 'stage'
foreach($name in @('wireguard.exe','wg.exe')){
 $sig=Get-AuthenticodeSignature -LiteralPath (Join-Path $cached "WireGuard/$name")
 if($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'WireGuard'){throw 'Cached upstream runtime signature invalid'}
}
if(Get-ChildItem -LiteralPath $cached -Recurse -File | Where-Object {$_.Extension -in @('.conf','.dpapi','.key')}){throw 'Private configuration must not be staged'}
New-Item -ItemType Directory -Force $stage | Out-Null
Get-ChildItem -LiteralPath $cached | ForEach-Object {Copy-Item -LiteralPath $_.FullName -Destination $stage -Recurse -Force}
$legacy=Join-Path $stage 'VPN20-Client.ps1'
if(Test-Path -LiteralPath $legacy){Remove-Item -LiteralPath $legacy -Force}
$env:GOPROXY='off';$env:GOSUMDB='off';$env:GOTOOLCHAIN='local'
Push-Location $root
try {
 & go test ./cmd/vpn20-client ./cmd/vpn20-client-ui -count=1
 if($LASTEXITCODE){throw 'Client tests failed'}
 & go vet ./cmd/vpn20-client ./cmd/vpn20-client-ui
 if($LASTEXITCODE){throw 'Client vet failed'}
 & go build -trimpath -ldflags "-s -w -X main.version=$Version" -o "$stage/vpn20-client.exe" ./cmd/vpn20-client
 if($LASTEXITCODE){throw 'CLI build failed'}
 & go build -trimpath -ldflags "-s -w -H=windowsgui -X main.buildLabel=$Version" -o "$stage/vpn20-client-ui.exe" ./cmd/vpn20-client-ui
 if($LASTEXITCODE){throw 'GUI build failed'}
 Copy-Item -LiteralPath "$root/web/public/favicon.ico" -Destination "$stage/vpn20.ico" -Force
 $guide="BẢN TEST CỤC BỘ — chưa kiểm thử cài đặt trong CI, chưa phát hành chính thức.`r`n`r`n"+[IO.File]::ReadAllText("$PSScriptRoot/HUONG-DAN.txt")
 [IO.File]::WriteAllText("$stage/HUONG-DAN.txt",$guide,[Text.UTF8Encoding]::new($true))
 $sourceName="VPN20-Client-$Version-source.zip"
 $baseline=(& git rev-parse HEAD).Trim()
 [IO.File]::WriteAllText("$stage/SOURCE.txt","Source: $sourceName`nBaseline: $baseline with local Windows Client patch.`nUnpublished TEST build.`n",[Text.UTF8Encoding]::new($false))
 foreach($arg in @('--self-test','--tray-self-test')){
  $name=$arg.TrimStart('-')
  $process=Start-Process -FilePath "$stage/vpn20-client-ui.exe" -ArgumentList $arg -WindowStyle Hidden -PassThru -RedirectStandardOutput "$out/$name.log" -RedirectStandardError "$out/$name-error.log"
  if(!$process.WaitForExit(10000)){$process.Kill();throw 'Native GUI smoke timeout'}
  if($process.ExitCode -eq 77){Write-Output 'Tray interaction SKIPPED: no interactive Explorer taskbar'}
  elseif($process.ExitCode){throw "Native GUI smoke failed: $arg"}
 }
 & $InnoCompiler "/DVersion=$Version" "/DSourceDir=$stage" "/DOutputDir=$out" "$PSScriptRoot/vpn20-client.iss" *> "$out/installer-build.log"
 if($LASTEXITCODE){throw 'Inno TEST build failed'}
 & git archive --format=zip "--output=$out/$sourceName" HEAD
 if($LASTEXITCODE){throw 'Source archive failed'}
 $scope=@('cmd/vpn20-client','cmd/vpn20-client-ui','packaging/windows-client','docs/windows-client-recovery.md')
 $files=@(& git diff --name-only HEAD -- @scope)+@(& git ls-files --others --exclude-standard -- @scope)
 Add-Type -AssemblyName System.IO.Compression.FileSystem
 $zip=[IO.Compression.ZipFile]::Open("$out/$sourceName",[IO.Compression.ZipArchiveMode]::Update)
 try {
  foreach($file in $files | Sort-Object -Unique){
   if($entry=$zip.GetEntry($file)){$entry.Delete()}
   if(Test-Path -LiteralPath (Join-Path $root $file) -PathType Leaf){[IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,(Join-Path $root $file),$file)|Out-Null}
  }
 }finally{$zip.Dispose()}
 $hashes=foreach($file in @("VPN20-Client-$Version-windows-x64-setup.exe",$sourceName)){
  (Get-FileHash -LiteralPath (Join-Path $out $file) -Algorithm SHA256).Hash.ToLowerInvariant()+'  '+$file
 }
 [IO.File]::WriteAllText("$out/SHA256SUMS-TEST.txt",($hashes -join "`n")+"`n",[Text.UTF8Encoding]::new($false))
 $hashes
}finally{Pop-Location}
