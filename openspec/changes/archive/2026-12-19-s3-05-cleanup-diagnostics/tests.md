# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft API | TestTestStorageProtection, TestTestStorage, TestS3MultipartProbe, TestStorageAccess, TestChangeResourceAddress | For both operations sample ordinary and protected success, denied deletion and inconclusive listing after both ordinary deletions. Check HTTP 200, isConnected, the failed operation and advice to check permissions for denial or storage for uncertainty before retesting, no stage or lock code on cleanup failure, unchanged settings and secrets, and redaction in errors and logs. Preserve access, revision, requested lock errors and multipart stages. |
| MinIO | TestS3StorageClassConnection, TestS3Compliance, TestFileOperations/S3 | Check actual absence of ordinary probes. Verify explicit protection, rejection of bucket defaults with explicit days, then inherited retention after clearing days. Independently verify retained versions in MinIO outside the connection test. Keep the ordinary backup deadline check. |
| Shared failure prefix | Existing dictionary, StorageComponent and EditStorageComponent tests | Preserve the placeholder in every language. Three assertions expect the old wording with or without a diagnostic. Two check that multipart failures omit the generic prefix. Update only those strings and patterns. |
| Provider compatibility | Existing ObjectStorage cycles | Exercise stricter checks against existing targets. Change 06 adds independent inspection before backup writes. |
| Probe reads | TestTestConnection, TestTestConnectionReadback, TestTestConnectionReplay | Remove replacement simulations, owner cases and owner headers from fixtures. Assert one UUID per run, both exact suffixes under the configured prefix and distinct prefixes for two concurrent unversioned runs. Exercise the other modes with one call per scenario. Keep byte mismatches including fallback, mixed reads, missing or conflicting version headers, exact version targeting and no replay. |
| Multipart interruption | TestTestConnectionMultipartFailure | After part upload exhausts the connection deadline, require one abort of that upload, retention inspection and exactly one delete of the confirmed unprotected first version. Keep zero deletes for an unconfirmed version. Preserve the UPLOAD_PART timeout diagnostic in both cases, even if cleanup fails. Keep no abort after completion. |
| Provider cleanup | TestTestConnection, TestTestConnectionCleanup and TestTestConnectionReadback | Cover combinations here only. Use S3Bucket for key and version deletes. Check the mode once before the pair during cleanup. A marker or unexpected version header stops deletion immediately. Unknown initial history and suspended null versions forbid deletion. Keep exact version deletes and no retention lookup by key. Attempt both safe individual deletes even after a refusal. Reject mixed evidence in either order and remove only a confirmed unprotected version. Distinguish denied versioning checks from outages. |
| Provider retention | TestTestConnectionCleanup, TestTestStorageProtection, TestTestConnectionReplay | Assert zero listings and deletes for explicitly protected pairs and inherited COMPLIANCE or GOVERNANCE on both exact versions. Preserve a protected first probe on second failure. With one lock in either position remove only the safe ordinary probe and fail. Without a minimum, denied inspection or a 503 on retention lookup still allows success through confirmed removal. Expired retention cannot excuse a refused delete. |
| Probe confirmation | TestTestConnection, TestTestConnectionCleanup, TestTestConnectionReadback | Require one complete, empty object or version page under the run prefix after two successful deletes. Reject surviving entries, truncation, throttling and outages. No further pages, preliminary or multipart listings. |
| Shared retention reader | TestSaveFileCompliance, TestSaveFileMultipartProtection, TestS3Publication, TestStorageFileCleanupProtection, TestTestConnection | Preserve exact version requests, COMPLIANCE minimum, recorded deadlines and rejection of missing or short protection on writes. Distinguish unset from unreadable policies. Reject duplicate fields. Check one lookup per explicitly protected probe. |
| Manual backup deletion | TestDeleteLogicalBackup | The shared retention lookup must still block deletion for an older secondary version under GOVERNANCE. Verify 409, intact copies, no queued deletion, successful restore and deletion after release. |
| Shared inventory and individual deletes | TestDeleteFile, TestStorageFileCleanup and TestRunPass | Require fresh R2 versioning checks even for identical signed URLs. Preserve prefix filtering before pagination, malformed listing rejection, backup parts, retries and expired lease rejection. Active or uncertain protection still blocks backup deletion. |

## Not selected

- Keep existing XML parsing rules without dedicated unknown-field scenarios.
- Same-content replacement detection and its tests are removed. Exact-version retention checks still cover a newer version with different protection.
- The save API, provider interface, other provider implementations, database engines and backup format stay unchanged. Hosted cycles may skip locally without credentials.
- No new frontend scenarios or browser suite. Only translated wording changes. Layout, Backup lock, draft approval and request handling stay unchanged.

## Selection

```tests
backend ./internal/modules/backups -run ^TestDeleteLogicalBackup$/^keeps_all_copies_when_an_older_secondary_version_has_active_retention$
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage|TestStorageAccess|TestChangeResourceAddress
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
frontend src/shared/i18n/dictionaries.test.ts
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx
```
