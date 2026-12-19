# Test plan

## Scenario matrix

Each ordinary cycle checks connection, upload, readback, cancellation, deletion and final inventory. Local regression cases supplement the nine cycles and four protection checks. This table describes planned coverage. Record live results under Development verification.

| Environment | Target | Versioning | Scenarios |
|---|---|---|---|
| Cloud | AWS S3 | Enabled | Ordinary cycle and explicit COMPLIANCE on the Object Lock bucket |
| Cloud | AWS S3 plain | Never enabled | Ordinary cycle with individual deletes and no Object Lock |
| Cloud | Backblaze B2 | Enabled | Ordinary cycle and explicit COMPLIANCE |
| Cloud | Cloudflare R2 | Off | Ordinary cycle and native lock refusal on deletion after a write without S3 retention |
| Local run with cloud credentials | Cloudflare R2 | Off | Cleanup stays pending after clearing the minimum and restarting. Outside the thirteen required CI results. |
| Cloud | Supabase | Off | Deletion preflight before writes and ordinary cycle |
| Cloud | Neon | Off | Ordinary cycle and isolation of concurrent prefixes |
| Cloud | UpCloud | Off | Region discovery and ordinary cycle |
| Container | Garage | Off | Ordinary cycle, interruption and isolated probe cleanup |
| Container | MinIO | Off | Ordinary cycle, overlapping runs, preservation of an interrupted Neon prefix, region discovery and refused cleanup |
| Container | MinIO | Enabled without Object Lock | Hidden versions, delete markers and cancellation after a committed chunk |
| Container | MinIO | Enabled with Object Lock | COMPLIANCE, default retention, restart and legal hold on one chunk until released |
| Local HTTP fixture | R2 responses | Off | Partial deletion followed by a bucket lock refusal and successful resumption after release |
| Local HTTP fixture | S3 responses | Suspended | Old and null versions, failed deletion and preservation of markers |
| Local HTTP fixture | S3 responses | Varies | Governance, missing or conflicting protection evidence, incomplete listings, transient errors and lost responses |

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle | ObjectStorage on all nine targets | Check empty prefix after connection, lengths, SHA-256, both preflights, exact keys including numbered parts before deletion, deletion and cancellation after a confirmed part. |
| Inventory | MinIO, Garage and cloud cycles | Seed only a leftover probe to verify that backup writes stop. Inspect the entire prefix, including unfinished uploads, on every run. Reject incomplete pagination, inaccessible history or changed R2 evidence. |
| Version inspection | Versioned MinIO | Fail independently on a hidden version with a marker and a lone marker despite empty visible listings. Overwrite an expected key with identical bytes. Confirm two versions without markers and otherwise correct inventory. Fail before deletion. |
| Isolation | Garage interruption, MinIO refusal and overlap | Abort owned uploads in both failures. Preserve errors and neighbors. Only the refused key remains on MinIO. Reject unversioned batch cleanup. Require distinct MinIO prefixes and both region modes. |
| Interrupted Neon run | TestNeonObjectStorageCycleOnContainer | Before the overlapping MinIO runs, seed a marked `databasus_e2e_<unix-time>_aa11/` prefix dated two hours earlier (`neon_object_storage_test.go:229–255`). Exercise the same startup path as Neon. After both teardowns, verify the original object bytes and the same unfinished upload key and ID under that prefix. |
| Final inventory | ObjectStorage cycles | Report cancellation leftovers before cleanup. Reuse a complete final inventory immediately. Reinspect interrupted runs and R2 at teardown. Verify the prefix again after removal or abort. |
| Settings and diagnostics | TestDecideObjectStorageRun and TestKeyRedactor | Use one parameterized suite for the six clouds. Exercise flag parsing and optional skips once. Cover missing and partial settings, routing, lookalikes and redaction per cloud. MinIO's wrong secret and one unreachable gateway must fail without skipping. Report target, operation and failed key without exposing credentials, encoded forms, signed URLs or response bodies. |
| R2 settings | TestStorageFileCleanupCompliance | With otherwise complete R2 settings, reject an invalid shared flag before storage creation with zero outbound requests. Skip unconfigured optional R2. On live R2 keep cleanup pending after clearing the minimum and restarting. |
| AWS buckets | TestDecideObjectStorageRun, TestObjectStorageGateway and both AWS cycles | Reject missing or duplicate bucket names. Confirm zero plain writes for enabled, suspended or unreadable versioning. Verify separate results with shared credentials and no retention on plain writes. |
| UpCloud | TestDecideObjectStorageRun and live ObjectStorage cycle | Reject IAM, STS and lookalike destinations before signing. With only four settings, verify region discovery, individual cleanup and empty object and upload listings. |
| Supabase | TestObjectStorageGateway | Verify both clients preserve the base path. Reject `ListBucketResult` as version evidence. Compare encoded and literal prefixes and keys, including a literal `%2F`, and refuse cleanup on mismatch. A failed deletion preflight stops all writes and cleanup. Check manual cleanup instructions preserve concurrent runs and objects of uncertain ownership. |
| Protection | TestMinIOObjectStorageProtection, three hosted protection cases, TestCheckDeletion and TestDeleteFile | Require the active retention error from both operations alongside verified COMPLIANCE, deadline, version and intact bytes. Denied access, failed listings and unknown retention must not match. On R2, verify a successful ordinary write, HTTP 409 `ObjectLockedByBucketPolicy` on deletion and intact bytes. Use the HTTP fixture to reject an earlier failure, 403 or unrelated 409. Reuse restart, deadline, partial removal and resumption coverage. |
| Retries and compatibility | TestObjectStorageGateway and existing S3 regressions | Count actual requests for transient recovery, exhaustion at three attempts including SDK retries, cancellation and no unsafe replay. Reuse TestSaveFileRetries, probes and deletion tests. Repeat each reproduced failure live. |
| Workflow | scripts suite | Keep the thirteen declarations, both architectures and credential checks in `neon_secret_test.py`. Assert distinct AWS plain and versioned declarations. Check uncached serial race runs, shared flag, commented examples, logical Neon isolation and publication prerequisites. |
| Required results | scripts suite | Exercise the runner once with real Go tests in `native_runner_selection_test.py:195–222`. With a passing required peer, a child missing, skipped, failed or passing only in another package must cause a nonzero exit and the exact `required CI check did not pass: <package> <child>` diagnostic. Expect success when all tests pass and the process exits zero. |
| Process exit | Same Go fixture | After successful preflight, enable a mode where `TestMain` calls `os.Exit(1)` after `m.Run()` returns zero. Confirm all required children passed and no individual test failed. Require a nonzero group exit without a missing-result diagnostic. |

## Development verification

On 2026-12-19, read-only checks found no bucket visible to the UpCloud test user and no Object Lock configuration on B2. Before live writes, confirm the UpCloud bucket and access, enable B2 Object Lock without default retention and verify the one-day R2 prefix rule. These observations do not count as passing cycles.

Task 3.1 runs the selected provider checks locally with the [release runner flags](../../../scripts/testing/backend_runs.py#L15-L24) for race detection, parallelism, failure handling and timeout. Record date, target, child, connection, independent inventory, protection where applicable and verdict or safe failure stage. Record the Supabase deletion preflight result before writes. Keep secrets and raw output out. Verify cloud expiry separately.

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
