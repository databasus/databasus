# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Entry, packaged assets and launch instructions | desktop:build and test:window | Missing resources can prevent startup |
| Window, tray, services and session | test:window and test:backend | Reopening, exit and browser isolation depend on actual processes |

Run `mise run desktop:build`, `pnpm --dir desktop test:backend` and `pnpm --dir desktop test:window` separately. Use one window scenario with two starts, one disposable profile and a read-only Linux x64 installation.

**First start**

- Launch again during startup. Require the second instance to exit and the first to show one focused window with one backend. Close to hide, reopen by relaunch, then hide and reopen from the tray. Check focus, window count, original window ID and backend PID each time.
- Create an account and two workspaces via API. Sign in, select the second and verify session persistence under `browser`. Choose Quit and require backend exit before PostgreSQL shutdown.

**Second start**

- Hold the old port with `desktop/listener.js`. Require a different backend port and the same workspace ID without signing in again.
- Verify sandbox isolation. Await denial of fetch, navigation and popup attempts against the listener. Require zero connections, no external launch and unchanged page and window count.
- Follow an internal link in place. Script downloads of a local asset and a page-created blob. Both must finish without navigation or external launch.
- Capture browser launches. A real click on an unrelated HTTPS link must open that URL once, leaving the window unchanged. For a scripted click on the same link and real clicks on HTTP and custom schemes, await each denial and verify no navigation or launch.
- Kill the backend. Require loss of page access and closure of an established connection before the error dialog appears. Check safe details and the log path when available.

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
