# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Migration adding source clusters and changing the WAL and history keys | `TestPhysicalSourceClusterMigration`; the upgrade test | It rewrites the keys and fills `source_cluster_id` on every physical artifact of an existing instance |
| Physical catalog: source cluster entity, `source_cluster_id` on writes, first source cluster on demand, database deletion | WAL archiving, history publication and initial backup in `physicalapitests/walstreaming` and `physicalapitests/backuping`; physical database deletion in `internal/modules/backups` and `physicalapitests/walstreaming` | Every new artifact row needs a source cluster, and deletion must remove source clusters after the artifacts that reference them |
| WAL queue marker and startup drain | queued WAL recovery and restart tests in `physicalapitests/walstreaming` | The receiver now starts only after the queue drained into the marked cluster |
| Restore set, estimate, INCREMENTAL decision, retention and WAL ranges reading one source cluster | `physicalapitests/catalog` chain, range and retention tests; `physicalapitests/restoring` restore set, scope and estimate tests; physical restores in `e2e/postgresqlphysical` | The cluster filter enters every query that builds a chain, a line or a range |
| `createPhysicalRestoreToken` answer, the stored token and the generated types | `TestPhysicalRestoreTokenContract`, `TestDownloadPhysicalRestoreSet`; `PhysicalRestoreComponent.test.tsx`, `physicalBackupsApi.test.ts` | The response gains a required field, the download resolves inside the token's source cluster, and the form reads the field |
| `SourceIdentityError`, the preflight read of the live major and the inspection of a cluster of any major | `TestVerifiedWalReceiver` in the PostgreSQL physical engine; the identity tests in `physicalapitests/walstreaming` | The error and the timeline decision carry new fields that the callers branch on |
| `AdoptPhysicalClusterIdentity` in the `databases` module | `TestPhysicalSourceClusterAdoption` | It writes the saved identity and the audit event |
| Adoption in the WAL manager, preflight and recheck | `TestPhysicalSourceClusterAdoption`, `TestPhysicalBackupSourceClusterAdoption`, the identity and notification tests in `physicalapitests/walstreaming`, failure tests in `physicalapitests/backuping` | A same-major mismatch must keep its old path, and adoption drains the old queue through the marker before the new receiver starts |
| `pg_upgrade` test image and fixture | `TestPostgresqlUpgradeFixture`; `TestPhysicalBackupAcrossPgUpgrade` | New fixture code |
| Physical verification claim and restore set subject | Physical verification tests in `internal/modules/verification` | The assignment's version and the restore set now come from the source cluster |
| Test containers: `summarize_wal` set only on PostgreSQL 17 and later, one fixture image builder for Patroni and `pg_upgrade` | `TestVerifiedWalReceiverForeignMajor`, `TestPostgresqlUpgradeFixture`, `TestPatroniFixtureLifecycle` | A PostgreSQL 16 physical server must start, and the Patroni image is now built by the shared builder |
| Timeline decision carrying the live major | `Test_DecideTimelineCompatibility_WithMatchingAndConflictingIdentity_ReturnsExpectedDecision`, `TestReadLiveTimeline` | The live timeline read returns the major beside the identifier |
| `apptest` physical seeds and raw test inserts that now fill `source_cluster_id` | `TestPhysicalBackupLoops`, `TestPhysicalStartupWork`, `TestMovePhysicalBackupConfigToAnotherStorage`, `TestSchedulePhysicalBackupDuringOrphanCleanup`, `TestCascadePhysicalBackupDuringClaim`, `TestTimelineHistoryForkPoint` and the seeded catalog and restoring tests | Every seeded artifact row needs a source cluster |
| Restore coverage limited to the latest source cluster | the restore coverage and storage restorability tests in `physicalapitests/streamstatistics` | The statistics report coverage from the newest source cluster's chain only |
| Source cluster rows referencing `databases` with `RESTRICT`, seeded by the `apptest` physical seeds | `TestDeleteWorkspace`, `TestDeleteStorage`, `TestTransferStorage`, `TestTransferDatabase`, `TestRecoveredInstallation`, `TestTelemetryReport` | They seed physical artifacts and then delete, move or recover their database, which must handle the source cluster rows |
| Physical verification claim writing the source cluster and taking the version from the estimate | the agent report, notification, after-backup and database event tests of physical verification | Every claimed physical run passes through the changed claim |
| Guidance for `SYSTEM_IDENTIFIER_MISMATCH` in the seven interface dictionaries | `dictionaries.test.ts` | The text names automatic adoption, and every dictionary must keep the key |
| Browser end-to-end scenario of a physical restore | `suite e2e-browser` | Its stubbed restore token answer gains `postgresqlVersion` |
| `docs/glossary.md`, `docs/architecture.md` | none | Documentation only |

## Not selected

