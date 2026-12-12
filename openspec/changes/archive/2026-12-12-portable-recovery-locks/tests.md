# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Private files and replacement | TestPrivateFileAccess, TestPrivateFileReplacement | Temporary writes and replacement must preserve private access and complete contents. |
| Journal access | TestJournalStatus, TestUploadPreparation, TestUploadCancellation, TestUploadReceiving, upload and Apply API tests | Polling shares the journal mutex with updates. Taking the lock twice would stall recovery. |
| Staging and key installation | Recovery package tests, upload and Apply API tests | Preparation, cancellation, expiry and publication read or replace the same files. |
| Startup and rebuild | Application lifecycle and command tests | Startup and console commands must respect pending publication and the installed key. |
| Recovered installation | Recovered-installation and backup-after-recovery tests, TestRecoveryCycle | A saved credential must still decrypt after an interrupted switch. |
| Linux container fixture | TestRecoveryCycle, TestRemoveAbandonedNetworks | The failure cases need an additional file mount. The shared Docker helper must still start containers without one. |
| Glossary and architecture guide | Content check in task 2.3 | The documentation must distinguish Docker placement from journal synchronization and local storage requirements. |

Run `mise run test-change portable-recovery-locks` on Linux. Record the platform, filesystem, commands and results for the native checks below.

### Native filesystem checks

On Linux run `go -C backend test -count=1 -v ./internal/lib/privatefiles -run '^TestPrivateFile(Replacement|Access)$'`. For task 1.1 select only `TestPrivateFileAccess`. Run both tests for task 1.2.

- Exercise same-directory replacement for the journal and staged key, and live key installation from a private operation directory into its ancestor on the same volume. For creation and overwrite, stop a child writer during the temporary write and just before and after rename. Check absence or the exact old bytes before replacement and the exact new bytes afterwards. For each destination, prepare a complete replacement and force rename to fail. On Linux remove write access to the destination directory. On Windows hold a reader that denies delete sharing. Keep the destination file writable so a copy fallback would change it. Require an error and verify the original file identity and bytes.
- In `TestPrivateFileReplacement`, retry an interrupted key write. Just before rename, verify that a fresh private file in the operation directory holds the complete staged key. The abandoned copy must remain unchanged through replacement.
- Check Unix permissions and NTFS access from creation through replacement. On NTFS use a broadly readable parent and a token whose default owner is a group. Verify the runtime user owns the files and a second unprivileged account cannot read staged, temporary or installed keys. Reopen staging with broad permissions and verify ownership and restricted access before reuse. Require refusal if private access cannot be established.
- In the NTFS case of `TestPrivateFileAccess`, give the second account ownership of the operation directory while allowing the runtime user to write there. Attempt a private key write through the production path. Require an ownership error and verify the writer never requests key bytes using a source that records every read. Check that the destination remains unchanged. Checking the directory only after cleanup could miss a temporary disclosure.
- In the Windows case of `TestPrivateFileAccess`, call the production installation function with a wrapper that performs the real rename and then grants the second account read access before verification. Confirm the account can read the test key and require installation to return a permission error with the complete staged key still present. Retry with a fresh private copy, verify restricted access and confirm the installed bytes match staging. The Linux publication tests cover how the publisher handles installation errors.

### Run the NTFS tests on the development VM

Run this Bash block from the invoking checkout on the Ubuntu host, separately from `mise run test-change`. It takes the same lock as `$HOME/winvm/scripts/locked-run.sh`. The local `winssh` wrapper opens an elevated PowerShell session. The shared folder transports only the current test binary. All test files must reside on the guest's NTFS volume.

```bash
(
  set -euo pipefail
  exec 9>/tmp/databasus-test-run.lock
  flock 9
  vm=databasus-win-smoke
  remote="$HOME/winvm/scripts/winssh"
  run=$(mktemp -d "$HOME/winvm/shared/privatefiles.XXXXXXXX")
  started=false
  trap '
    if "$started"; then docker stop -t 120 "$vm"; fi
    rm -f "$run/check.exe"
    rmdir "$run"
  ' EXIT
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend test -c -o "$run/check.exe" ./internal/lib/privatefiles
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
      & "$($dir.FullName)\check.exe" "-test.v" "-test.count=1" "-test.run" "^TestPrivateFile(Replacement|Access)$"
      $result = $LASTEXITCODE
    } finally { Remove-Item -LiteralPath $dir.FullName -Recurse -Force }
    exit $result
POWERSHELL
  )
  "$remote" "\$name = '${run##*/}'; $checks"
)
```

In the Windows fixture require NTFS, an elevated token and the Administrators group as the default owner. Have `TestPrivateFileAccess` create a unique local standard account with `NetUserAdd` and an in-memory random password. Register `NetUserDel` for cleanup on creation. Use `LogonUserW` for that account and run the read checks under its token. Verify that it can read a public control file in the same parent before checking private files. Close the token before removing the account. Never log the password. Require explicit passes for each selected test. A skipped case or a cross-build alone leaves verification pending.

### Journal access within one server

