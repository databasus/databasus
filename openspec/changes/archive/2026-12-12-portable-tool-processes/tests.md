# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Linux test process tracking in `internal/lib/toolstub` | Cancellation and pipeline tests | The fixtures need to distinguish exit from reaping. |
| Shared command setup and cancellation | `internal/lib/process` on all three targets | A callback racing startup can stop the caller, miss a worker or discard an immediate exit. |
| Linux group lifetime, parent death and final reap | Linux process tests, physical backup and WAL engine and API tests, physical chain restores | A stop can strand a worker or replication slot. An early kill can lose the interrupt response, archive bytes or receiver diagnostics. |
| WAL receiver replacement | `TestWaitForGroup`, `TestReceiveWal`, `TestPhysicalWalBackpressure`, receiver shutdown and restart tests | A cancelled attempt can immediately yield to its replacement. All old workers must exit before that happens. |
| Windows job, startup and handles | Native Windows process tests below | Late assignment misses the first worker. Cancellation and failed startup must release handles and leave no suspended tool. |
| Output handling and error precedence | Process tests, client tool checks, app readiness and agent upgrade tests | Short version commands depend on complete combined output. The upgrade check also uses a zero limit. |
| Database tools sharing the launcher | PostgreSQL logical, MySQL, MariaDB and MongoDB dump and restore tests, MySQL family compression probe and end-to-end runs | All four stream archives. They also depend on arguments, environment, stdin, stderr, failure classification and prompt teardown on storage errors. Parallel restores launch workers. |
| Logical cancellation through the API | Backup and restore cancellation tests | A status alone cannot detect a surviving worker or an unavailable backend. |
| Backup and restore pipeline | `TestStreamDumpToStorage`, `TestRestoreFromStorage`, `TestRunBackupWithFailingStorage` | Delayed diagnostics, cancellation while storage stops reading and storage failure after dump completion depend on copy completion and error precedence. |
| Physical output stalls and user-visible errors | `TestStreamBaseBackup`, `TestRunStream`, `TestClassifyBackupNotification`, `TestPhysicalBackupStorageFailure` | Existing tests cover slow uploads, the post-exit stall limit, storage failure classification and notification formatting separately. |
| Internal PostgreSQL dump and restore | Internal database tests and instance recovery cycle | The internal archive must survive the entire trip through pipes and the restored installation must start. |
| External tool rule in `docs/architecture.md` | Compare the documented guarantees with the native scenarios | Documentation has no executable behavior. |

### Shared native scenarios

Run the package on each target. Use a test executable with explicit helper arguments, unique temporary directories, readiness handshakes and process identities recorded before cancellation. Refuse to count skipped or unmatched cases as passes. Use `testwait.Until` for observable state. Register independent cleanup for every helper and its descendants before triggering failures. Inspect liveness before cleanup, distinguish an exited Linux zombie from running work and keep Windows process handles for exit checks. A failed supervisor must leave no child behind. In `TestSupervisorCleanup` kill the supervisor after both descendants report readiness. Have the outer test check each recorded identity and terminate surviving workers independently. In `TestReceiveWal` register the receiver and its worker for cleanup by process handle before cancellation.

