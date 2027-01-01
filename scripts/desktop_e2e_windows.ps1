param([string]$Revision, [string]$Stage, [string]$Account, [string]$PayloadFile)

$ErrorActionPreference = 'Stop'
$app = "$env:ProgramFiles\Databasus"
$shortcut = "$([Environment]::GetFolderPath('CommonPrograms'))\Databasus.lnk"
$registration = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Databasus'
$session = (Get-Process -Id $PID).SessionId
$utf8NoBom = [System.Text.UTF8Encoding]::new($false)

function Invoke-UserStage {
    $principal = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent())
    if (!$session -or ![Environment]::UserInteractive -or $env:USERNAME -ne $Account -or
        $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Expected interactive ordinary user' }

    $env:PATH = "$env:SystemRoot\System32;$env:SystemRoot"
    if (Get-Command psql,pg_dump,pg_restore,mysql,mariadb,mongodump -ErrorAction SilentlyContinue) { throw 'System clients visible' }

    "Session $session ordinary user $Account" | Set-Content "reports\$Stage"
    if ($Stage -in 'beforeRemoval', 'afterRemoval', 'afterReinstall') {
        Test-RetainedProfile
        "Completed $Stage" | Add-Content "reports\$Stage"
        exit 0
    }

    $env:IS_DISABLE_ANONYMOUS_TELEMETRY = "true"
    $link = (New-Object -ComObject WScript.Shell).CreateShortcut($shortcut)
    if ($link.TargetPath -ne "$app\Databasus.exe") { throw 'Wrong shortcut' }

    if ($Stage -ne 'register') {
        $icon = "$app\resources\ui\build\favicon.ico"
        $iconPath, $index = $link.IconLocation -split ',', 2
        if ($iconPath -ne $icon -or $index.Trim() -ne '0' -or !(Test-Path -LiteralPath $icon -PathType Leaf)) {
            throw 'Missing Databasus Start menu icon'
        }
        if ((Get-ItemProperty $registration).DisplayIcon -ne $icon) { throw 'Wrong installed app icon' }
    }

    $payload = [System.IO.File]::ReadAllText($PayloadFile, $utf8NoBom)
    $payload | & .\node.exe driver\installed.mjs $Stage windows | Add-Content "reports\$Stage"
    exit $LASTEXITCODE
}

function Invoke-Installer($installerPath, $options) {
    $process = Start-Process $installerPath $options -Wait -PassThru
    if ($process.ExitCode) { throw "Setup $installerPath $options exited with $($process.ExitCode)" }
}

