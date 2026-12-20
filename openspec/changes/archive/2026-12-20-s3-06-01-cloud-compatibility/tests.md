# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| R2 settings | TestStorageFileCleanupCompliance | With otherwise complete R2 settings, reject an invalid shared flag before storage creation with zero outbound requests. Skip unconfigured optional R2. On live R2 keep cleanup pending after clearing the minimum and restarting. |
| Version policies | TestCheckDeletion and TestDeleteFile | Accept the policy-specific 404 on verified B2. Refuse the same code on verified AWS, over unverified TLS or with HTTP 400. Preserve the version in all three cases. Check active retention, native lock refusal and permission errors. |
| Shared S3 test bucket | S3 endpoint, publication, revision, connection, legacy deletion and cleanup cases | Use one listener per fixture. Verify both the TLS policy tests and the plain HTTP callers. |
| Connection deadline | TestTestConnection | Stall a multipart request and check abort and safe cleanup without replay. |
| Independent clients | [06.03 gateway tests](../2026-12-20-s3-06-03-cloud-protection/tests.md) | Count requests after a lost UpCloud region response, an interrupted body, cancellation and an ambiguous delete. Local HTTP responses reproduce failures that hosted services cannot reliably trigger. |

See the [combined evidence](../2026-12-20-s3-06-cloud-checks/tests.md#development-verification) for live results.

## Not selected

The later changes test the full provider cycles and CI runner. Automatic cloud deletion after retention expires is outside this series.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile|TestResumeLegacyDeletion|TestTestConnection|TestSaveFile|TestOpenFile|TestEndpointRouting|TestDiscoverRegion|TestGateway
backend ./internal/modules/storages -run TestStorageFileCleanup|TestS3Compliance|TestTestStorageProtection|TestS3MultipartProbe|TestS3Gateway|TestS3SettingsRevisions|TestS3Publication|TestS3Endpoint|TestS3SavedEndpoint
backend ./internal/modules/storages/internal/files -run TestRunPass|TestClaimDue
```
