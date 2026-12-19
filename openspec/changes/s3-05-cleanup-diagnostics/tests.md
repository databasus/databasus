# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft checks | TestTestStorageProtection, TestS3Compliance, TestTestStorage, TestS3, TestStorageAccess and TestChangeResourceAddress | Exercise both operations on removal, unexplained 403, explicit protection and inherited protection. On MinIO keep the default after clearing days, require success with both protected versions present and no unfinished upload, and preserve the ordinary backup deadline check. Explicit days still reject defaults. Assert HTTP 200, isConnected, unchanged settings and secrets, no queued work and no echoed secrets in errors or logs. Preserve access, revision and multipart failures. In saved and draft TestTestStorageProtection cases, assert `error` identifies deletion versus listing and distinguishes denied access from inconclusive checks without fixing the wording. |
| S3 feedback | StorageComponent, EditStorageComponent, StorageLifecycle, RequestLifecycle and dictionaries | Check neutral translated failures with and without a literal diagnostic across a language switch. A write failure must not suggest deletion permissions. Check the hint and warning are visible and associated with Backup lock without hover on entry, reload and after clearing days. Remove tooltip expectations. Preserve the draft, withhold Save until a successful retest and keep lock and multipart guidance separate. |
| Shared editor | browser-ui | Keep the multipart case in storageProviderDetails.spec.ts. Check the visible warning and hint when entering and clearing days, and the generic failure at 320 CSS pixels and 200% text size. Verify wrapping, keyboard access to Test connection and no Save. |
| Provider compatibility | Existing ObjectStorage cycles | Exercise stricter connection checks against the existing targets. Change 06 adds independent inspection before backup writes. |
| Probe removal | S3 package and TestFileOperations/S3 | Require two individual key deletes on proven unversioned storage, mode checks before each and after listing, and direct exact version deletes without prior listings. Cover mixed reads, missing headers, unknown or changing history, suspended null versions, ownership, concurrent keys and no replay. |
| Retention | TestTestConnection and TestTestStorageProtection | Accept 403 on both exact versions with active inherited COMPLIANCE or GOVERNANCE. Reject one protected version, mixed deletion outcomes, expired, malformed, missing, denied or wrong-version evidence and denied listings. Cleanup failures omit stage and lock code. Preserve explicit minimum and mode checks. Ordinary successful removal needs no retention lookup. |
| Cleanup evidence | TestTestConnection, TestTestConnectionReadback and TestTestStorageProtection | Attempt both safe deletes with mode checks first. Check inherited retention only for two exact-version 403s without a minimum. Require fresh listings only after two ordinary 204s or two verified protected 403s. Test mixed responses in both orders with no inherited lookup or confirmation listings. An explicit protected 204 takes precedence as a lock error. Fail on a surviving target on the last page, a contradictory cursor, throttling, outage or deadline cancellation after readback. Match the original upload ID separately from its key and version. Foreign uploads, versions and adjacent keys survive without blocking success. No abort after completion. |
| Manual backup deletion | TestDeleteLogicalBackup | The shared retention lookup must still block deletion for an older secondary version under GOVERNANCE. Verify 409, intact copies, no queued deletion, successful restore and deletion after release. |
| Shared inventory and individual deletes | TestStorageFileCleanup and TestRunPass | Preserve prefix filtering before pagination, malformed listing rejection, backup parts, retries and expired lease rejection. Active or uncertain protection still blocks backup deletion. |

## Not selected

- No changes to the save API, provider interface, other providers, database engines or backup format. Approval logic and dialog hosts stay unchanged. Shared editor coverage exercises feedback. Hosted cycles may skip locally without credentials.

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
frontend src/features/edit-storage
frontend src/app/ui/RequestLifecycle.test.tsx
suite browser-ui
```
