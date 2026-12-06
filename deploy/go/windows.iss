#ifndef PackageDir
  #error Defina PackageDir para o stage produzido por go run ./cmd/package
#endif
#ifndef AppVersion
  #define AppVersion "3.1.0"
#endif
; Microsoft's WebView2 Evergreen Bootstrapper, downloaded and checked by
; deploy/go/download-webview2-bootstrapper.ps1. Setup runs it only when the
; WebView2 Runtime is missing; it is never installed with the app.
#define WebView2Bootstrapper SourcePath + "..\..\bin\MicrosoftEdgeWebview2Setup.exe"
#if !FileExists(WebView2Bootstrapper)
  #error Bootstrapper do WebView2 ausente em bin: rode deploy/go/download-webview2-bootstrapper.ps1
#endif
[Setup]
AppId=com.animecaos.App
AppName=AnimeCaos
AppVersion={#AppVersion}
AppPublisher=AnimeCaos
DefaultDirName={localappdata}\Programs\AnimeCaos
DefaultGroupName=AnimeCaos
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#SourcePath}..\..\release
OutputBaseFilename=AnimeCaos-{#AppVersion}-windows-setup
SetupIconFile={#PackageDir}\icon.ico
UninstallDisplayIcon={app}\AnimeCaos.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
[Files]
Source: "{#PackageDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "{#WebView2Bootstrapper}"; Flags: dontcopy
[InstallDelete]
; Packages up to v3.1.x carried the WebView2 Fixed Version (672 MB) here. Setup
; keeps files that left the package, and the app now uses the system runtime.
Type: filesandordirs; Name: "{app}\bin\webview2"
[Icons]
Name: "{group}\AnimeCaos"; Filename: "{app}\AnimeCaos.exe"
Name: "{group}\Desinstalar AnimeCaos"; Filename: "{uninstallexe}"
[Run]
Filename: "{app}\AnimeCaos.exe"; Description: "Abrir AnimeCaos"; Flags: nowait postinstall skipifsilent
[Code]
const
  WebView2ClientKey = 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}';

function RuntimeVersionIn(const RootKey: Integer; var Version: String): Boolean;
begin
  Result := RegQueryStringValue(RootKey, WebView2ClientKey, 'pv', Version) and
    (Version <> '') and (Version <> '0.0.0.0');
end;

// Microsoft's documented check: the pv value of the per-machine key (the
// 32-bit view on 64-bit Windows) or of the per-user key, other than empty or
// 0.0.0.0. Returns '' when the runtime is missing.
function WebView2RuntimeVersion: String;
var
  Version: String;
begin
  Result := '';
  if RuntimeVersionIn(HKLM32, Version) then
    Result := Version
  else if RuntimeVersionIn(HKCU, Version) then
    Result := Version;
end;

// Setup runs non-elevated, so the bootstrapper installs the runtime for the
// current user. It downloads the runtime and needs internet; without it the
// app offers the same installation when it opens.
procedure InstallWebView2Runtime;
var
  Version: String;
  ResultCode: Integer;
begin
  Version := WebView2RuntimeVersion;
  if Version <> '' then
  begin
    Log('WebView2 Runtime ja instalado: ' + Version);
    exit;
  end;
  Log('WebView2 Runtime ausente; executando o bootstrapper da Microsoft.');
  WizardForm.StatusLabel.Caption := 'Instalando o Microsoft Edge WebView2 Runtime...';
  ExtractTemporaryFile('MicrosoftEdgeWebview2Setup.exe');
  if Exec(ExpandConstant('{tmp}\MicrosoftEdgeWebview2Setup.exe'), '/silent /install', '', SW_HIDE, ewWaitUntilTerminated, ResultCode) then
    Log('Bootstrapper do WebView2 terminou com codigo ' + IntToStr(ResultCode))
  else
    Log('Bootstrapper do WebView2 nao iniciou: ' + SysErrorMessage(ResultCode));
  Version := WebView2RuntimeVersion;
  if Version <> '' then
    Log('WebView2 Runtime instalado pelo bootstrapper: ' + Version)
  else
  begin
    Log('WebView2 Runtime continua ausente depois do bootstrapper.');
    SuppressibleMsgBox('N'#227'o foi poss'#237'vel instalar o Microsoft Edge WebView2 Runtime agora. ' +
      'Ao abrir, o AnimeCaos oferece a instala'#231#227'o de novo; '#233' preciso estar conectado '#224' internet.',
      mbInformation, MB_OK, IDOK);
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
    InstallWebView2Runtime;
end;