- `TestShortCommand` runs concurrent, immediate success and failure cases. Compare exact binary stdout, separate stderr, alternating writes to a combined stream and the original nonzero exit status. Check argument boundaries, spaces in paths, working directory, stdin and environment removal and override, including mixed-case Windows keys. Never dump the inherited environment into failures.
- `TestStartWhileContextEnds` runs the caller in an isolated supervisor. Cover pre-cancelled start, repeated cancellation racing creation, and cancellation after an immediate child and grandchild both report readiness. Assert actual starts occurred. Accept a cancellation from start or wait according to when it arrived. Require a second invocation of the same executable to survive and a fresh command to succeed. Include a child still holding output after the leader exits with no read limit.
- `TestProcessCleanup` leaves a live worker with streams closed after success and after a failing exit. Also hold stdout alone, stderr alone and both open without data. On success require `errors.Is(err, exec.ErrWaitDelay)` after a single idle allowance. On independent failure require the original exit error and code. On Windows check recorded workers immediately at return. On Linux use `testwait.Until` after return to verify each recorded worker exits, including a stopped worker. Keep an unrelated process alive on both platforms. Prove the existing Linux leak before fixing it. For the zero-limit test use an exit observation that works before reaping. A check for disappearance of the leader PID would deadlock with deferred reaping.
- In `TestOutputDrain`, give each peer a distinct payload. Signal readiness only after checking isolation and writing the first byte. Check that the second peer has neither end of the first pipe and that the first sees EOF while the second is still running. Register cleanup by PID for the late writer. In `TestLateWorker` remove its directory before releasing the writer and require it to exit independently.
- Retain the existing slow, blocked, failing and non-comparable writer tests. Hold a write beyond the idle budget, release it and verify all buffered bytes. Check that the exit error wins over a drain failure, cancellation remains identifiable alongside a failing exit, and no copy can touch the destination after return. Exercise direct files and a missing executable too.
- On Linux verify the interrupt handler's exit code, forced stop when ignored, cleanup of a worker that ignores the signal when the leader exits, and abrupt parent death of a directly launched tool.

### Linux integration checks

- In a separate `TestWaitForGroup` case, cancel the receiver context as for a pending restart. Run the same group wait loop with a per-call probe that returns `EPERM` repeatedly, then reports a present group, then blocks at a test barrier before returning `ESRCH`. Observe the diagnostic callback and entry into successive probes. Require both the wait result and a marker for the caller's next launch to remain pending at the barrier. Release the final probe and require exactly one return with the original cancellation result before the next launch. Use channels for synchronization and always release the barrier during cleanup.
- In `TestWaitForGroup` let the test start a second child in the live leader's group. Keep that child's exit status unreaped under test control. After the group stop and leader reap, confirm that the group still exists and the wait is pending. Reap the child and require the wait to finish. Use an isolated supervisor with an independent cleanup path. Verify that an unrelated group survives. In `TestReceiveWal` start a receiver fixture that immediately creates a worker ignoring the interrupt with its streams closed. Cancel after readiness. Require the previous group to be absent on return and verify the replacement's first action sees no live previous worker. No polling for worker exit after receiver return is allowed here. Run `TestPhysicalWalBackpressure` to exercise the real pause and resume loop and assert the same source replication slot survives the restart.
- In `TestStreamDumpToStorage` retain the streaming cancellation case. Use `openStubPostgresqlDumpSource` with a small uncompressed payload that fits in one pipe and exceeds one byte. Let `stalledStorage` consume one byte. Record the leader PID and observe its actual exit via a Linux process handle that signals exit even before reaping. Require the pipeline still pending and storage blocked. Measure from cancellation to the pipeline's recorded completion time and require `runcontext.ErrBackupCancelled` within ten seconds.
- For the second logical case, run a successful dump with a silent worker inheriting only stdout. Record both identities, confirm the worker holds the descriptor, write a final marker to a consuming storage and exit. Measure from the last bytes and leader exit using monotonic timestamps. With the production limit require a dump failure about ten seconds later, allowing scheduling tolerance but excluding immediate failure and two consecutive limits. Require neither cancellation nor a storage error. Verify worker exit with `testwait.Until` before independent fixture cleanup. Bound both cases with the normal test guard.
- In `TestCancelLogicalBackup` use `apptest.WithClientToolsDir` for one application's private client directory. Preserve version probes and other required tools. At its first action the dump wrapper starts a worker, records both identities and waits behind a gate before any dump output. Cancel via HTTP at that marker. Require 202 and eventual `CANCELED`. Check API responsiveness and wait for the recorded processes to exit. Let the next invocation execute the real dump and require a completed backup of the same source. Keep SSH setup and streaming cancellation as separate cases. In `TestCancelRestore` also wait for a real parallel restore with live workers, cancel and wait for their exit.
- Run the existing physical storage tests unchanged. `TestStreamBaseBackup` checks the ten-minute stall after tool exit. `TestRunStream` checks the upload failure and storage ID. `TestClassifyBackupNotification` checks the rendered storage name. `TestPhysicalBackupStorageFailure` covers a denied upload and a successful 75-second hold. These tests do not trace one stalled write through to a delivered notification.

