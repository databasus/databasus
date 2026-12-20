# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| New drafts | edit-storage, dictionaries and browser-ui | Begin with a valid bucket and keys. Reject missing hosts, unfilled host templates, invalid IPv6 zones, unsupported schemes, empty ports before paths without a scheme, empty @, credentials, query, fragment, invalid paths and virtual hosting on gateway paths. Keep virtual hosting enabled and recover with a root URL. Check the Advanced settings instruction and the correction for `/s3//`. Keep pasted credentials in the input only. Verify one live translated correction excludes both address and token, Test connection is disabled and Save unavailable, with zero requests. Correct only Endpoint to enable testing. With Endpoint empty, reject edge hyphens, a 64-character label and us-east-1/path beside Region and recover with a label or blank Region. Check focus and wrapping at 320 CSS pixels and 200% text. |
| AWS defaults | StorageComponent.test.tsx | Keep both saved S3 editing journeys with blank Endpoint and Region. A successful connection test must enable Save. |
| Saved drafts | edit-storage | Open an invalid saved endpoint. Before editing, verify immediate guidance and blocked test and save with zero requests. Change the URL and restore the invalid value. Key prompts clear but testing stays disabled. Correct the URL, enter both keys and retest successfully. |
| Successful requests | edit-storage | Check the exact URL sent when testing a gateway without a scheme, an HTTP root and a scoped IPv6 address. Test and save an HTTP gateway with a path and require the original URL in both requests. Revert virtual hosting on a valid saved gateway and retest with stored keys. Check both key entry orders after an address change. Keep the missing key prompt and block testing until both keys are present. Retest and save. Clear Endpoint to select AWS and verify omission in both requests. |

## Not selected

- API and transfer checks run in 03.03 and 03.04. The shared API client and server error handling stay unchanged. No engine or backend changes here.

## Selection

```tests
frontend src/features/edit-storage
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
suite browser-ui
```
