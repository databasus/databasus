# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| S3 provider | TestDeleteFile, TestSaveFile, TestTestConnection | Inspect versions, markers and uploads in MinIO. Paginate versions and markers sharing the same key. Use protocol fixtures for provider-specific replies, mismatched and repeated cursor fields, malformed listings, hidden data and partial failures. |
| Pending deletion | TestStorageFileCleanup and its S3 scenarios | Run the real job across restarts. Observe the queue and remote objects. Reject contradictory policy fields. Interrupt deletion after checking protection, hold an older version of the same key and verify the whole file survives until release. |
| Interrupted work | S3 retry, listing, protection and upload scenarios | Finish listing with one page per attempt despite timeouts or dropped connections. Add a protected version after the first reverse multipart check. Interrupt protection repeatedly, place a hold on a checked chunk and require the file to survive until a full check succeeds. Keep legal hold unset through retention expiry. Check eventual removal, no premature deletion, no replay after crashes and no retention bypass. |
| Checkpoint persistence | TestRunPass, migrations and upgrade | Reject missing keys and IDs for each inventory kind. Check expired leases and stale claims at the storage boundary. |
| Application assembly | TestNew, TestRunJobPass and TestPublishStorageFile | Exercise the smaller multipart limit for cancellation tests and the normal production configuration. |
| Provider integration | File operations, TestWriteFile and Neon cycles | Exercise write failures, version compatibility and the shared storage interfaces. |

## Not selected

- No database client, engine version, API or screen changes. The worker receives the same file reference from every backup method.
- No live cloud credentials are required. The managed cycle may skip without them. The container cycle and protocol tests still run.

## Selection

```tests
backend ./migrations
backend ./internal/app/apptest -run Test(New|RunJobPass|PublishStorageFile)
suite upgrade
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run Test(FileOperations|SaveFile|NeonObjectStorage)
backend ./internal/modules/storages -run Test(StorageFileCleanup|S3StorageClassConnection|TestStorage)
backend ./internal/modules/storages/internal/files -run Test(WriteFile|RunPass|RequestFileDeletions|RequestDiscardedFileDeletions)
```
