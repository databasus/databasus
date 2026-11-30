# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `instancebackups` migration | new `TestInstanceBackupsEveryStorageMigration`, `TestInstanceBackupsRecoveryMarkerMigration` | the new migration moves state out of `instancebackups_destinations` and adds a column to `instancebackups_configs`, and the recovery marker test applies every migration after its own |
| settings, computing destinations, reconciliation and lock order in `configs` | `TestGetInstanceBackupSettings`, `TestUpdateInstanceBackupSettings`, `TestListInstanceBackupDestinations`, `TestStopInstanceBackupProtectionDuringIncidentPass` | the settings contract, the protection transitions and the choice in the storage list change |
| production, `planCopies`, publication, retention, health and status by destinations | `TestStartInstanceBackup`, `TestScheduleInstanceBackup`, `TestDeliverInstanceBackup`, `TestRestartDuringInstanceBackup`, `TestApplyInstanceBackupRetention`, `TestTrackInstanceBackupHealth`, `TestGetInstanceBackupSetupReminder`, `TestListInstanceBackups`, `TestGetInstanceBackup`, `TestDownloadInstanceBackup`, `TestCreateInstanceBackupDownloadToken` | the delivery state moves to a new table, and the fixtures of these tests select storages through the changed contract |
| incident threshold | `TestTrackInstanceBackupHealth`, `TestMailInstanceBackupIncident` | a partial protection incident no longer opens while more than a third of the destinations are healthy |
| `StorageDeleting` subscriber | `TestDeleteDestinationStorage`, `TestDeleteWorkspaceWithDestination`, `TestDeleteStorageWithInstanceBackupCopies` | deleting a destination that is not the last now succeeds, deleting the last one is refused, and publication and deletion take locks in a new order |
| `workspace-deletion` rules for the last destination | `TestDeleteWorkspaceWithDestination` in `instancebackups`, `TestDeleteWorkspace` in `workspaces` | a workspace deletion is refused only for the last destination, and it removes the workspace's storages from the manual selection and the exclusions |
| order of `RecordDelivery` and copy rows during publication and retry | `TestDeliverInstanceBackup`, `TestRestartDuringInstanceBackup`, `TestDeleteStorageWithInstanceBackupCopies` | publication and retry now take the configuration before the state row and before the copy row |
| `DATABASUS_BACKUPS` check in the public status | `TestInstanceHealth`, `TestInstanceHealthDiagnostics` in `internal/app`, `TestGetInstanceHealthWithDatabasusBackups` and `TestTrackInstanceBackupHealth` in `instancebackups`, `TestIsAlertThresholdReached` in `instancebackups/internal/health`, `TestCheckServerAlive` in `cmd/databasus` | the status gets a fifth check based on the open incident, a separate function computes the threshold, and the Docker healthcheck must not notice the check |
| `instancebackups` tables inside the snapshot | `TestCreateInstanceRecovery`, `TestCancelInstanceRecovery`, `TestApplyInstanceRecovery`, `TestRequestInstanceRecoveryConfirmation`, `TestRecoveredInstallation`, `TestInstanceBackupsAfterRecovery` | recovery imports a snapshot with the new destination schema, and after it backups go to the recovered destinations |
| `apptest` turns the mode off after startup | `TestNew` in `apptest`; the deletion tests `TestDeleteStorage`, `TestDeleteStorageAccess`, `TestAbandonStorageCleanup`, `TestAbandonStorageCleanupAccess`, `TestDeleteStorageRegistrationRace`, `TestStorageFileCleanup` in `storages`; `TestDeleteWorkspace` in `workspaces`; `TestCurrentStorageCleanup`, `TestStorageCleanupLifecycle` in `backups`; `TestDeleteDatabase` in `databases`; `TestDeleteWorkspaceWithNotifiers` in `notifiers` | these tests delete their only storage or the workspace that holds it. Without the mode turned off they would get `databasus_backup_in_use` |
| `backend/cmd/databasus/main_test.go` | `TestServeUntilStopped` | the test selects a storage for the Databasus backup through the changed settings contract |
| `instancebackups/e2e/source_installation_test.go` | `TestRecoveryCycle` | the source installation selects storages through the changed settings contract |
| `backend/api/openapi.yaml` | backend build, frontend typecheck | the `InstanceBackupSettings` and `InstanceBackupDestinationChoice` schemas change, and the servers, clients and types are regenerated |
| Databasus backups section in the frontend | tests in `src/pages/instance-settings` | the form, the settings view, the empty state and the backup row change |
| interface dictionaries in seven languages | `src/shared/i18n` | new and changed keys are checked for completeness and matching placeholders |
| storage and workspace deletion text | `src/pages/storages`, `src/pages/workspace-settings`, `src/app/ui/WorkspaceNavigation.test.tsx` | the explanation of the `databasus_backup_in_use` code changes |
| `frontend/src/app/ui/ApplicationScreen.tsx` | `src/app/ui/ApplicationScreen.test.tsx` | the screen now passes `onOpenDatabasusBackups` to the workspace settings for root admin |
| HTTP fixtures and `frontend/browser` scenarios | `suite browser-ui` | `instanceBackupFixtures.ts` moves to the new contract, and `instanceBackups.spec.ts` gets scenarios for the mode, the circles and the refused deletion |
| `e2e/browser/scenarios/test_databasus_recovery.py` | `suite e2e-browser` | the recovery scenario on the real stack sends the Databasus backup settings in the new shape, and a new installation starts with the mode on |
| upgrade from the previous release | `suite upgrade` | the upgrade test checks the mode value after the migration and uses the new settings contract |

