# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle | ObjectStorage on all eight targets | Check empty prefix after connection, lengths, SHA-256, both preflights, exact keys including numbered parts before deletion, deletion and cancellation after a confirmed part. |
| Inventory | MinIO, Garage and cloud cycles | Seed only a leftover probe to verify that backup writes stop. Inspect the entire prefix, including unfinished uploads, on every run. Reject incomplete pagination, inaccessible history or changed R2 evidence. |
| Version inspection | Versioned MinIO | Fail independently on a hidden version with a marker and a lone marker despite empty visible listings. Overwrite an expected key with identical bytes. Confirm two versions without markers and otherwise correct inventory. Fail before deletion. |
| Isolation | Garage interruption, MinIO refusal and overlap | Abort owned uploads in both failures. Preserve errors and neighbors. Only the refused key remains on MinIO. Reject unversioned batch cleanup. Require distinct MinIO prefixes and both region modes. Check each run's final inventory in shared teardown. |
| Settings and diagnostics | TestDecideObjectStorageRun and TestKeyRedactor | Cover valid and invalid flags, optional skips, partial and missing required settings, routing, lookalikes and redaction for all six clouds. MinIO's wrong secret and one unreachable gateway must fail without skipping. Report target, operation and failed key without exposing credentials, encoded forms, signed URLs or response bodies. |
| R2 settings | TestStorageFileCleanupCompliance | With otherwise complete R2 settings, reject an invalid shared flag before storage creation with zero outbound requests. Skip unconfigured optional R2. On live R2 keep cleanup pending after clearing the minimum and restarting. |
| UpCloud | TestDecideObjectStorageRun and live ObjectStorage cycle | Reject IAM, STS and lookalike destinations before signing. With only four settings, verify region discovery, individual cleanup and empty object and upload listings. |
| Supabase | TestObjectStorageGateway | Verify both clients preserve the base path. A failed deletion preflight stops all writes and cleanup. Check manual cleanup instructions preserve concurrent runs and objects of uncertain ownership. |
| Protection | TestMinIOObjectStorageProtection, three hosted protection cases, TestCheckDeletion and TestDeleteFile | Require the active retention error from both operations alongside verified COMPLIANCE, deadline, version and intact bytes. Denied access, failed listings and unknown retention must not match. Require R2's exact 409 ObjectLockedByBucketPolicy. Reuse restart, deadline, partial removal and resumption coverage. |
| Retries and compatibility | TestObjectStorageGateway and existing S3 regressions | Check transient recovery, three-attempt exhaustion including SDK retries, cancellation and no unsafe replay. Reuse TestSaveFileRetries, probes and deletion tests. Repeat each reproduced failure live. |
| Workflow | scripts suite | Keep the twelve declarations, both architectures and credential checks in `neon_secret_test.py`. Check uncached serial race runs, shared flag, commented examples, logical Neon isolation and publication prerequisites. |
| Required results | scripts suite | Extend `native_runner_selection_test.py:195–222` with real Go tests. With a passing required peer, a child missing, skipped, failed or passing only in another package must cause a nonzero exit and the exact `required CI check did not pass: <package> <child>` diagnostic. Expect success when all tests pass and the process exits zero. |
| Process exit | Same Go fixture | After successful preflight, enable a mode where `TestMain` calls `os.Exit(1)` after `m.Run()` returns zero. Confirm all required children passed and no individual test failed. Require a nonzero group exit without a missing-result diagnostic. |

## Development verification

Pending task 3.1. Record date, target, child, connection, independent inventory, protection where applicable and verdict or safe failure stage. Record the Supabase deletion preflight result before writes. Keep secrets and raw output out. Verify cloud expiry separately.

## Not selected

Remove the MinIO cases that replace file contents or deny multipart listing before cancellation. The two diagnostics lose dedicated coverage. Skip artificial removal of a numbered part. The shared cycle still checks SHA-256, the exact inventory and an uploaded part before cancellation.

UpCloud Object Lock requires separate closed beta access. Only the ordinary cycle is required there.

No engines, UI, HTTP contracts or release triggers change. Local fixtures cannot certify native CI. Skips provide no hosted evidence. Interrupted Neon Object Storage and Supabase runs require manual cleanup.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile|TestTestConnection|TestSaveFile|TestOpenFile|TestEndpointRouting|TestDiscoverRegion|TestGateway
backend ./internal/modules/storages -run TestStorageFileCleanup|TestS3Compliance|TestTestStorageProtection|TestS3MultipartProbe|TestS3Gateway
backend ./internal/modules/storages/internal/files -run TestRunPass|TestClaimDue
suite scripts
```
