# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Gateway failures | TestObjectStorageGateway | Recover from a lost UpCloud location response and an interrupted body, then reuse the region. Require one request and a failure on HTTP 403 for both UpCloud location and AWS versioning. Interrupt two consecutive listing responses with HTTP 429 and 503. Require the third request to recover. Simulate throttling, refusal, cancellation, an unavailable gateway, malformed history, a mismatched decoded prefix and a foreign key. Check that failed preflights stop writes. After the failed Supabase history request, reject any object or multipart listing from teardown. Verify the AWS final upload markers preserve the last upload. |
| Protection | TestMinIOObjectStorageProtection, three hosted protection cases, TestCheckDeletion and TestDeleteFile | Require the active retention error from both operations alongside verified COMPLIANCE, deadline, version and intact bytes from an independent version read. With legal hold off, a denied retention read must fail both operations without matching active retention or removing the version. Failed listings and unknown retention must not match either. Check that the only object before and after refusal is the same current key and version, with no markers or unfinished uploads. On R2, verify a successful ordinary write, HTTP 409 `ObjectLockedByBucketPolicy` on deletion and intact bytes from an independent read by key. Use the HTTP fixture to reject an earlier failure, 403 or unrelated 409. Reuse restart, deadline, partial removal and resumption coverage. |
| Retries and compatibility | TestObjectStorageGateway and existing S3 regressions | Count actual requests for transient recovery, exhaustion at three attempts including SDK retries, cancellation and no unsafe replay. Reuse TestSaveFileRetries, probes and deletion tests. Repeat each reproduced failure live. |

## Not selected

The final part requires [all thirteen results](../2026-12-20-s3-06-cloud-checks/tests.md#development-verification) and tests the workflow. No cloud lifecycle or delayed disposal checks are included.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run TestObjectStorageGateway|TestMinIOObjectStorageProtection|TestCloudObjectStorageProtection
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile
backend ./internal/modules/storages -run TestStorageFileCleanupProtection|TestStorageFileCleanupCompliance
backend ./internal/modules/storages/internal/files -run TestRunPass|TestClaimDue
```
