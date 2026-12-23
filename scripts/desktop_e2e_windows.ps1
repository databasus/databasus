param([string]$Revision, [string]$Stage, [string]$Account)

$ErrorActionPreference = 'Stop'
$app = "$env:ProgramFiles\Databasus"
$shortcut = "$([Environment]::GetFolderPath('CommonPrograms'))\Databasus.lnk"
$registration = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Databasus'
$session = (Get-Process -Id $PID).SessionId

if ($Stage) {
    $principal = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent())
    if (!$session -or ![Environment]::UserInteractive -or $env:USERNAME -ne $Account -or
        $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Expected interactive ordinary user' }

    $env:PATH = "$env:SystemRoot\System32;$env:SystemRoot"
    if (Get-Command psql,pg_dump,pg_restore,mysql,mariadb,mongodump -ErrorAction SilentlyContinue) { throw 'System clients visible' }

    $env:IS_DISABLE_ANONYMOUS_TELEMETRY = "true"
    $env:DATABASUS_DESKTOP_APP = $app
    $target = (New-Object -ComObject WScript.Shell).CreateShortcut($shortcut).TargetPath
    if ($target -ne "$app\Databasus.exe") { throw 'Wrong shortcut' }

    "Session $session ordinary user $Account" | Set-Content "reports\$Stage"
    & .\node.exe driver\installed.mjs $Stage $target | Add-Content "reports\$Stage"
    exit $LASTEXITCODE
}

function Invoke-Setup($options) {
    $process = Start-Process "$PSScriptRoot\Databasus-0.0.2-x64.exe" $options -Wait -PassThru
    if ($process.ExitCode) { throw "Setup $options exited with $($process.ExitCode)" }
}

function Get-InstalledProcesses {
    $prefix = "$app\"
    @(Get-CimInstance Win32_Process | Where-Object {
        $_.ExecutablePath -and $_.ExecutablePath.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase)
    })
}

function Start-RunningDesktop($credential, $label) {
    Start-Process "$app\Databasus.exe" -Credential $credential -LoadUserProfile -WorkingDirectory $app -ArgumentList '--autostart' | Out-Null
    $deadline = (Get-Date).AddSeconds(90)
    do {
        $running = Get-InstalledProcesses
        $hasApp = $running | Where-Object { $_.ExecutablePath -ieq "$app\Databasus.exe" }
        $hasBackend = $running | Where-Object { $_.ExecutablePath -ieq "$app\resources\databasus.exe" }
        $hasPostgres = $running | Where-Object { $_.Name -ieq 'postgres.exe' }
        if ($hasApp -and $hasBackend -and $hasPostgres) { return }
        Start-Sleep -Milliseconds 500
    } while ((Get-Date) -lt $deadline)
    $names = ($running | ForEach-Object { $_.Name }) -join ','
    $titles = (Get-Process -Name Databasus -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowTitle } | ForEach-Object { $_.MainWindowTitle }) -join '; '
    $profileRoot = "C:\Users\$Account\AppData\Local\Databasus"
    foreach ($logName in 'logs\control.log', 'logs\postgres.log', 'databasus-data\databasus.log') {
        $logPath = Join-Path $profileRoot $logName
        if (Test-Path $logPath) {
            Get-Content $logPath -Tail 10 -ErrorAction SilentlyContinue | ForEach-Object { "Failed at [$label][$logName] $_" } | Add-Content "reports\task"
        }
    }
    throw "Running Desktop ($label) did not finish starting (processes: $names; titles: $titles)"
}

