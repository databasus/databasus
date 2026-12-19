# Design

## Context

`frontend/src/app/ui/ApplicationScreen.tsx:223` supplies the installation mode. `frontend/src/pages/auth/ui/AuthPage.tsx:66` already chooses registration or sign-in. The packaged recovery test in `desktop/tests/window.test.js:111` creates its account and downloads the key through requests.

## Goals / Non-Goals

Apply [Desktop visibility](specs/desktop-window/spec.md) consistently across navigation and rendering. Leave sessions, recovery and stored policies alone.

## Decisions

- Follow `frontend/AGENTS.md` and [frontend boundaries](../../../docs/architecture.md#frontend). Use `useIsDesktop` through the users public API. Counting accounts would change the UI after recovery and require extra data.
- Omit the membership section and access form as units, including their help and actions. Hiding individual inputs leaves empty sections. Keep mail and backup settings outside the condition (`frontend/src/pages/instance-settings/ui/InstanceSettingsPage.tsx:407`).
- Resolve unavailable tabs in `frontend/src/pages/databases/lib/getDatabaseTab.ts:5` for all callers. Hiding tab labels alone leaves direct links active. Keep recovered physical sources visible in Config so their connections remain accessible. Omit the backup type in both display and edit views, retaining its saved value (`frontend/src/features/database-connection/ui/EditPostgresqlPhysicalConnectionComponent.tsx:62`).
- Render Config directly for recovered physical sources. A single tab offers no choice. Reuse the healthcheck history panel above settings and refresh it when healthcheck settings change. Removing Backups alone would hide the only history panel (`frontend/src/pages/databases/ui/DatabaseComponent.tsx:158`).
- Reuse the shared row actions and status label for tables and cards. Hiding verification only in Config leaves a launch action (`frontend/src/pages/databases/logical-backups/ui/LogicalBackupActions.tsx:89`).

## Screens

The sketches show an owner with edit access. Brackets mark actions. An asterisk marks the primary action.

```text
Workspace settings
  Workspace name [Orders]
  [Save Changes]* [Reset]   (when edited)
  Danger Zone
    Delete this workspace [Delete workspace]
  Audit Logs

Databasus settings
  Databasus backups
    [Set up backups]* [Recover from backup] [Download master key]
  Mail server
    The mail server is not configured.
  Audit Logs [Open]

[Config] [Backups]
  Orders
  Database settings [Edit]
  Backup config [Edit]
  Healthcheck settings [Edit]
  Notifiers settings [Edit]
  [Test connection]* [Transfer] [Copy] [Delete]

(recovered physical source, Config address, no tab bar)
  Healthcheck attempts      (when enabled)
    Period [Today]
  Orders
  Database settings [Edit]
    Host | Port | Username | Password | SSL mode
  Healthcheck settings [Edit]
  Notifiers settings [Edit]
  [Test connection]* [Transfer] [Copy] [Delete]

Database settings           (editing that connection)
  [Parse from clipboard]
  Host | Port | Username | Password | SSL mode
  [Advanced settings]
  [Cancel] [Test connection]*   (replaced by [Save]* after success)

[Config] [Backups]          (logical source)
  Healthcheck attempts      (when enabled)
    Period [Today]
  Backups [Filters]
  [Make backup right now]*
  Created at | Status | Size | Duration | Actions
  ...        | ...    | ...  | ...      | [Delete backup] [Restore from backup] [Download]
```

Narrow layouts keep cards and the existing “Backup now” label. No dialog or copy changes.

## Risks / Trade-offs

Hidden settings can still affect sign-in and scheduled work. Keep ordinary challenges, permissions, backup errors and audit history visible. Test two distinct accounts so retained administrator state cannot pass unnoticed.

## Migration Plan

Rebuild the packaged UI. Rolling back the UI requires no data changes.
