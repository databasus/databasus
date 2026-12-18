# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Reads, uploads and probes | S3 package and TestS3MultipartProbe | In TestOpenFile return 404 for the manifest and a successful HEAD for the base object. Require OpenFile to succeed, consume the stream and confirm a malformed trailer triggers a range retry that is refused. Check the warning and read error for sensitive markers. Preserve standard multipart completion codes. Inject distinct signatures, credentials and signed URLs in GET, ordinary errors, malformed redirects and HTTP 200 multipart completion. Confirm contact with the refusing server and reject markers in errors and logs without printing them. Reject gateway API keys and malformed trailers. Retry a protected PUT after a dial timeout, never after an uncertain send. Separately return a valid 302 redirect to a second local listener and require zero requests there. Keep successful completion, throttling retries including bodyless errors and safe denial and retention diagnostics. |
| Inspection and deletion | Deletion, compliance and worker retries | Keep the oversized region response check for closure without draining. Test both header and body conflicts, incomplete protection, misleading listings, held versions, batch errors with arbitrary codes and successful removal of the outstanding version on retry. |
| Catalog retention | Logical retention and physical cleanup | Keep held backups and WAL in the catalog before worker cleanup. These exercise the same protection decision used by other catalog callers across backup policies. |
| Notifications | Logical, physical full and incremental failures | Keep the storage name and redacted refusal in failed-backup notifications. Exclude credentials, signed URLs and headers. |
| Backup delivery | Logical and physical copy failures | Require contact, failed copies, nonempty sanitized persisted causes and failure logs by ID. Encode both refusal documents with the shared XML fixture. On instance delivery retry require a nonempty failure cause and identical recovered bytes. Confirm the refusal remains identifiable while the API, stored errors and logs omit the signed address, keys and signature. |

## Not selected

- These checks use existing root endpoints. Path coverage follows in 03.03. Exercise Garage and both Neon cycles to check real inspection responses. Hosted Neon may skip without credentials. Exclude unrelated storage providers and the unsaved fixed-prefix case that fails before contact. No endpoint, UI or schema changes. The same provider handles all engine bytes. Other installation workflows exercise unchanged scheduling and import logic.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run ^Test(S3StorageClassConnection|S3MultipartProbe|S3Compliance|TestStorageProtection|StorageFileCleanup(Compliance|Protection|Listing|MalformedListing|Retry|Verification|Uploads))$
backend ./internal/modules/storages -run ^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures
backend ./internal/modules/storages -run ^TestTestStorage$/S3
backend ./internal/modules/storages/internal/providers -run ^Test(GarageObjectStorage|NeonObjectStorage|NeonObjectStorageCycleOnContainer)$
backend ./internal/modules/backups -run ^TestLogicalBackupCopyErrorRedaction$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
backend ./internal/modules/instancebackups -run ^TestDeliverInstanceBackup$/^keeps_the_stored_copy_and_retries_the_failed_one
backend ./internal/modules/backups -run ^TestStorageWriteIncidents$/names_
backend ./internal/modules/backups/physicalapitests/backuping -run ^TestPhysicalBackupNotifications$/names_the_storage
backend ./internal/modules/backups/physicalapitests/walstreaming -run ^TestPhysicalStorageWriteIncidents$/(names_A|fails_the_incremental)
backend ./internal/modules/backups -run ^TestLogicalBackupRetention$/keeps_the_newest_and_a_held_backup
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCleanPhysicalBackups$
```
