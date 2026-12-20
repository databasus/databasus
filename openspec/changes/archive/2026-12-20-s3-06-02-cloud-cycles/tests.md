# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle | ObjectStorage on all nine targets | Check empty prefix after connection, lengths, SHA-256, both preflights, exact keys including numbered parts before deletion, deletion and cancellation after a confirmed part. |
| Inventory | MinIO, Garage and cloud cycles | Seed only a leftover probe to verify that backup writes stop. Inspect the entire prefix, including unfinished uploads, on every run. Reject incomplete pagination, inaccessible history or changed R2 evidence. |
| Version inspection | Versioned MinIO | Fail independently on a hidden version with a marker and a lone marker despite empty visible listings. Copy the small file to its own key during readback in the full cycle. Use one MinIO instance with a separate bucket per scenario. Confirm two versions without markers and otherwise correct inventory. Fail before deletion. |
| Isolation | Garage interruption, MinIO refusal and overlap | Abort owned uploads in both failures. Preserve errors and neighbors. Only the refused key remains on MinIO. Reject unversioned batch cleanup. Require distinct MinIO prefixes and both region modes. |
| Interrupted Neon run | TestNeonObjectStorageCycleOnContainer | Before the overlapping MinIO runs, seed a marked `databasus_e2e_<unix-time>_aa11/` prefix dated two hours earlier (`neon_object_storage_test.go:42–85`). Exercise the same startup path as Neon. After both teardowns, verify the original object bytes and the same unfinished upload key and ID under that prefix. |
| Final inventory | ObjectStorage cycles | Report cancellation leftovers before cleanup. Reuse a complete final inventory immediately. Reinspect interrupted runs and R2 at teardown. Verify the prefix again after removal or abort. |
| Settings and diagnostics | TestDecideObjectStorageRun and the denied MinIO credentials case | Use one parameterized suite for the six clouds. Assert the decision and diagnostic for missing settings, partial settings, invalid flags and rejected endpoints. Cover missing and partial settings, routing, lookalikes and safe diagnostics. MinIO's wrong secret and one unreachable gateway must fail without skipping. Report target, operation and failed key without exposing credentials, encoded forms, signed URLs or response bodies. |
| AWS buckets | TestDecideObjectStorageRun and both AWS cycles | Reject missing or duplicate bucket names. The 06.03 gateway fixtures confirm zero plain writes for enabled, suspended or unreadable versioning. Verify separate results with shared credentials and no retention on plain writes. |
| UpCloud | TestDecideObjectStorageRun and live ObjectStorage cycle | Reject IAM, STS and lookalike destinations before signing. With only four settings, verify region discovery, individual cleanup and empty object and upload listings. |
| Supabase | TestCloudObjectStorage and 06.03 gateway fixtures | Verify both clients preserve the base path. Reject `ListBucketResult` as version evidence. Compare encoded and literal prefixes and keys, including a literal `%2F`, and refuse cleanup on mismatch. A failed deletion preflight stops all writes and cleanup. Check manual cleanup instructions preserve concurrent runs and objects of uncertain ownership. |

See the [combined evidence](../2026-12-20-s3-06-cloud-checks/tests.md#development-verification) for live results.

## Not selected

The [final change](../2026-12-20-s3-06-cloud-checks/tests.md#not-selected) records the excluded fault injections. Part 06.03 tests the gateway and protected buckets. The nine ordinary cycles still check digests, exact keys, uploaded parts and an empty final inventory.

The cancellation reader is shared with TestSaveFile and TestGatewayTransfers. The cycle reports only operation and target details. The gateway refusal tests in 06.03 check for leaked response text.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3 -run TestSaveFile|TestGatewayTransfers
backend ./internal/modules/storages/internal/providers -run TestCloudObjectStorage$|TestGarageObjectStorage|TestNeonObjectStorageCycleOnContainer|TestDecideObjectStorageRun
```
