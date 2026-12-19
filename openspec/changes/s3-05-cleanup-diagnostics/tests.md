# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft API | TestTestStorageProtection, TestTestStorage, TestS3MultipartProbe, TestStorageAccess, TestChangeResourceAddress | For both operations sample ordinary and protected success, denied deletion and inconclusive listing. Check HTTP 200, isConnected, the failed operation and advice to check permissions for denial or storage for uncertainty before retesting, no stage or lock code on cleanup failure, no queued work, unchanged settings and secrets, and redaction in errors and logs. Preserve access, revision, requested lock errors and multipart stages. |
| MinIO | TestS3StorageClassConnection, TestS3Compliance, TestFileOperations/S3 | Check actual absence of ordinary probes and unfinished uploads. Verify explicit protection, rejection of bucket defaults with explicit days, then inherited retention after clearing days. Confirm both exact versions remain and the upload is gone. Keep the ordinary backup deadline check. |
| Shared failure prefix | Existing dictionary, StorageComponent and EditStorageComponent tests | Preserve the placeholder in every language. Three assertions expect the old wording with or without a diagnostic. Two check that multipart failures omit the generic prefix. Update only those strings and patterns. |
| Provider compatibility | Existing ObjectStorage cycles | Exercise stricter checks against existing targets. Change 06 adds independent inspection before backup writes. |
| Probe reads | TestTestConnection, TestTestConnectionReadback, TestTestConnectionReplay | Remove replacement simulations, owner cases and owner headers from fixtures. Assert one UUID per run, both exact suffixes under the configured prefix and distinct prefixes for repeated and concurrent runs. Keep byte mismatches including fallback, mixed reads, missing or conflicting version headers, exact version targeting and no replay. |
| Multipart interruption | TestTestConnectionMultipartFailure | After part upload exhausts the connection deadline, require one abort of that upload, retention inspection and exactly one delete of the confirmed unprotected first version. Keep zero deletes for an unconfirmed version. Preserve the UPLOAD_PART timeout diagnostic in both cases, even if cleanup fails. Keep no abort after completion. |
| Provider cleanup | TestTestConnection and TestTestConnectionReadback | Cover combinations here only. Require discovery before key deletion, mode checks before each delete and after listing, no retention lookup by key, no unsafe deletion on unknown or changing history or suspended null versions, and direct deletes by confirmed ID. Attempt both safe individual deletes even after a refusal. |
| Provider retention | TestTestConnection | Assert zero deletes for explicitly protected pairs and inherited COMPLIANCE or GOVERNANCE on both exact versions. Preserve a protected first probe on second failure. With one lock in either position remove only the safe ordinary probe and fail. Without a minimum, denied inspection or a 503 on retention lookup still allows success through confirmed removal. Expired, malformed, missing, denied or wrong-version evidence cannot excuse a refused delete. |
| Shared probe listings | TestTestConnection, TestTestConnectionReadback | Assert the run prefix and one pagination sequence per required list per phase. Confirm mixed targets with object and version lists and just one upload sequence. Restart confirmation from page one only after two ordinary 204s or two active locks. Reject missing protected versions, denied or contradictory pages, surviving targets on the last page, throttling, outages and deadline expiry. Check the original multipart key and upload ID on both paths. Leave foreign uploads, other versions and adjacent keys under the same prefix untouched without blocking success. |
| Shared retention reader | TestSaveFileCompliance, TestSaveFileMultipartProtection, TestS3Publication, TestStorageFileCleanupProtection, TestTestConnection | Preserve exact version requests, COMPLIANCE minimum, recorded deadlines and rejection of missing or short protection on writes. Distinguish unset from unreadable policies. Reject duplicate fields. Extra XML tolerated on explicit writes must still block backup deletion and cannot prove inherited retention. Check one lookup per explicitly protected probe. |
| Manual backup deletion | TestDeleteLogicalBackup | The shared retention lookup must still block deletion for an older secondary version under GOVERNANCE. Verify 409, intact copies, no queued deletion, successful restore and deletion after release. |
| Shared inventory and individual deletes | TestStorageFileCleanup and TestRunPass | Preserve prefix filtering before pagination, malformed listing rejection, backup parts, retries and expired lease rejection. Active or uncertain protection still blocks backup deletion. |

## Not selected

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
