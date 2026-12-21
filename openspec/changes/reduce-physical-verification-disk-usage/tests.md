# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Agent restore and claim together | Agent E2E suite, especially TestVerifyPhysicalBackup | Use a real server, agent, storage and isolated PostgreSQL. Verify a selected FULL, an encrypted chain with two incrementals, automatic recovery, a time target and promoted timelines. Require the reached position, connection checks, page checksums where enabled and no leftover container. |
| Shared recovery script | TestRecoveryScriptVerifiesBackups, TestGetRecoveryScript and TestDownloadPhysicalRestoreSet | Check agent and manual entry points. Cover plain TAR, gzip and zstd, incomplete or mismatched checksums, invalid members, damaged manifests, producer and extractor failure, cleanup ordering and unchanged local input. |
| Existing manual consumers | PostgreSQL 17 and 19 chain, host and target-time restores, browser recovery on 18 | Guard both directory layouts, the URL and local archive workflows, target refusal, original rows and WAL replay through the commands a user receives. |
| Restore set estimate and physical disk planner | TestGetPhysicalRestoreSetEstimates, TestPlanPhysicalRestore | Check HasIncrementals for the selected incremental, latest chain and earlier time target with only a FULL and WAL. Keep embedded WAL coverage. Extend the existing planner table for each dominant stage, missing inputs and fractional rounding. Real backups cannot reliably produce exact fractional MiB boundaries. |
| Claim API, generated bindings and allocation | TestClaimVerification, TestVerificationAgentCapacityValidation, TestVerificationClaimBudgetOfPhysicalBackups, TestVerificationClaimBudget, TestVerificationClaimRestorePlan and TestPhysicalVerificationSourceCluster | Verify absent, false, true and insufficient support, transfer size, exact fit, one MiB short, no capacity, unknown estimates, source pinning, logical reservations, concurrent claims and release. A large disk share can hide a wrong estimate. Check with a smaller share too. |
| Stream and recovery target | TestVerificationBackupStreamOfPhysicalBackups, TestVerificationAgentReportValidationOfPhysicalBackups | A stream may select a newer chain after claim. Verify the target at stream open, how a failed transfer is retried and how the server checks the reached position. |
| Physical download and runner | TestPhysicalVerification, TestExecuteJob, TestRun, abort, API streaming and idle reader tests | Keep cancellation, idle timeout, local processing, retry exhaustion, missing final list, late checksum failure and 410 coverage. Exercise the interrupted HTTP response once in the agent E2E scenario below. |
| Container stdin, diagnostics and resource limit | Container exec and disk tests, TestDiskWatcher, TestIsDiskExhausted, TestStageBackupViaExec | An early extractor exit can break stdin before its diagnostic arrives. Simulate unsafe disk exhaustion, verify the retryable budget message, cancellation and cleanup, and keep the logical file transfer intact. |
| Architecture and glossary | Same E2E and claim scenarios | Check the described isolation, estimate and reservation boundaries against actual assignment and cleanup. No separate documentation test. |

### Permanent regression checks

**Claim compatibility.** In TestVerificationClaimBudgetOfPhysicalBackups use the same pending job and a capacity between estimates. Claims with physical support and the new flag omitted or false must return 204 without spending an attempt. The new flag alone must also leave the job pending. A claim with both flags must receive the job under the staged budget. TestClaimVerification checks what the updated agent sends.

**Streaming, retry and disk limit.** Use one TestVerifyPhysicalBackup case with a fixed chain, one slot and a whole-GiB limit between estimates. Configure the agent's capacity and leave the server's assignment intact. Have the existing gateway interrupt only the first download. Send a TAR prefix containing one extra file absent from the real set. Flush enough bytes for extraction and wait for the file to reach its declared size while the response is open. Check that no outer TAR is accumulating under any name. Record AttemptCount and cut the stream before the checksum list.

When the gateway receives the retry request, search both measured roots (`/var/lib/postgresql` and `/tmp`) in the running container before forwarding the request. Require a successful search with no trace of the first download's uniquely named file, including in sibling directories. Forward the real response unchanged. Require the same job to reach the selected target under its assigned limit, with unchanged AttemptCount and the original artifacts still downloadable. Reuse existing timeout, cancellation, retry exhaustion and 410 tests.