if ($Account) {
    $password = ConvertTo-SecureString ("Ab1!" + [guid]::NewGuid().ToString()) -AsPlainText -Force
    $user = New-LocalUser -Name $Account -Password $password
    Add-LocalGroupMember -SID S-1-5-32-545 -Member $user
    $credential = [PSCredential]::new("$env:COMPUTERNAME\$Account", $password)
    New-Item reports -ItemType Directory | Out-Null
    icacls reports /grant "$($Account):(OI)(CI)M" | Out-Null
    if ($LASTEXITCODE) { throw 'Cannot grant report access' }

    try {
        foreach ($phase in 'backup','recover') {
            Invoke-Setup '/S'

            $record = Get-Content "$app\build.json" -Raw | ConvertFrom-Json
            $entry = Get-ItemProperty $registration
            if ($record.revision -ne $Revision -or $record.target -ne 'win32-x64' -or
                $entry.DisplayVersion -ne '0.0.2' -or $entry.UninstallString -ne "`"$app\Uninstall.exe`"") { throw 'Wrong installation' }

            $driver = Start-Process powershell.exe -Credential $credential -LoadUserProfile -WorkingDirectory $PSScriptRoot -Wait -PassThru `
                -ArgumentList "-NoProfile -File $PSCommandPath -Stage $phase -Account $Account"
            if ($driver.ExitCode -or !(Select-String -Quiet -Path "reports\$phase" -Pattern "^Completed $phase$")) { throw "$phase failed" }

            if ($phase -eq 'backup') {
                $decoyDir = Join-Path $PSScriptRoot 'decoy'
                New-Item $decoyDir -ItemType Directory -Force | Out-Null
                $decoyPath = Join-Path $decoyDir 'postgres.exe'
                Copy-Item "$env:SystemRoot\System32\PING.EXE" $decoyPath -Force
                $decoy = Start-Process $decoyPath -ArgumentList '-n', '300', '127.0.0.1' -PassThru -WindowStyle Hidden
                try {
                    Start-RunningDesktop $credential 'replacement'
                    Invoke-Setup '/S'
                    if ((Get-InstalledProcesses).Count) { throw 'Desktop still running after silent replacement' }
                    if ($decoy.HasExited) { throw 'Unrelated postgres.exe outside installation was stopped during replacement' }

                    Start-RunningDesktop $credential 'removal'
                    Start-Process "$app\Uninstall.exe" -ArgumentList '/S' | Out-Null
                    $removeDeadline = (Get-Date).AddSeconds(60)
                    while (((Test-Path $app) -or (Test-Path "$app\Databasus.exe") -or (Test-Path "$app\Uninstall.exe") -or (Test-Path $shortcut) -or (Test-Path $registration) -or (Get-InstalledProcesses).Count) -and (Get-Date) -lt $removeDeadline) {
                        Start-Sleep -Milliseconds 500
                    }
                    if ((Test-Path $app) -or (Test-Path "$app\Databasus.exe") -or (Test-Path "$app\Uninstall.exe") -or (Test-Path $shortcut) -or (Test-Path $registration) -or (Get-InstalledProcesses).Count) {
                        throw 'Direct uninstaller removal failed while Desktop was running'
                    }
                    if ($decoy.HasExited) { throw 'Unrelated postgres.exe outside installation was stopped during removal' }
                } finally {
                    if ($decoy -and !$decoy.HasExited) { Stop-Process -Id $decoy.Id -Force -ErrorAction SilentlyContinue }
                    Remove-Item $decoyDir -Recurse -Force -ErrorAction SilentlyContinue
                }
            } else {
                Invoke-Setup '/S /REMOVE'
                if ((Test-Path "$app\Databasus.exe") -or (Test-Path $shortcut) -or (Test-Path $registration)) { throw 'Removal failed' }
            }
        }
    } catch {
        "Failed at task line $($_.InvocationInfo.ScriptLineNumber): $($_.Exception.Message)" | Add-Content "reports\task"
        throw
    }

    exit 0
}

Get-CimInstance Win32_OperatingSystem | Format-List Caption,Version
if ($Revision -notmatch '^[0-9a-f]{40}$' -or (Test-Path $app) -or (Test-Path $shortcut) -or (Test-Path $registration)) { throw 'Expected fresh host and revision' }

$explorer = (Get-Process explorer -IncludeUserName | Select-Object -First 1).UserName
$task = 'Desktop' + [guid]::NewGuid().ToString('N').Substring(0,10)
$root = "C:\$task"
$principal = New-ScheduledTaskPrincipal -UserId $explorer -LogonType Interactive -RunLevel Highest
$action = New-ScheduledTaskAction -Execute powershell.exe -WorkingDirectory $root `
    -Argument "-NoProfile -File $root\desktop_e2e_windows.ps1 -Revision $Revision -Account $task"

try {
    Copy-Item $PSScriptRoot $root -Recurse
    Register-ScheduledTask $task -Principal $principal -Action $action | Out-Null
    Start-ScheduledTask $task

    $deadline = (Get-Date).AddMinutes(8)
    do {
        Start-Sleep -Milliseconds 500
        $info = Get-ScheduledTaskInfo $task
        if ((Get-Date) -gt $deadline) { throw 'Windows test timed out' }
    } until ($info.LastRunTime.Year -gt 2020 -and $info.LastTaskResult -ne 0x41301 -and (Get-ScheduledTask $task).State -eq 'Ready')

    if ($info.LastTaskResult -or !(Test-Path "$root\reports\recover")) { throw "Windows test failed ($($info.LastTaskResult))" }
} finally {
    Stop-ScheduledTask $task -ErrorAction SilentlyContinue
    Unregister-ScheduledTask $task -Confirm:$false -ErrorAction SilentlyContinue
    Get-Content "$root\reports\*" -ErrorAction SilentlyContinue | Where-Object { $_ -match '^(Session |Completed |Failed at )' }

    $user = Get-LocalUser $task -ErrorAction SilentlyContinue
    if ($user) {
        Get-Process -IncludeUserName | Where-Object UserName -eq "$env:COMPUTERNAME\$task" | Stop-Process -Force
        Get-CimInstance Win32_UserProfile -Filter "SID='$($user.SID)'" | Remove-CimInstance
        Remove-LocalUser -SID $user.SID
    }

    if (Test-Path "$app\Uninstall.exe") { Invoke-Setup '/S /REMOVE' }

    Remove-Item $root -Recurse -Force
}