### Native runs

Run `go -C backend test -count=1 -v ./internal/lib/process` on Linux x64. Check `uname -m` and `go env GOHOSTOS GOHOSTARCH` on each host. Run `go -C backend test -race -count=1 ./internal/lib/process` on Linux x64 as well. Use `GORACE=atexit_sleep_ms=0` for the race run so the race runtime does not delay short-lived helpers. Cross-compile the Linux arm64 package locally and check the CI test selection. The existing `test-backend` job in `.github/workflows/ci-release.yml` runs the tests with `-race` on native Linux arm64. CI records the result for the tested commit. Local completion does not depend on that run.

On a Windows x64 runner with the checkout and Go, use the same package command. On the Ubuntu development host use the VM procedure below. Both paths must run shared tests and Windows-only tests. Record the source revision, pending source digest, runtime OS and architecture, executed test names and result for each local run.

- `TestWindowsJob` checks membership in the specific job before work, including the first worker. Hold startup before assignment and before resume to exercise cancellation deterministically. Use a real suspended process with a handle lacking assignment rights to test failure, and a denied resume to test cleanup. Check that the tool never writes its work marker. Include a blocked stdin source. For exits with status 0 and 259, seed both captured pipes before reporting assignment failure and verify the exact bytes. Repeat failures and check that handles and workers do not accumulate. `TestParentDeath` kills the supervisor after both generations are active and requires both to exit.
- In `TestWindowsJobTermination` force `TerminateJobObject` to return access denied for a silent writer, a worker with both streams closed and a cancelled live tree. Check every process handle on return. Require the original termination error and any applicable idle or cancellation error. All three cases hit the outer guard before the fallback and passed with kill on close.
- In `TestWindowsWorkerCreation`, cancel a running tree and let its worker start another child between the job snapshot and the termination call. Require Windows to reject the launch before the child can run. The initial probe reproduced the untracked launch. With the job process limit set to zero before enumeration, Windows refused the launch.
- For the Windows held-output probe, run `TestProcessCleanup` with only stdout held by a silent child. Use an outer test guard to cancel and clean up if the idle deadline fails. Record the missing timeout before the fix. Repeat with stderr and both streams. Exercise a read pending before exit, data arriving before expiry, a subsequent slow write, concurrent cancellation and zero limit. Verify the callback cannot fire against a completed read or released job. Launch a second tool while the first writes and verify it neither receives the first tool's handles nor delays EOF. Check cleanup on partial pipe creation.

### Windows VM command

Use the machine-wide lock separately from `mise run test-change`. The VM wrapper runs PowerShell. Use a unique guest directory and a fresh executable. For a focused run append `"-test.run" "<expression>"` to the guest executable arguments. Require the requested test names in the output and compare the two binary hashes before accepting a result.

