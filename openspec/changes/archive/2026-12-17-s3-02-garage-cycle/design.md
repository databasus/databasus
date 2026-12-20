# Design

## Context

In backend/internal/modules/storages, internal/providers/providertest/s3_bucket.go:105–106,388–393 couples HTTP 501 on version listing to two IDs in a batch response. The successful paths in internal/providers/s3/provider_test.go:226–246 and s3_cleanup_retry_test.go:140–155 forbid both requests, so neither consumes those IDs.

## Goals / Non-Goals

Exercise real Garage as a normal path-style S3 destination. Keep the cleanup guarantees from 01.

## Decisions

Reuse the provider cycle and the test container lifecycle from backend/internal/lib/testcontainers/minio.go:30–52. Pin the multi-architecture Garage image in the catalog per docs/how-to-upgrade-deps.md. Bootstrap one disposable node, assign capacity, create a bucket and generate a temporary key without printing credentials. Expose only its random loopback S3 port. Wait for readiness and clean up on failure.

Compare both platform digests with the upstream manifest. Require the real cycle to pass before deleting the simulation. Issue #987 can leave an empty bucket and a failed deletion. The shared cycle checks both the returned error and independent listings before teardown (internal/providers/object_storage_file_cycle_test.go:30–66).

Remove HasInternalIDs and the paired-ID reply. The local container supplies the offline service in the storage-file-cleanup scenario. Keep request counts and queue outcomes in the generic tests. Use the existing Before hook to return 501 only on version listing where recovery depends on it (s3_cleanup_retry_test.go:157–258). A successful provider cycle cannot prove queue release or safe retries after lost replies. Keep older Garage identity, missing-prefix and NoSuchKey cases (internal/providers/s3/provider_test.go:316–318,551–566). The pinned server cannot reproduce those earlier responses.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Risks / Trade-offs

Keep connection files under the isolated probe prefix. Assert backup and cancellation absence before cleanup even if probe removal is unsafe. Fail on missing images or startup errors in supported environments.

## Image verification

[Docker Hub](https://hub.docker.com/v2/repositories/dxflrs/garage/tags/v2.6.0) reports both Linux platform digests published on 2026-11-24 at 16:46 UTC and the index in the same minute. All passed the fourteen-day waiting period on 2026-12-08. Checked on 2026-12-17 against the upstream manifest without an exception.

## Migration Plan

No service migration. Use the existing storage-providers job (.github/workflows/ci-release.yml:304 and docs/testing.md:530–541). Reverting this change restores the simulation and loses the real Garage check.
