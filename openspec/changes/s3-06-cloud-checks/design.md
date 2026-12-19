# Design

## Context

04-02 adds real R2 to the shared provider cycle (object_storage_file_cycle_test.go:30–66). 05 replaces immediate fixture cleanup with a check for visible probes and uploads (object_storage_run_test.go:195–219). The raw client currently drops endpoint paths (object_storage_target_test.go:40–64 in backend/internal/modules/storages/internal/providers).

## Goals / Non-Goals

Verify Supabase through the same provider cycle as R2. Leave release requirements to 07.

## Decisions

Use the shared settings checks, inventory and sequential cleanup from 04-02 for Supabase. On disposable versioned MinIO, check separate prefixes for a version hidden by a marker and for a lone marker. Either must fail before teardown, as must incomplete inspection. A combined case alone could miss a check that ignores markers. Leave the versions and markers untouched until container disposal (backend/internal/lib/testcontainers/containers.go:173–181). This keeps hidden keys hidden without a second deletion protocol. R2 still fails on any history and leaves those objects alone. Add TEST_SUPABASE_S3_* for ENDPOINT, REGION, BUCKET, ACCESS_KEY and SECRET_KEY plus TEST_IS_SUPABASE_S3_REQUIRED. Validate the [hosted Supabase endpoint](https://supabase.com/docs/guides/storage/s3/authentication) before signing. Check the parsed host and exact base path. Preserve the path for both clients. A host-only listing can check the wrong destination.

Extend the interrupted Garage run (garage_object_storage_test.go:46–78) with an unfinished upload. Reuse the proxy behind `startRemovalRefusingProxy` (neon_object_storage_test.go:305–313,327–343) with a predicate that flags batches and observes successful individual requests instead of refusing deletes. Use Garage credentials, region and path addressing from garage_object_storage_test.go:20–27. The MinIO proxy client hardcodes different credentials (object_storage_target_test.go:87–99). Any batch request already fails the test, so a separate gateway adds no coverage.

Call the existing connection test without requesting Object Lock. Under 05 it returns an error unless both probes are removed. Stop on any error. Extend the independent check from 05 to the entire run prefix and required version history before backup writes. Reuse the inventory and history checks (object_storage_run_test.go:75–92,243–251). A cleanup pass here could hide a failed delete. Keep scoped teardown for failures, both backup deletion preflights, actual removal and independent absence checks.

Follow backend/AGENTS.md and docs/architecture.md:203–235,326–343.

## Risks / Trade-offs

Isolate tests in a dedicated Supabase project with a never-versioned bucket. [Generated S3 keys](https://supabase.com/docs/guides/storage/s3/authentication) bypass row-level security and grant full S3 access to every bucket in that project. The bucket setting only selects the test destination. During setup and before recovering a stopped run, check the exact bucket in [native Supabase settings](https://supabase.com/docs/guides/storage/buckets/object-versioning). Require `DISABLED`. Stop on `ENABLED`, `SUSPENDED` or unknown status. Keep versioning disabled throughout use. The [S3 API](https://supabase.com/docs/guides/storage/s3/compatibility) cannot reveal retained versions. Keep native administrative credentials out of the test and CI. The setup check cannot substitute for the provider’s own confirmation of unversioned mode. If it cannot establish that mode or confirm removal, the cycle fails and 07 stays blocked.

Go output is buffered until the package exits (scripts/testing/backend_runs.py:165–179). Before the first Supabase write, save the exact prefix in a unique file under the checkout’s ignored `temp/supabase-runs/`. Identify the run by its runner ID or direct test process ID and unique prefix. Close the file before writing to storage. Fail before uploading if recording fails. Remove the record only after confirmed cleanup. Once the owner has stopped and the native check passes, manually list objects and multipart uploads at that exact prefix. Check every decoded key, abort only those upload IDs, delete matching ordinary objects individually and re-list both until empty. If the checkout or record is lost, ownership is ambiguous or inspection fails, stop. Never sweep concurrent runs by age.

## Migration Plan

Document Supabase setup, key rotation and interrupted-run recovery in docs/testing.md. Keep the example settings commented so they cannot override injected credentials.
