$ErrorActionPreference = 'Stop'
if ($env:PROCESSOR_ARCHITECTURE -ne 'AMD64') { throw "Expected AMD64, got $env:PROCESSOR_ARCHITECTURE" }

function Invoke-Quiet([scriptblock]$Command) {
    $prev = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try { & $Command 2>$null } finally { $ErrorActionPreference = $prev }
}

$wsl = (Get-Command wsl.exe -ErrorAction Stop).Source
$docker = (Get-Command docker -ErrorAction Stop).Source
& $wsl --status | Out-Host
if ($LASTEXITCODE) { throw "WSL2 unavailable (exit $LASTEXITCODE)" }

Set-Content -Path (Join-Path $env:USERPROFILE '.wslconfig') -Value '[wsl2]', 'memory=8GB', 'localhostForwarding=false' -Encoding ascii

Get-PSDrive -PSProvider FileSystem | Select-Object Name, @{Name='FreeGB';Expression={[math]::Round($_.Free / 1GB, 1)}} | Out-Host

$distro = 'Ubuntu-24.04'
$installed = @(Invoke-Quiet { & $wsl --list --quiet } | ForEach-Object { ($_ -replace "`0", '').Trim() } | Where-Object { $_ })
if ($installed -notcontains $distro) {
    & $wsl --set-default-version 2 | Out-Host
    $installArgs = @('--install', '-d', $distro, '--no-launch', '--web-download')
    if (Test-Path 'D:\') {
        $dDrive = Get-PSDrive -Name D -ErrorAction SilentlyContinue
        if ($dDrive -and $dDrive.Free -ge 20GB) {
            $wslLocation = "D:\wsl\$distro"
            New-Item -ItemType Directory -Force -Path $wslLocation | Out-Null
            $installArgs += @('--location', $wslLocation)
        }
    }
    for ($attempt = 1; $attempt -le 4; $attempt++) {
        $installLog = (& $wsl @installArgs | Out-String) -replace "`0", ''
        $installExit = $LASTEXITCODE
        $installLog | Out-Host
        if ($installExit -eq 0) { break }

        if ($attempt -eq 4 -or $installLog -notmatch 'HTTP_E_STATUS_(SERVICE_UNAVAIL|BAD_GATEWAY|GATEWAY_TIMEOUT|SERVER_ERROR)\b') {
            throw "Failed to install $distro (exit $installExit)"
        }

        $delay = 5 * [math]::Pow(2, $attempt - 1)
        Write-Warning "WSL download failed temporarily. Retrying in $delay seconds."
        Start-Sleep -Seconds $delay
    }
}

$setupScript = @'
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq && apt-get install -y -qq docker.io
for drive in c d; do
  [ -d "/mnt/${drive}" ] && mkdir -p "/${drive}" && (mountpoint -q "/${drive}" || mount --bind "/mnt/${drive}" "/${drive}")
done
if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
  mkdir -p /etc/systemd/system/docker.service.d
  printf '[Service]\nExecStart=\nExecStart=/usr/bin/dockerd -H unix:///var/run/docker.sock -H tcp://0.0.0.0:2375\n' > /etc/systemd/system/docker.service.d/tcp.conf
  systemctl daemon-reload && systemctl restart docker
elif ! pgrep -x dockerd >/dev/null 2>&1; then
  nohup dockerd -H unix:///var/run/docker.sock -H tcp://0.0.0.0:2375 > /var/log/dockerd.log 2>&1 < /dev/null &
fi
'@ -replace "`r`n", "`n"

$encoded = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($setupScript))
& $wsl -d $distro -u root -- bash -c "echo $encoded | base64 -d | bash" | Out-Host
if ($LASTEXITCODE) { throw "WSL2 Docker Engine setup failed (exit $LASTEXITCODE)" }

# Keep the WSL2 VM alive between GitHub Actions steps.
Start-Process -FilePath $wsl -ArgumentList '-d', $distro, '-u', 'root', '--', 'sleep', 'infinity' -WindowStyle Hidden | Out-Null

# Connect directly to the WSL2 VM address instead of 127.0.0.1 so traffic bypasses wslrelay.exe,
# which drops trailing buffers on close and resets parallel localhost connections under load.
$wslIp = ((& $wsl -d $distro -u root -- hostname -I | Out-String).Trim() -split '\s+')[0]
if (-not $wslIp) { throw 'Failed to determine WSL2 IP address' }

$dockerHost = "tcp://${wslIp}:2375"
$deadline = (Get-Date).AddSeconds(60)
$osType = ''
do {
    $osType = (Invoke-Quiet { & $docker -H $dockerHost info --format '{{.OSType}}' } | Out-String).Trim()
    if ($LASTEXITCODE -eq 0 -and $osType -eq 'linux') { break }
    Start-Sleep -Seconds 2
} while ((Get-Date) -lt $deadline)
if ($osType -ne 'linux') {
    Invoke-Quiet { & $wsl -d $distro -u root -- tail -n 50 /var/log/dockerd.log } | Out-Host
    throw "Docker Engine at $dockerHost did not report OSType=linux (got '$osType')"
}

$envExample = Get-Content -Path '.env.example' -Raw
if ($envExample -match '(?m)^TEST_DATABASE_DSN=(.+)$') {
    $testDsn = $Matches[1].Trim() -replace 'host=127\.0\.0\.1', "host=$wslIp"
    Add-Content -Path '.env' -Value "TEST_DATABASE_DSN=$testDsn" -Encoding ascii
}

Add-Content -Path $env:GITHUB_ENV -Value "DOCKER_HOST=$dockerHost", "TESTCONTAINERS_HOST_OVERRIDE=$wslIp", 'COMPOSE_CONVERT_WINDOWS_PATHS=1' -Encoding ascii

# Keep Go temp and build cache off C: where the WSL2 ext4.vhdx holds Docker images.
if (Test-Path 'D:\') {
    $dDrive = Get-PSDrive -Name D -ErrorAction SilentlyContinue
    if ($dDrive -and $dDrive.Free -ge 5GB) {
        $tempDir = 'D:\ci-temp'
        $goCache = 'D:\ci-gocache'
        New-Item -ItemType Directory -Force -Path $tempDir, $goCache | Out-Null
        Add-Content -Path $env:GITHUB_ENV -Value "TEMP=$tempDir", "TMP=$tempDir", "GOCACHE=$goCache" -Encoding ascii
    }
}
