# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Agent restore and claim together | Agent E2E suite, especially TestVerifyPhysicalBackup | Use a real server, agent, storage and isolated PostgreSQL. Verify a selected FULL, an encrypted chain with two incrementals, automatic recovery, a time target and promoted timelines. Require the reached position, connection checks, page checksums where enabled and no leftover container. |
| Physical download and runner | TestPhysicalVerification, TestArchivePreparation, TestRunConcurrentRestores, TestExecuteJob, TestRun, abort, API streaming and idle reader tests | Require a retryable report and container removal without a download or recovery when preparation fails. Keep cancellation, idle timeout, local processing, retry exhaustion, missing final list, retryable local checksum errors, late checksum failure and 410 coverage. Exercise the interrupted HTTP response once in the agent E2E scenario below. |
| Container stdin, diagnostics and resource limit | TestDockerEngineExec in the agent E2E suite, disk tests, TestDiskWatcher, TestIsDiskExhausted, TestStageBackupViaExec | An early extractor exit can break stdin before its diagnostic arrives. Check disk exhaustion during extraction and WAL replay, verify the retryable budget message, cancellation and cleanup, and keep the logical file transfer intact. |
| Downloaded restore bundle | TestVerifyPhysicalBackup and the manual restore cases in part 02 | Both consumers check HTTP success and read the complete stream. Manual restore saves the file. The interrupted stream check discards the bytes after reading them. |
| Architecture | Same E2E and claim scenarios | Check the described isolation, estimate and reservation boundaries against actual assignment and cleanup. No separate documentation test. |

### Permanent regression checks

**Claim capability.** TestClaimVerification checks both flags sent to the server. Part 01 checks compatibility and allocation.

**Streaming, retry and disk limit.** Use one TestVerifyPhysicalBackup case with a fixed FULL, one slot and a whole-GiB limit between estimates. Configure the agent's capacity and leave the server's assignment intact. Have the existing gateway interrupt only the first download. Send a TAR prefix containing one extra file absent from the real set. Flush enough bytes for extraction and wait for the file to reach its declared size while the response is open. Check that no outer TAR is accumulating under any name. Record AttemptCount and cut the stream before the checksum list.

When the gateway receives the retry request, search both measured roots (`/var/lib/postgresql` and `/tmp`) in the running container before forwarding the request. Require a successful search with no trace of the first download's uniquely named file, including in sibling directories. Forward the real response unchanged. Require the same job to reach the selected target under its assigned limit, with unchanged AttemptCount and the original artifacts still downloadable. Reuse existing timeout, cancellation, retry exhaustion and 410 tests.

### One-time measurement

Run the same FULL and chain before and after the change on the same host, engine, filesystem and resource limits with enough room for both runs. Use the sampling method of `sampleRestoreDiskPeakBytes` from `restore_peak_linux_test.go`. Record elapsed time, sample interval, sizes at extraction, assembly and replay, and the largest observed usage. Sampling can miss short spikes. Keep the results in the change without adding a permanent benchmark, timing threshold or second agent binary.

## Not selected

- Scheduler, after-backup, database event and notification scenarios use claims for setup. Their triggers, deletion rules and message contents stay unchanged. The claim, stream and report tests exercise the affected operations directly.
- PostgreSQL 17 and 19 exercise both physical layouts. Version 18 shares the newer layout and runs via the part 02 browser scenario. Earlier majors do not support this physical path. Logical agent regressions run with the shared E2E suite.
- Dedicated Patroni and CloudNativePG failover scenarios exercise unchanged source discovery and topology. The agent's existing promoted-timeline cases and manual recovery checks cover the shared recovery behavior.
- Storage provider implementations, backup creation, retention algorithms, image builds, schema upgrades and UI rendering logic are unchanged. No separate provider, upgrade, frontend unit or other database engine suite is needed.
- The separate Podman run depends on a configured socket. The selected Docker cases use the common container API. No new runtime-specific command or mount is planned.

## Selection

Run `mise run test-change 03-reduce-physical-verification-disk-usage-agent` after reconciling the selection with the implementation.

```tests
backend ./internal/agent/e2e/...
backend ./internal/agent/api -run ^(TestClaimVerification|TestDownloadBackup|TestDownloadBackupStreaming|TestReadThroughIdleTimeoutReader|TestStopIdleTimeoutReader)$
backend ./internal/agent/runner -run ^(TestPhysicalVerification|TestArchivePreparation|TestRunConcurrentRestores|TestExecuteJob|TestRun|TestExecuteJobAbortMidRestore|TestDiskWatcher)$
backend ./internal/agent/container -run ^(TestToExecOptions|TestStartPhysicalContainer|TestGetDiskUsageBytes)$
backend ./internal/agent/restore -run ^(TestIsDiskExhausted|TestStageBackupViaExec)$
```

## One-time observations

On the same Ubuntu Docker host, PostgreSQL 17 ran as postgres without networking or extra resource caps. Both passes used identical plain TAR files from the script fixture, one FULL and the same FULL with one incremental. The sampler used the two roots, apparent bytes and 100 ms interval from TestRestorePeak. The table gives bytes after extraction, immediately after assembly or rename, after startup and at the largest periodic sample. Timing spans container stdin transfer through startup. The measured fixture has embedded WAL only. A temporary Docker driver applied the sampling loop directly to the fixture container. These measurements preceded the final grouping of the extracted files and checksum scratch files under a single staging parent. The driver excluded agent startup, network transfer and reporting.

| Input | Strategy | Extracted | Assembled | Started | Sample peak | Seconds |
|---|---|---:|---:|---:|---:|---:|
| FULL | Copy | 97761334 | 193759907 | 210547179 | 210547147 | 4.22 |
| FULL | Staged | 48899225 | 48227939 | 64834020 | 96882045 | 10.51 |
| Chain | Copy | 142003278 | 258822464 | 275609736 | 275609736 | 10.91 |
| Chain | Staged | 71022600 | 117237398 | 64834202 | 117237398 | 10.91 |

The assembly readings include the input tree where it still exists. Sampling can miss transient peaks and a stage reading can exceed a periodic sample. Docker exec and disk walks add overhead. These single runs cannot establish throughput or predict peaks for other compression ratios, WAL loads or concurrent restores. The separate agent test fixes the catalog FULL data size at 300 MiB to test admission under a 2 GiB limit with a small real backup.
