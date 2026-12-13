# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| S3 provider and MinIO fixtures | S3 package | Version discovery, ownership, failure mapping, interrupted uploads and connection probes share removal paths. |
| Provider integration | File operation and Neon cycles | A mandatory version API call could break an unversioned endpoint. |
| Completion of pending work | Storage cleanup and file worker | The joint release must preserve pending work when the bucket changes before the first worker pass. A false success discards retries. Partial deletion must survive restart. |
| Operator instructions | Permission fixtures in the S3 package | Restricted credentials must behave as documented. |
| Inventory checkpoints | Migrations and upgrade | Durable progress must survive page boundaries, restart and claim changes without authorizing a stale worker. |

## Not selected

- No database client, engine version, API or screen changes. The worker receives the same file reference from every backup method.
- No live cloud credentials are required. The managed cycle may skip without them. The container cycle and protocol tests still run. Translated prose adds no executable suite.

## Selection

```tests
backend ./migrations
suite upgrade
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run Test(FileOperations|SaveFile|NeonObjectStorage)
backend ./internal/modules/storages -run Test(StorageFileCleanup|S3StorageClassConnection|TestStorage)
backend ./internal/modules/storages/internal/files -run Test(RunPass|RequestFileDeletions|RequestDiscardedFileDeletions)
```
