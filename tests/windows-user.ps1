$ErrorActionPreference = 'Stop'
if ([Security.Principal.WindowsIdentity]::GetCurrent().Owner.Value -eq 'S-1-5-32-544') { throw 'Expected a standard user' }
$env:USERPROFILE = [Environment]::GetFolderPath('UserProfile')
$env:USERNAME = [Environment]::UserName
$env:HOME = $env:USERPROFILE
$env:APPDATA = [Environment]::GetFolderPath('ApplicationData')
$env:LOCALAPPDATA = [Environment]::GetFolderPath('LocalApplicationData')
$env:TEMP = $env:TMP = Join-Path $env:LOCALAPPDATA 'Temp'
New-Item -ItemType Directory -Force $env:TEMP | Out-Null
$root = $PSScriptRoot
Set-Location $root
$env:PATH = "$env:ProgramFiles\RedHat\Podman;$env:ProgramFiles\Podman;$env:PATH"
$env:CONTAINERS_MACHINE_PROVIDER = 'wsl'
if (Test-Path "$root\runtime.flag") { & "$root\windows-runtime.ps1"; exit 0 }
$setup = Start-Process "$root\setup.exe" -ArgumentList '/VERYSILENT /NORESTART /SUPPRESSMSGBOXES' -Wait -PassThru
if ($setup.ExitCode) { throw "Installer failed: $($setup.ExitCode)" }
Set-Location "$env:LOCALAPPDATA\Programs\Gocker"
if ((Get-FileHash .\gocker-desktop.exe).Hash -ne (Get-FileHash "$root\gocker-desktop.exe").Hash) { throw "Unexpected installed binary" }
& .\gocker.exe version
if ($LASTEXITCODE) { throw 'CLI did not launch' }
$app = Start-Process .\gocker-desktop.exe -PassThru
try {
  for ($i=0; $i -lt 40; $i++) {
    Start-Sleep 1
    $app.Refresh()
    if ($app.HasExited) { throw "App exited $($app.ExitCode)" }
    if ($app.MainWindowHandle -ne 0 -and $app.MainWindowTitle -like '*Gocker*') { break }
  }
  if ($app.MainWindowHandle -eq 0) { throw 'No native window opened' }
  Write-Output "Standard user opened $($app.MainWindowTitle)"
  Start-Sleep 4
  if ($app.HasExited) { throw 'Window closed prematurely' }
} finally { if (!$app.HasExited) { Stop-Process -Id $app.Id } }

$uninstall = Start-Process .\unins000.exe -ArgumentList '/VERYSILENT /NORESTART' -Wait -PassThru
if ($uninstall.ExitCode -or (Test-Path .\gocker.exe)) { throw 'Uninstall failed' }
Write-Output 'Per-user uninstall passed'
