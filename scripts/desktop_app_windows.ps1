param([string]$Workspace, [string]$AppPath, [string]$Stage, [string]$Account, [string]$Staging)

$ErrorActionPreference = 'Stop'

function Grant-Access([string]$Path, [string]$Principal, [string]$Rights) {
    if (!$Path -or !(Test-Path $Path)) { return }
    & icacls.exe $Path /grant "$($Principal):$Rights" /Q | Out-Null
    if ($LASTEXITCODE) { throw "Failed to grant $Rights on $Path to $Principal" }
}

if ($Stage -eq 'worker') {
    $session = (Get-Process -Id $PID).SessionId
    $principal = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent())
    if ($session -le 0 -or ![Environment]::UserInteractive -or $env:USERNAME -ne $Account -or
        $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Expected interactive ordinary user' }

    $config = Get-Content "$Staging\env.json" -Raw | ConvertFrom-Json
    foreach ($key in 'CI', 'GITHUB_ACTIONS', 'GITHUB_JOB', 'RUNNER_TEMP', 'DATABASUS_DESKTOP_APP', 'PATH', 'MISE_DATA_DIR') {
        Set-Item "Env:$key" ([string]$config.$key)
    }
    $env:MISE_CACHE_DIR = "$Staging\mise-cache"
    $env:MISE_STATE_DIR = "$Staging\mise-state"
    $env:MISE_TRUSTED_CONFIG_PATHS = [string]$config.WORKSPACE

    $logPath = "$Staging\output.log"
    "Session $session ordinary user $Account" | Set-Content -Path $logPath -Encoding utf8
    $git = (Get-Command git -ErrorAction Stop).Source
    $prevPreference = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        & $git config --global --add safe.directory ($config.WORKSPACE -replace '\\', '/') 2>&1 | Add-Content -Path $logPath -Encoding utf8
        if ($LASTEXITCODE) { exit $LASTEXITCODE }

        & $config.MISE_EXE run test-group desktop 2>&1 | Add-Content -Path $logPath -Encoding utf8
        exit $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prevPreference
    }
}

if ($Stage -eq 'supervisor') {
    $config = Get-Content "$Staging\env.json" -Raw | ConvertFrom-Json
    $password = ConvertTo-SecureString ('Ab1!' + [guid]::NewGuid().ToString()) -AsPlainText -Force
    $user = New-LocalUser -Name $Account -Password $password
    Add-LocalGroupMember -SID S-1-5-32-545 -Member $user
    $credential = [PSCredential]::new("$env:COMPUTERNAME\$Account", $password)

    foreach ($dir in @($Staging, $config.WORKSPACE, $config.RUNNER_TEMP, $config.DATABASUS_DESKTOP_APP)) { Grant-Access $dir $Account '(OI)(CI)M' }
    foreach ($dir in @($config.MISE_DIRS)) { Grant-Access $dir $Account '(OI)(CI)RX' }

    $worker = Start-Process powershell.exe -Credential $credential -LoadUserProfile -WorkingDirectory $config.WORKSPACE -Wait -PassThru `
        -ArgumentList "-NoProfile -File `"$PSCommandPath`" -Stage worker -Account $Account -Staging `"$Staging`""
    Set-Content -Path "$Staging\status" -Value $worker.ExitCode -Encoding ascii
    exit $worker.ExitCode
}

if ($env:PROCESSOR_ARCHITECTURE -ne 'AMD64') { throw "Expected AMD64, got $env:PROCESSOR_ARCHITECTURE" }
$resolvedWorkspace = (Resolve-Path $Workspace).Path
$miseExe = (Get-Command mise -ErrorAction Stop).Source
$miseDataDir = if ($env:MISE_DATA_DIR) { $env:MISE_DATA_DIR } else { Join-Path $env:LOCALAPPDATA 'mise' }
$miseDirs = @($miseDataDir, (Split-Path -Parent $miseExe)) + @($env:PATH -split ';' | Where-Object { $_ -and $_ -match 'mise' -and (Test-Path $_) }) | Select-Object -Unique
$explorer = (Get-Process explorer -IncludeUserName | Select-Object -First 1).UserName
if (!$explorer) { throw 'Interactive explorer.exe session not found' }

$task = 'DesktopApp' + [guid]::NewGuid().ToString('N').Substring(0, 10)
$stagingDir = "C:\$task"
New-Item -Path $stagingDir -ItemType Directory -Force | Out-Null
@{
    CI = $env:CI; GITHUB_ACTIONS = $env:GITHUB_ACTIONS; GITHUB_JOB = $env:GITHUB_JOB; RUNNER_TEMP = $env:RUNNER_TEMP
    DATABASUS_DESKTOP_APP = (Resolve-Path $AppPath).Path; PATH = $env:PATH; WORKSPACE = $resolvedWorkspace
    MISE_EXE = $miseExe; MISE_DATA_DIR = $miseDataDir; MISE_DIRS = @($miseDirs)
} | ConvertTo-Json -Depth 4 | Set-Content -Path "$stagingDir\env.json" -Encoding utf8

$principal = New-ScheduledTaskPrincipal -UserId $explorer -LogonType Interactive -RunLevel Highest
$action = New-ScheduledTaskAction -Execute powershell.exe -WorkingDirectory $resolvedWorkspace `
    -Argument "-NoProfile -File `"$PSCommandPath`" -Stage supervisor -Account $task -Staging `"$stagingDir`""

try {
    Register-ScheduledTask -TaskName $task -Principal $principal -Action $action | Out-Null
    Start-ScheduledTask -TaskName $task
    $deadline = (Get-Date).AddMinutes(20)
    do {
        Start-Sleep -Seconds 1
        $info = Get-ScheduledTaskInfo -TaskName $task
        if ((Get-Date) -gt $deadline) { throw 'Windows native Desktop test timed out' }
    } until ($info.LastRunTime.Year -gt 2020 -and $info.LastTaskResult -ne 0x41301 -and (Get-ScheduledTask -TaskName $task).State -eq 'Ready')
    $exitCode = if (Test-Path "$stagingDir\status") { (Get-Content "$stagingDir\status" -Raw).Trim() } else { '' }
    if ($info.LastTaskResult -or $exitCode -ne '0') { throw "Windows native Desktop test failed (task=$($info.LastTaskResult), worker=$exitCode)" }
} finally {
    Stop-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName $task -Confirm:$false -ErrorAction SilentlyContinue
    if (Test-Path "$stagingDir\output.log") { Get-Content "$stagingDir\output.log" | Out-Host }
    $user = Get-LocalUser -Name $task -ErrorAction SilentlyContinue
    if ($user) {
        Get-Process -IncludeUserName -ErrorAction SilentlyContinue | Where-Object UserName -eq "$env:COMPUTERNAME\$task" | Stop-Process -Force -ErrorAction SilentlyContinue
        Get-CimInstance Win32_UserProfile -Filter "SID='$($user.SID)'" -ErrorAction SilentlyContinue | Remove-CimInstance -ErrorAction SilentlyContinue
        Remove-LocalUser -SID $user.SID -ErrorAction SilentlyContinue
    }
    Remove-Item -Path $stagingDir -Recurse -Force -ErrorAction SilentlyContinue
}
