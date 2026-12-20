# Design

## Context

At the [change baseline](proposal.md#impact), in `backend/internal/modules/storages/internal/providers/`, `object_storage_file_cycle_test.go:30–96` removes probes before inspection, `object_storage_run_test.go:150–215` ignores history and `object_storage_target_test.go:40–64` drops endpoint paths. Only Neon is mandatory in `.github/workflows/ci-release.yml:31–34,282–289`.

## Goals / Non-Goals

Exercise the production provider and verify its effects independently. Keep scheduling in the file store per backend/AGENTS.md and docs/architecture.md:203–225. Tests never change bucket policy or bypass protection.

## Decisions

### Prepare buckets first

Share dedicated private buckets between local runs and CI. Scope metadata, inventory, file, multipart and protection permissions to the [scenarios](tests.md#scenario-matrix). Keep administrative credentials separate.

- Use disposable [Garage](https://garagehq.deuxfleurs.fr/documentation/reference-manual/s3-compatibility/) and [MinIO](https://docs.min.io/aistor/administration/object-locking-and-immutability/) containers. Isolate MinIO lock checks in a separate bucket.
- Enable [Object Lock on B2](https://www.backblaze.com/docs/en/cloud-storage-enable-object-lock-with-the-s3-compatible-api). B2 [keeps versions](https://www.backblaze.com/docs/cloud-storage-s3-compatible-api-bucket-versions).
- Use an unversioned R2 bucket. Limit the one-day [R2 bucket lock](https://developers.cloudflare.com/r2/buckets/bucket-locks/) to `databasus_locked/`. A bucket-wide rule would also retain ordinary probes.
- Use dedicated projects for [Neon](https://neon.com/docs/storage/s3-compatibility) and Supabase. Leave versioning and locks off. A stored lock configuration alone cannot prove enforcement on Neon.
- Use an unversioned [UpCloud bucket](https://upcloud.com/docs/guides/connecting-to-an-object-storage-instance-s3cmd/) because [Object Lock](https://upcloud.com/docs/products/managed-object-storage/object-locking/) requires separate beta access.

Share the regional endpoint and credentials between the AWS [Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) bucket (`TEST_AWS_S3_BUCKET`) and the plain bucket (`TEST_AWS_S3_PLAIN_BUCKET`). Grant file and inventory access to both and retention writes only to the versioned bucket. A second bucket is necessary because [suspending versioning preserves history](https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html). Check the plain bucket's versioning status before the connection probe. Keep the two buckets fixed so parallel runs never change each other's settings.

Enable Object Lock without default retention. Defaults can retain probes and prevent explicit protection (`s3/object_lock.go:41–68`). Keep `databasus_e2e_` unlocked.

### Release evidence

Use the [06.01 inspection rules](../2026-12-20-s3-06-01-cloud-compatibility/design.md) and [06.02 file cycle](../2026-12-20-s3-06-02-cloud-cycles/design.md). A passing parent cannot show that each child ran. Require each package and child pair, plus a successful process exit. Exercise the real Go runner so a simulated event stream cannot hide process failures.

## Risks / Trade-offs

- [Supabase keys](https://supabase.com/docs/guides/storage/s3/authentication) reach the whole project. Keep production data out of the test project.
- A killed run can leave objects without a local record. Confirm the stopped run's exact prefix and decoded keys before removing objects individually or aborting matching uploads. Re-list both. Stop on uncertainty.
- Retained objects incur storage costs. Automatic disposal by the cloud after retention ends is outside this change. Databasus must still defer cleanup and resume it once protection ends.

## Migration Plan

Remove both per-service S3 flags from settings, examples, documentation and CI. The shared flag applies to all cloud cycles together. Keep the logical Neon database flag separate. Comment example settings so they cannot overwrite injected values.

After the live pass, install repository secrets before enabling release CI for all nine targets. Reuse the serial group's required package and child pairs (`scripts/ci/ci_selection.py:36–48`, `scripts/testing/backend_runs.py:104–111`). Roll back workflow and tests together.
