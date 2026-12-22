# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| NSIS and installed identity | Ubuntu package build and standalone Windows test | Bad staging can damage the native build or leave an unusable installation. |
| Windows driver and reused window actions | Windows test and native desktop | A skipped launch or lost backup can look like successful recovery. |
| Windows preparation scripts | scripts and standalone Windows test | Missing driver dependencies or a stale EXE prevent a valid run. |
| Logical PostgreSQL launcher | Password regression, encrypted round trip, TestDump, TestRestore and TestTimescaleRestore | Either tool could use the wrong password or leak credentials. |
| Workflow and setup instructions | scripts, workflow lint and the documented commands | Missing results or a stale installer could pass the release check. |

### One Windows test

Run task 3.2 on the verified Namespace profile. Use silent NSIS operations as administrator. Run the driver and Desktop in the interactive Explorer session as one ordinary user with the default profile and no system database clients on PATH. On each launch, verify the session and unelevated account. Require the renderer's sandbox to be enabled in the opened window using the `webContents.getLastWebPreferences()` assertion from desktop/tests/window.test.js:185–187.

1. Install in 64-bit Program Files. Verify the target and revision in the installed build record, program registration and Start menu shortcut. Launch the shortcut target. Register, complete onboarding, create a workspace and reload the page. Check the version and `desktop-x64-windows` in the main window. Schedule encrypted local backups of a populated PostgreSQL 17 database. Record the completed backup ID and nonempty ordered source rows. Start a local Databasus backup and wait for that archive ID to complete.
2. Quit Desktop, stop the test cluster and uninstall. Verify removal of the executable, shortcut and uninstall entry. Reinstall with the same EXE.
3. Open the retained workspace. Download the original archive by ID and export the key from this installation. Rename the workspace and read back the changed name. Import the archive and key through Settings. Sign in, require the original workspace name and database backup ID, then restore that ID to an empty database. Report success only after the ordered rows match the original rows. Keep credentials, key and archive contents out of diagnostics.

On success or error, stop the test processes, uninstall Desktop if still installed and remove the temporary task, account and files. Discard the runner on forced cancellation.

The [standalone, replacement and conflict checks](https://github.com/databasus/databasus/actions/runs/51032978209) passed on `namespace-profile-4vcpu-8ram-windows-2022-x64` with Windows Server 2022 Standard 10.0.20348. Both recovery runs used one ordinary account each in Explorer session 1. The [sequential Debian and Windows run](https://github.com/databasus/databasus/actions/runs/51028020707) also passed. Windows used the installer from the Ubuntu job and completed both stages under the same account.

### One-time installer checks outside CI

Before setup, try installing with an unrelated uninstall registration and then with a foreign shortcut. Require refusal and preservation of each entry. After setup, redirect the shortcut and check removal refuses before deleting any files. Restore the shortcut.

On the same disposable host, hide the running window before step 2 and try silent in-place setup. Require a nonzero exit. Verify the installed resources, shortcut target and uninstall registration are unchanged and reopen the running application. Quit Desktop and stop the test cluster. Run setup again, verify successful replacement, one shortcut and one installed program entry, then reopen the original workspace and quit. Place an unrelated file in the installation directory before removal. Verify it survives removal and move it out before reinstallation.

### Packaging and CI

Verify that NSIS produces the EXE and leaves the unpacked launcher and metadata unchanged. Once with an existing EXE, package a copy whose application version differs from the build record. Require the version mismatch error before compilation, unchanged inputs and preservation of the existing EXE.

For automatic main and manual develop, verify one Ubuntu build, the existing Debian command, then packaging and upload of a single artifact. Require a successful Ubuntu job before Windows, an x64 check before download and invocation of the packaged script for this commit. Check that either job failing, skipping or being cancelled prevents release. Manual develop must still stop before version selection.

### PostgreSQL credentials

In the logical engine package, reuse postgres_server_test.go with PostgreSQL 17 requiring passwords and the real client bundle. Run the password regression under TestSource before its parallel groups so t.Setenv restores the process environment before those groups start. With a conflicting PGPASSWORD and correct configured credentials, dump a known row with Source.Dump, restore that archive into an empty database with Source.Restore and verify the row. Set a working host password and a wrong configured password for the same role. Require authentication failure from each operation, reusing the valid archive for restore. Check the parent value after each operation and keep both passwords out of diagnostics. The existing encrypted backup E2E covers application integration.

## Not selected

- PostgreSQL 12 and 19 cover the supported endpoints and 17 covers the installed case. Other versions use the same environment rule. Physical backups and unrelated engines use different launchers.
- No historical Windows build or cross-version migration is exercised. The Debian journey still checks both DEBs through the shared packaging code.
- Task 3.2 runs the standalone Windows script outside the shared runner. Linux checks cannot establish Windows execution. Stage 18 covers interactive setup and removal on Windows 11, including their prompts.

## Selection

```tests
backend ./internal/engines/postgresql/logical -run ^TestSource$/^postgres:17$/^isolates_client_passwords_when_PGPASSWORD_conflicts_with_configured_credentials$
backend ./internal/modules/backups/e2e/postgresql -run ^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|17|19)$/^restores_the_rows_of_an_encrypted_backup$
backend ./internal/engines/postgresql/logical -run ^Test(Dump|Restore|TimescaleRestore)$
suite desktop
suite desktop-e2e-debian-12
suite scripts
```