**File lifetime and integrity.** Use the shared script fixture to check that each verified archive disappears before the next unpack, inputs survive through assembly and only recovery copies remain at startup. Cover both changed bytes and a delivered WAL segment missing from the checksum list. Reuse the same fixture for unsafe paths and links.

**A lone FULL.** Verify that the original directory becomes PGDATA without a copy. Compare marker rows and target position with the manual workflow, with and without later WAL. In TestRecoveryScriptVerifiesBackups change only the manifest's system identifier to disagree with the control file and recompute the manifest checksum. Separately, package the fixture's existing incremental and its own valid manifest as the sole FULL. Recompute transfer checksums for both cases. Require both the manual copy path and the agent's rename path to reject each case before startup for the specific reason, including the backup label in the second case.

### One-time measurement

Run the same FULL and chain before and after the change on the same host, engine, filesystem and resource limits with enough room for both runs. Reuse `sampleRestoreDiskPeakBytes` from `restore_peak_linux_test.go`. Record elapsed time, sample interval, sizes at extraction, assembly and replay, and the largest observed usage. Sampling can miss short spikes. Keep the results in the change without adding a permanent benchmark, timing threshold or second agent binary.

## Not selected

- The WAL gap and orphan sweep cases on PostgreSQL 17 and 19 end at restore token issuance. Only the streamed WAL case runs the recovery script and checks rows on both sides of the target time.
- Scheduler, after-backup, database event and notification scenarios use claims for setup. Their triggers, deletion rules and message contents stay unchanged. The claim, stream and report tests exercise the affected operations directly.
- PostgreSQL 17 and 19 exercise both physical layouts. Version 18 shares the newer layout and runs via the browser scenario. Earlier majors do not support this physical path. Logical agent regressions run with the shared E2E suite.
- Dedicated Patroni and CloudNativePG failover scenarios exercise unchanged source discovery and topology. The agent's existing promoted-timeline cases and manual recovery checks cover the shared recovery behavior.
- Storage provider implementations, backup creation, retention algorithms, image builds, schema upgrades and UI rendering logic are unchanged. No separate provider, upgrade, frontend unit or other database engine suite is needed.
- The separate Podman run depends on a configured socket. The selected Docker cases use the common container API. No new runtime-specific command or mount is planned.

## Selection

Run `mise run test-change reduce-physical-verification-disk-usage` after reconciling the selection with the implementation.

```tests
backend ./internal/agent/e2e/...
backend ./internal/engines/postgresql/physical/recoveryscript -run ^TestRecoveryScriptVerifiesBackups$
backend ./internal/modules/backups/physicalapitests/restoring -run ^(TestGetPhysicalRestoreSetEstimates|TestGetRecoveryScript|TestDownloadPhysicalRestoreSet)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run ^TestRestorePhysicalBackupToTargetTime$/^recovers_rows_up_to_the_target_and_drops_later_ones_with_streamed_wal$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run ^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupOnHost)$
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run ^TestRestorePhysicalBackupToTargetTime$/^recovers_rows_up_to_the_target_and_drops_later_ones_with_streamed_wal$
suite e2e-browser
backend ./internal/modules/verification/internal/verifications -run ^TestPlanPhysicalRestore$
backend ./internal/modules/verification -run ^(TestVerificationAgentCapacityValidation|TestVerificationClaimBudgetOfPhysicalBackups|TestVerificationClaimBudget|TestVerificationClaimRestorePlan|TestPhysicalVerificationSourceCluster|TestVerificationBackupStreamOfPhysicalBackups|TestVerificationAgentReportValidationOfPhysicalBackups)$
backend ./internal/agent/api -run ^(TestClaimVerification|TestDownloadBackup|TestDownloadBackupStreaming|TestReadThroughIdleTimeoutReader|TestStopIdleTimeoutReader)$
backend ./internal/agent/runner -run ^(TestPhysicalVerification|TestExecuteJob|TestRun|TestExecuteJobAbortMidRestore|TestDiskWatcher)$
backend ./internal/agent/container -run ^(TestToExecOptions|TestStartPhysicalContainer|TestGetDiskUsageBytes)$
backend ./internal/agent/restore -run ^(TestIsDiskExhausted|TestStageBackupViaExec)$
```
