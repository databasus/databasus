# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Agent restore and claim together | Agent E2E suite, especially TestVerifyPhysicalBackup | Use a real server, agent, storage and isolated PostgreSQL. Verify a selected FULL, an encrypted chain with two incrementals, automatic recovery, a time target and promoted timelines. Require the reached position, connection checks, page checksums where enabled and no leftover container. |
| Shared recovery script | TestRecoveryScriptVerifiesBackups, TestGetRecoveryScript and TestDownloadPhysicalRestoreSet | Check agent and manual entry points. Cover plain TAR, gzip and zstd, incomplete or mismatched checksums, invalid members, damaged manifests, producer and extractor failure, cleanup ordering and unchanged local input. |
| Existing manual consumers | PostgreSQL 17 and 19 chain, host and target-time restores, browser recovery on 18 | Guard both directory layouts, the URL and local archive workflows, target refusal, original rows and WAL replay through the commands a user receives. |
| Physical disk planner | TestGetPhysicalRestoreSetEstimates, TestPlanPhysicalRestore | Reuse existing catalog coverage for equal and unequal embedded WAL counts across targets. Check the resulting FULL and chain budgets in the planner and claims. Extend the existing arithmetic table for each dominant stage, repeated embedded segments, unequal ranges, missing inputs and fractional rounding. Real backups cannot reliably produce exact fractional MiB boundaries. |
| Claim API, generated bindings and allocation | TestClaimVerification, TestVerificationAgentCapacityValidation, TestVerificationClaimBudgetOfPhysicalBackups, TestVerificationClaimBudget, TestVerificationClaimRestorePlan and TestPhysicalVerificationSourceCluster | Verify absent, false, true and insufficient support, transfer size, exact fit, one MiB short, no capacity, unknown estimates, source pinning, logical reservations, concurrent claims and release. A large disk share can hide a wrong estimate. Check with a smaller share too. |
| Physical claim callers | Scheduler, after-backup, stream, report, deletion and notification tests in verification | Assignment and retry depend on the catalog selection and target timing. Preserve running assignments and retention behavior. |
| Physical download and runner | TestPhysicalVerification, TestExecuteJob, TestRun, abort, API streaming and idle reader tests | Keep cancellation, idle timeout, local processing, retry exhaustion, missing final list, late checksum failure and 410 coverage. Exercise the interrupted HTTP response once in the agent E2E scenario below. |
| Container stdin, diagnostics and resource limit | Container exec and disk tests, TestDiskWatcher, TestIsDiskExhausted, TestStageBackupViaExec | An early extractor exit can break stdin before its diagnostic arrives. Simulate unsafe disk exhaustion, verify the retryable budget message, cancellation and cleanup, and keep the logical file transfer intact. |
| Architecture and glossary | Same E2E and claim scenarios | Check the described isolation, estimate and reservation boundaries against actual assignment and cleanup. No separate documentation test. |

### Permanent regression checks

Use one real agent and a fixed chain with a whole-GiB allowance between the two estimates and one slot. Omit the new flag on the first physical claim through the existing gateway. Assert 204 and unchanged attempts. Let the next claim include the flag. Require the same job to complete under the actual assigned budget and the original artifacts to remain downloadable.

Add one TestVerifyPhysicalBackup subtest for streaming and local retry. Extend the existing gateway to pause the first response body before the final checksum list. Use a real chain with one extra incremental for that response. Flush the complete extra archive and enough of the following entry for extraction to finish. Wait for the extracted FULL and extra incremental to reach their declared sizes. While the stream is open, check that no outer TAR is accumulating under any name and record the verification's AttemptCount.

Cut that response and forward the retry to the server for the selected shorter chain. Pause this response at the same boundary. Once the shorter chain has been extracted, check that the extra incremental is absent, then release the checksum list. Require the shorter target to be reached and the same verification to complete with its original AttemptCount. A server requeue would increment the count and hide a failure to clean the original workspace.

Use the shared script fixture to check that each verified archive disappears before the next unpack, inputs survive through assembly and only recovery copies remain at startup. Cover both changed bytes and a delivered WAL segment missing from the checksum list. Reuse the same fixture for unsafe paths, links and gaps in incremental numbering.

For FULL alone verify the original directory becomes PGDATA without a copy. Compare marker rows and target position with the original workflow. In TestRecoveryScriptVerifiesBackups change only the manifest's system identifier to disagree with the control file. Keep file checksums valid and recompute the manifest checksum and outer transfer checksums. Require both paths to reject the FULL for that mismatch before PostgreSQL starts.

### One-time measurement

Run the same FULL and chain before and after the change on the same host, engine, filesystem and resource limits with enough room for both runs. Reuse `sampleRestoreDiskPeakBytes` from `restore_peak_linux_test.go`. Record elapsed time, sample interval, sizes at extraction, assembly and replay, and the largest observed usage. Sampling can miss short spikes. Keep the results in the change without adding a permanent benchmark, timing threshold or second agent binary.

## Not selected

- PostgreSQL 17 and 19 exercise both physical layouts. Version 18 shares the newer layout and runs via the browser scenario. Earlier majors do not support this physical path. Logical agent regressions run with the shared E2E suite.
- Dedicated Patroni and CloudNativePG failover scenarios exercise unchanged source discovery and topology. The agent's existing promoted-timeline cases and manual recovery checks cover the shared recovery behavior.
- Storage provider implementations, backup creation, retention algorithms, image builds, schema upgrades and UI rendering logic are unchanged. No separate provider, upgrade, frontend unit or other database engine suite is needed.
- The separate Podman run depends on a configured socket. The selected Docker cases use the common container API. No new runtime-specific command or mount is planned.

## Selection

```tests
backend ./internal/agent/e2e/...
backend ./internal/engines/postgresql/physical/recoveryscript -run ^TestRecoveryScriptVerifiesBackups$
backend ./internal/modules/backups/physicalapitests/restoring -run ^(TestGetPhysicalRestoreSetEstimates|TestGetRecoveryScript|TestDownloadPhysicalRestoreSet)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost|TestRestorePhysicalBackupToTargetTime)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost|TestRestorePhysicalBackupToTargetTime)$
suite e2e-browser
backend ./internal/modules/verification/internal/verifications -run ^TestPlanPhysicalRestore$
backend ./internal/modules/verification -run ^(TestVerificationAgentCapacityValidation|TestVerificationClaimBudgetOfPhysicalBackups|TestVerificationClaimBudget|TestVerificationClaimRestorePlan|TestPhysicalVerificationSourceCluster|TestVerificationDatabaseEventsOfPhysicalBackups|TestAfterBackupVerificationOfPhysicalBackups|TestVerificationSchedulerOfPhysicalBackups|TestVerificationBackupStreamOfPhysicalBackups|TestVerificationAgentReportValidationOfPhysicalBackups|TestVerificationNotificationsOfPhysicalBackups)$
backend ./internal/agent/api -run ^(TestClaimVerification|TestDownloadBackup|TestDownloadBackupStreaming|TestReadThroughIdleTimeoutReader|TestStopIdleTimeoutReader)$
backend ./internal/agent/runner -run ^(TestPhysicalVerification|TestExecuteJob|TestRun|TestExecuteJobAbortMidRestore|TestDiskWatcher)$
backend ./internal/agent/container -run ^(TestToExecOptions|TestStartPhysicalContainer|TestGetDiskUsageBytes)$
backend ./internal/agent/restore -run ^(TestIsDiskExhausted|TestStageBackupViaExec)$
```
