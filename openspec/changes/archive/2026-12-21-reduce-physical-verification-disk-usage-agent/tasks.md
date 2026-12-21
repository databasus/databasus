# Tasks

## 1. Receive physical backups in the disposable container

- [x] 1.1 For a one-time comparison, record baseline disk use and elapsed time for a fixed FULL and chain before editing the agent. Reuse the fixtures in `TestRecoveryScriptVerifiesBackups` and `TestVerifyPhysicalBackup` and the sampler from `TestRestorePeak`. Retain the inputs for 2.1.
- [x] 1.2 Stream the physical TAR into a fresh measured directory per download, retain the logical file path and separate transfer completion from recovery. Check interrupted downloads and early extractor exits in `TestPhysicalVerification` and `TestDockerEngineExec`. Reuse the API and runner checks for idle timeout, retry exhaustion, cancellation and `410`.

## 2. Advertise staged recovery

- [x] 2.1 Advertise staged cleanup and verify both flags with `TestClaimVerification`. In one `TestVerifyPhysicalBackup` case, configure one slot and a disk limit between estimates. Interrupt the first download after an extra file appears without an outer TAR. When the retry request arrives, check the entire measured workspace for the first file before forwarding the real set. Require recovery under the server's assignment without stale files or an increase in `AttemptCount`. Repeat the measurements from 1.1 once and record the results and limitations in the change. Remove temporary instrumentation.
- [x] 2.2 Document isolation in `docs/architecture.md`. Check automatic recovery through an encrypted FULL, two incrementals and later WAL in `TestVerifyPhysicalBackup`. Reconcile the evidence and test selection with the final diff. Run `mise run backend:format` and `mise run backend:lint`. Resolve failures and complete the planned verification and required review before handoff.