- Patroni and CloudNativePG suites: their failovers keep one system identifier, so adoption never runs, and their restore sets come from one source cluster. The restore set and retention changes are covered by the module tests in `physicalapitests/restoring` and `physicalapitests/catalog`, which build the same chains and lines.
- Physical e2e restores on PostgreSQL 18 other than the new upgrade test: the restore set code is version independent, so the oldest and newest versions, 17 and 19, cover it.
- Logical backups, logical verification and the other engines: no code path they use changes.
- The verification agent and its end-to-end tests: the agent already restores on the version its assignment names, and the assignment's shape does not change.
- WAL stream statistics in `physicalapitests/streamstatistics` other than the selected restore coverage and restorability tests, and the Monitoring tab: the statistics contract and the reason texts do not change. Adoption only clears the streamer's recorded mismatch, and `TestPhysicalSourceClusterAdoption` checks the verdict after adoption and after a PostgreSQL 16 refusal.

## Selection

```tests
backend ./migrations/... -run 'TestPhysicalSourceClusterMigration'
suite upgrade
backend ./internal/engines/postgresql/physical -run 'TestVerifiedWalReceiver|TestReadLiveTimeline$|TestResolveLiveTimelineID|TestInspectCluster$'
backend ./internal/lib/testcontainers -run 'TestPostgresqlUpgradeFixture'
backend ./internal/modules/backups/e2e/postgresqlphysical/patroni -run 'TestPatroniFixtureLifecycle$'
backend ./internal/modules/backups/internal/physical/timelines -run 'Test_DecideTimelineCompatibility'
backend ./internal/app/apptest -run 'TestPhysicalBackupLoops$|TestPhysicalStartupWork$|TestTelemetryReport$'
backend ./internal/modules/backups -run 'TestDeleteDatabaseWithPhysicalBackups$|TestMovePhysicalBackupConfigToAnotherStorage$|TestTransferDatabase$'
backend ./internal/modules/workspaces -run 'TestDeleteWorkspace$'
backend ./internal/modules/storages -run 'TestDeleteStorage$|TestTransferStorage$'
backend ./internal/modules/instancebackups -run 'TestRecoveredInstallation$'
backend ./internal/modules/backups/physicalapitests/walstreaming -run 'TestPhysicalSourceClusterAdoption|TestDeleteStreamingPhysicalDatabase$|TestWalSourceIdentity$|TestWalSourceIdentityNotifications$|TestWalSourceInspectionIdentity$|TestWalSourceRebuildIdentity$|TestWalSourceQueuedRestart$|TestArchivePhysicalWal$|TestArchivePhysicalWalAfterRestart$|TestRecoverQueuedPhysicalWal$|TestPhysicalTimelineHistory$|TestPhysicalTimelineHistoryConcurrency$|TestIncrementalPhysicalBackupAfterWalGap$'
backend ./internal/modules/backups/physicalapitests/backuping -run 'TestPhysicalBackupSourceClusterAdoption|TestPhysicalBackupFailures$|TestFailedPhysicalBackupStream$|TestPhysicalInitialBackup$|TestPhysicalScheduler$|TestPhysicalBackupNotifications$|TestSchedulePhysicalBackupDuringOrphanCleanup$'
backend ./internal/modules/backups/physicalapitests/catalog -run 'TestPhysicalSourceClusterCatalog|TestGetPhysicalBackupWalRanges$|TestPhysicalBackupChains$|TestCleanPhysicalBackups$|TestPhysicalWalRetentionAlongTimelineLine$|TestPhysicalWalRetentionAcrossStorages$|TestTimelineHistoryForkPoint$|TestCascadePhysicalBackupDuringClaim$'
backend ./internal/modules/backups/physicalapitests/streamstatistics -run 'TestGetPhysicalRestoreCoverage$|TestPhysicalStorageRestorability$|TestPhysicalHistoryRestoreCoverage$'
backend ./internal/modules/backups/physicalapitests/restoring -run 'TestPhysicalSourceClusterRestore|TestPhysicalRestoreTokenContract$|TestPhysicalRestoreWalScope$|TestPhysicalRestoreAcrossPromotion$|TestPhysicalRestoreAcrossPromotionEdges$|TestGetPhysicalRestoreSetEstimates$|TestSelectPhysicalRestoreArtifacts$|TestDownloadPhysicalRestoreSet$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg18 -run 'TestPhysicalBackupAcrossPgUpgrade'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run 'TestRestorePhysicalBackupChain$|TestRestorePhysicalBackupToTargetTime$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run 'TestRestorePhysicalBackupChain$|TestRestorePhysicalBackupToTargetTime$'
backend ./internal/modules/verification -run 'TestPhysicalVerificationSourceCluster|TestVerificationClaimBudgetOfPhysicalBackups$|TestVerificationBackupStreamOfPhysicalBackups$|TestVerificationSchedulerOfPhysicalBackups$|TestStartVerificationOfPhysicalBackups$|TestVerificationAgentReportValidationOfPhysicalBackups$|TestVerificationNotificationsOfPhysicalBackups$|TestAfterBackupVerificationOfPhysicalBackups$|TestVerificationDatabaseEventsOfPhysicalBackups$'
frontend src/pages/databases/physical-backups/ui/PhysicalRestoreComponent.test.tsx
frontend src/pages/databases/physical-backups/api/physicalBackupsApi.test.ts
frontend src/shared/i18n/dictionaries.test.ts
suite e2e-browser
```
