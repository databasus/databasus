# Design

## Context

docs/architecture.md:546,548 defines the persistent profile and telemetry. frontend/src/app/model/useApplicationStartup.ts:109 remembers the workspace in origin-scoped storage.

## Goals / Non-Goals

Use the existing UI and services. Keep the window, tray and session in Electron.

## Decisions

Map a stable local origin to the selected loopback port to preserve browser storage. Acquire the single-instance lock before starting services. Sandbox the renderer with isolated context and no Node access. Restrict navigation, requests and popups. Allow only a trusted click on https://github.com/databasus/databasus to open externally. Use sequential startup with bounded navigation and one shutdown path. Focus on relaunch when ready. Revoke page access on service exit. A second frontend would duplicate the existing UI.

## Risks / Trade-offs

Closing a window can interrupt schedules → hide on close, quit from the tray and flush the session. Use safe diagnostics. Development uses prepared resources and ignores package markers.

## Screens

```text
Databasus
  [Existing registration, sign-in or workspace]
Tray
  Open Databasus (primary)
  Open logs folder
  Quit

Databasus could not start / Databasus could not quit / Databasus stopped
  <failed stage and safe next step>
  Setup was interrupted. Keep the data folder and start with a new one. (if applicable)
  The internal database may still be running. (if applicable)
  Logs: <folder>
  [Close] [Open logs folder] (primary when available)
```
