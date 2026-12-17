# Design

## Context

The Garage fixture returns a key alone (backend/internal/modules/storages/internal/providers/s3/provider_test.go:289–321). Garage 2.6.0 returned an empty versioning configuration, 501 on listing versions and two IDs in a batch reply. The existing cycle separates probe teardown from backup assertions (backend/internal/modules/storages/internal/providers/object_storage_file_cycle_test.go:30–66).

## Goals / Non-Goals

Exercise real Garage as a normal path-style S3 destination. Reuse 01 for the legacy queue.

## Decisions

Reuse the provider cycle and the test container lifecycle from backend/internal/lib/testcontainers/minio.go:30–52. Pin the multi-architecture Garage image in the catalog per docs/how-to-upgrade-deps.md. Bootstrap one disposable node, assign capacity, create a bucket and generate a temporary key without printing credentials. Expose only its random loopback S3 port. Wait for readiness and clean up on failure.

Keep the legacy 501 identity and missing-prefix cases. Step 01 covers paired IDs and queue restart deterministically. This step adds only the real service cycle. Compare both platform digests to the upstream manifest before starting the local container.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Risks / Trade-offs

Keep connection files under the isolated probe prefix. Assert backup and cancellation absence before cleanup even if probe removal is unsafe. Fail on missing images or startup errors in supported environments.

## Migration Plan

No service migration. The existing storage-providers job runs the root package and other runs the S3 subpackage (.github/workflows/ci-release.yml:304 and docs/testing.md:530–541). Removing the fixture would lose coverage only.
