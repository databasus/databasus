# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| OS startup entry | Manual sign-in and existing Desktop window journeys | A command can fail to launch or pollute a test user's real settings. |
| Window lifecycle | Existing relaunch and hidden-window journeys | A second launch can be lost or reveal a hidden workspace. |
| Desktop README | None | Documents the same sign-in behavior. |

## Manual VM checks

Use disposable ordinary accounts on Windows x64, GNOME without a tray and KDE. Record each result separately. Do not automate these scenarios.

1. Once per OS before normal launch, record the user's startup entry and enabled state. On Linux explicitly set `XDG_CONFIG_HOME` to an initially empty disposable directory outside the test home for both development and packaged checks. After each run verify no Databasus entry appeared there and the original settings are unchanged. Restore the environment.
2. Launch the packaged executable from a Unicode path with spaces before account setup. Verify one user entry, no prompt or setting. Sign out and back in. Expect one running instance and a hidden workspace. A second login launch keeps it hidden. Disable the entry in the OS. Start a fresh primary instance manually and verify the entry is unchanged. On Windows also point the disabled `Databasus` value at a different executable. Relaunch and verify the exact value and disabled state survive. Delete the entry and check recreation on the next launch. On Linux reuse step 5 for recreation. Restore enabled login before step 6.
3. From a stopped profile, start the executable with `--autostart`. Confirm the primary holds the profile while services are still loading. Pause startup before navigation if needed. Run the same executable without arguments during loading. Resume and require the original window to appear focused when ready, without another launch or server.
4. Close the window and reopen it directly via the executable, including on trayless GNOME. Check tray Open on Windows and KDE. Verify Quit stops services once on Windows. Use step 6 for GNOME logout.
5. Once on KDE, replace the startup entry with a link to an unrelated file and start Desktop. Require unchanged target, usable manual startup and a warning without secrets. Remove the obstruction and relaunch from stopped state. Verify creation of the missing entry.
6. With login enabled, sign out during a running backup. Sign back in. An interrupted backup must show `FAILED`, its partial data unavailable for download or restore. Check another backup completes.

## Direct checks

Using the single build from task 1.1, run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` on Ubuntu x64. Copy the same build to [Windows x64](../../../docs/testing.md#native-windows-tools) and run `pnpm --dir desktop test` as an ordinary user.

Run the existing hidden-window check on Ubuntu with `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test:offline`.

## Not selected

The existing `TestCancelLogicalBackup` covers explicit cancellation. Both Linux desktops share the startup file handling. Quit uses the same launcher path on both platforms. Desktop checks run separately. Xvfb cannot verify real login. Linux arm64 is build-only. No scheduler, sleep, engine, frontend, installer or update changes.

## Selection

```tests
none
```
