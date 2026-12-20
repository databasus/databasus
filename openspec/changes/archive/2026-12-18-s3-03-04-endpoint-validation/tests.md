# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Submitted settings | TestS3EndpointValidation, TestS3EndpointEdits, TestTestStorage, TestCreateInvalidStorage, TestChangeResourceAddress | Cover all rejected syntax on create and representative root, gateway and region errors on update and draft tests with and without a storage ID. Require 400 invalid_request with the affected field and missing keys together, no writes or contact and no input in errors or logs. Keep missing bucket rejection. Accept HTTP roots and path-style gateways. |
| Saved settings | TestS3SavedEndpointValidation, TestUpdateStorageSecrets | Seed an invalid legacy URL and an invalid derived region. Verify visible settings, omitted keys, disconnected HTTP 200 with current revision, safe diagnostics and zero contact. |
| Discovery | TestBucketAddressing, TestEndpointRouting | Capture a signed HTTPS location request locally for s3.amazonaws.com with both fields empty. Verify signed regional requests after discovery and redirect hints, without following Location. Reject a dotted region before dialing. Check valid and invalid label boundaries, including trailing hyphens, and custom endpoint independence. |
| Cleanup | TestS3GatewayCleanup | Keep the existing check that a changed destination blocks cleanup and preserves the checkpoint. |

## Not selected

- TestChangeResourceAddress already checks key reuse when the region changes. No separate correction of a legacy address or replay of a historical URL checkpoint.
- Transfer coverage remains in 03.03. Existing retry tests cover repeated passes. Form changes and previous-release authentication follow in 03.05 and 03.06. No engine changes.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run ^Test(S3.*|StorageFileCleanup.+|TestStorageProtection|UpdateStorageSecrets)$
backend ./internal/modules/storages -run ^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures
backend ./internal/modules/storages -run ^Test(TestStorage|TestStorageSettings|ChangeResourceAddress|StorageSecretsLifecycle|CreateStorage|CreateInvalidStorage)$/(?i)s3
```
