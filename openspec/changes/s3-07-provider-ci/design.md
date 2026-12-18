# Design

## Context

MinIO and Neon (neon_object_storage_test.go:24–47) and Garage (garage_object_storage_test.go:17–44) already call one cycle in backend/internal/modules/storages/internal/providers. It verifies both reads and checks leftovers (object_storage_file_cycle_test.go:30–66). Release CI requires only Neon's exact child result (.github/workflows/ci-release.yml:31–34,282–289).

## Goals / Non-Goals

Require the same release evidence for all five targets. Preserve the weekly jobs and the provider boundary in backend/AGENTS.md and docs/architecture.md:203–235.

## Decisions

Extend the shared cycle from 06. Before deleting, use its independent paginated inventory against the full endpoint to find the 1 KiB object, 20 MiB stream's manifest and numbered data objects (s3/upload.go:143–171). A wrong prefix could otherwise look empty. Keep the SHA-256 and length checks, both preflights, cancellation after a confirmed part, and absence checks before teardown. Enforce the same diagnostic rule on all five targets. Check the entire prefix again after isolated probe and failure cleanup.

Use the overlapping MinIO child (neon_object_storage_test.go:50–78) as its required cycle. Both runs exercise the full lifecycle with distinct prefixes, independent failure records and final inventories. Remove the duplicate standalone success case at lines 40–48.

Add all five exact package and child pairs to the existing storage group declaration. The runner already accepts multiple requirements (scripts/ci/ci_selection.py:36–48, scripts/testing/backend_runs.py:104–111). Reuse its native serial race run. Additional jobs would repeat the package. Keep weekly jobs isolated and independent of release results.

Supply the five settings per service from 06 and both new required flags alongside Neon only in the storage group's Go test step. Keep example entries commented so mise preserves CI values (docs/testing.md:299–300). Use separate test buckets. Preserve Neon's existing abandoned-prefix sweep.

## Risks / Trade-offs

The paired R2 errors from 04 cannot prove absence. A bucket with inaccessible history can block release. Report the failing operation, preserve the verdict and never bypass cleanup checks. The storage API can verify logical absence only. It cannot certify erasure of physical media.

## Migration Plan

Archive 06 first. During development require both live cycles once with dedicated local credentials. Record each result in tests.md without secrets. Leave verification open and the release gate inactive until both prove removal. Configure the corresponding repository secrets before rollout. Rolling back 07 restores weekly-only coverage for these two services.
