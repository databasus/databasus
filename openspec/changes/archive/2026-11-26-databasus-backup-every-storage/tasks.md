# Tasks

## 1. Data and migration

- [x] 1.1 Add the goose migration from the Migration Plan section of design.md. It:
  - creates `instancebackups_destination_states` and moves the delivery state into it;
  - renames the generation columns to `destination_generation` and `next_destination_generation`;
  - moves the manual selection into `instancebackups_selected_storages` and drops `instancebackups_destinations`;
  - creates `instancebackups_excluded_storages`;
  - adds `should_back_up_every_storage` with a value based on the number of storages.

  Write a migration test in `backend/migrations` for these cases:
  - 3 storages and one selected: the mode turns on, and the time of the last copy is kept;
  - 6 storages: the mode stays off, and the selection stays the same;
  - an empty database: the mode turns on;
  - the rollback restores the selection, including a selected storage that has no state row.

  Check: `go -C backend test -count=1 ./migrations -run TestInstanceBackupsEveryStorageMigration`.

## 2. API contract

- [x] 2.1 Load the `api-design` skill first. Then update `backend/api/openapi.yaml` per decision 7 in design.md:
  - the `shouldBackUpEveryStorage` and `excludedStorageIds` fields in `InstanceBackupSettings`, and the rename of `storageIds` to `selectedStorageIds`;
  - `isExcluded` in `InstanceBackupDestinationChoice`;
  - new descriptions of `destinations`, of the settings operations, of storage deletion and of workspace deletion;
  - `DATABASUS_BACKUPS` in `HealthCheck.name` and `DESTINATIONS_FAILING` in `HealthCheck.failureCode`.

  After that, run `mise run generate-api`. Check: `mise run backend:lint`.

## 3. Destinations and delivery state in `configs`

- [x] 3.1 Add the mode to `Config` and take the new field into account in `IsDefault`. Create repositories for the manual selection, the exclusions and the delivery states. Add a function that computes the set of destinations, and `reconcileDestinations` from decisions 1–3 in design.md:
  - a new generation and `destination_since`;
  - `outstanding_due_at` for each path;
  - returning the number of rows before and after the reconciliation. The caller performs the protection transition through `applyProtectionTransition` and `is_run_requested` when state rows appear for the first time.

  Cover with tests the "New installation starts" scenario from the `databasus-backups` spec: the mode is on, there are no exclusions, and protection is "not configured".

  Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestUpdateInstanceBackupSettings|TestGetInstanceBackupSettings|TestTrackInstanceBackupHealth'`.
- [x] 3.2 Switch saving the settings to the mode, the exclusions and the manual selection, in the lock order from decision 4:
  - saving rejects unknown and duplicate exclusions;
  - stopped protection at zero destinations opens both through exclusions and through turning the mode off;
  - the audit describes the change of the mode and the exclusions;
  - the settings handler maps the new API fields, and the choice list sets `isExcluded`.

  Add tests for these scenarios:
  - "Root admin switches the mode off and on" and "An exclusion names an unknown storage" from the `databasus-backups` spec;
  - "Workspace editor tries to change exclusions" from the `storages` spec, for the mode, the manual selection and the exclusions;
  - "Final storage is excluded in every-storage mode" and "Every-storage mode is switched off with an empty manual selection" from the `databasus-backup-alerts` spec.

  Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestUpdateInstanceBackupSettings|TestListInstanceBackupDestinations|TestStopInstanceBackupProtectionDuringIncidentPass'`.

## 4. Run, delivery, retention and health by destinations

- [x] 4.1 Switch these to the computed destinations and `instancebackups_destination_states`:
  - production and `planCopies`, which call the reconciliation per decision 2;
  - publication and retry, where `RecordDelivery` takes the configuration before the state row and is called before the copy row changes;
  - retention, health and status, including the `INITIALIZING` health for a destination without a row and for `NOT_CONFIGURED` with a non-empty set;
  - the setup reminder, which is also computed from destinations.

  Add tests for these scenarios:
  - "A member creates the first storage", "A member creates another storage", "An excluded storage keeps its archives", and "A destination is removed during delivery" for an exclusion;
  - "A member reads their own bucket" and "A member requests the archive through the API" for a storage created by an ordinary member in every-storage mode;
  - "Every storage is excluded" from the `databasus-backup-ui` spec, in `TestGetInstanceBackupSetupReminder`.

  Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestStartInstanceBackup|TestScheduleInstanceBackup|TestDeliverInstanceBackup|TestRestartDuringInstanceBackup|TestApplyInstanceBackupRetention|TestTrackInstanceBackupHealth|TestGetInstanceBackupSetupReminder|TestListInstanceBackups|TestGetInstanceBackup|TestDownloadInstanceBackup|TestCreateInstanceBackupDownloadToken|TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation|TestRecoveredInstallation|TestInstanceBackupsAfterRecovery'`.
