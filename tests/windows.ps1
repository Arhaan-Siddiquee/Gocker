param([switch]$Runtime)
$ErrorActionPreference = 'Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Disposable hosted runner required' }
$name = if ($Runtime) { 'GockerWSL' } else { 'GockerTest' }
$dir = Join-Path $env:ProgramData $name
$secret = ConvertTo-SecureString ("tA4!" + [guid]::NewGuid().ToString('N')) -AsPlainText -Force
$user = New-LocalUser -Name $name -Password $secret -AccountExpires (Get-Date).AddHours(1)
try {
  if (!(Get-LocalGroupMember -Group 'Users' | Where-Object SID -eq $user.SID)) { Add-LocalGroupMember -Group Users -Member $user }
  New-Item -ItemType Directory -Path $dir | Out-Null
  icacls $dir /grant "${name}:(OI)(CI)M"
  Copy-Item out/gocker*.exe,tests/windows-user.ps1,tests/windows-runtime.ps1 $dir
  Copy-Item dist/*-setup.exe "$dir\setup.exe"
  if ($Runtime) { New-Item "$dir\runtime.flag" -ItemType File | Out-Null }
  $cred = [pscredential]::new("$env:COMPUTERNAME\$name",$secret)
  $proc = Start-Process -FilePath "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe" -ArgumentList "-NoProfile -NonInteractive -File $dir\windows-user.ps1" -WorkingDirectory $dir -Credential $cred -LoadUserProfile -PassThru -RedirectStandardOutput "$dir\stdout" -RedirectStandardError "$dir\stderr"
  $finished = $proc.WaitForExit(300000)
  if (!$finished) {
    Get-Content "$dir\stdout","$dir\stderr" -Tail 40
    Get-Process -Name podman,wsl,gocker -ErrorAction SilentlyContinue | Select-Object ProcessName,CPU
    throw 'Test session timed out'
  }
  Get-Content "$dir\stdout","$dir\stderr"
  if ($proc.ExitCode) { throw "User session exited $($proc.ExitCode)" }
} finally { Remove-LocalUser -Name $name }
