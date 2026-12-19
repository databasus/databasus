# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Packaged window journeys | Electron, including offline restore | Both use the local PostgreSQL and recovery fixtures |
| Workspace and Databasus settings | Settings screens, startup, browser UI and browser E2E | Desktop must retain personal security, mail, backups and audit access. Servers still need membership and 2FA controls |
| Application navigation and sessions | ApplicationScreen, WorkspaceNavigation and ApplicationSession | Server 2FA setup must reach Profile. Membership loads must reconcile access on workspace switches. Changing accounts must reset selection and open the correct Backups address |
| Database navigation and settings | URL navigation, database screens, connection forms and both browser suites | Links and selections can reopen hidden tabs or clear a saved backup type |
| Logical backup rows | Logical backup screens and browser UI | Cards and tables share actions and verification badges |

On Ubuntu x64 run the [packaged commands](tasks.md#2-packaged-electron-on-ubuntu-x64) separately. Electron has no suite selector.

1. In a fresh profile use the UI to register, download a nonempty key, create a workspace and local storage, back up known PostgreSQL rows and restore to an empty database. Compare ordered rows, sign out and sign back in. Check hidden controls alongside retained ones.
2. Before the snapshot, use the API to prepare a second password account with viewer access to one shared workspace. Keep another workspace private. After downloading the archive, rename the shared workspace and revoke that membership. Restore through the UI. In the same window sign in as administrator, verify both original workspace names and Users, then sign out through Profile. Sign in as the member. Require the shared workspace with its original name, no rename action, no private workspace and no Users page.

Exercise a recovered physical source and a verified logical backup with screen fixtures. Check direct links, fallback addresses, hidden controls and retained values. Repeat in server mode to confirm the controls remain available.

On Desktop, require the physical source's Config address without a tab bar. With health checks enabled, verify a recorded outage and the period selector defaulting to Today. Disable checks and confirm the history panel disappears after saving.

## Not selected

No backend, engine version, slot or physical operation changes. The packaged journey uses bundled PostgreSQL 17 for UI coverage. Native Windows and arm64 runs are outside this Ubuntu x64 check.

## Selection

```tests
frontend src/pages/workspace-settings
frontend src/pages/instance-settings
frontend src/features/database-connection
frontend src/pages/databases
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
frontend src/app/ui/WorkspaceNavigation.test.tsx
frontend src/app/ui/ApplicationSession.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
suite browser-ui
suite e2e-browser
```