function Assert-Installation($expectedVersion, $expectedRevision) {
    $record = Get-Content "$app\build.json" -Raw | ConvertFrom-Json
    $entry = Get-ItemProperty $registration
    if ($record.revision -ne $expectedRevision -or $record.target -ne 'win32-x64' -or
        $record.version -ne $expectedVersion -or $entry.DisplayVersion -ne $expectedVersion -or
        $entry.UninstallString -ne "`"$app\Uninstall.exe`"") {
        throw "Wrong installation: expected win32-x64 $expectedVersion at $expectedRevision"
    }
}

function Get-InstalledProcesses {
    $prefix = "$app\"
    @(Get-CimInstance Win32_Process | Where-Object {
        $_.ExecutablePath -and $_.ExecutablePath.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase)
    })
}

function Start-RunningDesktop($credential, $userName, $label) {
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
    $profileRoot = "C:\Users\$userName\AppData\Local\Databasus"
    foreach ($logName in 'logs\control.log', 'logs\postgres.log', 'databasus-data\databasus.log') {
        $logPath = Join-Path $profileRoot $logName
        if (Test-Path $logPath) {
            Get-Content $logPath -Tail 10 -ErrorAction SilentlyContinue | ForEach-Object { "Failed at [$label][$logName] $_" } | Add-Content "reports\task"
        }
    }
    throw "Running Desktop ($label) did not finish starting (processes: $names; titles: $titles)"
}

function Get-FreePort {
    $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0)
    $listener.Start()
    $port = $listener.LocalEndpoint.Port
    $listener.Stop()
    return $port
}

function Start-LocalS3($accessKey) {
    $start = [System.Diagnostics.ProcessStartInfo]::new()
    $start.FileName = Join-Path $PSScriptRoot 'node.exe'
    $start.WorkingDirectory = $PSScriptRoot
    $start.Arguments = "driver/local-s3.mjs s3 $accessKey"
    $start.UseShellExecute = $false
    $start.CreateNoWindow = $true
    $start.RedirectStandardOutput = $true
    return [System.Diagnostics.Process]::Start($start)
}

function Get-LocalS3Endpoint($process) {
    $ready = $process.StandardOutput.ReadLineAsync()
    if (!$ready.Wait([TimeSpan]::FromMinutes(2))) {
        throw "local-s3 (PID $($process.Id)) did not report a listening endpoint"
    }

    if ($ready.Result -notmatch '^http://127\.0\.0\.1:\d+$') {
        if ($process.WaitForExit(1000)) { throw "local-s3 exited early with $($process.ExitCode)" }
        throw 'Invalid local-s3 endpoint'
    }

    return $ready.Result
}

function Get-DirectoryHashes($directory) {
    $root = (Resolve-Path $directory).Path.TrimEnd('\') + '\'
    $hashes = @{}
    if (!(Test-Path $directory)) { return $hashes }
    foreach ($file in Get-ChildItem -Path $directory -File -Recurse) {
        $relative = $file.FullName.Substring($root.Length)
        $hashes[$relative] = (Get-FileHash -Path $file.FullName -Algorithm SHA256).Hash
    }
    return $hashes
}

function Assert-HashesEqual($expected, $actual, $label) {
    if ($expected.Count -ne $actual.Count) {
        throw "$label file count changed ($($expected.Count) vs $($actual.Count))"
    }
    foreach ($key in $expected.Keys) {
        if (!$actual.ContainsKey($key) -or $actual[$key] -ne $expected[$key]) {
            throw "$label file changed: $key"
        }
    }
}

function Assert-HashesSubset($expected, $actual, $label) {
    if (!$expected.Count) { throw "$label had no objects" }
    foreach ($key in $expected.Keys) {
        if (!$actual.ContainsKey($key) -or $actual[$key] -ne $expected[$key]) {
            throw "$label object changed or disappeared: $key"
        }
    }
}

function Invoke-Psql($pgBin, $pgPort, $pgPassword, [string[]]$arguments) {
    $previous = $env:PGPASSWORD
    $env:PGPASSWORD = $pgPassword
    try {
        $output = & (Join-Path $pgBin 'psql.exe') -XqAt -h 127.0.0.1 -p $pgPort -U postgres @arguments
        if ($LASTEXITCODE) { throw "psql exited with $LASTEXITCODE" }
        return ($output -join "`n")
    } finally {
        $env:PGPASSWORD = $previous
    }
}

function Get-OrdersSnapshot($pgBin, $pgPort, $pgPassword, $database) {
    $seedFlag = if ($database -eq 'orders') { 'True' } else { 'False' }
    return Invoke-Psql $pgBin $pgPort $pgPassword @(
        '-v', 'ON_ERROR_STOP=1',
        '-v', "seed=$seedFlag",
        '-f', "$PSScriptRoot\driver\orders.sql",
        $database
    )
}

function Invoke-Stage($stage, $userName, $credential, $payload) {
    $payloadPath = Join-Path $PSScriptRoot "payloads\$stage.json"
    $json = $payload | ConvertTo-Json -Depth 10 -Compress
    [System.IO.File]::WriteAllText($payloadPath, $json, $utf8NoBom)

    $driver = Start-Process powershell.exe -Credential $credential -LoadUserProfile -WorkingDirectory $PSScriptRoot -Wait -PassThru `
        -ArgumentList "-NoProfile -File `"$PSCommandPath`" -Stage $stage -Account $userName -PayloadFile `"$payloadPath`""
    if ($driver.ExitCode -or !(Select-String -Quiet -Path "reports\$stage" -Pattern "^Completed $stage$")) {
        throw "$stage failed (exit $($driver.ExitCode))"
    }
}

