# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Embedded WAL in docs/glossary.md | TestGetPhysicalRestoreSetEstimates | A FULL without separate WAL illustrates the distinction. The text needs no separate run. |
| Segment counting | TestEmbeddedWalSegmentCounts | Missing bounds or nonpositive sizes could cause arithmetic errors. |
| Backup catalog | TestGetPhysicalRestoreSetEstimates | Latest, selected and time targets can end at different backups. Check bounds, repeated numbers, ordering and compressed sizes. |
| Disk formula | TestPlanPhysicalRestore | Doubling the entire chain, rounding early or assuming zero changes fit. |
| Assignment and queue | TestVerificationClaimBudgetOfPhysicalBackups, TestPhysicalVerificationSourceCluster | Check #968, archived WAL, source segment size, logical reservations, #967 and attempts. |
| Retention and deletion | TestVerificationDatabaseEventsOfPhysicalBackups | Completing a verification before a database event requires a successful physical claim. |
| Other physical claims | Automatic, scheduled, streaming, report and notification tests | An incorrect estimate could prevent assignment for a backup or WAL range. |
| Agent enforcement | TestPhysicalVerification | Confirm usage of 6513015267 bytes succeeds at both 10240 and 24576 MiB. Assigned limits alone cannot establish this. |
| Real agent | TestVerifyPhysicalBackup | High estimates can block assignment and low ones can interrupt reconstruction on PostgreSQL 17 and 19. |

## Not selected

- PostgreSQL 18 shares the arithmetic. End-to-end cases cover the oldest and newest supported physical versions. Clients and engine code stay unchanged.
- Separate logical, container and other engine tests do not use the calculation. Physical claims cover shared reservations.
- Migration, backup creation, storage and recovery scripts stay unchanged. Only the selected chain is read. Upgrade and browser scenarios do not depend on these counts.
- HTTP contracts, settings, installation and agent code stay unchanged.

## Selection

```tests
backend ./internal/modules/backups/internal/physical/chains -run ^TestEmbeddedWalSegmentCounts$
backend ./internal/modules/backups/physicalapitests/restoring -run ^TestGetPhysicalRestoreSetEstimates$
backend ./internal/modules/verification/internal/verifications -run ^TestPlanPhysicalRestore$
backend ./internal/modules/verification -run ^(TestVerificationClaimBudgetOfPhysicalBackups|TestPhysicalVerificationSourceCluster|TestVerificationDatabaseEventsOfPhysicalBackups|TestAfterBackupVerificationOfPhysicalBackups|TestVerificationSchedulerOfPhysicalBackups|TestVerificationBackupStreamOfPhysicalBackups|TestVerificationAgentReportValidationOfPhysicalBackups|TestVerificationNotificationsOfPhysicalBackups)$
backend ./internal/agent/runner -run ^TestPhysicalVerification$
backend ./internal/agent/e2e -run ^TestVerifyPhysicalBackup$
```
