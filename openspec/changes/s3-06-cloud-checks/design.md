# Design

## Context

The shared cycle in backend/internal/modules/storages/internal/providers/object_storage_file_cycle_test.go:30–66 exercises multipart reads and cancellation. The raw client in object_storage_target_test.go:40–64 drops the path. Neon already gates release (.github/workflows/ci-release.yml:304 and docs/testing.md:539).

## Goals / Non-Goals

Detect hosted drift weekly without passing additional credentials into release builds. Preserve the required offline cycle and existing Neon jobs.

## Decisions

Use two independent scheduled jobs on the default branch with read-only permissions, pinned tools and actions, no publishing, and no pull request execution. Run the exact provider test for each service with caching of test results disabled. Reuse the Neon settings checks with TEST_R2_S3_* and TEST_SUPABASE_S3_* for ENDPOINT, REGION, BUCKET, ACCESS_KEY and SECRET_KEY plus TEST_IS_R2_S3_REQUIRED or TEST_IS_SUPABASE_S3_REQUIRED. Supply each set only to its own test step. Never use global API tokens. Use a dedicated test project and bucket for each service.

Use the CI required-result checks exercised by scripts/ci/tests/neon_secret_test.py:200–239. Require the exact provider package and child scenario to pass in JSON events as well as a successful process with race detection. Always publish only sanitized test names and durations grouped by architecture and target, even on failure. Never retain the raw event stream.

Keep one file cycle for MinIO, Garage, Neon, R2 and Supabase. Limit target setup to service settings and lifecycle. Extend the cycle with deletion preflight and the detailed connection result from 05. Separate cloud copies of this test could silently omit an operation. Accept VERIFIED or the internal indication from 05 that full discovery succeeded and only replaceable probes prevented verification. Require actual backup removal in either case. An undifferentiated UNVERIFIED would hide timeouts. Keep probe teardown separate. Use the complete endpoint in raw verification, including the path. Check fresh, decoded, exact run prefixes before cleanup and reject foreign entries. Teardown must never mask a failed cleanup.

The raw checks currently list current keys and uploads and batch-delete leftovers (object_storage_run_test.go:142–211). Check versions and markers independently before teardown wherever version listing is supported. A marker can hide a retained backup. Require complete paginated version evidence for versioned, suspended or uncertain buckets. Only independently confirmed unversioned targets with unavailable version APIs may rely on current keys and uploads. Never infer that mode from a failed or malformed listing alone.

Use that inventory for teardown after success and failure. Remove owned replaceable keys individually on confirmed ordinary storage because the Supabase gateway rejected batches. Where versions exist remove owned data by exact version before markers and abort only owned upload IDs. Recheck for leftovers and report any failure without overwriting the original verdict.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Risks / Trade-offs

Redact both keys, URLs and bodies. Use a new timestamp and UUID per run, teardown on failure, and document lifecycle expiry for killed jobs. Never sweep another cloud run. Service failures fail the scheduled workflow independently.

## Migration Plan

Document secret setup and rotation in docs/testing.md. Missing required settings fail visibly. Removing the schedule affects only hosted monitoring.
