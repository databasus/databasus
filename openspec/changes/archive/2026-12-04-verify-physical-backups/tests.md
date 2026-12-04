# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| the recovery script moves into the engine and gets `--verify-backups` | `backend ./internal/engines/postgresql/physical/recoveryscript/...`, `backend ./internal/modules/backups/physicalapitests/restoring/...` | a new package with tests of the script; `TestGetRecoveryScript` compares the served text |
| the same script restores user restore sets on the host and in clusters | `backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run 'TestRestorePhysicalBackupChain\|TestRestorePhysicalBackupOnHost'`, the same for `pg19`, `backend ./internal/modules/backups/e2e/postgresqlphysical/patroni -run 'TestPatroniIndependentRecoveryPostgres17\|TestPatroniIndependentRecoveryPostgres19'`, `backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg -run 'TestCNPGIndependentRecoveryPostgres17\|TestCNPGIndependentRecoveryPostgres18'` | the move and the new flag change the script that these scenarios run without the flag; Patroni and CloudNativePG check the cleanup of inherited configuration |
| the physical backup completion event in the completion transaction, and marking the backup failed only on an event handler error | `backend ./internal/modules/backups/physicalapitests/backuping/...` | the publication is added to the transaction of the transition to `COMPLETED`; `TestPhysicalBackupCompletedEvent` pins the rollback, and `TestStaleStoragePublication` pins that a stale storage publication still leaves the backup running |
| the verification set stream, the batch set estimate and `GetPhysicalBackups` in the `backups` module; the race in `TestRemovePhysicalBackupStorage` | `backend ./internal/modules/backups/physicalapitests/restoring/...`, including the new `TestGetPhysicalRestoreSetEstimates` | serving a set without a token shares the transaction, the config lock, the stream counter and the choice of a set from a backup with the user stream; the `TestStartVerification` scenarios check `GetPhysicalBackups` |
| the recovery moment of a WAL range, `GetPhysicalWalSegmentTargetTime` | `backend ./internal/modules/backups/physicalapitests/restoring/...`, `backend ./internal/modules/backups/internal/physical/chains/...` | the new WAL walk up to the end of a segment shares the moment rule and the timeline line walk with point-in-time recovery |
| `lastWalSegmentId` in the physical backup list row | `backend ./internal/modules/backups/physicalapitests/catalog/...`, `frontend src/pages/databases/physical-backups` | the list query that groups segments into ranges returns the new ID; `TestGetPhysicalBackupWalRanges` pins it, and the list screens read the same schema |
| the batch read `GetPostgresqlPhysicalVerificationSettings` and deleting verifications together with the database | `backend ./internal/modules/databases -run 'TestGetPostgresqlPhysicalVerificationSettings\|TestDeleteDatabase'` | a new module function; the database deletion handler now deletes the database's verifications first, and `TestVerificationDatabaseEvents` pins deleting a physical database with verifications |
| the `verification_runs` migration, the `verification_runs_physical` table, `after_backup_kinds` | `backend ./migrations/...` | the migration test and every test that builds the schema |
| the `verification` module: the method registry, config, triggers, manual start by a physical backup and by a WAL range, claim, stream, report, deletion | `backend ./internal/modules/verification` | the row fields, the choice of candidates at claim and the report check change; cancellation and retries work on the same rows; the shared test fixture now sends the new start subject and `afterBackupKinds`, so every test of the package runs, including `TestVerificationAccess` and the heartbeat, diagnostic and agent tests |
| the method registry and the disk plan in the `verifications` package | `backend ./internal/modules/verification/internal/verifications/...` | the registry replaces the branches in `claim_service.go`, and the physical budget is computed next to `PlanRestore`; `TestPlanRestore` and the new unit test of the formula pin both plans |
| the `openapi.yaml` and `agent.yaml` contracts | `backend ./internal/modules/verification` | the clients from `apptest` check responses against the contract; the nullable `backupId` and the new fields change the schemas |
| agent: the runner, the container, the physical verification branch | `backend ./internal/agent/runner/...`, `backend ./internal/agent/container/...`, `backend ./internal/agent/physicalrestore/...`, `backend ./internal/agent/api/...`, `backend ./internal/agent/psql/...`, `backend ./internal/agent/verifier/...`, `backend ./internal/agent/e2e/...` | the new execution branch (`TestPhysicalVerification`), the flag in claim (`TestClaimVerification`), a container without initdb and pulling the image again when it lacks `zstd` (`TestStartPhysicalContainer`), the server process liveness check (`TestServerLivenessScript`), the `psql` session parameters, the summary queries shared with logical verification; the physical verification e2e scenarios on PostgreSQL 17 and 19 (`TestVerifyPhysicalBackup`): successful sets, a WAL range, timeline 2, a hostile source configuration, corruption of one database's system catalog, of a WAL segment, of an INCREMENTAL file and of a page, an agent without the flag. Their source and the corruption of stored backups live in `internal/app/apptest/physicaltest`, and the `WithMaxWorkerProcesses` option in `internal/lib/testcontainers`; the same e2e scenarios check these packages |
| waiting for physical cluster readiness without a timeout while the server is alive | `backend ./internal/agent/runner/...`, `backend ./internal/agent/container/...`, `backend ./internal/agent/e2e/...` | `Spawn` currently always waits for readiness with a 60-second timeout; the physical branch creates the container without waiting and waits for the end of WAL replay itself |
| the verification image | `backend ./internal/agent/e2e/...` | the e2e scenarios build the image from the recipe |
| the current agent version in the upgrade test | `suite upgrade` | the upgrade test runs a verification with the current agent version against the current server, and claim and the assignment change shape |
| the database tabs and settings section | `frontend src/pages/databases/ui/DatabaseComponent.test.tsx`, `frontend src/pages/databases/settings/ui/DatabaseConfigComponent.test.tsx` | the tab and the section appear for physical databases |
| new copy in every interface dictionary | `frontend src/shared/i18n/dictionaries.test.ts` | the test compares keys, placeholders, `Trans` tags and code fragments across languages |
| the verification section and list | `frontend src/pages/databases/verification` | the form with backup kinds, building the config, the list and the physical verification details |
| the restore verification action in the physical backup list | `frontend src/pages/databases/physical-backups` | rows of completed FULL and INCREMENTAL backups get a manual start by `backupId`, and WAL ranges get one by `walSegmentId` |
| starting a manual verification takes a verification subject instead of `backupId` | `frontend src/pages/databases/logical-backups` | the logical backup list calls the same `startVerification` and sends `{ backupId }` |
| the verification config sent by tests of other packages gains `afterBackupKinds` | `backend ./internal/modules/backups -run TestRemoveBackupVerifications`, `backend ./internal/app/apptest -run TestTelemetryReport` | `saveVerificationConfig` in `verification_removal_test.go` and `TestTelemetryReport` send the changed config |
| browser UI fixtures and scenarios gain `afterBackupKinds` and `method`; the verification list and drawer change | `suite browser-ui` | `databaseFixtures.ts` and seven `scenarios/*.spec.ts` changed, and `verificationScreens.spec.ts` renders the changed `VerificationsTable` and `VerificationDetailDrawer` against pixel references |

