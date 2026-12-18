# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft settings | TestTestStorage, TestS3, TestChangeResourceAddress and TestStorageFileCleanup | Verify HTTP field errors using the endpoint rules from 03.03 and the new root restrictions. Bypass the UI for create, update and draft tests. Cover every rejected syntax on create and representative root, gateway and virtual-host failures on the other operations, including empty user information, username alone, password, token query, fragment and empty delimiters on roots and paths. Assert the 400 field error, no writes or contact and no input or secret markers in errors or logs. In TestS3EndpointValidation change to an invalid endpoint without keys on update and draft test. Require endpoint and both key fields together, unchanged credentials and zero contacts. Check empty endpoint with absent region, a valid label, a path, extra DNS labels, user information, leading hyphen and an overlong region in TestS3EndpointValidation. Reject invalid derived addresses on create, update and draft with omitted stored keys before contact. Keep empty AWS defaults and HTTP roots valid. A changed path requires both keys and cannot inherit cleanup. |
| Cleanup after URL correction | TestStorageFileCleanupCorrectedEndpoint, TestStorageFileCleanupDestination, TestStorageFileCleanupRetry and S3 package | Seed a legacy root URL checkpoint using the old full URL hash and `RequiresVersions`. Correct the URL without changing the normalized destination. Restart and verify that each of two due passes increments persisted attempt_count by one. Verify the persisted `S3 cleanup destination changed` error, unchanged checkpoint, pending request, zero inspection or deletion calls and intact neighbor. Seed a real version entry and scan cursor and compare the entire persisted checkpoint after each retry. Without a checkpoint, verify normal inspection and cleanup. Verify both the original and neighboring versions survive blocked retries and only the neighbor remains after successful cleanup. Check valid root checkpoints still resume. |
| Upgrade and correction | TestS3EndpointCorrection, TestCreateStorage, TestUpdateStorageSecrets, TestStorageSecretsLifecycle | Check encryption. Previous-release authentication runs in 03.06. Seed a reachable local legacy URL with password and token markers. Check viewer and editor reads and lists for the flag, omitted endpoint and no markers. Test with the returned current probeRevision. Require HTTP 200, isConnected=false, a nonempty error and zero provider contacts. Check the entire saved probe response and logs for the seeded URL, password and token for both roles. Replay the returned settings on rename, edit and draft test. Verify 400 without leaks, writes or contact even with blank endpoint and fresh keys. Require explicit replacement with distinct replacement keys, verify the flag clears and authenticate a saved probe through the gateway. Also seed an HTTPS path with virtual hosting. Correct using the identical URL and path-style addressing. For update and draft, omit each key and both, verify field errors and zero contact. With fresh keys prove draft authentication and no stored change, then persist, read and probe again. Repeat TestS3EndpointCorrection with empty endpoint and a saved region containing user information and a query token. Verify viewer and editor reads and lists flag it and omit both fields. Check probe and log secrecy, no contact, blank correction fields, key requirements and explicit replacement. Test with a safe region or discovery, read again before saving to confirm the flag remains, then verify the saved region no longer contains the old value. Contrast valid AWS defaults. |
| Hidden settings in the UI | Storage details, editor and dictionaries | Only flagged records disable rename and saved test. Verify explicit replacement, both keys, one prompt without address-change notices even for the same URL, successful retest, disabled AWS fallback and restoration after acknowledgement. Check translation coverage. |

## Not selected

- Transport and file workflows run in 03.03. Detailed input and rename checks follow in 03.05–03.06. No engine behavior changes.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestListStorages|TestS3|TestStorageFileCleanup|TestTestStorage|TestChangeResourceAddress|TestUpdateStorageSecrets|TestStorageSecretsLifecycle|TestCreateStorage
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/features/edit-storage
frontend src/shared/i18n/dictionaries.test.ts
```