function New-OrdinaryUser($name) {
    $password = ConvertTo-SecureString ("Ab1!" + [guid]::NewGuid().ToString()) -AsPlainText -Force
    $user = New-LocalUser -Name $name -Password $password
    Add-LocalGroupMember -SID S-1-5-32-545 -Member $user
    return [PSCredential]::new("$env:COMPUTERNAME\$name", $password)
}

function Test-RetainedProfile {
    $profileRoot = Join-Path $env:LOCALAPPDATA 'Databasus'
    $snapshot = "$PSScriptRoot\exchangeA\retained.xml"
    if ($Stage -eq 'afterReinstall') {
        Assert-HashesEqual (Import-Clixml $snapshot) (Get-DirectoryHashes $profileRoot) 'retained profile after reinstall'
        return
    }

    $backupsDir = Join-Path $profileRoot 'databasus-data\backups'
    if ($Stage -eq 'beforeRemoval') {
        $archiveHash = (Get-FileHash "$PSScriptRoot\exchangeA\archive" -Algorithm SHA256).Hash
        $matchedArchive = Get-ChildItem -Path $backupsDir -Filter '*.dbbackup' -File -Recurse |
            Where-Object { (Get-FileHash -Path $_.FullName -Algorithm SHA256).Hash -eq $archiveHash } |
            Select-Object -First 1
        if (!$matchedArchive) { throw 'Local Databasus archive missing from user profile' }
        [System.IO.File]::WriteAllText((Join-Path $matchedArchive.DirectoryName 'neighbor'), "untouched`n", $utf8NoBom)
    }

    $hashes = Get-DirectoryHashes $backupsDir
    foreach ($name in 'desktop.json', 'databasus-data\secret.key') {
        $path = Join-Path $profileRoot $name
        if (!(Get-Item $path).Length) { throw "Missing $name" }
        $hashes["..\$name"] = (Get-FileHash $path -Algorithm SHA256).Hash
    }

    if ($Stage -eq 'beforeRemoval') {
        $hashes | Export-Clixml $snapshot
    } else {
        Assert-HashesEqual (Import-Clixml $snapshot) $hashes 'retained files after removal'
        Get-DirectoryHashes $profileRoot | Export-Clixml $snapshot
    }
}

if ($Stage) {
    try {
        Invoke-UserStage
    } catch {
        "Failed at $Stage line $($_.InvocationInfo.ScriptLineNumber): $($_.Exception.Message)" | Add-Content "reports\$Stage"
        exit 1
    }
}