## Not selected

- `TestCreateMasterKeyExport`, `TestRequestMasterKeyConfirmation`, `TestMasterKeyAcknowledgment`, `TestMasterKeyExportCodeRequirement`: the master key export and confirmation neither read nor change destinations. The new field in `IsDefault` affects only automatic initialization, and the recovery tests check that.
- The other tests of `storages`, `workspaces`, `backups`, `databases` and `notifiers`: they do not delete storages or workspaces. The mode turned off in `apptest` changes nothing for them, except that the production job finds no destinations, as it does now without a selection.
- `TestDeleteNotifier`, `TestDeleteDatabaseAccess`, `TestOperationsWithoutSession` and the `workspaces` audit tests: they do not delete storages.
- `src/widgets/instance-backup-status`: the floating notification reads the incident and the reminder from the status, and their shape does not change. The threshold changes only when the backend opens an incident.
- `suite e2e-unit`, `suite lifecycle` and `suite lifecycle-interruption-checks`: only the `test_databasus_recovery.py` scenario changes. The browser suite's Python helper code and the run's startup and cleanup do not change, and installation setup does not turn the mode off.
- The other `e2e/browser` scenarios: they do not delete storages and do not send Databasus backup settings. The mode being on adds background copies to their storages, but the scenarios do not check storage contents.
- The README, its translations and the website FAQ: only text changes, and no tests cover it. The website is checked with `pnpm lint` and `pnpm build`.
- Engine versions: the Databasus backup snapshots only the internal database, and the deletion tests do not depend on the version of the user database.

## Selection

```tests
backend ./migrations -run 'TestInstanceBackupsEveryStorageMigration|TestInstanceBackupsRecoveryMarkerMigration'
backend ./internal/modules/instancebackups -run 'TestGetInstanceBackupSettings|TestUpdateInstanceBackupSettings|TestListInstanceBackupDestinations|TestStopInstanceBackupProtectionDuringIncidentPass|TestStartInstanceBackup|TestScheduleInstanceBackup|TestDeliverInstanceBackup|TestRestartDuringInstanceBackup|TestApplyInstanceBackupRetention|TestTrackInstanceBackupHealth|TestGetInstanceBackupSetupReminder|TestListInstanceBackups|TestGetInstanceBackup|TestDownloadInstanceBackup|TestCreateInstanceBackupDownloadToken|TestMailInstanceBackupIncident|TestDeleteDestinationStorage|TestDeleteWorkspaceWithDestination|TestDeleteStorageWithInstanceBackupCopies|TestBackUpToEveryStorage|TestGetInstanceHealthWithDatabasusBackups|TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation|TestRecoveredInstallation|TestInstanceBackupsAfterRecovery'
backend ./internal/modules/instancebackups/e2e -run 'TestRecoveryCycle'
backend ./internal/app/apptest -run 'TestNew'
backend ./internal/modules/storages -run 'TestDeleteStorage|TestDeleteStorageAccess|TestAbandonStorageCleanup|TestAbandonStorageCleanupAccess|TestDeleteStorageRegistrationRace|TestStorageFileCleanup'
backend ./internal/modules/workspaces -run 'TestDeleteWorkspace'
backend ./internal/modules/backups -run 'TestCurrentStorageCleanup|TestStorageCleanupLifecycle'
backend ./internal/modules/databases -run 'TestDeleteDatabase$'
backend ./internal/modules/notifiers -run 'TestDeleteWorkspaceWithNotifiers'
backend ./cmd/databasus -run 'TestServeUntilStopped|TestCheckServerAlive'
backend ./internal/modules/instancebackups/internal/health -run 'TestIsAlertThresholdReached'
backend ./internal/app -run 'TestInstanceHealth|TestInstanceHealthDiagnostics'
frontend src/pages/instance-settings
frontend src/shared/i18n
frontend src/pages/storages
frontend src/pages/workspace-settings
frontend src/app/ui/WorkspaceNavigation.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
suite browser-ui
suite e2e-browser
suite upgrade
```