- [x] 4.2 Add the decision to open and close an incident by the threshold from decision 6 in design.md. Only `HEALTHY` and `OVERDUE` are counted. Health and the status block do not change. Pin with tests every scenario of the threshold requirement in the `databasus-backup-alerts` spec, the changed scenario "Only one destination succeeds", and the due-time scenarios "Root admin adds a destination in settings" and "A storage appears later in every-storage mode". Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestTrackInstanceBackupHealth|TestMailInstanceBackupIncident'`.

- [x] 4.3 Per decision 10 in design.md, expose in `instancebackups/module.go` the predicate `IsDatabasusBackupFailing(ctx)`, based on the open incident, and add the `DATABASUS_BACKUPS` check to `systemhttpapi`. Tests:
  - in `instancebackups`: the predicate answers "yes" with an open `FAILED`, `PARTIAL` or `OVERDUE` incident, and "no" with `STOPPED`, with `RESUMING` and without an incident;
  - `TestGetInstanceHealthWithDatabasusBackups` in `instancebackups`: the public status is checked over HTTP in the module, where destinations can be prepared. Two overdue destinations out of three give 503, the `DESTINATIONS_FAILING` code and a body without the names of storages, workspaces or errors. One out of three gives a passed check, and so do stopped protection and the absence of destinations. A failure to read the incident gives `QUERY_FAILED`;
  - `TestCheckServerAlive` in `cmd/databasus`: the check that `databasus healthcheck` performs passes while `/system/health` answers 503;
  - in `internal/app`, update `TestInstanceHealth` for the fifth check.

  Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestTrackInstanceBackupHealth|TestGetInstanceHealthWithDatabasusBackups'`, `go -C backend test -count=1 ./internal/modules/instancebackups/internal/health -run TestIsAlertThresholdReached`, `go -C backend test -count=1 ./internal/app -run 'TestInstanceHealth|TestInstanceHealthDiagnostics'` and `go -C backend test -count=1 ./cmd/databasus -run TestCheckServerAlive`.

## 5. Deleting storages and workspaces

- [x] 5.1 Rewrite the `StorageDeleting` subscriber per decision 4. Rename `TestDeleteSelectedDestinationStorage` to `TestDeleteDestinationStorage`, and `TestDeleteWorkspaceWithSelectedDestination` to `TestDeleteWorkspaceWithDestination`. The subscriber locks the configuration and refuses only when the deletion removes the last destination. The storage is removed from the manual selection, the exclusions and the states in the deletion transaction. Update the `OnStorageDeleting` comments in `module.go` and `internal/module/module.go`.

  Pin in `destination_deletion_test.go` and `backup_storage_deletion_test.go` every scenario of the changed requirements of the `storages`, `storage-file-cleanup` and `workspace-deletion` specs, including:
  - deletion at zero destinations;
  - simultaneous deletion of the last two destinations;
  - a race between deletion and exclusion, in both commit orders;
  - deleting a workspace with all destinations and with one of several;
  - a delivery retry against the deletion of a destination that is not the last;
  - deleting a workspace at zero destinations, and deleting a workspace whose storages are recorded in an inactive manual selection and exclusions;
  - two simultaneous deletions while every-storage mode has a storage that has no state row yet: both succeed without a deadlock error, and the storage without a row stays a destination.

  Add the scenarios "A destination storage is deleted during publication" and "A destination storage is deleted" from the `databasus-backups` spec. In the second one, check that the archives remain in the storage and the history records about them are unavailable.

  Check: `go -C backend test -count=1 ./internal/modules/instancebackups -run 'TestDeleteDestinationStorage|TestDeleteWorkspaceWithDestination|TestDeleteStorageWithInstanceBackupCopies'`.

## 6. Test harness

