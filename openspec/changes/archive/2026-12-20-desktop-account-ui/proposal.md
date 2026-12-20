# Proposal

## Why

Desktop shows team management controls and restore verification actions that are meant for server installations.

## What Changes

- Hide workspace membership and instance access settings in Desktop.
- Hide restore verification settings, the tab, actions and badges while keeping ordinary backup and restore controls.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-window` defines which controls Desktop shows in settings and on logical database screens.

## Impact

Change baseline: 86db19bd68c18e196e7c3c063ab7c07d49cdc6d7

Owned paths:
- frontend/src/pages/databases/logical-backups/ui/LogicalBackupActions.tsx
- frontend/src/pages/databases/logical-backups/ui/LogicalBackupStatusLabel.tsx
- frontend/src/pages/databases/settings/ui/DatabaseConfigComponent.tsx
- frontend/src/pages/databases/ui/DatabaseComponent.test.tsx
- frontend/src/pages/databases/ui/DatabaseComponent.tsx
- frontend/src/pages/instance-settings/ui/InstanceSettingsPage.tsx
- frontend/src/pages/instance-settings/ui/instance-backups/InstanceBackupsSection.test.tsx
- frontend/src/pages/workspace-settings/ui/WorkspaceMembersComponent.tsx
- frontend/src/pages/workspace-settings/ui/WorkspaceSettingsComponent.test.tsx
- frontend/src/pages/workspace-settings/ui/WorkspaceSettingsComponent.tsx

`frontend/src/pages` follows `AGENTS.md` and `frontend/AGENTS.md`. Estimate 100 handwritten lines, including 40 for presentation and 60 for screen tests.

Out of scope:

- Authentication, permissions, stored settings, background jobs and API changes.
- Server UI changes, routing changes and new end-to-end tests.
