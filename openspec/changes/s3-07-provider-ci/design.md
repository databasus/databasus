# Design

## Context

Neon, R2 and MinIO (neon_object_storage_test.go:24–90) and Garage (garage_object_storage_test.go:17–44) already call one cycle in backend/internal/modules/storages/internal/providers. It verifies both reads and checks leftovers (object_storage_file_cycle_test.go:30–66). 04-02 and 06 add optional hosted cycles. Only Neon is required in the storage group (.github/workflows/ci-release.yml:31–34,282–289).

## Goals / Non-Goals

Require the same release evidence for all five targets. Preserve the provider boundary in backend/AGENTS.md and docs/architecture.md:203–235.

## Decisions

Reuse the independent inventory from 04-02, including the Supabase endpoint path from 06. Keep the exact comparison of the small object, manifest and numbered part in every cycle (object_storage_file_cycle_test.go:68–75). Omit the numbered part once to exercise the shared failure path before deletion, even if teardown succeeds. Keep the SHA-256 and length checks, both preflights, cancellation after a confirmed part, and absence checks before teardown. Use the shared check from 06 on all five targets. Each connection test runs without requested retention. Stop before backup writes on any test error or if independent inspection cannot confirm an empty run prefix. Teardown can remove leftovers but cannot rescue a failed run.

In `TestNeonObjectStorageCycleOnContainer`, require the child `passes both runs and leaves nothing when two runs share a bucket`. Both runs exercise the full lifecycle with distinct prefixes, independent failure records and final inventories. Give one run its own target copy with an empty region for real discovery and keep the other explicit. Once both configurations pass, remove only its sibling `saves, reads and deletes files with nothing left behind on MinIO`.

Add the MinIO, Garage, R2 and Supabase package and child pairs to the Neon declaration. Require `TestR2ObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2` in `./internal/modules/storages/internal/providers`. The runner already accepts multiple requirements (scripts/ci/ci_selection.py:36–48, scripts/testing/backend_runs.py:104–111). Reuse its uncached native serial race run on both architectures. Additional jobs would repeat the package.

Supply the four R2 settings from 04-02 and five Supabase settings from 06 alongside Neon only in the storage group's Go test step. Set `TEST_IS_R2_S3_REQUIRED=true` and `TEST_IS_SUPABASE_S3_REQUIRED=true` there. R2 must exercise region discovery with no region setting. Keep example entries commented so mise preserves CI values (docs/testing.md:299–300). Use separate test buckets. Preserve Neon's existing abandoned-prefix sweep.

## Risks / Trade-offs

The paired R2 errors from 04-02 cannot prove absence. A bucket with inaccessible history can block release. Report the failing operation, preserve the verdict and never bypass cleanup checks. The storage API can verify logical absence only. It cannot certify erasure of physical media.

## Migration Plan

Before starting 07, archive 06 and confirm local access to its dedicated Supabase bucket with all five test settings and native status `DISABLED`. Provisioning stays outside this change. Verify Supabase in the shared verbose run with dedicated local credentials and record the result in tests.md without secrets. Leave its release requirement inactive until removal succeeds. Configure both R2 and Supabase repository secrets before rollout. Routine local runs may skip unconfigured clouds. Rollback restores the Neon-only storage requirement.
