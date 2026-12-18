# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Mounted endpoints | S3 package, provider cycles and storage tests | Exercise explicit and implicit HTTPS, both trailing slash forms, unreserved segments and a bare host against local TLS. Reject empty interior segments, `.` and `..` before any request. Cover a Supabase-style mount and an unrelated host. Verify both probes, region lookup, version and protection queries, reads, writes, abort and individual deletion stay under exactly one prefix. Include proxy CONNECT, both certificate policies, redirects, refused reads, completion errors and role-independent safe diagnostics. |
| Signed object paths | S3 transfer and copy tests | Pass original Host, escaped path and signature unchanged through TLS to a real verifier. Check exact small, chunk and manifest keys by direct listing before byte-for-byte reads, interrupted range recovery and cleanup. Use a separate mounted fixture for bucket operations since a physical bucket prefix alone cannot model these. Check failure logs and copy errors for leaked secrets. |
| Destination and cache | Cleanup and restart tests | Alternate two paths on one authority with the same bucket, distinct key pairs and different inferred regions. Configure each mount to accept only its own pair and require authenticated requests on both. Use a distinct explicit region without lookup. In TestChangeResourceAddress change only implicit to explicit HTTPS on the same path. Require HTTP 400 invalid_request with a missing-key field error on both keyless update and draft test, unchanged credentials and zero contact. Combined field errors follow in 03.04. Verify the existing root checkpoint fingerprint before comparing distinct path hashes. Restart separately with a mismatched file destination and with only the checkpoint bound to another path while the file destination matches. Leave region blank and cache cold. Require zero requests including discovery, pending deletion and unchanged full progress in both cases. Exercise ordinary, versioned and misleading inspection responses. |
| Shared client | Concurrent writers, lease, instance delivery and remote recovery | Test encrypted delivery after retry and restart, cancellation and retention with existing roots. |

## Not selected

- Local-only instance download, storage and workspace deletion and post-recovery history checks never reach the S3 client.
- 03.01 exercises the full client migration. Generic refusal cases run in 03.02. API correction and UI follow in 03.04–03.06. Other recovery cases vary installation after transfer. Engine formats are unchanged. Live Supabase follows in S3 06.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run ^Test(.*ObjectStorage|KeyRedactor)
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/S3$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorage|ChangeResourceAddress|StorageSecretsLifecycle|UpdateStorageSecrets|AbandonStorageCleanup|DeleteStorage|CreateStorage)
backend ./internal/modules/instancebackups -run ^Test(DeliverInstanceBackup|RestartDuringInstanceBackup|ApplyInstanceBackupRetention|RecoveredInstallation|TrackInstanceBackupHealth|MailInstanceBackupIncident|BackUpToEveryStorage|DeleteDestinationStorage)$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$/^recovers_a_fresh_named_volume
backend ./internal/modules/backups -run ^Test(LogicalBackupCopyErrorRedaction|DeleteLogicalBackup|LogicalBackupRetention)$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
```
