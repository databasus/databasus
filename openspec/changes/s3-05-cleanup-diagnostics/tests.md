# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Unversioned cleanup | TestTestConnection, TestTestConnectionReadback and TestTestStorageProtection | Replace the expectation that unversioned probes survive successful readback. For key reads and HTTP 200 without an ID on confirmed unversioned storage, require two individual deletes at the exact keys without version IDs or batches. Check fresh empty listings, final mode and connected VERIFIED through both operations. A delete 403 yields DENIED. A surviving key after 204 yields UNVERIFIED. Keep Save available. |
| Reads without confirmed IDs from 04-01 | TestTestStorage, TestS3 and both editor journeys | With unknown history, use two key reads with unsupported discovery for UNVERIFIED and one key read plus a 200 without an ID with a cleanup 403 for DENIED. Require connected results through both operations and no deletion of either probe. Show the warning and allow Save. A denied object read or missing ownership fails the check without status or approval. |
| Saved and draft API and diagnostics | TestTestStorage, TestS3, TestStorageAccess, TestChangeResourceAddress and TestStorageFileCleanup | Use TestTestStorageProtection for ordinary and retained 403, mixed discovery denial, exact request counts and unchanged storage. Require exact version deletes without prior listings. In both operations check fresh paginated discovery after 204 and 403, including an independent listing denial after a protected refusal. With only neighbors on the final page expect VERIFIED. Leave one owned version on that page for connected UNVERIFIED. Check exact delete targets and intact neighbors and foreign uploads. In TestTestStorageProtection stall cleanup after both successful readbacks until the deadline cancels the request. Require HTTP 200, isConnected=true, UNVERIFIED, one ordinary and one multipart upload with no replay and no queued deletion. Check optional status, lock and multipart precedence, permissions, stale revision, secret handling, no persistent queue work and no storage changes. |
| Cleanup response classification | TestTestStorageProtection | Return 429 or 503 on a listing after an exact version delete. Require connected UNVERIFIED without permission guidance. Keep the 403 denial and retained-version cases distinct. |
| Multipart identity | TestTestStorageProtection | Have S3Bucket issue an upload ID distinct from the probe key and version ID. Capture that ID at initiation. After both versions disappear, list the same probe key with the captured ID and a distinct foreign upload ID. Expect connected UNVERIFIED. With only the foreign ID expect VERIFIED. Assert zero aborts and intact foreign uploads in both cases. |
| Probe discovery and exact cleanup | S3 package, TestFileOperations/S3 and provider cycles | Interrupt discovery for the second unversioned probe or change versioning during key cleanup. Require UNVERIFIED and no further key deletes, even with empty ordinary listings. A later version listing alone cannot authorize removal. Leave suspended null versions, other tests’ keys and neighboring objects intact. Preserve ownership failures at readback, confirmed version targeting, early failure and no replay checks. |
| Shared inventory | TestTestStorageProtection, TestStorageFileCleanupListing, TestStorageFileCleanupMalformedListing and TestStorageFileCleanupRetry | Reuse S3Bucket, filter by the requested prefix before pagination and echo it. Preserve malformed responses. Reject a contradictory continuation in the post-delete scan and the backup inventory. Require connected UNVERIFIED for the probe and pending cleanup for the backup. Leave neighboring part-like keys and foreign uploads untouched during diagnosis. Retain backup manifest, part and restart coverage. |
| Editor, saved page and seven dictionaries | EditStorageComponent, StorageLifecycle, StorageComponent, RequestLifecycle and dictionaries | In StorageComponent and StorageLifecycle check one localized VERIFIED success, DENIED guidance, a localized UNVERIFIED warning and PROTECTED feedback without a warning. Check the expired backup risk in both views. Keep Save enabled on approved drafts for all four outcomes. In StorageLifecycle click Save after UNVERIFIED, assert the request carries the tested settings and verify the UI acknowledges the saved storage. Check blocked saves, stale results and translation updates without retesting. |
| Shared result and embedded editors | SFTP identity and selection, recovered local storage, storage list, backup selection, transfer, instance destinations and workspace navigation | Missing S3-only status must preserve other checks and approval. A changed editor cannot carry approval between workspaces or dialogs. |
| Responsive feedback | browser-ui | In storageProviderDetails.spec.ts keep the multipart failure and retest S3 with isConnected=true and UNVERIFIED. At 320 CSS pixels and 200% text size verify that long translated warnings wrap and keyboard users can focus the enabled Save button. |
| S3 cleanup lease | TestRunPass/rejects_cleanup_progress_after_lease_expiry_and_reassignment | An expired claim cannot save progress or delete the object. The reassigned claim can finish. |
| Shared bucket fixture | TestStorageFileCleanupMinio, TestStorageFileCleanupProtection and TestStorageFileCleanupRetry | Preserve published file cleanup, held versions, intact neighbors and recovery across restarts. |

## Not selected

- Logical retention and copy policy are unchanged. TestWriteFile uses local storage or a test provider.
- No scheduling, database engine or backup format changes. No migrations or browser end-to-end harness changes. Generated bindings are checked by lint and build. Optional external cycles can skip locally.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/storages -run TestSftpSelectedConnection|TestSftpConnectionIdentity|TestLocalStorageAfterRecovery
frontend src/pages/storages/ui/StoragesComponent.test.tsx
frontend src/pages/databases/backup-config/ui/BackupStorageSelection.test.tsx
frontend src/pages/databases/settings/ui/DatabaseTransferDialogComponent.test.tsx
frontend src/pages/instance-settings/ui/instance-backups/CreateDestinationDialog.test.tsx
frontend src/app/ui/WorkspaceNavigation.test.tsx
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
