# Design

## Context

After 04-01, both connection probes can pass without confirming a version. Backup preflight and cleanup still need their own evidence (backend/internal/modules/storages/internal/providers/s3/inventory_scan.go:20–84). On real R2, header authentication returned 403 for bucket versioning. Query authentication returned 400 `InvalidArgument` naming `X-Amz-Algorithm`. Including `x-id` produced a different error.

## Goals / Non-Goals

Keep verification separate from permission to delete. Follow backend/AGENTS.md and docs/architecture.md:203–222.

## Decisions

Use the existing SDK signer for a short-lived query-signed GetBucketVersioning request only at a verified R2 account endpoint. Keep the client's TLS and redirect policy. Omit `x-id` and never expose the signed URL or response body. Apply the exception alongside Garage and Neon (s3/inventory.go:76–105) only for the observed structured rejection. [R2 lacks S3 versioning controls](https://developers.cloudflare.com/r2/api/s3/api/), documents [irreversible deletion](https://developers.cloudflare.com/r2/objects/delete-objects/) and [strongly consistent listings](https://developers.cloudflare.com/r2/reference/consistency/). Those guarantees justify ordinary inventory. Neither a second unsupported operation nor the signing region proves absence of history. Keep normal region discovery and explicit overrides (s3/region.go:114–164).

Use the original write's protection request for R2 eligibility. Registration persists `requires_lock` but the destination lookup omits it (internal/files/file_destination_repository.go:16–57). Return it separately from address identity and carry it into preflight and queued cleanup (deletion_check.go:75–99, deletion_job.go:215–229). Use the write's own settings for immediate cleanup. Current settings can change and a failed write may have no deadline. Keep destination matching and all required version scans intact.

Reuse ordinary scans and per-key checks. Route confirmed [native lock refusals](https://developers.cloudflare.com/r2/buckets/bucket-locks/#notes) through the existing denied-delete retry path (s3/file_deletion.go:157–209). The pending request already survives restarts. An ambiguous outcome still requires version discovery (s3/deletion_checkpoint.go:64–70).

Share the run, skip and failure checks in neon_object_storage_settings_test.go:49–149. Neon requires a region. R2 validates the account endpoint before sending credentials, leaves the provider region blank and uses `auto` for the independent client.

Extend the shared cycle (object_storage_file_cycle_test.go:30–66). Check both files independently before deletion so a wrong prefix cannot pass. For 07, keep the exact child name `TestR2ObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2`.

Use one sequential cleanup for unversioned test targets (object_storage_run_test.go:143–195). These runs own few keys. Replace the goroutine, channel and batch request with a listing iterator and individual deletes. Check each decoded key against the selected prefix, abort only matching uploads and report listing and removal errors. Only the test harness may remove replaceable probes under its isolated `probe/` prefix.

Independently check R2 versioning and history before any test removal, after deletion and cancellation, and at teardown. Stop all further removal on a marker, history or inconclusive evidence. Keep Neon's sweep. For interrupted R2 runs, use bucket lifecycle rules for object expiry and unfinished uploads.

## Risks / Trade-offs

A future change to R2 history semantics could escape detection. Withdraw the exception if its guarantees change. A native lock can leave a partially deleted backup unavailable for restore after catalog removal. Retry at the original destination.

## Migration Plan

Document dedicated test credentials, rotation and expiry. Rollback restores conservative S3 checks. Leave unconfirmed work pending.
