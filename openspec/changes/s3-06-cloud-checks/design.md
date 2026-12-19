# Design

## Context

In `backend/internal/modules/storages/internal/providers/`, `object_storage_file_cycle_test.go:30–96` removes probes before inspection, `object_storage_run_test.go:150–215` ignores history and `object_storage_target_test.go:40–64` drops endpoint paths. Only Neon is mandatory in `.github/workflows/ci-release.yml:31–34,282–289`.

## Goals / Non-Goals

Exercise the production provider and verify its effects independently. Keep scheduling in the file store per backend/AGENTS.md and docs/architecture.md:203–225. Tests never change bucket policy or bypass protection.

## Decisions

### Prepare buckets first

Share dedicated private buckets between local runs and CI. Scope metadata, inventory, file, multipart and protection permissions to the [scenarios](tests.md#scenario-matrix). Keep administrative credentials separate.

- Use disposable [Garage](https://garagehq.deuxfleurs.fr/documentation/reference-manual/s3-compatibility/) and [MinIO](https://docs.min.io/aistor/administration/object-locking-and-immutability/) containers. Isolate MinIO lock checks in a separate bucket.
- Enable [Object Lock on B2](https://www.backblaze.com/docs/en/cloud-storage-enable-object-lock-with-the-s3-compatible-api). B2 [keeps versions](https://www.backblaze.com/docs/cloud-storage-s3-compatible-api-bucket-versions).
- Limit the one-day [R2 bucket lock](https://developers.cloudflare.com/r2/buckets/bucket-locks/) to `databasus_locked/`. A bucket-wide rule would also retain ordinary probes.
- Use dedicated projects for [Neon](https://neon.com/docs/storage/s3-compatibility) and Supabase. Leave versioning and locks off. A stored lock configuration alone cannot prove enforcement on Neon.
- Use an unversioned [UpCloud bucket](https://upcloud.com/docs/guides/connecting-to-an-object-storage-instance-s3cmd/) because [Object Lock](https://upcloud.com/docs/products/managed-object-storage/object-locking/) requires separate beta access.

Share the regional endpoint and credentials between the AWS [Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) bucket (`TEST_AWS_S3_BUCKET`) and the plain bucket (`TEST_AWS_S3_PLAIN_BUCKET`). Grant file and inventory access to both and retention writes only to the versioned bucket. A second bucket is necessary because [suspending versioning preserves history](https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html). Check the plain bucket's versioning status before the connection probe. Keep the two buckets fixed so parallel runs never change each other's settings.

Enable Object Lock without default retention. Defaults can retain probes and prevent explicit protection (`s3/object_lock.go:41–68`). Keep `databasus_e2e_` unlocked. Expire protected test objects after retention, including noncurrent versions and markers where supported. Configure stale upload expiry where supported except on Neon and Supabase.

### One shared cycle

Drive all six clouds from one table of settings, routing, inventory and lock capabilities. Check shared flag parsing once and parameterize the service-specific cases. Reuse `decideObjectStorageRun` and the existing cycle. Validate HTTPS hosts, region and exact paths before signing. Require port 443, reject userinfo, query, fragments, redirects and lookalikes. Use regional AWS and B2 endpoints. Discover the region for R2 and UpCloud. Reject UpCloud IAM and STS endpoints. Preserve the [Supabase base path](https://supabase.com/docs/guides/storage/s3/authentication) in both clients.

Share the settings decision across test packages. The R2 restart case in `backend/internal/modules/storages/s3_compliance_test.go:620–657` reads the environment independently. Pass only validated settings to storage creation and keep its existing restart assertions. CI credentials stay confined to the provider group.

Confirm versioning is off on the Supabase test bucket during setup. Its [S3 API](https://supabase.com/docs/guides/storage/s3/compatibility) can return an ordinary listing for a version request. Use object and upload listings for the test inventory and manual cleanup. Compare decoded keys and prefixes exactly, accounting for decoding already performed by the SDK. Run the provider's standard read-only deletion preflight (`s3/inventory_scan.go:22–45`) before TestConnection. A failed preflight blocks writes and cleanup. Keep production deletion checks unchanged.

Inspect every page before teardown. Match one current version per expected key on versioned targets. Apply [existing exceptions](../../specs/storage-file-cleanup/spec.md) for Garage, Neon and R2. R2's paired errors alone cannot prove absence. Stop removal on uncertain history. Clean owned keys individually or eligible versions before markers. Abort only matching uploads. Leave deliberately hidden MinIO fixtures to container disposal.

Use `databasus_e2e_<random-id>/` for ordinary runs. Remove the timestamp and Neon Object Storage sweep (`object_storage_run_test.go:42–55,93–149`). Age cannot prove a run stopped. Follow the Supabase manual recovery procedure for interrupted runs. Keep Neon database cleanup unchanged.

Report unexpected objects, versions, markers and uploads before removal so cleanup cannot hide a failed operation. Use the complete independent inventory after cancellation to start cleanup immediately for that run. Nothing writes between these steps. Return on confirmed emptiness. Inspect afresh for interrupted runs, incomplete inventories and R2 teardown (`object_storage_run_test.go:57–71`). A fresh listing cannot clear an earlier failure or a block on removal. Re-list after removal or abort and report any remainder.

### Protection and retries

Use one small backup per protected prefix under `databasus_locked/<unique-run>/`. On Object Lock buckets, verify COMPLIANCE by version. Return a distinct sentinel from `s3/errors.go` only for a verified future deadline (`s3/version_protection.go:55–62`). Match it with `errors.Is` on both preflight and deletion. Intact bytes alone cannot distinguish retention from a permission failure.

For R2, save an ordinary file under the locked prefix with `ObjectLockDays` unset and `HasRequestedLock` false. Requesting S3 retention would force version inspection before deletion (`s3/inventory_scan.go:69–71`). Only the provider's [native refusal](https://developers.cloudflare.com/r2/buckets/bucket-locks/) on that key counts.

A one-day lock outlives CI. Reuse the worker and MinIO restart tests and the R2 HTTP fixture for partial deletion and resumption. The separate local restart check with R2 credentials verifies that cleanup stays pending.

Prefer the independent client's SDK retry policy for safe transient failures. Use exponential backoff with jitter and cap attempts at three per request within the deadline. Disable SDK retries for unsafe operations. If a custom policy is necessary, use one retry loop to avoid multiplying attempts. Never rerun assertions or provider calls. Preserve [production upload rules](../../specs/storages/spec.md#requirement-s3-and-azure-blob-uploads-outlast-temporary-provider-refusals), including ten repeats beyond SDK retries, probe and completion limits and no replay of uncertain protected writes.

## Risks / Trade-offs

- [Supabase keys](https://supabase.com/docs/guides/storage/s3/authentication) reach the whole project. Keep production data out of the test project.
- A killed run can leave objects without a local record. Confirm the stopped run's exact prefix and decoded keys before removing objects individually or aborting matching uploads. Re-list both. Stop on uncertainty.
- Retained objects incur storage costs. Verify lifecycle expiry separately from Databasus deletion.

## Migration Plan

Remove both per-service S3 flags from settings, examples, documentation and CI. The shared flag applies to all cloud cycles together. Keep the logical Neon database flag separate. Comment example settings so they cannot overwrite injected values.

After the live pass, install repository secrets before enabling release CI for all nine targets. Reuse the serial group's required package and child pairs (`scripts/ci/ci_selection.py:36–48`, `scripts/testing/backend_runs.py:104–111`). Roll back workflow and tests together and leave expiry rules in place.
