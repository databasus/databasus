# Design

## Context

R2 rejected a probe version read with 501. The provider also rejects missing IDs unless it confirms unversioned storage (s3/connection_probe.go:103–136 under backend/internal/modules/storages/internal/providers).

## Goals / Non-Goals

Keep verification separate from permission to delete. Follow backend/AGENTS.md and docs/architecture.md:203–222.

## Decisions

Check requested protection first. For each probe, try its ID and apply the fallback in the storages spec. Compare ownership even on version reads because a gateway can ignore the ID. Pass only verified immutable versions to removal. Preserve the missing-ID guard and literal `null` handling (s3/connection_probe.go:35–72).

Recognize R2 alongside Garage and Neon (s3/inventory.go:76–105). On the verified account endpoint, accept the observed structured `400 InvalidArgument` naming `X-Amz-Algorithm` from GetBucketVersioning. [R2 lacks S3 versioning controls](https://developers.cloudflare.com/r2/api/s3/api/), documents [irreversible deletion](https://developers.cloudflare.com/r2/objects/delete-objects/) and [strongly consistent listings](https://developers.cloudflare.com/r2/reference/consistency/). Those guarantees justify ordinary inventory. Neither a second unsupported operation nor the signing region proves absence of history. Keep normal region discovery and explicit overrides (s3/region.go:114–164).

Reuse ordinary scans and per-key checks. Treat [native lock refusals](https://developers.cloudflare.com/r2/buckets/bucket-locks/#notes) like denied deletes (s3/file_deletion.go:157–209). An ambiguous outcome still requires version discovery (s3/deletion_checkpoint.go:64–70).

Extend Neon's shared cycle (object_storage_file_cycle_test.go:30–66). List both files independently on every target so a wrong prefix cannot pass. For 07, keep the exact child name `TestR2ObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2`. Use a blank provider region and `auto` for the independent R2 client. Isolate probes under `probe/` and check decoded keys against the run prefix before cleanup (object_storage_run_test.go:142–211). Keep Neon's sweep. Use bucket expiry for interrupted R2 runs.

## Risks / Trade-offs

A future change to R2 history semantics could escape detection. Withdraw the exception if its guarantees change. A native lock can leave a partially deleted backup unavailable for restore after catalog removal. Retry at the original destination.

## Migration Plan

Document dedicated test credentials, rotation and expiry. Rollback restores conservative S3 checks. Leave unconfirmed work pending.
