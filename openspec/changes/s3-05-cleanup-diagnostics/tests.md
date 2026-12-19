# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft checks | TestTestStorageProtection, TestS3Compliance, TestTestStorage, TestS3, TestStorageAccess and TestChangeResourceAddress | Verify both operations on ordinary success, ordinary 403, requested retention with two 403s and denied listing after protected refusal. An accepted delete under active retention must produce the lock error. Require HTTP 200, correct isConnected, safe cleanup errors without stage or lock code, unchanged secrets and settings and no queued work. Check that echoed secrets never reach responses or logs. Preserve access, revision and multipart failures. On MinIO a bucket default alone cannot excuse denied deletion. |
| S3 feedback | StorageComponent, EditStorageComponent, StorageLifecycle, RequestLifecycle and dictionaries | Verify translated next steps with and without a separate literal diagnostic, including a language switch. Check the visible Backup lock hint and accessible warning before and after clearing days. Preserve the draft, withhold Save until a successful retest and keep lock and multipart guidance separate. |
| Shared editor | browser-ui | Keep the multipart case in storageProviderDetails.spec.ts. Check the expanded hint and generic failure at 320 CSS pixels and 200% text size. Verify wrapping, keyboard access to Test connection and no Save. |
| Provider cycle | ObjectStorage cycles | Immediately after TestConnection succeeds, require findLeftovers to confirm an empty probe prefix. Seed a leftover in an isolated run and assert failure before backup writes despite successful teardown. Preserve history checks and neighbors. |
| Probe removal | S3 package and TestFileOperations/S3 | Require two individual key deletes on proven unversioned storage, mode checks before each and after listing, and direct exact version deletes without prior listings. Cover mixed reads, missing headers, unknown or changing history, suspended null versions, ownership, concurrent keys and no replay. |
| Cleanup evidence | TestTestConnection, TestTestConnectionReadback and TestTestStorageProtection | Require fresh listings for ordinary 204 and protected 403 only. For ordinary 403 and protected 204 assert no confirmation scan for that attempt, the correct error and remaining safe deletes with mode checks. Fail on a surviving target on the last page, a contradictory cursor, throttling, outage or deadline cancellation after readback. Match the original upload ID separately from its key and version. Foreign uploads, versions and adjacent keys survive without blocking success. No abort after completion. |
| Shared inventory and individual deletes | TestStorageFileCleanup and TestRunPass | Preserve prefix filtering before pagination, malformed listing rejection, backup parts, held versions, retries and expired lease rejection. |

## Not selected

- No changes to the save API, provider interface, other providers, database engines or backup format. Approval logic and dialog hosts stay unchanged. Shared editor coverage exercises feedback. Hosted cycles may skip locally without credentials.

## Selection

```tests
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