```bash
(
  set -euo pipefail
  exec 9>/tmp/databasus-test-run.lock
  flock 9
  vm=databasus-win-smoke
  remote="$HOME/winvm/scripts/winssh"
  run=$(mktemp -d "$HOME/winvm/shared/process.XXXXXXXX")
  started=false
  trap '
    if "$started"; then docker stop -t 120 "$vm"; fi
    rm -f "$run/check.exe"
    rmdir "$run"
  ' EXIT
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend test -c -o "$run/check.exe" ./internal/lib/process
  sha256sum "$run/check.exe"
  if [[ $(docker inspect -f '{{.State.Running}}' "$vm") == false ]]; then
    docker start "$vm"
    started=true
  fi
  deadline=$((SECONDS + 240))
  until timeout 15 "$remote" "echo up" >/dev/null 2>&1; do
    (( SECONDS < deadline )) || exit 1
    sleep 5
  done
  checks=$(cat <<'POWERSHELL'
    $ErrorActionPreference = "Stop"
    $dir = New-Item -ItemType Directory -Path "C:\Windows\Temp\$name"
    try {
      $env:TEMP = $env:TMP = $dir.FullName
      Copy-Item "\\host.lan\Data\$name\check.exe" $dir.FullName
      Get-FileHash "$($dir.FullName)\check.exe"
      & "$($dir.FullName)\check.exe" "-test.v" "-test.count=1" "-test.timeout=10m"
      $result = $LASTEXITCODE
    } finally { Remove-Item -LiteralPath $dir.FullName -Recurse -Force }
    exit $result
POWERSHELL
  )
  "$remote" "\$name = '${run##*/}'; $checks"
)
```

## Not selected

- Intermediate engine versions use the same launcher and streams. Select PostgreSQL 12 and 19 for logical backups, 17 and 19 for physical backups, MySQL 5.7 and 26, MariaDB 5.5 and 13.0, and MongoDB 4.2 and 9.0. Keep dedicated protocol and failure fixtures at the versions they exercise. The shipped bundle check still exercises each installed version command.
- Cluster orchestration, failover, TLS and SSH routing do not change process ownership. The physical chain, receiver restart and shutdown suites cover the local tools without rebuilding Patroni or CloudNativePG clusters. The verification agent uses this launcher for binary verification. Its detached daemon and container lifecycle have separate owners.
- SQLite and Files use remote SSH or SFTP. No remote command, storage provider, frontend, packaging, runner, upgrade migration or HTTP contract changes. The Linux API and archive tests exercise the local integration. Windows server and client bundle integration depend on later desktop stages. macOS and Windows physical backups are outside this change.
- Run Windows-only tests in the VM. Native Linux arm64 execution belongs to CI.

## Implementation evidence

The initial Linux amd64 race run of `TestStart`, `TestStartWhileContextEnds` and `TestShortCommand` passed before the launcher changes. The prototype startup failure did not reproduce. With the original launcher all eight `TestProcessCleanup` cases left a live worker, including a failed command with both pipes held that consumed two one-second allowances. A shortened outer test guard bounded these deliberate failures.

### Native package results

Source revision `b2c333a8cca797a2b6101d3346426b8ae43fab14` plus the working tree edits. The package digest from `sha256sum backend/internal/lib/process/*.go | sha256sum` was `07ce59a9f0a96cbc6de1d5de92ef868336331692565271b65f25183a82c2eb33`.

The shared tests were `TestStart`, `TestStartWhileContextEnds`, `TestShortCommand`, `TestProcessEnvironment`, `TestParentDeath`, `TestWait`, `TestRun`, `TestCancelAfterExit`, `TestProcessCleanup`, `TestLateWorker` and `TestOutputDrain`. Each native run executed all shared tests without skips.

- Linux x86_64, Go host linux/amd64. Both `go -C backend test -count=1 -v ./internal/lib/process` and `GORACE=atexit_sleep_ms=0 go -C backend test -race -count=1 ./internal/lib/process` passed. The package also passed with the CI flags `-race -p=8 -parallel=2 -count=1 -failfast -timeout 35m`. Linux also ran `TestStopSignal`, `TestDetachedOutput`, `TestStoppedWorker` and `TestWaitForGroup`. The new `TestSupervisorCleanup` reproduced surviving workers after supervisor death and passed 50 consecutive runs with outer cleanup enabled.
- Windows AMD64 VM. Without the idle timer the stdout-only probe waited for the outer cancellation at 120 seconds. With the timer the focused startup run from task 3.1 and the full VM command above passed. The final full run used matching host and guest executable hashes, SHA-256 `952ed1dc438fbeb43f54184cfd4f47a9ba4308ca532ae23a758c2c3d72d7637b`. Windows also ran `TestWindowsJob`, `TestWindowsJobTermination`, `TestWindowsWorkerCreation` and `TestJobHandles`. The held-output tests check the worker handles immediately at return. Job accounting reached zero before those handles signalled in the initial run, so the launcher also waits on handles captured before termination.
- Linux arm64. `GOARCH=arm64 go -C backend test -c -o /tmp/portable-arm64.test ./internal/lib/process` compiled an AArch64 executable. The package lists and test filters from `mise run backend:test-group-packages` and `mise run backend:test-group-tests` for `other-1-of-3` through `other-3-of-3` cover all 16 Linux package tests. Native execution is deferred to CI. No native arm64 result is claimed here.

