# Design

## Context

`frontend/src/app/ui/ApplicationScreen.tsx:223` supplies the installation mode. Workspace settings render the members section at `frontend/src/pages/workspace-settings/ui/WorkspaceSettingsComponent.tsx:352`. The database tab bar lists Verifications at `frontend/src/pages/databases/ui/DatabaseComponent.tsx:136`.

## Goals / Non-Goals

Apply [Desktop visibility rules](specs/desktop-window/spec.md) where each control renders. Leave routing and authorization unchanged.

## Decisions

- Follow `frontend/AGENTS.md` and [frontend boundaries](../../../docs/architecture.md#frontend). Use `useIsDesktop` through the users public API. Counting accounts would make the controls depend on who has registered.
- Omit the membership section and access form as units, including their help and actions. Hiding individual inputs leaves empty sections. Keep mail and backup settings outside the condition (`frontend/src/pages/instance-settings/ui/InstanceSettingsPage.tsx:407`).
- Hide the Verifications tab and settings section. Use the shared row actions and status label for tables and cards. Hiding verification only in Config leaves a launch action (`frontend/src/pages/databases/logical-backups/ui/LogicalBackupActions.tsx:89`).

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

Saved access policies still apply when their controls are hidden. Keep sign-in challenges and personal authenticator settings available.

## Migration Plan

Rebuild the packaged UI. Rolling back the UI requires no data changes.
