# Design

## Context

04 adds real R2 to the shared provider cycle (object_storage_file_cycle_test.go:30–66) and release CI. 05 distinguishes causes of unverified cleanup. The raw client currently drops endpoint paths (object_storage_target_test.go:40–64 in backend/internal/modules/storages/internal/providers).

## Goals / Non-Goals

Verify Supabase through the same provider cycle as R2. Leave release requirements to 07.

## Decisions

Reuse the settings validation, independent inventory and teardown from 04. Add TEST_SUPABASE_S3_* for ENDPOINT, REGION, BUCKET, ACCESS_KEY and SECRET_KEY plus TEST_IS_SUPABASE_S3_REQUIRED. Preserve the full Supabase endpoint including its path for both clients. A host-only listing can check the wrong destination. Verify individual teardown on a gateway rejecting batches.

Use the detailed result from 05 in the shared connection step. Accept VERIFIED or complete discovery where only replaceable probes prevented removal. Interrupted discovery and surviving immutable versions also yield UNVERIFIED and fail. Explicit denial yields DENIED and always fails. Keep both deletion preflights, actual backup removal and independent absence checks mandatory.

Follow backend/AGENTS.md and docs/architecture.md:203–235,326–343.

## Risks / Trade-offs

Use a dedicated Supabase test project and bucket, scoped S3 credentials and a recovery procedure for killed runs. [Supabase](https://supabase.com/docs/guides/storage/s3/compatibility) lacks lifecycle expiration and automatic multipart abort. Record the non-secret run prefix before writing. After confirming the owner stopped, manually list objects and multipart uploads at the exact recorded prefix. Check every decoded key, abort only those upload IDs, delete matching ordinary objects individually and re-list both until empty. Stop on ambiguous ownership or failed inspection. Never sweep concurrent runs by age.

## Migration Plan

Document Supabase setup, key rotation and interrupted-run recovery in docs/testing.md. Keep the example settings commented so they cannot override injected credentials.