## Not selected

- Logical restore in the agent (`internal/agent/restore`): the change does not touch its code. `internal/agent/verifier` is selected because the physical branch uses its queries for the number of schemas and tables. The selected e2e scenarios of logical verification exercise the shared logical restore packages.
- Tests of the `backups` module for logical backups and for `walstreaming` and `streamstatistics`: the event is published in the existing transition transaction, and the selected `TestPhysicalBackupCompletedEvent` pins its behavior, including the rollback on a subscriber error. The set stream is selected through `restoring`.
- The other `postgresqlphysical` e2e scenarios (point-in-time recovery, secondary storage, PgBouncer, slots, SSH tunnel, PostgreSQL 18): they run the same script the same way as the selected chain and on-host restore scenarios, and the change does not touch taking backups.
- `TestRecoveryCycle` in `internal/modules/instancebackups/e2e`: it downloads the same script through `GetRecoveryScript` and runs it without the new flag. `TestGetRecoveryScript` pins that the text matches byte for byte, and the selected `TestRestorePhysicalBackupOnHost` scenarios check running it on the host without the flag.
- The browser end-to-end scenarios, `suite e2e-browser`: screen tests check the screens, and that suite has no verification scenario; the change does not touch its files.
- PostgreSQL 18 in the agent's e2e scenarios: physical backups are supported from 17, and the scenarios take the oldest and the newest version, 17 and 19. The agent branch does not depend on the version, except for the choice of image.
- The rootful Podman subset: it needs a configured Podman socket. The new code uses nothing beyond exec and container creation, which this subset already checks.

## Selection

```tests
backend ./internal/engines/postgresql/physical/recoveryscript/...
backend ./internal/modules/backups/physicalapitests/restoring/...
backend ./internal/modules/backups/physicalapitests/catalog/...
backend ./internal/modules/backups/internal/physical/chains/...
backend ./internal/modules/backups/physicalapitests/backuping/...
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run 'TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run 'TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost'
backend ./internal/modules/backups/e2e/postgresqlphysical/patroni -run 'TestPatroniIndependentRecoveryPostgres17|TestPatroniIndependentRecoveryPostgres19'
backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg -run 'TestCNPGIndependentRecoveryPostgres17|TestCNPGIndependentRecoveryPostgres18'
backend ./internal/modules/databases -run 'TestGetPostgresqlPhysicalVerificationSettings|TestDeleteDatabase'
backend ./migrations/...
backend ./internal/modules/backups -run TestRemoveBackupVerifications
backend ./internal/app/apptest -run TestTelemetryReport
backend ./internal/modules/verification/internal/verifications/...
backend ./internal/modules/verification
backend ./internal/agent/runner/...
backend ./internal/agent/container/...
backend ./internal/agent/physicalrestore/...
backend ./internal/agent/api/...
backend ./internal/agent/psql/...
backend ./internal/agent/verifier/...
backend ./internal/agent/e2e/...
suite upgrade
suite browser-ui
frontend src/pages/databases/ui/DatabaseComponent.test.tsx
frontend src/pages/databases/settings/ui/DatabaseConfigComponent.test.tsx
frontend src/pages/databases/verification
frontend src/pages/databases/physical-backups
frontend src/pages/databases/logical-backups
frontend src/shared/i18n/dictionaries.test.ts
```
