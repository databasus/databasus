# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Reads, uploads and probes | S3 package and TestS3MultipartProbe | Make HEAD succeed before refusing GET. Inject distinct signatures, credentials and signed URLs in GET, ordinary errors, malformed redirects and HTTP 200 multipart completion. Confirm contact with the refusing server and reject markers in errors and logs without printing them. Separately return a valid redirect to a second local listener and require zero requests there. Keep successful completion, throttling retries including bodyless errors and safe denial and retention diagnostics. |
| Inspection and deletion | Deletion, compliance and worker retries | Keep the oversized region response check for closure without draining. Test both header and body conflicts, incomplete protection, misleading listings, held versions, batch errors with arbitrary codes and preserved progress. |
| Backup delivery | Logical and physical copy failures | Require contact, failed copies, nonempty sanitized persisted causes and failure logs by ID. Escape query separators as &amp; in the physical copy XML so decoding succeeds. Confirm the refusal remains identifiable while the API, stored errors and logs omit the signed address, keys and signature. |

## Not selected

- These checks use existing root endpoints. Path coverage follows in 03.03. Exercise Garage and both Neon cycles to check real inspection responses. Hosted Neon may skip without credentials. Exclude unrelated storage providers and the unsaved fixed-prefix case that fails before contact. No endpoint, UI or schema changes. The same provider handles all engine bytes. Other installation workflows exercise unchanged scheduling and import logic.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorageProtection)
backend ./internal/modules/storages -run ^TestTestStorage$/S3
backend ./internal/modules/storages/internal/providers -run ^Test(GarageObjectStorage|NeonObjectStorage|NeonObjectStorageCycleOnContainer)$
backend ./internal/modules/backups -run ^TestLogicalBackupCopyErrorRedaction$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
backend ./internal/modules/instancebackups -run ^TestDeliverInstanceBackup$
```
