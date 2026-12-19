# Design

## Context

In `backend/internal/modules/storages/internal/providers/`, `object_storage_file_cycle_test.go:30–96` removes probes before inspection, `object_storage_run_test.go:150–215` ignores history and `object_storage_target_test.go:40–64` drops endpoint paths. Only Neon is mandatory in `.github/workflows/ci-release.yml:31–34,282–289`.

## Goals / Non-Goals

Exercise the production provider and verify its effects independently. Keep scheduling in the file store per backend/AGENTS.md and docs/architecture.md:203–225. Tests never change bucket policy or bypass protection.

## Decisions

### Prepare buckets first

Use dedicated private buckets shared by local and CI runs. Document setup, key rotation and manual cleanup in docs/testing.md. Grant only the metadata, inventory, file, multipart and protection permissions each scenario needs. Keep administrative credentials separate.

| Target | Ordinary cycle | Protection |
|---|---|---|
| [Garage](https://garagehq.deuxfleurs.fr/documentation/reference-manual/s3-compatibility/) | Disposable unversioned container | None |
| [MinIO](https://docs.min.io/aistor/administration/object-locking-and-immutability/) | Disposable unversioned bucket | Second bucket with Object Lock |
| [Backblaze B2](https://www.backblaze.com/docs/cloud-storage-s3-compatible-api-bucket-versions) | Always versioned | [Object Lock](https://www.backblaze.com/docs/en/cloud-storage-enable-object-lock-with-the-s3-compatible-api) |
| [Cloudflare R2](https://developers.cloudflare.com/r2/buckets/bucket-locks/) | Unversioned, discover region | One-day rule only on `databasus_locked/` |
| [Supabase Storage](https://supabase.com/docs/guides/storage/s3/compatibility) | Dedicated project with versioning off on the test bucket | None |
| [Neon Object Storage](https://neon.com/docs/storage/s3-compatibility) | Dedicated project without versioning or locks | Stored configuration cannot prove enforcement |
| [UpCloud Managed Object Storage](https://upcloud.com/docs/guides/connecting-to-an-object-storage-instance-s3cmd/) | Dedicated unversioned bucket, discover region | [Object Lock](https://upcloud.com/docs/products/managed-object-storage/object-locking/) requires separate closed beta access |
| [AWS S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) | Versioned general purpose bucket | Object Lock |

Enable Object Lock without default retention. Defaults can retain probes and prevent explicit protection (`s3/object_lock.go:41–68`). Keep `databasus_e2e_` unlocked. Expire protected test objects after retention, including noncurrent versions and markers where supported. Configure stale upload expiry where supported except on Neon and Supabase.

### One shared cycle

Use one cloud table for settings, routing, inventory and lock capabilities. Reuse `decideObjectStorageRun` and the existing cycle. Validate HTTPS hosts, region and exact paths before signing. Require port 443, reject userinfo, query, fragments, redirects and lookalikes. Use regional AWS and B2 endpoints. Use only the UpCloud S3 endpoint with the existing region discovery flow. Its IAM and STS endpoints serve different APIs. Preserve the [Supabase base path](https://supabase.com/docs/guides/storage/s3/authentication) in both clients.

Share the settings decision across test packages. The R2 restart case in `backend/internal/modules/storages/s3_compliance_test.go:620–657` reads the environment independently. Pass only validated settings to storage creation and keep its existing restart assertions. CI credentials stay confined to the provider group.

Treat the dedicated Supabase bucket as unversioned for test inventory and manual cleanup. Run the provider's standard read-only deletion preflight (`s3/inventory_scan.go:22–45`) before TestConnection. A failed preflight blocks writes and cleanup. Keep production deletion checks unchanged.

Inspect every page before teardown. Match one current version per expected key on versioned targets. Apply [existing exceptions](../../specs/storage-file-cleanup/spec.md) for Garage, Neon and R2. R2's paired errors alone cannot prove absence. Stop removal on uncertain history. Clean owned keys individually or eligible versions before markers. Abort only matching uploads. Leave deliberately hidden MinIO fixtures to container disposal.

Use `databasus_e2e_<random-id>/` for ordinary runs. Remove the timestamp and Neon Object Storage sweep (`object_storage_run_test.go:42–55,93–149`). Age cannot prove a run stopped. Follow the Supabase manual recovery procedure for interrupted runs. Keep Neon database cleanup unchanged.

Extend the final R2 inventory check in shared teardown to every ordinary run (`object_storage_run_test.go:57–71`). Each overlapping MinIO run then verifies its own prefix once at teardown. Keep the independent checks before teardown so cleanup cannot hide a failed delete.

### Protection and retries

Use one small backup per protected prefix under `databasus_locked/<unique-run>/`. Verify COMPLIANCE by version. Return a distinct sentinel from `s3/errors.go` only for a verified future deadline (`s3/version_protection.go:55–62`). Match it with `errors.Is` on both preflight and deletion. Intact bytes alone cannot distinguish retention from a permission failure. Keep R2's exact native refusal separate.

A one-day lock outlives CI. Reuse the existing worker, MinIO restart and R2 partial deletion tests for eventual cleanup.

Limit only independent client requests to three attempts including SDK retries. Use exponential backoff with jitter for safe transient failures within the deadline. Never rerun assertions or provider calls. Preserve [production upload rules](../../specs/storages/spec.md#requirement-s3-and-azure-blob-uploads-outlast-temporary-provider-refusals), including ten repeats beyond SDK retries, probe and completion limits and no replay of uncertain protected writes.

## Risks / Trade-offs

- [Supabase keys](https://supabase.com/docs/guides/storage/s3/authentication) reach the whole project. Keep production data out of the test project.
- A killed run can leave objects without a local record. Confirm the stopped run's exact prefix and decoded keys before removing objects individually or aborting matching uploads. Re-list both. Stop on uncertainty.
- Retained objects incur storage costs. Verify lifecycle expiry separately from Databasus deletion.

## Migration Plan

Remove both per-service S3 flags from settings, examples, documentation and CI. The shared flag applies to all cloud cycles together. Keep the logical Neon database flag separate. Comment example settings so they cannot overwrite injected values.

After the live pass, install repository secrets before enabling release CI for all eight targets. Reuse the serial group's required package and child pairs (`scripts/ci/ci_selection.py:36–48`, `scripts/testing/backend_runs.py:104–111`). Roll back workflow and tests together and leave expiry rules in place.
