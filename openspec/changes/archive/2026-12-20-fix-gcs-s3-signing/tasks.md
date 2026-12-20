# Tasks

## 1. Restore signed backup transfers

- [x] 1.1 Use dummy credentials to check SigV4 on PutObject and GetObject across the two Google address forms. Include a repeated attempt and AWS and lookalike controls. Compare the full gzip-labelled response with the stored bytes. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run 'Test(BucketAddressing|OpenFile|SaveFile|GCSSigning)'` and reproduce the signed header failure before changing production.
- [x] 1.2 Apply the Google-only signing change and disable transparent gzip at transport construction per design decisions 1–3. Preserve signature verification, response protection and checksums. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3` and confirm the regression, transport, R2 and gateway checks pass.

## 2. Verify Google Cloud Storage in the shared cycle

- [x] 2.1 Extend the shared settings table and endpoint validation for GCS. Keep the existing five commented placeholders in `.env.example`. Document setup, region auto, private unversioned bucket requirements, IAM, secret handling and the new required set in docs/testing.md. Verify optional, partial, required and unsafe settings with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers -run TestDecideObjectStorageRun`.
- [x] 2.2 Add GCS to the existing `TestCloudObjectStorage` table and one denial case named `blocks writes and cleanup when GCS denies the versioning request` to `TestObjectStorageGatewayRefusals`. Run `mise exec -- go -C backend test -count=1 -v ./internal/modules/storages/internal/providers -run '^(TestCloudObjectStorage|TestObjectStorageGatewayRefusals)$/^(leaves_no_backups_or_uploads_after_cancellation_on_GCS|blocks_writes_and_cleanup_when_GCS_denies_the_versioning_request)$'`. Require an explicit PASS for each child. A parent pass or skip is insufficient. Leave the full matrix to the final test plan.

## 3. Require the live result in release verification

- [x] 3.1 Add the five group-scoped settings and the same GCS child to the release workflow's `storage-providers` group and extend the workflow assertions. Check both architectures, isolation and all fifteen storage results with `PYTHONPATH=scripts python3 -m unittest ci.tests.neon_secret_test environment.tests.local_settings_test` and `mise run lint-workflows`. Document the release prerequisite in docs/testing.md and verify the example names through the same automated checks.