if ($Account) {
    $versions = Get-Content "$PSScriptRoot\versions.json" -Raw | ConvertFrom-Json
    if ($versions.candidate_revision -ne $Revision) {
        throw "versions.json candidate revision $($versions.candidate_revision) differs from $Revision"
    }

    $baselineInstaller = "$PSScriptRoot\Databasus-$($versions.baseline_version)-x64.exe"
    $candidateInstaller = "$PSScriptRoot\Databasus-$($versions.candidate_version)-x64.exe"
    if (!(Test-Path $baselineInstaller) -or !(Test-Path $candidateInstaller)) {
        throw 'Missing baseline or candidate installer'
    }

    $accountA = $Account
    $accountB = "${Account}B"
    $credentialA = New-OrdinaryUser $accountA
    $credentialB = New-OrdinaryUser $accountB

    foreach ($dir in 'reports', 'payloads', 'exchangeA', 'exchangeB', 's3', 'pgdata') {
        New-Item (Join-Path $PSScriptRoot $dir) -ItemType Directory -Force | Out-Null
    }
    icacls "$PSScriptRoot\reports" /grant "$($accountA):(OI)(CI)M" /grant "$($accountB):(OI)(CI)M" | Out-Null
    icacls "$PSScriptRoot\payloads" /grant "$($accountA):(OI)(CI)R" /grant "$($accountB):(OI)(CI)R" | Out-Null
    icacls "$PSScriptRoot\exchangeA" /grant "$($accountA):(OI)(CI)M" | Out-Null
    icacls "$PSScriptRoot\exchangeB" /grant "$($accountB):(OI)(CI)M" | Out-Null
    icacls "$PSScriptRoot\pgdata" /grant "$($accountA):(OI)(CI)M" | Out-Null
    if ($LASTEXITCODE) { throw 'Cannot grant directory permissions' }

    $pgPassword = [guid]::NewGuid().ToString('N')
    $s3Access = [guid]::NewGuid().ToString('N').Substring(0, 20)
    $s3Secret = [guid]::NewGuid().ToString('N')
    $s3Process = $null
    $decoy = $null
    $pgBin = $null
    $pgDataDir = Join-Path $PSScriptRoot 'pgdata\data'

    try {
        Invoke-Installer $baselineInstaller '/S'
        Assert-Installation $versions.baseline_version $versions.baseline_revision

        $pgTools = Join-Path $PSScriptRoot 'pg17'
        Copy-Item "$app\resources\assets\tools\windows-x64\postgresql\postgresql-17" $pgTools -Recurse -Force
        icacls $pgTools /grant "$($accountA):(OI)(CI)RX" | Out-Null
        if ($LASTEXITCODE) { throw 'Cannot grant pg17 execute permissions' }
        $pgBin = Join-Path $pgTools 'bin'
        $pgPort = Get-FreePort

        $pwFile = Join-Path $PSScriptRoot 'pgdata\initdb.pw'
        [System.IO.File]::WriteAllText($pwFile, $pgPassword, $utf8NoBom)
        try {
            $init = Start-Process (Join-Path $pgBin 'initdb.exe') -Credential $credentialA -LoadUserProfile -WorkingDirectory "$PSScriptRoot\pgdata" -Wait -PassThru -WindowStyle Hidden `
                -ArgumentList "-D `"$pgDataDir`" --encoding=UTF8 --locale=C --username=postgres --auth=scram-sha-256 --pwfile=`"$pwFile`""
            if ($init.ExitCode) { throw "initdb failed with $($init.ExitCode)" }
        } finally {
            Remove-Item $pwFile -Force -ErrorAction SilentlyContinue
        }

        $pgLog = Join-Path $PSScriptRoot 'pgdata\postgres.log'
        # Start-Process -Wait also waits for the server that pg_ctl leaves running.
        $startPg = Start-Process (Join-Path $pgBin 'pg_ctl.exe') -Credential $credentialA -LoadUserProfile -WorkingDirectory "$PSScriptRoot\pgdata" -PassThru -WindowStyle Hidden `
            -ArgumentList "start -D `"$pgDataDir`" -l `"$pgLog`" -w -t 30 -o `"-h 127.0.0.1 -p $pgPort -c jit=off`""
        $startPg.WaitForExit()
        if ($startPg.ExitCode) { throw "pg_ctl start failed with $($startPg.ExitCode)" }

        foreach ($db in 'orders', 'upgraded', 'recovered') {
            Invoke-Psql $pgBin $pgPort $pgPassword @('-d', 'postgres', '-c', "CREATE DATABASE $db")
        }

        $sourceSnapshot = Get-OrdersSnapshot $pgBin $pgPort $pgPassword 'orders'
        if (!$sourceSnapshot) { throw 'Empty orders source snapshot' }

        $s3Process = Start-LocalS3 $s3Access
        $s3Endpoint = Get-LocalS3Endpoint $s3Process

        $basePayload = @{
            baselineVersion = $versions.baseline_version
            candidateVersion = $versions.candidate_version
            method = 'windows'
            launcher = "$app\Databasus.exe"
            serverBinary = "$app\resources\databasus.exe"
            postgresHost = '127.0.0.1'
            postgresPort = $pgPort
            password = $pgPassword
            s3Endpoint = $s3Endpoint
            access = $s3Access
            secret = $s3Secret
        }

        $registerPayload = $basePayload.Clone()
        $registerPayload.exchangeDir = "$PSScriptRoot\exchangeA"
        Invoke-Stage 'register' $accountA $credentialA $registerPayload

        $catalog = Get-Content "$PSScriptRoot\exchangeA\catalog" -Raw | ConvertFrom-Json
        $s3Files = @(Get-ChildItem -Path "$PSScriptRoot\s3\backups" -File -Recurse)
        if (!($s3Files | Where-Object { $_.FullName -like "*$($catalog.backupId)*" })) {
            throw 'Scheduled backup missing in local S3'
        }

        $decoyDir = Join-Path $PSScriptRoot 'decoy'
        New-Item $decoyDir -ItemType Directory -Force | Out-Null
        $decoyPath = Join-Path $decoyDir 'postgres.exe'
        Copy-Item "$env:SystemRoot\System32\PING.EXE" $decoyPath -Force
        $decoy = Start-Process $decoyPath -ArgumentList '-n', '600', '127.0.0.1' -PassThru -WindowStyle Hidden

        Start-RunningDesktop $credentialA $accountA 'upgrade'
        Invoke-Installer $candidateInstaller '/S'
        if ((Get-InstalledProcesses).Count) { throw 'Desktop still running after silent upgrade' }
        if ($decoy.HasExited) { throw 'Unrelated postgres.exe outside installation was stopped during upgrade' }
        Assert-Installation $versions.candidate_version $versions.candidate_revision

        $upgradePayload = $basePayload.Clone()
        $upgradePayload.exchangeDir = "$PSScriptRoot\exchangeA"
        $upgradePayload.catalog = $catalog
        Invoke-Stage 'upgrade' $accountA $credentialA $upgradePayload

        if ((Get-OrdersSnapshot $pgBin $pgPort $pgPassword 'upgraded') -ne $sourceSnapshot) {
            throw 'upgraded database differs from source'
        }

        $remoteBefore = Get-DirectoryHashes "$PSScriptRoot\s3\backups"
        Invoke-Stage 'beforeRemoval' $accountA $credentialA @{}

        Start-RunningDesktop $credentialA $accountA 'removal'
        Start-Process "$app\Uninstall.exe" -ArgumentList '/S' | Out-Null
        $removeDeadline = (Get-Date).AddSeconds(60)
        while (((Test-Path $app) -or (Test-Path "$app\Databasus.exe") -or (Test-Path "$app\Uninstall.exe") -or (Test-Path $shortcut) -or (Test-Path $registration) -or (Get-InstalledProcesses).Count) -and (Get-Date) -lt $removeDeadline) {
            Start-Sleep -Milliseconds 500
        }
        if ((Test-Path $app) -or (Test-Path "$app\Databasus.exe") -or (Test-Path "$app\Uninstall.exe") -or (Test-Path $shortcut) -or (Test-Path $registration) -or (Get-InstalledProcesses).Count) {
            throw 'Direct uninstaller removal failed while Desktop was running'
        }
        if ($decoy.HasExited) { throw 'Unrelated postgres.exe outside installation was stopped during removal' }
        Stop-Process -Id $decoy.Id -Force -ErrorAction SilentlyContinue
        $decoy = $null
        Remove-Item $decoyDir -Recurse -Force -ErrorAction SilentlyContinue

        Invoke-Stage 'afterRemoval' $accountA $credentialA @{}
        Assert-HashesSubset $remoteBefore (Get-DirectoryHashes "$PSScriptRoot\s3\backups") 'remote S3 after removal'

        Invoke-Installer $candidateInstaller '/S'
        Assert-Installation $versions.candidate_version $versions.candidate_revision
        Invoke-Stage 'afterReinstall' $accountA $credentialA @{}

        $reinstallPayload = $basePayload.Clone()
        $reinstallPayload.exchangeDir = "$PSScriptRoot\exchangeA"
        $reinstallPayload.catalog = $catalog
        Invoke-Stage 'reinstall' $accountA $credentialA $reinstallPayload
        Assert-HashesSubset $remoteBefore (Get-DirectoryHashes "$PSScriptRoot\s3\backups") 'remote S3 after reinstall'

        $profileB = "C:\Users\$accountB\AppData\Local\Databasus"
        if (Test-Path $profileB) { throw 'Expected clean second Windows user profile' }
        Copy-Item "$PSScriptRoot\exchangeA\key" "$PSScriptRoot\exchangeB\key" -Force
        Copy-Item "$PSScriptRoot\exchangeA\archive" "$PSScriptRoot\exchangeB\archive" -Force

        $recoverPayload = $basePayload.Clone()
        $recoverPayload.exchangeDir = "$PSScriptRoot\exchangeB"
        $recoverPayload.catalog = $catalog
        Invoke-Stage 'recover' $accountB $credentialB $recoverPayload

        if ((Get-OrdersSnapshot $pgBin $pgPort $pgPassword 'recovered') -ne $sourceSnapshot) {
            throw 'recovered database differs from source'
        }

        Invoke-Installer $candidateInstaller '/S /REMOVE'
        if ((Test-Path "$app\Databasus.exe") -or (Test-Path $shortcut) -or (Test-Path $registration)) {
            throw 'Final removal failed'
        }
    } catch {
        "Failed at task line $($_.InvocationInfo.ScriptLineNumber): $($_.Exception.Message)" | Add-Content "reports\task"
        throw
    } finally {
        if ($decoy -and !$decoy.HasExited) { Stop-Process -Id $decoy.Id -Force -ErrorAction SilentlyContinue }
        if ($s3Process) {
            if (!$s3Process.HasExited) { $s3Process.Kill() }
            $s3Process.WaitForExit()
            $s3Process.Dispose()
        }
        if ($pgBin -and (Test-Path $pgDataDir)) {
            Start-Process (Join-Path $pgBin 'pg_ctl.exe') -Credential $credentialA -LoadUserProfile -WorkingDirectory "$PSScriptRoot\pgdata" -Wait -WindowStyle Hidden `
                -ArgumentList "stop -D `"$pgDataDir`" -m immediate" -ErrorAction SilentlyContinue
        }
    }

    exit 0
}

Get-CimInstance Win32_OperatingSystem | Format-List Caption,Version
if ($Revision -notmatch '^[0-9a-f]{40}$' -or (Test-Path $app) -or (Test-Path $shortcut) -or (Test-Path $registration)) { throw 'Expected fresh host and revision' }

$versions = Get-Content "$PSScriptRoot\versions.json" -Raw | ConvertFrom-Json
$candidateInstaller = "$PSScriptRoot\Databasus-$($versions.candidate_version)-x64.exe"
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

    $deadline = (Get-Date).AddMinutes(18)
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

    foreach ($userName in $task, "${task}B") {
        $user = Get-LocalUser $userName -ErrorAction SilentlyContinue
        if ($user) {
            Get-Process -IncludeUserName -ErrorAction SilentlyContinue | Where-Object UserName -eq "$env:COMPUTERNAME\$userName" | Stop-Process -Force -ErrorAction SilentlyContinue
            Get-CimInstance Win32_UserProfile -Filter "SID='$($user.SID)'" -ErrorAction SilentlyContinue | Remove-CimInstance -ErrorAction SilentlyContinue
            Remove-LocalUser -SID $user.SID -ErrorAction SilentlyContinue
        }
    }

    if ((Test-Path "$app\Uninstall.exe") -and (Test-Path $candidateInstaller)) {
        Invoke-Installer $candidateInstaller '/S /REMOVE'
    }

    Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
}
