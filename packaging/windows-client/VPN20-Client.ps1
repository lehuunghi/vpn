param([switch]$SelfTest, [string]$Screenshot)
$ErrorActionPreference = 'Stop'
if (!$SelfTest -and !([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Start-Process -FilePath "$env:WINDIR\System32\WindowsPowerShell\v1.0\powershell.exe" -Verb RunAs -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-STA','-WindowStyle','Hidden','-File',('"'+$PSCommandPath+'"')
    exit
}
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$script:cli=Join-Path $PSScriptRoot 'vpn20-client.exe'
$form=[Windows.Forms.Form]::new()
$form.Text='VPN20 Client'; $form.ClientSize=[Drawing.Size]::new(550,390)
$form.StartPosition='CenterScreen'; $form.FormBorderStyle='FixedDialog'; $form.MaximizeBox=$false
$form.Font=[Drawing.Font]::new('Segoe UI',10)
$form.BackColor=[Drawing.Color]::FromArgb(244,248,250)
$icon=Join-Path $PSScriptRoot 'vpn20.ico'; if(Test-Path -LiteralPath $icon){$form.Icon=[Drawing.Icon]::new($icon)}
$title=[Windows.Forms.Label]::new();$title.Text='VPN20 Client';$title.Font=[Drawing.Font]::new('Segoe UI',22,[Drawing.FontStyle]::Bold);$title.SetBounds(28,22,490,45);$form.Controls.Add($title)
$intro=[Windows.Forms.Label]::new();$intro.Text='Kết nối an toàn vào mạng VPN và LAN của bạn.';$intro.SetBounds(30,75,490,28);$form.Controls.Add($intro)
$script:state=[Windows.Forms.Label]::new();$state.Text='Chưa ghép thiết bị';$state.Font=[Drawing.Font]::new('Segoe UI',13,[Drawing.FontStyle]::Bold);$state.SetBounds(30,120,490,54);$form.Controls.Add($state)
$script:detail=[Windows.Forms.Label]::new();$detail.Text='Chọn gói mời Windows do quản trị viên VPN20 cung cấp.';$detail.SetBounds(30,180,490,62);$form.Controls.Add($detail)
$script:buttons=@()
foreach($item in @(@('Ghép thiết bị',30),@('Kết nối',200),@('Ngắt kết nối',370))){
 $button=[Windows.Forms.Button]::new();$button.Text=$item[0];$button.SetBounds([int]$item[1],255,150,42);$form.Controls.Add($button);$script:buttons+=$button
}
$foot=[Windows.Forms.Label]::new();$foot.Text='Split tunnel: Internet thông thường vẫn đi qua mạng hiện tại.';$foot.SetBounds(30,322,490,46);$form.Controls.Add($foot)
$script:operation=$null;$script:statusProcess=$null;$script:nextStatus=[DateTime]::MinValue;$script:errorUntil=[DateTime]::MinValue
function Start-Command([string]$Arguments,[string]$Kind){
 $p=[Diagnostics.Process]::new();$p.StartInfo.FileName=$script:cli;$p.StartInfo.Arguments=$Arguments
 $p.StartInfo.UseShellExecute=$false;$p.StartInfo.CreateNoWindow=$true;$p.StartInfo.RedirectStandardOutput=$true;$p.StartInfo.RedirectStandardError=$true
 $p.StartInfo.StandardOutputEncoding=[Text.Encoding]::UTF8;$p.StartInfo.StandardErrorEncoding=[Text.Encoding]::UTF8
 $null=$p.Start();return @{Process=$p;Kind=$Kind}
}
function Begin-Action([string]$Arguments,[string]$Kind){
 if($script:operation){return}
 foreach($b in $script:buttons){$b.Enabled=$false}
 $script:state.Text=if($Kind -eq 'pair'){'Đang ghép thiết bị…'}else{'Đang thực hiện…'}
 try{$script:operation=Start-Command $Arguments $Kind}catch{$script:state.Text='Không mở được VPN20 Client';$script:detail.Text='Hãy cài lại VPN20 Client.';foreach($b in $script:buttons){$b.Enabled=$true}}
}
$buttons[0].Add_Click({
 $dialog=[Windows.Forms.OpenFileDialog]::new();$dialog.Title='Chọn gói mời Windows VPN20';$dialog.Filter='Gói mời VPN20 (*.json)|*.json';$dialog.CheckFileExists=$true
 if($dialog.ShowDialog($form) -eq 'OK'){Begin-Action ('pair "'+$dialog.FileName+'"') 'pair'};$dialog.Dispose()
})
$buttons[1].Add_Click({Begin-Action 'connect' 'connect'})
$buttons[2].Add_Click({Begin-Action 'disconnect' 'disconnect'})
$timer=[Windows.Forms.Timer]::new();$timer.Interval=500
$timer.Add_Tick({
 if($script:operation -and $script:operation.Process.HasExited){
  $task=$script:operation;$script:operation=$null;$p=$task.Process;$errorText=$p.StandardError.ReadToEnd();$null=$p.StandardOutput.ReadToEnd();$exitCode=$p.ExitCode;$p.Dispose()
  foreach($b in $script:buttons){$b.Enabled=$true}
  if($exitCode -ne 0){$script:state.Text='Chưa thực hiện được';$script:detail.Text=if($errorText){$errorText.Trim()}else{'Kiểm tra Internet, quyền Administrator và thử lại.'};$script:errorUntil=[DateTime]::UtcNow.AddSeconds(12);$script:nextStatus=$script:errorUntil}
  elseif($task.Kind -eq 'pair'){Begin-Action 'connect' 'connect'}
  else{$script:nextStatus=[DateTime]::MinValue}
 }
 if($script:statusProcess -and $script:statusProcess.Process.HasExited){
  $p=$script:statusProcess.Process;$script:statusProcess=$null;$body=$p.StandardOutput.ReadToEnd();$null=$p.StandardError.ReadToEnd();$exitCode=$p.ExitCode;$p.Dispose()
  if(!$script:operation -and $exitCode -eq 0 -and [DateTime]::UtcNow -ge $script:errorUntil){
   try{$s=$body|ConvertFrom-Json
    if(!$s.paired){$script:state.Text='Chưa ghép thiết bị';$script:detail.Text='Bấm Ghép thiết bị và chọn gói mời Windows còn hạn.'}
    elseif($s.connected){$path=if($s.path -eq 'direct'){'Trực tiếp'}else{'Qua relay'};$script:state.Text='Đã kết nối · '+$path;$script:detail.Text='Bạn có thể truy cập mạng VPN và LAN đã được cấp quyền.'}
    elseif(!$s.wireguardRunning){$script:state.Text='Đã ngắt kết nối';$script:detail.Text='Bấm Kết nối để bật VPN20.'}
    else{$script:state.Text='Đang kết nối lại…';$script:detail.Text='Kiểm tra Internet và máy chủ. VPN20 tự thử lại khi mất mạng.'}
   }catch{$script:state.Text='Không đọc được trạng thái'}
  }
 }
 if(!$script:operation -and !$script:statusProcess -and [DateTime]::UtcNow -ge $script:nextStatus){try{$script:statusProcess=Start-Command 'status' 'status'}catch{};$script:nextStatus=[DateTime]::UtcNow.AddSeconds(3)}
})
$form.Add_Shown({if(!$SelfTest){$timer.Start()}})
$form.Add_FormClosed({$timer.Stop();$timer.Dispose()})
if($SelfTest){
 if($buttons.Count -ne 3 -or $form.Controls.Count -ne 8){throw 'GUI controls missing'}
 if($Screenshot){$form.ShowInTaskbar=$false;$form.StartPosition='Manual';$form.Location=[Drawing.Point]::new(-3000,-3000);$form.Show();$form.Refresh();[Windows.Forms.Application]::DoEvents();$bitmap=[Drawing.Bitmap]::new($form.Width,$form.Height);$form.DrawToBitmap($bitmap,[Drawing.Rectangle]::new(0,0,$bitmap.Width,$bitmap.Height));$bitmap.Save($Screenshot);$bitmap.Dispose();$form.Close()}
 $form.Dispose();'VPN20 Client GUI self-test passed';exit
}
$null=$form.ShowDialog();$form.Dispose()
