# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Private files and replacement | TestPrivateFileAccess, TestPrivateFileReplacement | Temporary writes and replacement must preserve private access and complete contents. |
| Journal, staging and key installation | Recovery package tests, upload and Apply API tests | Preparation, cancellation, expiry and publication read or replace the same files. |
| Startup and rebuild | Application lifecycle, command entry points and TestPortableRecovery | Recovery must finish before the application opens with the recovered key. |
| Recovered installation | Recovered-installation and backup-after-recovery tests, TestRecoveryCycle, TestPortableServerRestart | A saved credential must still decrypt after an interrupted switch. |
| Glossary and architecture guide | Content check in task 1.3 | The definition covers accounts, settings, credentials and the backup catalog. The placement rule applies to the Docker deployment. |

Run `mise run test-change portable-recovery-locks` on Linux. Run the native checks below at the corresponding milestones.

### Native filesystem checks

Run `go -C backend test -count=1 -v ./internal/lib/privatefiles -run '^TestPrivateFile(Replacement|Access)$'` on Linux and Windows x64 with local NTFS. Test first creation and overwrite for journal and key bytes. Synchronize a child writer at each boundary in task 1.2. Require the previous bytes or absence until replacement, then the exact new bytes. Exercise an I/O failure before replacement and the next successful write.

On NTFS extend `TestPrivateFileReplacement` with the journal read operation used by status polling. Keep its file handle open while replacing the journal through the production writer. Require replacement to succeed before closing the original reader and compare a fresh read with the complete new journal. This covers one operator checking progress during background preparation.

On NTFS use a broadly readable parent and a runtime token whose default owner is a group. Verify the explicit user owner and protected DACL. Check that the runtime user can reopen files after interruption and an unrelated unprivileged user cannot read staged, retained, temporary or installed keys. Refuse before writing secrets if the required permissions cannot be set.

### Application recovery

Run `go -C backend test -count=1 -v ./cmd/databasus -run '^TestPortableRecovery$'` on Linux and NTFS. Reuse the upload, Apply and sign-in helpers in `cmd/databasus/main_test.go`. Use an isolated PostgreSQL 17 target and keep its directory between child restarts. Check ordinary startup without a journal or key. For interrupted recovery use the production publication and startup entry points, followed by `app.New`.

- Interrupt once per application scenario after switching the internal database and before installing the staged key. Synchronize at this point, confirm the active database marker matches the operation ID and check the live key still has the original target bytes. Use fresh instances of this pending state for the following checks.
- On restart force a key installation error. Require a diagnostic, no service, the pending ID and the intact staged key. Remove the fault and restart.
- On NTFS seed a private partial temporary key owned by the runtime identity with exactly one hard link and no configured input collision. Verify that restart recreates it from staging. Reopen broadly accessible staging and verify private access before reuse or refusal if repair fails.
- In separate NTFS cases use a foreign-owned file, directory, symbolic link, other reparse point, runtime-owned file readable by another account and private runtime-owned file with a second hard link. Require a specific ownership, file type, link, permissions or hard-link diagnostic for the corresponding cause. In every case require no service, unchanged entry, permissions, bytes and any target, the same pending ID and intact staged archive and key. For hard links verify both names still identify the same file.
- Restart pending UI publication with both mounted inputs configured. In separate cases put the archive or source key at the temporary key location as a private runtime-owned single-link file. Include an equivalent spelling of the path. Require a diagnostic identifying the conflicting input and no service. Verify both original inputs, the live key, pending ID and staged inputs remain unchanged.
- After successful restart check one completion for the original ID, one generation increment, the exact source key and removal of staging and the temporary key. Before taking the snapshot save a webhook notifier with a test Authorization header. Sign in after restart and test that saved notifier by ID without supplying a credential override. Require success and the exact header at the test receiver.

For this direct Windows test, wait for `portable-tool-processes` and the command fixture support planned in desktop stage 04 (`native-backend-test-fixtures`). Supply a working native PostgreSQL 17 bundle with its DLLs. Pass its absolute root to the source via `apptest.WithClientToolsDir` and to each child via `Environment.ClientToolsDir`. Confirm the native dump and restore tools run.

### Installed server

Reuse `requireRunningRecovery` after interrupted UI publication in the existing Linux `TestRecoveryCycle` (`backend/internal/modules/instancebackups/e2e/recovery_cycle_test.go:352`). It uses the saved MinIO credentials to restore an encrypted backup and verifies the restored rows. No extra receiver is needed. On Windows run `go -C backend test -count=1 -v ./cmd/databasus -run '^TestPortableServerRestart$'`. Build the actual executable with its `.exe` suffix in the guest. Use the same fixture setup to give the executable its own pending installation. Start it normally and perform the authenticated webhook check over loopback. Do not inject further interruptions into the installed server. This requires `native-backend-runtime` and a complete native client installation from `desktop-tool-bundles` or equivalent. Use normal discovery and `CheckClientTools` with all required tools and DLLs. A skipped test, cross-build or injected bundle root cannot establish executable acceptance.

### Windows prerequisites

Run native checks on the existing Windows x64 VM under the machine-wide reservation, using a fresh NTFS copy of the invoking worktree. Record the OS, filesystem, commands and results for each milestone. The filesystem cases need two distinct Windows identities. The installed server needs a free loopback port 4005 and its PostgreSQL fixture and webhook receiver in the guest. Keep the shared VM runner and fixture ports in desktop stage 04. Report missing prerequisites as pending native verification. A cross-build alone cannot establish a passing native run.

## Not selected

- Concurrent operator actions, lock contention, lock transitions and overlapping console commands are outside the supported procedure. The prerequisite removes both recovery file locks.
- PostgreSQL switch decisions, Apply semantics and the recovery dialog are unchanged. Existing regression tests exercise the common recovery paths.
- Customer engine versions do not affect the filesystem operations on the installation's internal PostgreSQL database.
- Shared Windows test tooling, fixture-image locking and the Linux process suspension helper belong to desktop stage 04. Their tests run with that work. Installer and agent code are independent.
- Network storage and power loss are outside the local process-termination guarantee.

## Selection

```tests
backend ./internal/lib/privatefiles
backend ./internal/modules/instancebackups/internal/recovery
backend ./internal/app -run ^(TestServerLifecycle|TestRunConsoleCommand)$
backend ./cmd/databasus -run ^(TestBinary|TestStartupRecoveryRefusal|TestServeUntilStopped|TestPortableRecovery)$
backend ./internal/modules/instancebackups -run ^(TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation|TestRecoveredInstallation|TestInstanceBackupsAfterRecovery)$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
```
