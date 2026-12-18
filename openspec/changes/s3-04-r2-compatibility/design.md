# Design

## Context

R2 returned an upload ID but rejected the version read with 501. [Cloudflare](https://developers.cloudflare.com/r2/api/s3/api/) lists GetBucketVersioning as unsupported. The provider rejects missing IDs unless it confirms unversioned storage (s3/connection_probe.go:103–136). Neon already runs a real cycle (neon_object_storage_test.go:24–37 in backend/internal/modules/storages/internal/providers).

## Goals / Non-Goals

Prove the full R2 file lifecycle without granting deletion rights from a probe or depending on diagnostics from 05.

## Decisions

Check requested protection first. For each ordinary write try its ID. Only a missing ID or structured 501 NotImplemented on that read permits checking bucket history for a key read. Confirmed enabled or suspended versioning rules it out. Denied inspection leaves history unknown. Denied object reads fail. Preserve literal `null` handling. Never replay a write.

Verify bytes and per-write ownership on every read. Require exactly one matching X-Amz-Version-Id for immutable reads because gateways can ignore versionId. Mismatches fail without fallback. Pass only verified immutable versions to removal, respecting the missing-ID guard (s3/connection_probe.go:35–72).

Reuse region discovery (s3/bucket.go:77–91, s3/region.go:114–164). [R2 accepts us-east-1 for signing](https://developers.cloudflare.com/r2/api/s3/api/#bucket-region) and [returns auto for GetBucketLocation](https://developers.cloudflare.com/r2/platform/release-notes/#2022-05-16). Keep explicit regions and the Garage and Neon boundaries (s3/inventory.go:76–105,146).

Use the [R2 object deletion contract](https://developers.cloudflare.com/r2/objects/delete-objects/) and [complete, strongly consistent listing](https://developers.cloudflare.com/r2/reference/consistency/) as the authority for logical removal. R2 documents irreversible deletion, lists all objects and [does not implement enabling S3 versioning](https://developers.cloudflare.com/r2/api/s3/api/). This service-specific guarantee cannot be inferred from ordinary S3 listings.

Require the verified endpoint and exact error pair in the cleanup spec. Confirm a single signed `auto` location for the same bucket at the start of preflight and each cleanup attempt, then after the final listing. Never reuse the signing cache as evidence. Location confirms identity and says nothing about version history, so recheck only version mode per key (s3/file_deletion.go:157–169). Keep complete ListObjectsV2 and ListMultipartUploads scans of the exact prefix, restart checks and mandatory version discovery. Reject changed evidence, denials, malformed replies and unrelated errors.

Let R2 enforce [bucket locks](https://developers.cloudflare.com/r2/buckets/bucket-locks/#notes) on deletion. Probing would add a write request per object at preflight and again during cleanup. For an ordinary delete on verified R2, treat a structured 409 ObjectLockedByBucketPolicy as a definitive refusal. Reuse the refusal path to return an error and restart discovery on retry (s3/file_deletion.go:194–209). An ambiguous result would require version discovery that R2 cannot provide (s3/deletion_checkpoint.go:66–70). Keep that safeguard for all ambiguous responses and marker or version evidence.

Run `TestR2ObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2` with Neon's settings validation and cycle (object_storage_file_cycle_test.go:30–66). Check the HTTPS account endpoint before sending credentials. Leave the provider region blank and set the independent client to `auto`. Add both deletion preflights. Independently confirm the R2 evidence and list both files before deletion, then verify absence after deletion and cancellation. Reuse paginated listings at the full endpoint. Stop before deletion or teardown if history appears or unversioned status is uncertain.

Keep probes under a separate subprefix. Check decoded keys against the unique prefix, remove owned keys individually, abort only owned uploads and recheck the prefix (object_storage_run_test.go:142–211). Keep Neon's sweep. Use bucket expiry for killed R2 runs. Follow backend/AGENTS.md and docs/architecture.md:203–235,326–343.

## Risks / Trade-offs

Catalog removal commits before remote deletion (docs/architecture.md:208–212). A native lock can leave even a fully locked backup unavailable for restore through Databasus. If only some parts are locked, earlier deletes can make the remaining data unusable.

The paired errors alone leave cleanup pending. If R2 changes its irreversible deletion or listing guarantees, withdraw this exception. No logical inventory proves physical erasure. Report failures without raw responses. A skip leaves live region discovery and compatibility unverified.

## Migration Plan

Document a dedicated non-production bucket, scoped S3 credentials, rotation and lifecycle expiry. Leave release enforcement to 07. Retry pending work at its original destination.
