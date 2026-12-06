param([Parameter(Mandatory)][string]$Installer)
$ErrorActionPreference='Stop'
$app=Join-Path $env:ProgramFiles 'VPN20Client'
$data=Join-Path $env:ProgramData 'VPN20Client'
if(Get-Service VPN20Client -ErrorAction SilentlyContinue){throw 'Smoke test requires a disposable machine without VPN20 Client.'}
if(Test-Path -LiteralPath $data){throw 'Smoke test refuses to touch an existing client data directory.'}
$installed=$false
$marker=Join-Path $data 'upgrade-marker.txt'
try{
 Write-Host 'Client: fresh install'
 $p=Start-Process -FilePath $Installer -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-' -WindowStyle Hidden -Wait -PassThru
 if($p.ExitCode -ne 0){throw "Client setup failed: $($p.ExitCode)"};$installed=$true
 Set-Content -LiteralPath $marker -Value 'retain-data'
 $service=Get-CimInstance Win32_Service -Filter "Name='VPN20Client'"
 if($service.State -ne 'Running' -or $service.StartMode -ne 'Auto' -or $service.StartName -ne 'LocalSystem'){throw 'Bridge is not an automatic running service'}
 foreach($f in @('vpn20-client.exe','vpn20-client-ui.exe','WireGuard/wireguard.exe','WireGuard/wg.exe')){if(!(Test-Path (Join-Path $app $f))){throw "Missing $f"}}
 $status=& "$app/vpn20-client.exe" status | ConvertFrom-Json
 if($LASTEXITCODE -ne 0 -or $status.paired -or !$status.bridgeRunning -or $status.connected){throw 'Unpaired service state incorrect'}
 $acl=Get-Acl -LiteralPath $data
 foreach($ace in $acl.Access){if($ace.AccessControlType -eq 'Allow' -and $ace.IdentityReference.Translate([Security.Principal.SecurityIdentifier]).Value -in @('S-1-1-0','S-1-5-11','S-1-5-32-545')){throw 'Private data ACL is too broad'}}
 Write-Host 'Client: installed GUI check'
 $gui=Start-Process -FilePath "$app/vpn20-client-ui.exe" -ArgumentList '--self-test' -WindowStyle Hidden -Wait -PassThru
 if($gui.ExitCode){throw 'Console-free GUI launcher check failed'}
 $before=(Get-CimInstance Win32_Service -Filter "Name='VPN20Client'").ProcessId
 $tray=Start-Process -FilePath "$app/vpn20-client-ui.exe" -ArgumentList '--tray-self-test' -WindowStyle Hidden -Wait -PassThru
 if($tray.ExitCode -eq 77){Write-Host 'Tray interaction SKIPPED: runner has no interactive Explorer taskbar'}
 elseif($tray.ExitCode){throw 'Tray hide/restore/Explorer recovery check failed'}
 $after=Get-CimInstance Win32_Service -Filter "Name='VPN20Client'"
 if($after.State -ne 'Running' -or $after.ProcessId -ne $before){throw 'Tray operations restarted or stopped the VPN bridge'}
 Write-Host 'Client: installed encrypted LAN traffic'
 $env:VPN20_CLIENT_INSTALLED_TEST='1'
 try{& go test -count=1 -v -timeout 6m ./cmd/vpn20-client -run '^TestInstalledClientEncryptedTraffic$';if($LASTEXITCODE){throw 'Installed encrypted Client traffic test failed'}}finally{Remove-Item Env:VPN20_CLIENT_INSTALLED_TEST -ErrorAction SilentlyContinue}
 $profileHash=(Get-FileHash (Join-Path $data 'device.dpapi') -Algorithm SHA256).Hash
 # Upgrade preserves profile data without attempting to register it as a peer.
 $startupHash=(Get-FileHash (Join-Path $data 'startup.json') -Algorithm SHA256).Hash
 Write-Host 'Client: upgrade preserving identity and disconnected state'
 $p=Start-Process -FilePath $Installer -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-' -WindowStyle Hidden -Wait -PassThru
 if($p.ExitCode -ne 0 -or !(Test-Path -LiteralPath $marker)){throw 'Upgrade failed or deleted data'}
 if((Get-FileHash (Join-Path $data 'device.dpapi') -Algorithm SHA256).Hash -ne $profileHash){throw 'Upgrade changed client identity'}
 $status=& "$app/vpn20-client.exe" status | ConvertFrom-Json
 if($status.wireguardRunning -or $status.connected){throw 'Upgrade did not preserve the disconnected state'}
 if($status.autoStart -or (Get-CimInstance Win32_Service -Filter "Name='VPN20Client'").StartMode -ne 'Manual'){throw 'Upgrade re-enabled disabled Windows startup'}
 if((Get-FileHash (Join-Path $data 'startup.json') -Algorithm SHA256).Hash -ne $startupHash){throw 'Upgrade changed the startup preference'}
 Write-Host 'Client: repair'
 & "$app/vpn20-client.exe" disconnect;if($LASTEXITCODE){throw 'Disconnect failed'}
 & "$app/vpn20-client.exe" install;if($LASTEXITCODE){throw 'Repair installation failed'}
 & "$app/vpn20-client.exe" autostart true;if($LASTEXITCODE){throw 'Re-enable startup failed'}
 $task=Get-ScheduledTask -TaskName 'VPN20 Client UI' -ErrorAction Stop
 if($task.Actions.Execute -ne "$app\vpn20-client-ui.exe" -or $task.Actions.Arguments -ne '--startup'){throw 'Unexpected startup task action'}
}finally{
 if($installed){
  Write-Host 'Client: silent uninstall preserving data'
  $uninstall=Join-Path $app 'unins000.exe'
  $p=Start-Process -FilePath $uninstall -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -WindowStyle Hidden -Wait -PassThru
  if($p.ExitCode -ne 0){throw 'Client uninstall failed'}
  if(Get-Service VPN20Client -ErrorAction SilentlyContinue){throw 'Bridge service survived uninstall'}
  if(Get-ScheduledTask -TaskName 'VPN20 Client UI' -ErrorAction SilentlyContinue){throw 'GUI startup task survived uninstall'}
  if(!(Test-Path -LiteralPath $marker)){throw 'Uninstall unexpectedly deleted user data'}
 }
}
'VPN20 Client install, GUI, idle service, upgrade, repair and uninstall PASS'
