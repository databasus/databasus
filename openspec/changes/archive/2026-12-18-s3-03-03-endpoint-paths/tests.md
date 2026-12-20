# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Gateway requests | S3 package and storage tests | Exercise explicit HTTP, explicit and implicit HTTPS, a bare host, optional trailing slash and unreserved characters. On a Supabase-style path and an unrelated host, verify one prefix before the bucket for both probes, discovery, version and protection queries, small and multipart transfers, abort and individual deletion. Route a signed HTTP gateway request through the configured forward proxy. Assert the proxy receives the original host and full path with no direct connection. For HTTPS verify CONNECT, both certificate policies and no HTTP fallback on TLS failure. |
| Bucket addressing | TestBucketAddressing | Keep root cases. With `https://s3.eu-west-1.amazonaws.com/gateway` and bucket `backups`, require host `s3.eu-west-1.amazonaws.com` and path `/gateway/backups/archive.parts` even though the root automatically uses virtual hosting. |
| Routing failures | TestEndpointRouting | Reject empty interior segments, `.` and `..` before contact. Send a signed request through the valid HTTP path, check its exact path on failure and keep the redirect target untouched. Preserve root coverage. |
| Signed transfers | S3 and provider tests | Forward Host, escaped path and signature unchanged over TLS to a real verifier. List exact small object, chunk and manifest keys before byte-for-byte reads, interrupted range recovery and cleanup. A separate gateway must handle bucket queries that an object prefix cannot model. |
| MinIO test setup | TestBootContainer and TestGatewayRegions | Check default startup and use separate MinIO instances to authenticate every lookup and read. Verify distinct file contents on alternating paths. |
| Region and credentials | S3 and TestChangeResourceAddress | Alternate two paths on one host, port and bucket with distinct keys and inferred regions. Each path must accept only its own keys and use its own region. An explicit region skips lookup. In TestS3GatewayCredentials, changing only the path or switching from implicit to explicit HTTPS without keys must fail update and draft test with HTTP 400 `invalid_request`, a missing-key error, unchanged credentials and zero contact. |
| Cleanup | Storage, worker and logical backup tests | Preserve root checkpoint hashes and distinguish path hashes. Restart with a mismatched file destination, then separately with only a mismatched checkpoint. With blank region and cold cache, require zero requests including discovery, pending deletion and unchanged progress. Keep Neon exceptions confined to root endpoints. Retain ordinary, versioned and misleading inspection cases, lease checks and worker restart. Refuse replacement buckets, preserve held backups and protected versions, and remove eligible remote copies. |
| Shared client | Provider cycles and concurrent S3 writes | Check root routing, cancellation and concurrent transfers through the shared parser. |

## Not selected

- 03.02 covers copy errors and log redaction. Its provider tests run with the S3 package. Add path assertions to existing redirect, refused read and multipart failure cases.
- Local-only cleanup and retention do not use the S3 client or destination checks.
- 03.01 covers instance backup delivery, retries, notifications and recovery through root endpoints. These callers add no path handling.
- API correction and UI follow in 03.04–03.06. Engine formats are unchanged. Live Supabase follows in S3 06.

## Selection

```tests
backend ./internal/lib/testcontainers -run ^TestBootContainer$
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run ^Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/S3$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/storages -run ^Test(S3.*|StorageFileCleanup.+|TestStorageProtection|UpdateStorageSecrets|AbandonStorageCleanup)$
backend ./internal/modules/storages -run ^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures
backend ./internal/modules/storages -run ^Test(TestStorage|TestStorageSettings|ChangeResourceAddress|StorageSecretsLifecycle|CreateStorage)$/(?i)s3
backend ./internal/modules/storages -run ^TestDeleteStorage$/^deletes_the_storage_and_names_the_files_left_behind
backend ./internal/modules/backups -run ^TestDeleteLogicalBackup$/^(refuses_deletion_without_inspecting|keeps_both_copies|keeps_all_copies_when_an_older_secondary_version|removes_a_backup_stored_in_three_storages)
backend ./internal/modules/backups -run ^TestLogicalBackupRetention$/^(keeps_the_newest_and_a_held_backup|removes_the_two_oldest|removes_an_expired_backup_)
```
