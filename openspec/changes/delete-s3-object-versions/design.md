# Design

## Context

`backend/internal/modules/storages/internal/providers/s3/bucket.go:242` discovers keys and unfinished uploads. The batch at line 847 sets only the key. An interrupted write also removes keys directly at line 532. A probe uses a shared name and a best-effort delete at lines 297 and 470. The worker releases the obligation on nil at `backend/internal/modules/storages/internal/files/deletion_job.go:123`. The assertions at `backend/internal/modules/storages/internal/providers/s3/provider_test.go:154` can pass when a marker hides all the bytes.

## Goals / Non-Goals

Keep version handling inside the S3 provider under `backend/AGENTS.md`. Preserve the ownership and retry boundaries in `docs/architecture.md:323`. Do not add a cleanup service, a global history scan or bucket administration.

## Decisions

### Select the operation from provider evidence

Use the existing MinIO client. [AWS DeleteObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObject.html) distinguishes never-versioned, enabled and suspended buckets. A valid never-versioned response permits ordinary deletion. Enabled or suspended requires version-aware removal, including the literal version ID `null`. If bucket inspection is unavailable, a valid [ListObjectVersions](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectVersions.html) response with version IDs also enables that path. A complete valid version listing with no matching entries plus an empty matching multipart inventory also proves absence without bucket inspection, including after a crash. Validate the response shape, pagination and completeness. An ordinary list returned for an ignored query is insufficient.

For services without version operations, use ordinary deletion only with positive evidence of an unversioned service, such as a documented unversioned endpoint with a matching capability response. Exercise the supported unversioned fixtures, including Neon and Garage. A 403, timeout, malformed success or unsupported operation alone proves nothing. Keep an ambiguous request pending. Assuming every endpoint implements bucket inspection would strand compatible services. Assuming every error means disabled could hide data permanently. Recheck capability on each cleanup attempt.

### Bound discovery by ownership

Use one prefix per immutable file name and filter exact base, manifest and valid part names using the existing grammar at `bucket.go:313`. Never follow a foreign manifest key. Find chunks even when the manifest is absent, hidden or corrupt. Keep legacy `.metadata` outside the set. Persist three phases for each pending file. First scan all pages and verify protection of every owned version before any committed deletion, including on cancellation. Save only owned key and version identifiers, protection results and the next key and version continuation markers. Defer the whole file on any lock, hold or uncertainty. Second, consume the cleared inventory in batches of at most 1,000. Third, perform a fresh complete verification of versions, markers and unfinished uploads. Abort only matching incomplete uploads. Rediscover any residue before further deletion.

Persist the cursor after each complete page, even a page of unrelated keys. Use provider pagination for each inventory, including multipart key and upload-ID markers. Do not mutate a listing while scanning it. Stop before the 30-second budget at `bucket.go:37` and resume at the next page or outstanding batch. Use a storage-owned checkpoint keyed by obligation ID, destination identity and scan cycle. Each write requires the current claim generation. A fresh claim reuses verified progress, never a partial page. Invalidate progress on changed ownership, invalidated cursor or a new inspection cycle. Never skip to completion after an error. Cancellation can attempt this inline only when the complete protection check fits. Otherwise leave the work to durable cleanup. A prefix-wide purge could remove a neighboring backup.

### Prove the result

Check every batch outcome, then enumerate again including incomplete uploads. [DeleteObjects](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObjects.html) permits mixed outcomes. The pinned MinIO client filters some per-item errors including InvalidArgument in `api-remove.go:283`. A successful status or a failed ordinary GET cannot establish absence. Return a sanitized error on any uncertainty. No bypass and no key-only retry. On cancellation immediately abort the active multipart upload and attempt the same version-aware cleanup under a bounded detached context. Direct provider callers rely on immediate cleanup. The file store retains its durable retry for any leftovers. Never fall back to a blind key delete. A connection probe is outside the backup queue. Generate a fresh random probe key under the configured prefix before every write, including when versioning is suspended. A shared key is unsafe because both unversioned overwrites and the reusable null version can replace the prior probe. Remove only the returned version of that unique key, using the literal null ID for a suspended bucket when returned. Use ordinary deletion only for a confirmed unversioned key. Leave the probe alone on uncertainty. Never purge previous probes.

## Risks / Trade-offs

- Extra requests and very long histories can exceed a single timeout. Keep bounded work and make progress across attempts. Test a partial batch and a restart.
- Changing versioning during cleanup can race an unversioned request. Recheck the result, handle an unexpected marker as pending and rediscover versions.
- Permanent removal changes recovery expectations. Document the loss of historical rollback and least privilege before rollout.

## Migration Plan

Create the inventory checkpoint schema with Goose independently of the companion migrations. Never deploy it alone. Ship all three changes in one build. Before the first worker pass, require the destination binding in `add-s3-compliance-lock` and protection checks in `respect-backup-object-lock`. Check the original endpoint, bucket and prefix against the settings used for cleanup before any provider call. Preserve mismatched obligations. A replacement's empty inventory cannot prove absence. Legacy requests use the migration-time address. A switch before upgrade can leave data in the old bucket and target matching versions in its replacement. Before upgrade review queued removals and grant the necessary scoped permissions, including `s3:GetObjectVersion`, protection inspection rights, `s3:ListBucketVersions`, `s3:DeleteObjectVersion` and bucket inspection where used. Preserve ordinary list, read, delete and multipart cleanup rights. Never grant a bypass for this purpose. Existing obligations resume on restart. Use a compatible forward repair after the combined migration. Deleted data cannot be recovered by changing the build.
