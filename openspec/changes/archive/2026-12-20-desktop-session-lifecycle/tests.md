# Test plan

## Impact

| Changed                               | Tests it can break                                    | Why                                                                                   |
| ------------------------------------- | ----------------------------------------------------- | ------------------------------------------------------------------------------------- |
| Startup registration                  | OS sign-in and test isolation                         | A wrong command can prevent startup or alter a tester's login items.                  |
| Lock order                            | Profile, Windows, backend shutdown and relaunch tests | A launch can displace the primary or write while the backend still holds the profile. |
| Window lifecycle                      | Relaunch and offline restore                          | A launch can be lost or reveal a hidden workspace.                                    |
| Desktop README and architecture guide | None                                                  | Documentation only.                                                                   |

## Direct checks

Extend `desktop/tests/window.test.js`. Start with `--autostart`. From window creation, record initial visibility and every `show` event through navigation and a second login launch. Require no visible window or show event before manual opening. Repeat login while visible and check visibility after processing. Keep ordinary launch, close and reopen coverage.

For each relaunch, subscribe to `second-instance` before spawning the second process. Wait for the event and a successful exit. In the early relaunch test, intercept the first workspace request during `--autostart`, relaunch manually, then release navigation. Record the sole backend PID for the temporary profile before relaunch. Check that the same PID is the only one after focus and again after reopening the hidden window. For an ordinary launch, wait for the window to become visible.

Use the build from task 1.1 on Ubuntu x64 and [Windows x64](../../../docs/testing.md#native-windows-tools).

- On Ubuntu run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` and `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test:offline`.
- On Windows run `pnpm --dir desktop test` as an ordinary user.

## Manual VM checks

Once per OS with an existing profile, pause a fresh `--autostart` primary just after it locks the profile, before reading settings. Start a manual instance and resume the primary as the second requests its instance lock. Require no busy dialog, a successful secondary exit and one focused window served by the original process. This covers the lock race before the window test attaches.

Use disposable accounts on Windows x64 and trayless GNOME. Verify development and packaged tests leave login items unchanged. On GNOME use an empty external `XDG_CONFIG_HOME` for both checks, then restore it. Test a symlink and a hard link to an unrelated file in turn at the entry. Expect a safe warning, an untouched target and a usable window. Remove each link.

On both systems, launch before account setup. Verify one enabled entry without a prompt. Check that registration writes only launch information outside the profile and leaves unrelated entries untouched.

1. Disable the entry, stop Desktop and relaunch from the same path. Verify the entry is enabled again.
2. Stop Desktop, move it to a Unicode path with spaces and relaunch. Verify one enabled entry for the new path.
3. Sign out and back in. Check one hidden instance. Open it via the executable on GNOME and the tray on Windows. Check Quit on Windows.

On KDE use a disposable account with startup enabled. Sign in, verify one hidden instance and open it from the tray. GNOME covers the shared Linux registration path.

## Results

- Ubuntu x64 with AppArmor and Xvfb passed 12 tests and the separate offline restore. Two Windows tests skipped. Linux arm64 was built only.
- An isolated packaged launch initially skipped registration because the executable was named `electron`. After the development check changed, registration, re-enabling, recreation and moving the full package to a Unicode path with spaces and a percent sign passed. Symbolic and hard links left their target unchanged. Development and test launches left startup disabled. A disposable instrumented copy paused after locking the profile and focused the original window on a concurrent launch.
- Windows x64 passed eight tests under an ordinary interactive account. Six Linux tests skipped. An elevated setup run failed the profile access check. A disposable ordinary account confirmed the registered command and re-enabling at the same path.
- With navigation held for the manual request and ordinary visibility awaited, all three window tests passed on Windows and Ubuntu. An extra combined Ubuntu run then stalled before opening the offline window and hit the shutdown deadline. The cause was not established. The prescribed standalone offline command passed with the same build.
- The relaunch test confirmed a single unchanged backend PID on Windows x64 and Ubuntu x64. An earlier Ubuntu run stalled during PostgreSQL setup before the first PID check and hit the shutdown deadline. The cause remains unknown. The standalone run passed after the Windows VM stopped.
- Real sign-in, tray interactions, Windows relocation and the Windows pause during profile preparation remain unverified.

## Not selected

Desktop runs separately. Xvfb cannot exercise OS sign-in. Linux arm64 is build-only. Backup recovery is unchanged. `TestLogicalBackupInLocalSubPath` covers partial files, restart and retry.

## Selection

```tests
none
```
