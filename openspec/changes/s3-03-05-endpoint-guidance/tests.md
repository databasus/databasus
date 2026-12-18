# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| New drafts | edit-storage, dictionaries and browser-ui | Begin with a valid bucket and keys. Reject missing hosts, unsupported schemes, empty @, credentials, query, fragment, invalid paths, HTTP paths and virtual hosting. Check the Advanced settings instruction. Keep pasted credentials in the input only. Verify one live translated correction excludes both address and token, Test connection is disabled and Save unavailable, with zero requests. Correct only Endpoint to enable testing. With Endpoint empty, reject us-east-1/path beside Region and recover with a label or blank Region. Check focus and wrapping at 320 CSS pixels and 200% text. |
| Successful requests | edit-storage | Assert exact outgoing endpoints for scheme-less gateway and HTTP root tests. Revert virtual hosting on a valid saved gateway and retest with stored keys. For an ordinary address change require fresh keys, retest and save. |
| Hidden address | edit-storage | Require a single prompt, no per-key change notices, example-only placeholder and no AWS help. Supply both keys, assert exact replacement endpoint in test and save requests. After acknowledgement check the optional placeholder and accessible AWS help. Clear Endpoint, re-enter keys, test and save the AWS default, verify omission in both requests and check both hints again. |
| Rejected requests | edit-storage | Reject locally valid tests and saves for both fields. Verify localized guidance without values or provider messages, preserved draft and successful correction. Delay a save rejection, edit Endpoint, then release the old error. Verify current input, validation and newer test feedback survive. |
| Field identity | Shared API and storage adapter | Verify endpoint and region identifiers survive normalization, malformed field lists never leak details, and unrelated errors keep their translations. |

## Not selected

- API and transfer checks run in 03.03 and 03.04. No engine or backend changes here.

## Selection

```tests
frontend src/shared/api/apiClient.test.ts
frontend src/entities/storages/api/storageApi.test.ts
frontend src/features/edit-storage
frontend src/shared/i18n/dictionaries.test.ts
suite browser-ui
```
