$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:CONTAINERS_MACHINE_PROVIDER = 'wsl'
$env:PATH = "$env:ProgramFiles\RedHat\Podman;$env:ProgramFiles\Podman;" + [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + $env:PATH
function Invoke-Gocker {
    & .\gocker.exe @args
    if ($LASTEXITCODE) { throw "gocker $($args[0]) failed" }
}
wsl.exe --status
podman.exe --version
Invoke-Gocker setup
Invoke-Gocker setup
Invoke-Gocker doctor
Invoke-Gocker pull docker.io/library/busybox:1.37
Invoke-Gocker create-network win-net
Invoke-Gocker create-volume win-vol
Invoke-Gocker run --name win-web --volume win-vol:/data --network win-net --port 17894:8080 docker.io/library/busybox:1.37 sh -c 'echo win-ready | tee /data/index.html; exec httpd -f -p 8080 -h /data'
curl.exe -fsS --retry 8 --retry-connrefused --retry-delay 1 http://127.0.0.1:17894/ | Select-String -Quiet 'win-ready' | Out-Null
if ($LASTEXITCODE) { throw 'Port forwarding failed' }
Invoke-Gocker stats
Invoke-Gocker inspect win-web
Invoke-Gocker stop win-web
Invoke-Gocker rm win-web
Invoke-Gocker remove-volume win-vol
Invoke-Gocker remove-network win-net
Invoke-Gocker stop-vm
