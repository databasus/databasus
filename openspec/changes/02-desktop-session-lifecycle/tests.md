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

Reuse `shouldRelaunch` with a fresh `--autostart` primary and a manual second launch. Verify the primary receives `second-instance` before the workspace finishes loading, then shows and focuses the same window with one server running. Hold navigation only if needed to guarantee that order.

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

## Not selected

Desktop runs separately. Xvfb cannot exercise OS sign-in. Linux arm64 is build-only. Backup recovery is unchanged. `TestLogicalBackupInLocalSubPath` covers partial files, restart and retry.

## Selection

```tests
none
```