- [x] 6.1 Per decision 9 in design.md, make `apptest` turn the mode off before the application is built, and add a `WithEveryStorageDatabasusBackups` option that keeps the product value. Enable this option in the every-storage mode tests in `instancebackups`. Check that the deletion tests of other modules pass without changes to the tests themselves. Check: `go -C backend test -count=1 ./internal/modules/storages ./internal/modules/workspaces ./internal/modules/backups ./internal/app/apptest -run 'TestDeleteStorage|TestAbandonStorageCleanup|TestStorageFileCleanup|TestDeleteWorkspace|TestCurrentStorageCleanup|TestStorageCleanupLifecycle|TestNew'`, `go -C backend test -count=1 ./internal/modules/databases -run 'TestDeleteDatabase$'`, `go -C backend test -count=1 ./internal/modules/notifiers -run TestDeleteWorkspaceWithNotifiers`, `go -C backend test -count=1 ./internal/modules/instancebackups` and `go -C backend test -count=1 ./internal/modules/instancebackups/e2e -run TestRecoveryCycle`.
- [x] 6.2 Update three tests for the new settings contract:
  - `backend/cmd/databasus/main_test.go`;
  - `backend/internal/modules/instancebackups/e2e/source_installation_test.go`;
  - the upgrade test `backend/e2e/upgrade/current_release_instance_backups_test.go`. The upgrade test seeds 6 storages, so it checks the "more than 5" branch: the mode is off and the lists are empty. The migration test checks the "no more than 5" branch. `TestBackUpToEveryStorage` in `instancebackups` checks the scenarios "An unconfigured small installation is upgraded" and "A stopped small installation is upgraded".

  Check: `go -C backend test -count=1 ./cmd/databasus -run TestServeUntilStopped`, `go -C backend test -count=1 ./internal/modules/instancebackups/e2e -run TestRecoveryCycle` and `mise run backend:test-upgrade`.

## 7. Interface

- [x] 7.1 Load the `frontend-design` and `frontend-localization` skills first. Then add to the settings form:
  - the "Back up to every storage" switch with the "Except these storages" field;
  - a warning about storages of any member and a warning about a local destination.

  Update the settings view per the requirement "Backup settings are read-only until root admin edits them", and base the empty state on destinations. Add the texts to every interface dictionary.

  In `InstanceBackupsSection.test.tsx` and `CreateDestinationDialog.test.tsx`, cover these scenarios:
  - "Owner excludes storages", "Every-storage mode with exclusions", "A local storage is selected", "Root admin cancels an edit", "Owner has no workspace", "Root admin creates a storage and cancels the first setup", "The every-storage warning follows the mode", "A partial failure below the threshold" and "A failed attempt waits for a retry" from the `databasus-backup-ui` spec;
  - "Root admin opens the settings dialog" from the `databasus-backups` spec.

  Check: `pnpm --dir frontend test src/pages/instance-settings` and `pnpm --dir frontend typecheck`.
- [x] 7.2 Add copy markers to `InstanceBackupRow` per decision 8 in design.md, with an accessible name and a tooltip, and keep the list of failed copies. Cover with a test the `databasus-backup-ui` spec scenarios "A backup reached only some storages", "A backup is still being delivered", "A copy's storage was deleted", "Retention removed a copy", "A copy in an excluded storage", "A copy waits for a retry" and "A failed copy explains itself". Check: `pnpm --dir frontend test src/pages/instance-settings/ui/instance-backups`.
- [x] 7.3 In storage deletion (`StorageComponent.tsx`) and workspace deletion, replace the text about `databasus_backup_in_use` with the explanations from the requirement "A storage that backups use cannot be deleted". Give one for the storage and one for the workspace, with a link to the section for root admin. Update the dictionaries and the tests `StorageComponent.test.tsx`, `WorkspaceSettingsComponent.test.tsx` and `WorkspaceNavigation.test.tsx`. Check: `pnpm --dir frontend test src/pages/storages src/pages/workspace-settings src/app/ui/WorkspaceNavigation.test.tsx`.
- [x] 7.4 Update the HTTP fixtures `frontend/browser/instanceBackupFixtures.ts` for the new contract. Add three scenarios to `frontend/browser/scenarios/instanceBackups.spec.ts`: the mode with exclusions in the settings view, the copy circles in the backup row, and the refusal to delete the last storage. Check: `pnpm --dir frontend test:browser --project=ui`.
- [x] 7.5 Switch `e2e/browser/scenarios/test_databasus_recovery.py` to the new settings request shape: manual mode and an explicit storage selection, so that the scenario backs up to the same place as it does now. Check: `mise run e2e:browser`.
- [x] 7.6 Run the full frontend checks. Check: `pnpm --dir frontend lint` and `pnpm --dir frontend build`.

## 8. Documentation

- [x] 8.1 Update three documents:
  - in `docs/architecture.md`, in the section "Producing and delivering a Databasus backup", replace the rule "A selected storage cannot be deleted" with the rule about the last destination, and briefly describe every-storage mode;
  - in `openspec/specs/instance-health/spec.md`, extend the Purpose with the Databasus backup check;
  - in `docs/glossary.md`, rewrite the definition of "Databasus backup destination": a destination is computed from the mode, the exclusions and the manual selection, and only the last one cannot be deleted. In the same file, define every-storage mode, excluded storage and manual selection.

  Use `rg` to find other mentions that a selected storage cannot be deleted in `docs/`, `README.md` and on the website, and bring them in line. Check: `mise run lint`.
