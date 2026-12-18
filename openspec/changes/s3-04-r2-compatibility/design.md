# Design

## Context

R2 returned an upload ID but rejected the version read with 501. [Cloudflare](https://developers.cloudflare.com/r2/api/s3/api/) lists GetBucketVersioning as unsupported. The provider rejects missing IDs unless it confirms unversioned storage (s3/connection_probe.go:103–136). Neon already runs a real cycle (neon_object_storage_test.go:24–37 in backend/internal/modules/storages/internal/providers).

## Goals / Non-Goals

Prove the full R2 file lifecycle without granting deletion rights from a probe or depending on diagnostics from 05.

## Decisions

Check requested protection first. For each ordinary write try its ID. Only a missing ID or structured 501 NotImplemented on that read permits checking bucket history for a key read. Enabled or suspended versioning rules it out. Denied inspection leaves history unknown. Denied object reads fail. Preserve literal `null` handling. Never replay a write.

Verify bytes and per-write ownership on every read. Require exactly one matching X-Amz-Version-Id for immutable reads because gateways can ignore versionId. Mismatches fail without fallback. Pass only verified immutable versions to removal, respecting the missing-ID guard (s3/connection_probe.go:35–72).

Preserve Garage and Neon boundaries (s3/inspection.go:74–81, s3/inventory.go:76–105). Apply the R2 signing default from the cleanup spec before region discovery (s3/bucket.go:77–91). Require an empty or root path for both Neon exceptions.

Use the [R2 object deletion contract](https://developers.cloudflare.com/r2/objects/delete-objects/) and [complete, strongly consistent listing](https://developers.cloudflare.com/r2/reference/consistency/) as the authority for logical removal. R2 documents irreversible deletion, lists all objects and [does not implement enabling S3 versioning](https://developers.cloudflare.com/r2/api/s3/api/). This service-specific guarantee cannot be inferred from ordinary S3 listings.

Only for the verified account endpoint and exact error pair in the cleanup spec, corroborate the service contract with a fresh signed [GetBucketLocation](https://developers.cloudflare.com/r2/platform/release-notes/#2022-05-16) returning a single `auto` for this bucket. This confirms service identity, never version state by itself. Require complete ListObjectsV2 and ListMultipartUploads for the exact prefix before clearance. Reuse discovery, restart rechecks and final fresh inventory. At each per-key confirmation refresh only bucket location and version mode (s3/file_deletion.go:157–169). Reconfirm both after the final listing. Never cache this decision, override mandatory version discovery or reinterpret 403, malformed replies, different parameters or other errors.

[R2 bucket locks](https://developers.cloudflare.com/r2/buckets/bucket-locks/) apply independently of S3 versioning. Check every committed key on verified R2 in both catalog preflight and worker clearance, including ordinary mode (s3/inventory_scan.go:21–44, s3/version_protection.go:15–26). Use the existing deadline. [R2 conditional writes](https://developers.cloudflare.com/r2/api/s3/conditional-operations/) check locks first. Send a signed empty PutObject with exactly one weak `If-Match: W/"databasus"`. Strong comparison can never match a weak tag, and a missing key also fails. Refuse dispatch without this signed condition or outside the verified R2 destination. Never redirect, retry or issue an unconditional write. Only structured 412 PreconditionFailed clears the lock check. A 409 ObjectLockedByBucketPolicy blocks it. Treat every other outcome as unknown. Do not apply this check to connection probes or use it to bypass required version or protection checks.

Require `TestR2ObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2` alongside Neon. Validate the dedicated HTTPS account endpoint before sending keys. Reuse Neon's validation for the four R2 settings. Leave the provider region empty and set the independent client to `auto`. Reuse the file cycle (object_storage_file_cycle_test.go:30–66). Extend it with both deletion preflights. Keep probes under a separate subprefix and clean them separately from backups. Use the full endpoint for independent paginated checks and teardown (object_storage_target_test.go:40–64, object_storage_run_test.go:142–211). Independently repeat bucket confirmation and both listings, checking that the saved files are visible before deletion. Outside the R2 contract current keys can hide versions. Require complete version and marker listings unless independently confirmed unversioned and listing is unsupported. Validate decoded keys under the exact fresh prefix, remove owned ordinary keys individually, remove versions before markers and abort only owned upload IDs. Recheck after cleanup. Preserve Neon's abandoned-prefix sweep. Use bucket expiry for killed R2 runs.

Extend the existing required results (.github/workflows/ci-release.yml:32–34,282–289). Require both exact children and successful uncached race execution. A passing parent can hide a skip. Follow backend/AGENTS.md and docs/architecture.md:203–235,326–343.

## Risks / Trade-offs

The paired errors alone leave cleanup pending. If R2 changes its irreversible deletion or listing guarantees, withdraw this exception. No logical inventory proves physical erasure. Per-object lock checks require write permission and can exhaust the shared deadline. Uncertainty preserves restore access. An outage, missing secret or unconfirmed removal blocks release. Report the failing stage without raw responses. A local skip provides no R2 evidence.

## Migration Plan

Document a dedicated non-production bucket, scoped S3 credentials, rotation and lifecycle expiry. Configure repository secrets before rollout. Rollback removes the R2 requirement and region default. Retry pending work at its original destination.
