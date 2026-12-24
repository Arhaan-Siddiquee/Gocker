$ErrorActionPreference = 'Stop'
Set-Location "$env:LOCALAPPDATA\Programs\Gocker"
$env:CONTAINERS_MACHINE_PROVIDER = 'wsl'
$env:PATH = "$env:ProgramFiles\RedHat\Podman;$env:ProgramFiles\Podman;" + [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + $env:PATH
function Invoke-Gocker {
    Write-Host "Running gocker $($args[0])"
    & .\gocker.exe @args
    if ($LASTEXITCODE) { throw "gocker $($args[0]) failed" }
}
Write-Host "Checking WSL"
$env:WSL_UTF8 = "1"
wsl.exe --status
if (Get-Command podman.exe -ErrorAction SilentlyContinue) { throw 'Need a clean host' }
$client = "$env:LOCALAPPDATA\Gocker\runtime\podman-6.2.1\podman.exe"
if (Test-Path $client) { throw 'Unexpected preexisting runtime' }
Invoke-Gocker setup
$stamp = (Get-Item $client).LastWriteTimeUtc
Invoke-Gocker setup
if ((Get-Item $client).LastWriteTimeUtc -ne $stamp) { throw 'Client was reinstalled' }
Invoke-Gocker doctor
Invoke-Gocker pull docker.io/library/busybox:1.37
Invoke-Gocker create-network win-net
Invoke-Gocker create-volume win-vol
Invoke-Gocker run --name win-web --volume win-vol:/data --network win-net --port 17894:8080 docker.io/library/busybox:1.37 sh -c 'echo win-ready | tee /data/index.html; exec httpd -f -p 8080 -h /data'
$body = curl.exe -fsS --retry 8 --retry-connrefused --retry-delay 1 http://127.0.0.1:17894/
if ($LASTEXITCODE -or $body -ne 'win-ready') { throw 'Port forwarding failed' }
Invoke-Gocker stats
Invoke-Gocker inspect win-web
Invoke-Gocker stop win-web
Invoke-Gocker rm win-web
Invoke-Gocker remove-volume win-vol
Invoke-Gocker remove-network win-net
Invoke-Gocker stop-vm
