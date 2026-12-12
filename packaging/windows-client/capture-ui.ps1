param([Parameter(Mandatory)][string]$Binary,[Parameter(Mandatory)][string]$Output)
$ErrorActionPreference='Stop'
if ($PSVersionTable.PSEdition -eq 'Core') {
 & "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -File $PSCommandPath -Binary $Binary -Output $Output
 if($LASTEXITCODE){throw 'Windows PowerShell UI capture failed'}
 return
}
# Capture only this read-only self-test process, never another user's window.
Add-Type -AssemblyName System.Drawing
Add-Type -ReferencedAssemblies @([System.Drawing.Bitmap].Assembly.Location,[System.Drawing.Point].Assembly.Location) -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;
public static class VPN20UICapture {
 delegate bool Callback(IntPtr h,IntPtr p);
 [DllImport("user32.dll")]static extern bool EnumWindows(Callback f,IntPtr p);
 [DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr h,out uint id);
 [DllImport("user32.dll")]static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")]static extern bool GetWindowRect(IntPtr h,out Bounds b);
 [DllImport("user32.dll")]static extern bool PrintWindow(IntPtr h,IntPtr dc,uint flags);
 [DllImport("dwmapi.dll")]static extern int DwmGetWindowAttribute(IntPtr h,int attribute,out Bounds b,int size);
 struct Bounds {public int Left,Top,Right,Bottom;}
 public static bool Capture(int process,string output){
  IntPtr found=IntPtr.Zero;
  EnumWindows((h,p)=>{uint id;GetWindowThreadProcessId(h,out id);if(id==process&&IsWindowVisible(h)){found=h;return false;}return true;},IntPtr.Zero);
  if(found==IntPtr.Zero)return false;
  Bounds b;if(!GetWindowRect(found,out b))return false;
  using(var image=new Bitmap(b.Right-b.Left,b.Bottom-b.Top)){
   using(var graphics=Graphics.FromImage(image)){IntPtr dc=graphics.GetHdc();try{if(!PrintWindow(found,dc,2))return false;}finally{graphics.ReleaseHdc(dc);}}
   Bounds visible;
   if(DwmGetWindowAttribute(found,9,out visible,16)==0&&visible.Left>=b.Left&&visible.Top>=b.Top&&visible.Right<=b.Right&&visible.Bottom<=b.Bottom){
    using(var crop=image.Clone(new Rectangle(visible.Left-b.Left,visible.Top-b.Top,visible.Right-visible.Left,visible.Bottom-visible.Top),PixelFormat.Format32bppArgb)){crop.Save(output,ImageFormat.Png);}
   }else image.Save(output,ImageFormat.Png);
  }return true;
 }
}
'@
$env:VPN20_UI_VISUAL_TEST='1'
try {
 $process=Start-Process -FilePath $Binary -ArgumentList '--self-test' -WindowStyle Hidden -PassThru
 $captured=$false
 for($attempt=0;$attempt -lt 30 -and !$process.HasExited;$attempt++) {
  Start-Sleep -Milliseconds 50
  if([VPN20UICapture]::Capture($process.Id,$Output)){$captured=$true;break}
 }
 $process.WaitForExit()
 if(!$captured -or $process.ExitCode){throw 'Native UI capture/self-test failed'}
 Write-Output "Captured native self-test UI: $Output"
}finally{Remove-Item Env:\VPN20_UI_VISUAL_TEST -ErrorAction SilentlyContinue}
