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

`frontend/src/pages` follows `AGENTS.md` and `frontend/AGENTS.md`. Estimate 100 handwritten lines, including 40 for presentation and 60 for screen tests.

Out of scope:

- Authentication, permissions, stored settings, background jobs and API changes.
- Server UI changes, routing changes and new end-to-end tests.
