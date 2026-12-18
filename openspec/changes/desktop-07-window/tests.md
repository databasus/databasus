# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Entry, packaged assets and launch instructions | desktop:build and test:window | Missing resources can prevent startup |
| Window, tray, services and session | test:window and test:backend | Reopening, exit and browser isolation depend on actual processes |

Run `mise run desktop:build`, `pnpm --dir desktop test:backend` and `pnpm --dir desktop test:window` separately. Use a read-only Linux x64 installation and a disposable profile.

- Relaunch during startup. Record the first window ID and backend PID. Close the window and verify it hides. Reopen by relaunching and then from the tray after hiding it again. Each time require one focused window with the original ID and the same backend PID.
- Prepare an account and two workspaces through the API. Sign in, select the second workspace and verify that the persistent session lives under the profile's `browser` directory. On Quit require backend exit before database shutdown.
- Occupy the old backend port with `desktop/listener.js`. Reopen on a different port and require the same workspace ID without another sign-in.
- Check sandbox isolation. Attempt a fetch, navigation and popup against that listener. Await the fetch rejection and each navigation or popup denial before checking for zero connections, no external launch and unchanged page and window count.
- Follow an internal link in the window. Use scripted clicks to download a local asset and a page-created blob. Require both downloads to complete without navigation or external launch.
- Capture system browser launches. A real click on an unrelated HTTPS link must open its exact URL once without changing the window. For a scripted click on that link and real clicks on HTTP or custom schemes, wait for each denial before checking for no navigation or launch.
- Stop the backend unexpectedly. Before the error dialog appears, require the window to lose page access and close an established connection. Check the dialog for safe details and the log path when available.

Run these checks once during implementation and record the results on Linux x64.

- Symlink the profile's `browser` directory to a disposable target. Monitor it from before packaged launch through exit. Require startup refusal, zero writes and unchanged contents. Leave other symlink cases to `profile.test.js`.
- Block the packaged window's initial document request after backend readiness. Require backend exit before PostgreSQL shutdown, a “Databasus could not start” dialog with the failed stage, safe next step and available log path, and launcher exit after dismissal.
- Launch in development with prepared resources and `DATABASUS_INSTALLATION_METHOD=deb`. Require `GET /api/v1/sign-in-options` to return `desktop-x64-dev` as `installationType`.

## Not selected

Desktop has no runner selector. Server browser tests cannot exercise Electron. Keep the existing backend checks for stalled startup and in-flight requests during shutdown or launcher loss. Package marker forwarding awaits installer tests.

## Selection

```tests
none
```
