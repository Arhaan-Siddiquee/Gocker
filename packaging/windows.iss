[Setup]
AppId=GockerDesktop
AppName=Gocker Desktop
AppVersion={#GockerVersion}
AppPublisher=Gocker
AppSupportURL=https://gocker-desktop.vercel.app/docs
DefaultDirName={localappdata}\Programs\Gocker
DefaultGroupName=Gocker
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=..\dist
OutputBaseFilename=gocker-desktop-windows-amd64-setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
SetupIconFile=..\out\gocker.ico
UninstallDisplayIcon={app}\gocker-desktop.exe
CloseApplications=yes

[Files]
Source: "..\out\gocker-desktop.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\out\gocker.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Gocker Desktop"; Filename: "{app}\gocker-desktop.exe"
Name: "{group}\Gocker CLI"; Filename: "{app}\gocker.exe"; Parameters: "shell"; WorkingDir: "{userdocs}"
Name: "{group}\Setup guide"; Filename: "https://gocker-desktop.vercel.app/docs#install"

[Run]
Filename: "{app}\gocker-desktop.exe"; Description: "Open Gocker Desktop"; Flags: nowait postinstall skipifsilent
