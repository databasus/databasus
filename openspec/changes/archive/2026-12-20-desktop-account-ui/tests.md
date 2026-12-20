# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Workspace and Databasus settings | Settings screens, WorkspaceNavigation, ApplicationScreen and both browser suites | Server users still need membership and 2FA controls. Desktop must retain workspace actions, audit history, mail and Databasus backups. |
| Workspace creation policy | ApplicationStartup | A server administrator saves the policy in Databasus settings before changing roles. |
| Database tabs and settings | Database screens, UrlNavigation and both browser suites | Server users must still see the Verifications tab and settings. Desktop must retain Config and Backups. |
| Logical backup actions and status | Logical backup screens and browser UI | Tables and cards share verification controls with ordinary restore and download actions. |

Extend existing screen tests with Desktop mode. Open settings as an owner and root administrator. Check hidden sections alongside retained controls. Open a logical PostgreSQL database with a verified backup. Check that the verification action and badge disappear while backup status, restore and download remain. Reuse server cases to check that the same controls stay available there.

## Not selected

The change only affects rendering. Session handling, connection forms, backend operations and database engines stay unchanged. Existing browser suites cover shared server workflows.

## Selection

```tests
frontend src/pages/workspace-settings
frontend src/pages/instance-settings
frontend src/pages/databases
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
frontend src/app/ui/WorkspaceNavigation.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
suite browser-ui
suite e2e-browser
```
