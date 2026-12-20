# Design

## Context

At the [change baseline](proposal.md#impact), in `backend/internal/modules/storages/internal/providers/`, `object_storage_file_cycle_test.go:30–96` removes probes before inspection, `object_storage_run_test.go:150–215` ignores history and `object_storage_target_test.go:40–64` drops endpoint paths. Only Neon is mandatory in `.github/workflows/ci-release.yml:31–34,282–289`.

## Goals / Non-Goals

Exercise the production provider and verify its effects independently. Keep scheduling in the file store per backend/AGENTS.md and docs/architecture.md:203–225. Tests never change bucket policy or bypass protection.

## Decisions

### One shared cycle

Use the [06.01 clients](../2026-12-20-s3-06-01-cloud-compatibility/design.md) for all managed targets. A single shared flag controls all configured services. Run the same assertions on both AWS buckets after verifying versioning independently. The [bucket prerequisites](../2026-12-20-s3-06-cloud-checks/design.md#prepare-buckets-first) apply before any writes.

Confirm versioning is off on the Supabase test bucket during setup. Its [S3 API](https://supabase.com/docs/guides/storage/s3/compatibility) can return an ordinary listing for a version request. Use object and upload listings for the test inventory and manual cleanup. Compare decoded keys and prefixes exactly, accounting for decoding already performed by the SDK. Run the provider's standard read-only deletion preflight (`s3/inventory_scan.go:22–45`) before TestConnection. A failed preflight blocks writes and cleanup. Keep production deletion checks unchanged.

Reuse the history check from the complete backup inventory before the first deletion. Check again between deletions. R2 always repeats both queries immediately before each deletion.

Inspect every page before teardown. Match one current version per expected key on versioned targets. Apply [existing exceptions](../../../specs/storage-file-cleanup/spec.md) for Garage, Neon and R2. R2's paired errors alone cannot prove absence. Stop removal on uncertain history. Clean owned keys individually or eligible versions before markers. Abort only matching uploads. Leave deliberately hidden MinIO fixtures to container disposal.

Use `databasus_e2e_<random-id>/` for ordinary runs. Remove the timestamp and Neon Object Storage sweep (`object_storage_run_test.go:42–55,93–149`). Age cannot prove a run stopped. Follow the Supabase manual recovery procedure for interrupted runs. Keep Neon database cleanup unchanged.

Report unexpected objects, versions, markers and uploads before removal so cleanup cannot hide a failed operation. Use the complete independent inventory after cancellation to start cleanup immediately for that run. Nothing writes between these steps. Return on confirmed emptiness. Inspect afresh for interrupted runs, incomplete inventories and R2 teardown (`object_storage_run_test.go:57–71`). A fresh listing cannot clear an earlier failure or a block on removal. Re-list after removal or abort and report any remainder.

## Risks / Trade-offs

A killed run may leave files. Manual cleanup requires a known stopped prefix. Automatic disposal after retention expires is outside this series.

## Migration Plan

Remove both service-specific S3 flags without aliases. Run the [final verification](../2026-12-20-s3-06-cloud-checks/tests.md#development-verification) with all four parts before enabling the release workflow. The new child names require the corresponding workflow changes.
