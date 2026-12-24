$ErrorActionPreference = 'Stop'
if ([Security.Principal.WindowsIdentity]::GetCurrent().Owner.Value -eq 'S-1-5-32-544') { throw 'Expected a standard user' }
$sid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
$env:USERPROFILE = Get-ItemPropertyValue "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\$sid" ProfileImagePath
$env:USERNAME = [Environment]::UserName
$env:HOME = $env:USERPROFILE
$env:PSModulePath = "$PSHOME\Modules;$env:ProgramFiles\WindowsPowerShell\Modules"
$env:APPDATA = "$env:USERPROFILE\AppData\Roaming"
$env:LOCALAPPDATA = "$env:USERPROFILE\AppData\Local"
$env:TEMP = "$env:LOCALAPPDATA\Temp"
$env:TMP = $env:TEMP
New-Item -ItemType Directory -Force -Path $env:TEMP,$env:APPDATA | Out-Null
$root = $PSScriptRoot
Set-Location $root
$env:PATH = "$env:ProgramFiles\RedHat\Podman;$env:ProgramFiles\Podman;$env:PATH"
$env:CONTAINERS_MACHINE_PROVIDER = 'wsl'

$setup = Start-Process "$root\setup.exe" -ArgumentList "/VERYSILENT /NORESTART /SUPPRESSMSGBOXES /DIR=$env:LOCALAPPDATA\Programs\Gocker /LOG=$root\install.log" -Wait -PassThru
if ($setup.ExitCode) { Get-Content "$root\install.log" -Tail 12; throw "Installer failed: $($setup.ExitCode)" }
Set-Location "$env:LOCALAPPDATA\Programs\Gocker"
fc.exe /b .\gocker-desktop.exe "$root\gocker-desktop.exe"
if ($LASTEXITCODE) { throw "Unexpected installed binary" }
& .\gocker.exe version
if ($LASTEXITCODE) { throw 'CLI did not launch' }
if (Test-Path "$root\runtime.flag") { & "$root\windows-runtime.ps1"; exit 0 }
$app = Start-Process .\gocker-desktop.exe -PassThru
try {
  for ($i=0; $i -lt 40; $i++) {
    Start-Sleep 1
    $app.Refresh()
    if ($app.HasExited) { throw "App exited $($app.ExitCode)" }
    if ($app.MainWindowHandle -ne 0 -and $app.MainWindowTitle -like '*Gocker*') { break }
  }
  if ($app.MainWindowHandle -eq 0 -or $app.MainWindowTitle -ne 'Gocker Desktop') { throw 'No native window opened' }
  Write-Output "Standard user opened $($app.MainWindowTitle)"
  Start-Sleep 4
  if ($app.HasExited) { throw 'Window closed prematurely' }
} finally { if (!$app.HasExited) { Stop-Process -Id $app.Id } }

$uninstall = Start-Process .\unins000.exe -ArgumentList '/VERYSILENT /NORESTART' -Wait -PassThru
if ($uninstall.ExitCode -or (Test-Path .\gocker.exe)) { throw 'Uninstall failed' }
Write-Output 'Per-user uninstall passed'
