# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared recovery script | TestRecoveryScriptVerifiesBackups, TestGetRecoveryScript and TestDownloadPhysicalRestoreSet | Check agent and manual entry points. Cover plain TAR, gzip and zstd, incomplete or mismatched checksums, invalid members, damaged manifests, producer and extractor failure, cleanup ordering and unchanged local input. |
| Existing manual consumers | PostgreSQL 17 and 19 chain, host and target-time restores, browser recovery on 18 | Guard both directory layouts, the URL and local archive workflows, target refusal, original rows and WAL replay through the commands a user receives. |

### Permanent regression checks

**File lifetime and integrity.** Use the shared script fixture to check that each verified archive disappears before the next unpack, inputs survive through assembly and only recovery copies remain at startup. Cover both changed bytes and a delivered WAL segment missing from the checksum list. Use a small inner TAR for unsafe paths, links, one or both missing TAR end blocks, checksum I/O errors and damaged gzip. Check that gzip failure stops before manifest copying. Keep a real FULL for archive removal and WAL copy errors after validation. Require exit 75 for local copy and removal failures and exit 1 for a missing required manifest. Record each cleanup checkpoint in order while restoring a real chain.

**A lone FULL.** Verify that the original directory becomes PGDATA without a copy. Compare marker rows and target position with the manual workflow, with and without later WAL. In TestRecoveryScriptVerifiesBackups change only the manifest's system identifier to disagree with the control file and recompute the manifest checksum. Separately, package the fixture's existing incremental and its own valid manifest as the sole FULL. Recompute transfer checksums for both cases. Require both the manual copy path and the agent's rename path to reject each case before startup for the specific reason, including the backup label in the second case.

## Not selected

- The WAL gap and orphan sweep cases on PostgreSQL 17 and 19 end at restore token issuance. Only the streamed WAL case runs the recovery script and checks rows on both sides of the target time.
- PostgreSQL 17 and 19 exercise both physical layouts. Version 18 shares the newer layout and runs via the browser scenario. Earlier majors do not support this physical path. Part 03 checks the agent integration.
- Storage provider implementations, backup creation, retention algorithms, image builds, schema upgrades and UI rendering logic are unchanged. No separate provider, upgrade, frontend unit or other database engine suite is needed.

## Selection

Run `mise run test-change 02-reduce-physical-verification-disk-usage` after reconciling the selection with the implementation.

```tests
backend ./internal/engines/postgresql/physical/recoveryscript -run ^TestRecoveryScriptVerifiesBackups$
backend ./internal/modules/backups/physicalapitests/restoring -run ^(TestGetRecoveryScript|TestDownloadPhysicalRestoreSet)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run ^TestRestorePhysicalBackupToTargetTime$/^recovers_rows_up_to_the_target_and_drops_later_ones_with_streamed_wal$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run ^TestRestorePhysicalBackupToTargetTime$/^recovers_rows_up_to_the_target_and_drops_later_ones_with_streamed_wal$
suite e2e-browser
```
