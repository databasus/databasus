# Design

## Context

docs/architecture.md:328 describes the private profile. frontend/src/app/model/useApplicationStartup.ts:109–116 reads the remembered workspace from origin-scoped storage and selects an accessible workspace.

## Goals / Non-Goals

Electron manages the window, tray and browser storage. The existing backend authenticates sessions. Keep writable state in the profile so the installation can stay read-only.

## Decisions

Set Electron's `userData` to the profile's validated private `browser` directory to isolate sessions. Call `app.requestSingleInstanceLock()` before taking the profile lock or starting services. Exit the second instance immediately. Map a stable local origin to the selected loopback port to preserve browser storage across port changes.

Run `withBackend` inside `withPostgres`. Their cleanup already stops the backend before PostgreSQL (desktop/backend.js:46–54, desktop/postgres.js:82–98). A separate process manager would duplicate that ordering.

Load the window after backend readiness with a navigation timeout. Ignore `second-instance` during startup because the first launch already shows and focuses the window when ready. Then use one handler for relaunch and Open Databasus in the tray to restore, show and focus it. Closing hides the window so schedules continue. Quit flushes the session and lets both services shut down.

On service loss, revoke page access and close connections before reporting the failure. Use one native error dialog for startup, shutdown and unexpected exits. Vary the title and safe recovery instructions by failure so errors remain visible even when the window cannot load.

Sandbox the renderer with isolated context and no Node access. Keep local navigation in the window. Allow same-origin file and blob downloads because frontend/src/shared/lib/followFileLink.ts:10 triggers them with a scripted click. Block foreign requests, external navigation and popups. Only forward trusted external HTTPS clicks from the isolated preload. The main process validates the sender and parsed destination before opening the system browser.

## Risks / Trade-offs

Forward `DATABASUS_INSTALLATION_METHOD` to the backend only for installed builds. Development uses prepared resources and ignores the marker.

## Screens

```text
Databasus
  Add database → PostgreSQL → Connection → Continue
  Settings → Allow external registrations [switch]
    Off by default. When enabled, anyone can create an account from the sign-in screen.
  Add member → Existing account → Add member (disabled on “No users found.”)
  Paste from clipboard → Text field → Submit
Tray
  Open Databasus (primary)
  Quit

Databasus could not start / Databasus could not quit / Databasus stopped
  <failed stage and safe next step>
  The internal database may still be running. (if applicable)
  PostgreSQL log: <path>
  Backend log: <path> (after backend launch)
  [Close] (primary)
```
