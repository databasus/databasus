# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Submitted settings | TestS3, TestTestStorage, TestCreateInvalidStorage, TestChangeResourceAddress | Cover all rejected syntax on create and representative root, gateway and region errors on update and draft test. Require 400 invalid_request with the affected field and missing keys together, no writes or contact and no input in errors or logs. Keep missing bucket rejection. Accept HTTP roots and path-style gateways. |
| Saved settings | TestS3, TestUpdateStorageSecrets | Seed an invalid legacy URL and an invalid derived region. Verify visible settings, omitted keys, disconnected HTTP 200 with current revision, safe diagnostics and zero contact. Correct through ordinary edits. Require keys for a changed endpoint and reuse them for unchanged text. |
| Discovery | TestBucketAddressing, TestEndpointRouting | Capture a signed HTTPS location request locally for s3.amazonaws.com with both fields empty. Check valid and invalid label boundaries, including trailing hyphens, and custom endpoint independence. |
| Cleanup | TestStorageFileCleanupDestination | Seed a distinct prior failure. Correct the URL without changing the normalized destination, restart and run one due retry. Verify that storages_pending_file_deletions.last_error replaces the prior failure with a checkpoint destination mismatch. Require a pending request, unchanged checkpoint including version requirements and zero inspection or deletion. |

## Not selected

- Transfer coverage remains in 03.03. Existing retry tests cover repeated passes. Form changes and previous-release authentication follow in 03.05 and 03.06. No engine changes.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run ^Test(S3.*|StorageFileCleanup.+|TestStorageProtection|UpdateStorageSecrets)$
backend ./internal/modules/storages -run ^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures
backend ./internal/modules/storages -run ^Test(TestStorage|TestStorageSettings|ChangeResourceAddress|StorageSecretsLifecycle|CreateStorage|CreateInvalidStorage)$/(?i)s3
```
