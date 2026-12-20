# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft checks | TestS3, TestTestStorage | Check permissions, revisions, unchanged secrets, sanitized diagnostics and multipart lock failures. Return connected on verified reads despite refused removal. |
| Readback | TestTestConnection | Mix 200 without a version header and structured 501 NotImplemented in both orders. Count requests. Only structured 501 NotImplemented triggers a second GET. Reject a different status, a stalled version read and changed bytes or ownership on the key read. Preserve the refusal diagnostic when fallback is blocked. Exercise both missing-header and 501 cases separately with each guard. Cover an omitted write ID and both unversioned and unknown buckets. Reject weaker evidence with protection or enabled or suspended versioning. |
| Content verification | TestTestConnection and TestS3MultipartProbe | In the shared S3Bucket fixture for both changed-content responses, echo that write's owner and applicable version ID. Flip one byte in the ordinary response without changing its length. Keep the shorter multipart response. Require failed readback and no delete of the affected probe. |
| Endpoint, region and storage class | S3 provider cases and TestFileOperations/S3 | Preserve probe routing, region discovery and storage class failures. Check MinIO with an empty prefix and explicit STANDARD class in addition to the isolated cycle. |
| Ownership and removal | Probe and protection cases | Reject empty, repeated and wrong IDs, missing, duplicate or swapped owners, timeouts, denials and malformed errors. Pair each unconfirmed read with an exact one. Delete only the confirmed immutable version. Preserve null probes, no replay, abort scope and safety on later failure or cancellation. |
| Shared S3 fixture and provider cycle | TestStorageFileCleanup, Garage, MinIO, Neon | Preserve cleanup behavior. Verify both probes against real local services. Gateways in the existing HTTP cases can mix responses that a single real bucket cannot reliably produce. |

## Not selected

- Live R2 needs backup cleanup from 04-02. Local 501 cases cover readback here. Neon may skip without settings.
- No UI, schema, retention policy or engine changes.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3 -run TestTestConnection|TestEndpointRouting|TestGatewayTransfers|TestDiscoverRegion|TestStorageClass
backend ./internal/modules/storages -run TestS3|TestTestStorage|TestStorageFileCleanup
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$/^connects_when_the_settings_are_right$
backend ./internal/modules/storages/internal/providers -run ^(TestGarageObjectStorage|TestNeonObjectStorage|TestNeonObjectStorageCycleOnContainer)$
```
