$ErrorActionPreference = 'Stop'
if ([Security.Principal.WindowsIdentity]::GetCurrent().Owner.Value -eq 'S-1-5-32-544') { throw 'Expected a standard user' }
$root = $PSScriptRoot
Set-Location $root
$env:PATH = "$env:ProgramFiles\RedHat\Podman;$env:ProgramFiles\Podman;$env:PATH"
$env:CONTAINERS_MACHINE_PROVIDER = 'wsl'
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
