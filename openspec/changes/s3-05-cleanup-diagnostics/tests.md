# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft API and diagnostics | TestTestStorage, TestS3, TestStorageAccess, TestChangeResourceAddress and TestStorageFileCleanup | Use TestTestStorageProtection for ordinary and retained 403, mixed discovery denial, exact request counts and unchanged storage. After 204 require the next page request in both operations. With only neighbors on the final page expect VERIFIED. Leave one owned version on that page for connected UNVERIFIED. Check exact delete targets and intact neighbors and foreign uploads. In TestTestStorageProtection stall cleanup after both successful readbacks until the deadline cancels the request. Require HTTP 200, isConnected=true, UNVERIFIED, one ordinary and one multipart upload with no replay and no queued deletion. Check optional status, lock and multipart precedence, permissions, stale revision, secret handling, no persistent queue work and no storage changes. |
| Probe discovery and exact cleanup | S3 package, TestFileOperations/S3 and provider cycles | In TestTestConnection compare complete discovery of replaceable probes against interruption. Require distinct internal reasons and public UNVERIFIED in both. Keep concurrent replacement, ownership and no replay cases. |
| Shared inventory | TestTestStorageProtection, TestStorageFileCleanupListing, TestStorageFileCleanupMalformedListing and TestStorageFileCleanupRetry | Reuse S3Bucket pagination with requested prefix echo and filtering before paging. Reject a contradictory continuation in both paths. Require connected UNVERIFIED for the probe and pending cleanup for the backup. Leave neighboring part-like keys and foreign uploads untouched during diagnosis. Retain backup manifest, part and restart coverage. |
| Editor, saved page and seven dictionaries | EditStorageComponent, StorageLifecycle, StorageComponent, RequestLifecycle and dictionaries | In StorageComponent and StorageLifecycle check one localized VERIFIED success, DENIED guidance, a localized UNVERIFIED warning and PROTECTED feedback without a warning. Keep Save enabled on approved drafts for all four outcomes. Check blocked saves, stale results and translation updates without retesting. |
| Shared result and embedded editors | SFTP identity and selection, recovered local storage, storage list, backup selection, transfer, instance destinations and workspace navigation | Missing S3-only status must preserve other checks and approval. A changed editor cannot carry approval between workspaces or dialogs. |
| Responsive feedback | browser-ui | In storageProviderDetails.spec.ts keep the multipart failure and retest S3 with isConnected=true and UNVERIFIED. At 320 CSS pixels and 200% text size verify that long translated warnings wrap and keyboard users can focus the enabled Save button. |
| Shared S3 backup operations | TestRunPass, TestWriteFile, TestDeleteLogicalBackup and TestLogicalBackupRetention | Exercise registration, worker recovery and deletion of published MinIO copies while retained copies survive. These paths also serve physical and instance copies. |

## Not selected

- No scheduling, database engine or backup format changes. No migrations or browser end-to-end harness changes. Generated bindings are checked by lint and build. Optional external cycles can skip locally.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run TestRunPass|TestWriteFile
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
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