- In `TestJournalStatus` hold the journal mutex with a prepared operation on disk. Start `GetLatestRecovery` in a named test goroutine. Use `testwait.Until` and the Go goroutine profile (`runtime/pprof`, debug level 2) to observe that specific caller waiting in `sync.Mutex.Lock` inside the journal read. Fail immediately if the result arrives first. Record acceptance only after observing the wait, unlock and require the same operation in the applying state. Keep this observation in the test. No production hook is needed.
- Before changing the reader run `go -C backend test -count=1 -run '^TestJournalStatus$' ./internal/modules/instancebackups/internal/recovery`. Require failure because the reader returns `READY` while the writer holds the mutex. After the change require the blocked read to return `APPLYING` and a fresh read to agree.
- In the Apply case of `TestUploadPreparation`, capture the prepared operation before Apply. During the final eligibility check start `expire` with that operation's ID. Use the existing log signal that expiry started. Calling `RunPass` and waiting for its initial journal read here would deadlock. After Apply releases the mutex, require expiry to finish with the accepted operation, staged files and staging database intact. Keep the ordinary expiry case through `RunPass`.
- Run the focused race check in task 1.3. The recovery package in the Linux selection also covers startup, cancellation and in-process publication with the shared mutex.

### Linux recovery

1. **Normal recovery.** Reuse `TestStartupRecovery` and the existing upload and Apply tests. Verify the exact installed key, recovered data and cleanup.
2. **Interruption after the internal database switch.** In the existing `TestInterruptedPublication` post-switch case, verify the active internal database marker matches the operation and the live key still has its original bytes. Leave an incomplete private copy in the operation directory and an unrelated file at `secret.key.tmp` beside the live key. Restart without configured inputs using a nonexistent PostgreSQL role unique to this test for the publisher's maintenance connection. Require a connection error from `ListDatabases`, refusal to start, the original operation still in `PUBLISHING`, intact staged and live keys and an unchanged generation. Run `go -C backend test -count=1 -run '^TestInterruptedPublication$' ./internal/modules/instancebackups/internal/recovery` before the fix and confirm that the journal incorrectly returns to `IMPORTED`. Restart with the original connection and no configured inputs. Verify that the installed key matches the staged bytes, the original operation increments the generation once and cleanup removes the entire operation directory. Check that the source files remain unchanged and `secret.key.tmp` retains its identity and contents.
3. **Key installation failure and retry.** In both the startup and UI cases of `TestRecoveryCycle`, start with an initialized key and bind-mount that same file read-write over its container path for the failing run. Preserve the existing data mount. Require a key installation error after the internal database switch, process exit without serving the recovered database, an unchanged live key and a pending journal with its staged key intact. Before restarting, verify that the operation directory contains no `previous.key` or other copy of the original key. Restart without the extra mount. Verify one completion, cleanup and the existing checks for consumed archives and repeated Apply. Keep `requireRunningRecovery` after UI recovery to exercise saved MinIO credentials and verify the restored rows.

### Verification results

- Linux amd64, ext4. The native Go command above passed both private file tests. The focused race check in task 1.3 and the recovery package passed. Before the fixes, the status reader returned `READY` during the update and the failed restart changed the phase to `IMPORTED`. The same tests now observe `APPLYING` and `PUBLISHING`, respectively.
- Windows x64, local NTFS. The VM command above passed `TestPrivateFileAccess` and `TestPrivateFileReplacement` with no skips. The access test ran with an elevated token and a separate standard account. The replacement test interrupted child writers for the journal, staged key and live key.
- Linux Docker. The direct `TestRecoveryCycle` command in task 2.2 passed both blocked key replacements and the restarts without the extra mount.

## Not selected

- Windows command and installed-server tests belong to desktop integration. Once native tool discovery and fixtures are ready, start the installed server from an interrupted publication and use a saved credential. Windows application recovery remains unverified until then.
- The additional bind mount applies only to the recovery fixture. Existing single-mount and unmounted container runs keep their behavior. The upgrade workflow and images do not change.
- Concurrent operator actions, cross-process locks and overlapping console commands are outside the single-server procedure. The server closes its own journal reader before replacement, so the Windows file tests need no open reader.
- The PostgreSQL rename transaction, Apply semantics and the recovery dialog are unchanged. The recovery package covers the new handling of an inconclusive lookup on restart. Existing regression tests exercise the common recovery paths.
- Customer engine versions do not affect the filesystem operations on the installation's internal database.
- Network storage and power loss are outside the local process-termination guarantee.

## Selection

```tests
backend ./internal/lib/privatefiles
backend ./internal/lib/testcontainers -run ^TestRemoveAbandonedNetworks$
backend ./internal/modules/instancebackups/internal/recovery
backend ./internal/app -run ^(TestServerLifecycle|TestRunConsoleCommand)$
backend ./cmd/databasus -run ^(TestBinary|TestStartupRecoveryRefusal|TestServeUntilStopped)$
backend ./internal/modules/instancebackups -run ^(TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation|TestRecoveredInstallation|TestInstanceBackupsAfterRecovery)$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
```
