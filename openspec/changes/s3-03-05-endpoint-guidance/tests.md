# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| New drafts | edit-storage, dictionaries and browser-ui | Begin with a valid bucket and keys. Reject missing hosts, unsupported schemes, empty @, credentials, query, fragment, invalid paths and virtual hosting on gateway paths. Check the Advanced settings instruction and the correction for `/s3//`. Keep pasted credentials in the input only. Verify one live translated correction excludes both address and token, Test connection is disabled and Save unavailable, with zero requests. Correct only Endpoint to enable testing. With Endpoint empty, reject us-east-1/path beside Region and recover with a label or blank Region. Check focus and wrapping at 320 CSS pixels and 200% text. |
| Successful requests | edit-storage | Check the exact URL sent when testing a gateway without a scheme and an HTTP root. Test and save an HTTP gateway with a path and require the original URL in both requests. Revert virtual hosting on a valid saved gateway and retest with stored keys. For an ordinary address change require fresh keys, retest and save. |
| Hidden address | edit-storage | Require a single prompt, no per-key change notices, example-only placeholder and no AWS help. Supply both keys, assert exact replacement endpoint in test and save requests. After acknowledgement check the optional placeholder and accessible AWS help. Clear Endpoint, re-enter keys, test and save the AWS default, verify omission in both requests and check both hints again. |
| Rejected requests | edit-storage | Reject locally valid tests and saves for both fields. Verify localized guidance without values or provider messages, preserved draft and successful correction. Delay a test and a save in separate cases. Edit Endpoint before releasing each HTTP 400 `invalid_request` for `settings.s3Endpoint`. Verify the current input and correction or newer test result survive both late responses. |
| Error handling | apiClient.test.ts and StorageLifecycle.test.tsx | Keep malformed field list and redaction checks in the shared client. Exercise endpoint and region classification through the screen and retain its existing permission denial case. |

## Not selected

- API and transfer checks run in 03.03 and 03.04. No engine or backend changes here.

## Selection

```tests
frontend src/shared/api/apiClient.test.ts
frontend src/features/edit-storage
frontend src/shared/i18n/dictionaries.test.ts
suite browser-ui
```