The direct Linux commands in tasks 2.3 through 2.6 passed, including startup cancellation and a second backup, parallel restore cancellation, the WAL restart barrier, back pressure, slot retention and both post-exit pipeline cases.

The final Linux run of `mise run test-change portable-tool-processes` passed all 28 selections. `mise run backend:format`, `mise run backend:lint` and `GOOS=windows golangci-lint run ./internal/lib/process` (from `backend`) passed.

## Selection

```tests
backend ./internal/lib/process
backend ./internal/engines/clienttools
backend ./internal/app -run '^(TestCheckClientTools|TestHealthClientTools)$'
backend ./internal/agent/upgrade
backend ./internal/engines/postgresql/internaldb
backend ./internal/modules/instancebackups/e2e -run '^TestRecoveryCycle$'
backend ./internal/engines/postgresql/logical -run '^(TestDump|TestRestore|TestDumpVersionMismatch)$'
backend ./internal/engines/mysql -run '^(TestDump|TestRestore)$'
backend ./internal/engines/mariadb -run '^(TestDump|TestRestore)$'
backend ./internal/engines/mysqlfamily -run '^TestCompressionProbe$'
backend ./internal/engines/mongodb -run '^(TestDump|TestRestore)$'
backend ./internal/modules/backups -run '^(TestCancelLogicalBackup|TestCancelRestore)$'
backend ./internal/modules/backups/internal/pipeline -run '^(TestStreamDumpToStorage|TestRestoreFromStorage|TestRunBackupWithFailingStorage)$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|26)$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$/^MariaDB_(5[.]5|13[.]0)$'
backend ./internal/modules/backups/e2e/mongodb -run '^TestBackupAndRestoreMongodb$/^MongoDB_(4[.]2|9[.]0)$'
backend ./internal/modules/backups/e2e/postgresql -run '^(TestBackupPostgresqlToFailingStorage|TestTimescaleRestoreShutdown|TestTimescaleRestoreForcedShutdown)$'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupMysqlToFailingStorage$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupMariadbToFailingStorage$'
backend ./internal/modules/backups/e2e/mongodb -run '^TestBackupMongodbToFailingStorage$'
backend ./internal/engines/postgresql/physical -run '^(TestStreamBaseBackup|TestBaseBackupTiming|TestBaseBackupClientArguments|TestReceiveWal|TestWalReceiverAuthentication|TestWalReceiverClientArguments|TestWalReceiverSetup|TestWalReceiverForkRealignment)$'
backend ./internal/engines/postgresql/physical -run '^TestWalTransactionTime$/^postgres:(17|19)$'
backend ./internal/modules/backups/internal/physical/backuping -run '^(TestRunStream|TestClassifyBackupNotification)$'
backend ./internal/modules/backups/physicalapitests/backuping -run '^(TestCancelRunningPhysicalBackup|TestPhysicalBackupShutdown|TestCancelDispatchedPhysicalBackup|TestPhysicalBackupStorageFailure)$'
backend ./internal/modules/backups/physicalapitests/walstreaming -run '^(TestWalStreamShutdown|TestArchivePhysicalWalAfterRestart|TestPhysicalWalBackpressure)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^TestRestorePhysicalBackupChain$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^TestRestorePhysicalBackupChain$'
```
