#ifndef Version
 #error Version is required
#endif
[Setup]
AppId={{AE2207BB-7356-4C23-92D8-410A8995DB20}
AppName=VPN20 Client
AppVersion={#Version}
AppPublisher=Công ty TNHH TN20
AppPublisherURL=https://20.com.vn
AppSupportURL=https://github.com/lehuunghi/vpn/issues
DefaultDirName={autopf}\VPN20Client
DefaultGroupName=VPN20 Client
DisableProgramGroupPage=yes
OutputDir={#OutputDir}
OutputBaseFilename=VPN20-Client-{#Version}-windows-x64-setup
SetupIconFile=..\..\web\public\favicon.ico
UninstallDisplayIcon={app}\vpn20.ico
LicenseFile={#SourceDir}\LICENSE
InfoAfterFile={#SourceDir}\HUONG-DAN.txt
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=admin
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
MinVersion=10.0.14393
CloseApplications=yes
RestartApplications=no
#ifdef SignedBuild
SignTool=vpn20sign
SignedUninstaller=yes
#endif

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs; Excludes: "vpn20-client.exe"
Source: "{#SourceDir}\vpn20-client.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\VPN20 Client"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -STA -WindowStyle Hidden -File ""{app}\VPN20-Client.ps1"""; IconFilename: "{app}\vpn20.ico"
Name: "{autodesktop}\VPN20 Client"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -STA -WindowStyle Hidden -File ""{app}\VPN20-Client.ps1"""; IconFilename: "{app}\vpn20.ico"
Name: "{group}\Gỡ VPN20 Client"; Filename: "{uninstallexe}"

[Run]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -STA -WindowStyle Hidden -File ""{app}\VPN20-Client.ps1"""; Description: "Mở VPN20 Client"; Flags: postinstall nowait skipifsilent runasoriginaluser

[Code]
function Command(Verb: String): Boolean;
var ExitCode: Integer;
begin
 Result := Exec(ExpandConstant('{app}\vpn20-client.exe'), Verb, '', SW_HIDE, ewWaitUntilTerminated, ExitCode) and (ExitCode = 0);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var ExitCode: Integer;
begin
 Result := '';
 if FileExists(ExpandConstant('{app}\vpn20-client.exe')) then
 begin
  ExtractTemporaryFile('vpn20-client.exe');
  if not (Exec(ExpandConstant('{tmp}\vpn20-client.exe'), 'stop-services --program-dir "' + ExpandConstant('{app}') + '"', '', SW_HIDE, ewWaitUntilTerminated, ExitCode) and (ExitCode = 0)) then
   Result := 'Không dừng được VPN20 Client. Hãy đóng ứng dụng và thử lại.';
 end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
 if CurStep = ssPostInstall then
  if not Command('install') then
   RaiseException('Không cài được dịch vụ VPN20 Client. Hãy chạy bộ cài bằng quyền Administrator và thử lại.');
end;

function InitializeUninstall(): Boolean;
begin
 Result := Command('uninstall-services');
 if not Result and not UninstallSilent then MsgBox('Không dừng được dịch vụ VPN20 Client. Hãy thử lại bằng quyền Administrator.', mbError, MB_OK);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
 if (CurUninstallStep = usPostUninstall) and not UninstallSilent then
  MsgBox('Đã gỡ VPN20 Client. Cấu hình thiết bị được giữ trong ProgramData\VPN20Client. Thu hồi thiết bị trên máy chủ trước khi xóa dữ liệu.', mbInformation, MB_OK);
end;
