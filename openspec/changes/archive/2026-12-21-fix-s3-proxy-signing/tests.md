# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| S3 backup and restore | TestRestoreFromStorageCopy | The PostgreSQL 17 scenario copies from MinIO before restoring and checks recovered rows. |
| S3 requests through a proxy | TestGarageObjectStorage and other object storage cycles | Compare direct and proxied Garage file operations and independent cleanup. Exercise configured cloud targets and MinIO using the same client. |
| Signed headers and bytes | S3 provider package | Verify discovery, addressing, retries, gzip-labelled bytes, ranged reads, redirects and both TLS modes. |
| Shared client consumers | S3 provider file operations, concurrent saves, storage API and cleanup | Check probes, multipart writes, deletion protection and listings through the public callers. |

## Not selected

- Run live Cloudflare verification separately with a temporary tunnel and disposable credentials. DNS and route readiness vary. Only Garage signature errors count as reproductions. No managed tunnel or secrets are required for the local regression.
- Engine versions do not select S3 headers. The existing PostgreSQL copy scenario covers this shared path. No migration, scheduling, UI, CI workflow or other provider logic changes.
- Cloud services without configured buckets may skip. The local Garage test supplies the proxy even when all cloud settings are absent.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/_on_S3$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorageProtection)
backend ./internal/modules/backups/e2e/postgresql -run ^TestRestoreFromStorageCopy$
```

## Live verification

On Ubuntu amd64, a temporary Go test overlay used the production S3 client, Garage 2.6.0 and disposable keys. It checked the tunnel origin with a random challenge before sending authenticated requests. The tunnel ran cloudflared 2026.12.2 over HTTP/2. Only the local route set Accept-Encoding in the test. The live route checked for a Cloudflare Ray ID and forwarded the header unchanged.

Before the fix, direct reads of bucket location and versioning returned 200. Both proxy routes delivered gzip in place of signed identity. Garage returned 403 Invalid signature for both reads and the connection check failed. After the fix, both reads returned 200 and the complete file cycle passed on all three routes. Garage saw 60 requests through the tunnel with no signature failures.

One post-fix tunnel stopped before registration. A separate live run verified the origin and completed all checks. The tunnel, temporary overlay and disposable servers were removed.
