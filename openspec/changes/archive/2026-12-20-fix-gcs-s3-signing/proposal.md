# Proposal

## Why

After the v3.82.0 upgrade, [#998](https://github.com/databasus/databasus/issues/998) reported 16 failed backups across four databases using Google Cloud Storage (GCS) through its S3-compatible API. The new S3 client signs `Accept-Encoding: identity`. Google adds a value before checking the signature and rejects the request. The same problem can prevent reading existing backups.

A read-only comparison on a dedicated GCS bucket returned 403 with the signed header and 200 without it. The current release tests cover six other clouds and missed this difference. Upload, recovery of the original bytes and cleanup still need live verification.

## What Changes

- Exclude this transport header from GCS signatures while keeping automatic decompression off. Keep the existing S3 settings and signing rules for other destinations.
- Check one write and one read locally with dummy credentials. Add GCS to the existing cloud test matrix for the full file cycle on a dedicated private bucket.
- Require the GCS result for release on both supported architectures. **BREAKING** for runners setting `TEST_IS_CLOUD_S3_REQUIRED=true` and for release configuration. Supply all five `TEST_GCS_S3_*` settings before rollout. An unconfigured local run with the flag off still skips GCS.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` covers GCS request signing and byte-preserving reads.
- `managed-object-storage-tests` adds GCS to the shared lifecycle and validates its destination.
- `ci-pipeline` requires a passing GCS cycle and limits secrets to the storage test step.

## Impact

One regression needs all three deltas. The local check catches signature changes without cloud access. Only the real endpoint exercises Google's handling of requests, and a skipped test cannot protect a release.

Estimate 85 handwritten lines across the client and transport (20), local HTTP regression coverage (35), shared test configuration and registration (12), release workflow and script assertions (10), example settings and setup guidance (8). This includes the five commented example lines already in the working tree. Follow AGENTS.md and backend/AGENTS.md. No dependency, storage schema, API or archive changes.

Out of scope:
- A separate GCS storage type, native Google authentication, UI changes or changes to credentials for existing backups.
- GCS Object Lock or version history support, weaker cleanup checks or broader endpoint exceptions.
- Provisioning repository secrets, changing cloud policies, running release jobs or publishing artifacts.

Change baseline: 6232acdeaa99bd0196a765754426aecbc15e3e43

Owned paths:
- .env.example
- .github/workflows/ci-release.yml
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/transport.go
- backend/internal/modules/storages/internal/providers/providertest/cloud.go
- backend/internal/modules/storages/internal/providers/object_storage_settings_test.go
- backend/internal/modules/storages/internal/providers/object_storage_gateway_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_test.go
- docs/testing.md
- scripts/ci/tests/neon_secret_test.py
