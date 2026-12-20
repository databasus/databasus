# Design

## Context

At the [change baseline](proposal.md#impact), in `backend/internal/modules/storages/internal/providers/`, `object_storage_file_cycle_test.go:30–96` removes probes before inspection, `object_storage_run_test.go:150–215` ignores history and `object_storage_target_test.go:40–64` drops endpoint paths. Only Neon is mandatory in `.github/workflows/ci-release.yml:31–34,282–289`.

## Goals / Non-Goals

Exercise the production provider and verify its effects independently. Keep scheduling in the file store per backend/AGENTS.md and docs/architecture.md:203–225. Tests never change bucket policy or bypass protection.

## Decisions

### Cloud endpoints

Drive all six clouds from one table of settings, routing, inventory and lock capabilities. Check shared flag parsing once and parameterize the service-specific cases. Use `providertest.GetCloud` to validate settings for the shared cycle and the R2 restart test. Validate HTTPS hosts, region and exact paths before signing. Require port 443, reject userinfo, query, fragments, redirects and lookalikes. Use regional AWS and B2 endpoints. Discover the region for R2 and UpCloud. Reject UpCloud IAM and STS endpoints. Preserve the [Supabase base path](https://supabase.com/docs/guides/storage/s3/authentication) in both clients.

Resolve UpCloud once for both independent clients. The SDK builds the first request before it can retry transport errors from region discovery. Use the same three-attempt read client as the R2 history checks for this lookup. Read the full response within each 15-second attempt. Receiving HTTP 200 alone does not guarantee that the region arrived. Parse the completed XML once so malformed responses fail immediately. Reject denied region lookups before MinIO can assume `us-east-1` on `AccessDenied` (minio-go v7.4.1, `bucket-cache.go:93–106`).

The R2 restart case in `backend/internal/modules/storages/s3_compliance_test.go` validates the shared flag before storage creation. CI credentials stay confined to the provider group.

### Request limits

Use the independent client's SDK retries for transient read failures. Limit cloud reads to three attempts with increasing jittered delays. Allow up to 30 seconds per SDK request through the response body and two minutes for an ordinary inventory. Limit buffered inspection responses to 16 MiB. Read successful GET bodies and retryable HTTP error bodies within the attempt. Otherwise an interrupted error body can stop the SDK before it evaluates the status (minio-go v7.4.1, `api.go:783–787,845–852`). Return authorization failures immediately and never apply the read policy to cleanup mutations. In 06.02 the two presigned R2 history queries use one retrying HTTP client each with a 15-second attempt limit, no logging and no redirects. Both share the one-minute inspection deadline. Send cleanup mutations once. Never rerun assertions or provider calls. Preserve [production upload rules](../../../specs/storages/spec.md#requirement-s3-and-azure-blob-uploads-outlast-temporary-provider-refusals), including ten repeats beyond SDK retries, probe and completion limits and no replay of uncertain protected writes.

The S3 connection check allows 30 seconds for region lookup, both writes, reads and normal cleanup. Failure cleanup can extend that deadline. Aborting a multipart upload and removing the first verified probe each have a separate two-second limit (`s3/connection_probe.go:62,197`). The 10-second budget expired on both R2 and UpCloud during separate runs. Use the same budget for saved settings, drafts and integration tests. Retrying the whole check could repeat a committed write and hide a cleanup failure.

### Compatibility evidence

B2 returned HTTP 404 `ObjectLockConfigurationNotFoundError` for both unset version policies. Accept this response only for an exact regional B2 HTTPS endpoint with certificate verification and consistent error headers. Keep checking both policies. AWS returns the final upload as a marker pair even on a complete page. The independent inspector accepts that pair only when it matches the last entry.

## Risks / Trade-offs

A failed connection can take longer to report. Preserve both bounded failure cleanup attempts. A generic 404 cannot authorize removal.

## Migration Plan

Install the commented settings from `.env.example`. The R2 restart check uses the shared flag first. Apply 06.02 before running the new cloud cycles. See [bucket prerequisites](../2026-12-20-s3-06-cloud-checks/design.md#prepare-buckets-first) before any writes.
