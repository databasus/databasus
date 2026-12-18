# Design

## Context

docs/architecture.md:328 describes the private profile. frontend/src/app/model/useApplicationStartup.ts:109–116 reads the remembered workspace from origin-scoped storage and selects an accessible workspace.

## Goals / Non-Goals

Use the existing UI and services. Keep the window, tray and session in Electron.

## Decisions

Acquire the single-instance lock before starting services. Use the selected profile's private `browser` directory for session storage only after validation. Shared storage could expose another profile's session. Map a stable local origin to the selected loopback port to preserve browser storage across port changes.

Use sequential startup with bounded navigation and one shutdown path. Focus on relaunch when ready. Revoke page access on service exit.

Sandbox the renderer with isolated context and no Node access. Keep local navigation in the window. Block foreign requests, navigation and popups. Capture trusted link clicks in the isolated preload. The main process validates the sender and parsed HTTPS destination before handing it to the system browser. This covers new documentation and community links without maintaining a domain list.

## Risks / Trade-offs

Hide the window on close so schedules keep running. Flush the session on Quit. Pass the package marker to the backend only for installed builds. Development uses prepared resources and ignores the marker.

## Screens

```text
Databasus
  [Existing registration, sign-in or workspace]
Tray
  Open Databasus (primary)
  Quit

Databasus could not start / Databasus could not quit / Databasus stopped
  <failed stage and safe next step>
  The internal database may still be running. (if applicable)
  Logs: <folder> (when available)
  [Close] (primary)
```
