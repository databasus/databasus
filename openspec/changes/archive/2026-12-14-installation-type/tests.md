# Test plan

## Impact

| Area | Checks | Risk |
|---|---|---|
| Configuration, Helm and Desktop | Configuration and startup tests, chart lint and template checks | A file or incompatible method could change the reported type or affect mode. |
| User API | Sign-in, settings, access, two-factor and version tests | Public options could expose private settings, or a save could change the type. |
| Desktop recovery | Desktop profile and transfer tests | Restored data could mask the current server type. |
| Reporting and privacy | Application startup, local HTTP receiver, identity and scheduler tests | Opt-out could still read data, new fields could leak identifiers or a read failure could send misleading values. |
| Database storages | Database entry, report, cap, configuration and storage tests | Assignments could mix across databases, lose duplicates, follow old copies or be truncated by the global cap. |
| Databasus backups | Telemetry and backup settings tests | Manual selection, exclusions, historical copies or failed delivery could give the wrong enablement. |
| System mail | Mail fixtures, settings and connection monitor | A notifier could change the flag or collection could probe SMTP. |
| Frontend startup | User predicate, auth, application, instance settings and workspace member tests | A session could trigger extra reads, show stale data or lose the type after a save. |
| Tooltip | Dictionary, startup and browser tests | Check seven locales, pointer and keyboard access, and live translation. |
| Footer | Application shell and browser tests | Inspect both themes at 768px. The additional 1.0.0 build in `frontend/tooling/browserInside.ts` checks update layout, alignment, original sizes, pending settings and mobile visibility. |
| Docker and browser configuration | Upgrade, end-to-end browser, ShellCheck and isolated image checks | Preserve architecture-specific builds and startup defaults. Exclude all eight environment files and their values. |
| Documentation | Tasks 1.1, 1.2 and 2.6 | Keep architecture, glossary and Helm documentation consistent with startup. |

## Not selected

- Engine commands and protocols remain unchanged. The application tests cover real sources and both backup methods. Separate engine version, WAL, recovery, cloud and filesystem matrices would exercise unrelated behavior.
- Agent code and schema remain unchanged. The version test covers its response. No agent end-to-end or dedicated migration suite is needed.
- The image uses the browser end-to-end suite. The controller, cleanup and scenarios under `e2e/browser` remain unchanged, so their unit, lifecycle and interruption suites are outside this selection.
- Electron, released packages and the external receiver are outside the change. Process markers and outgoing HTTP reports are verified locally. External persistence remains unverified.
- Helm and Markdown have no dedicated selectors. Their checks are listed in the relevant tasks. Review hooks remain unchanged.

## Selection

```tests
backend ./internal/lib/config
backend ./cmd/databasus -run '^Test(DesktopProfile|DesktopToServer|TelemetryAnnouncement|Binary)$'
backend ./internal/app -run '^Test(InstallationType|LoadEnvironment|New|Serve|ServerLifecycle|Router|NewRouter|DesktopTelemetry|TelemetryShutdown)$'
backend ./internal/app/systemhttpapi -run '^TestGetVersion$'
backend ./internal/modules/users -run '^Test(GetSignInOptions|GetInstanceSettings|UpdateInstanceSettings|AccessMark|TwoFactorSignIn)$'
backend ./internal/app/apptest -run '^TestTelemetry'
backend ./internal/modules/telemetry/internal/report
backend ./internal/modules/backups -run '^Test(ReadBackupConfig|SaveBackupConfig|SavePhysicalBackupConfigStorages|ChangeLogicalBackupStorageList)$'
backend ./internal/modules/storages -run '^Test(ListStorages|StorageEnumValidation)$'
backend ./internal/modules/instancebackups -run '^Test(GetInstanceBackupSettings|UpdateInstanceBackupSettings|ListInstanceBackupDestinations)$'
frontend src/shared/i18n/dictionaries.test.ts
frontend src/entities/users
frontend src/pages/auth
frontend src/app/ui
frontend src/widgets/app-shell/ui/AppShell.test.tsx
frontend src/pages/instance-settings/ui/InstanceSettingsPage.test.tsx
frontend src/pages/instance-settings/ui/instance-backups/InstanceBackupsSection.test.tsx
frontend src/pages/workspace-settings/ui/WorkspaceMembersComponent.test.tsx
suite browser-ui
suite upgrade
suite e2e-browser
```
