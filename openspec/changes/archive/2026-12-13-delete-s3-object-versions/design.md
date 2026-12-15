# Design

## Context

`backend/internal/modules/storages/internal/providers/s3/bucket.go:242` discovers keys and unfinished uploads. The batch at line 847 sets only the key. An interrupted write also removes keys directly at line 532. A probe uses a shared name and a best-effort delete at lines 297 and 470. The worker releases the obligation on nil at `backend/internal/modules/storages/internal/files/deletion_job.go:123`. The assertions at `backend/internal/modules/storages/internal/providers/s3/provider_test.go:154` can pass when a marker hides all the bytes.

## Goals / Non-Goals

Keep version handling inside the S3 provider under `backend/AGENTS.md`. Preserve the ownership and retry boundaries in `docs/architecture.md:323`. Do not add a cleanup service, a global history scan or bucket administration.

## Decisions

### Select the operation from provider evidence

Recheck capabilities on each attempt. Follow [AWS DeleteObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObject.html) using the existing MinIO client.

- Allow ordinary deletion only for a valid never-versioned bucket response or a documented unversioned service with matching capability evidence. For a verified HTTPS endpoint, accept a 501 NotImplemented response only with the Neon storage hostname or a Garage 2 server identity. [Garage documents its versioning limitation](https://github.com/deuxfleurs-org/garage/blob/main-v2/doc/book/reference-manual/s3-compatibility.md). Unidentified services stay pending.
- For enabled or suspended buckets, delete by version ID, including literal `null`. If inspection fails, a valid [ListObjectVersions](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectVersions.html) response with version IDs also permits this path. A complete empty result for both versions and multipart uploads proves absence even after a crash.
- Validate response type, pagination and completeness. Some services ignore the query and return an ordinary listing. That response, malformed success, 403, timeout or unsupported operation alone cannot prove versioning is disabled. Keep ambiguous requests pending.

### Reuse version-aware cleanup after interrupted uploads

Abort the active upload immediately. On failure of a chunked write, run the same bounded file cleanup under a detached context and return the original write error. The file store registers the request before calling S3. The worker retries any remaining uploads, versions and markers, including files deferred by protection.

### Resume listings and check protection before deletion

List by immutable file name. Match only the exact base key, its `.parts` manifest and numbered chunks using `isPartObjectKey`. Apply the same filter to multipart uploads. Ignore legacy `.metadata`. Reading paths from the manifest could delete another file and would miss chunks when the manifest is absent, hidden or corrupt.

Keep a storage-owned checkpoint per obligation ID, destination and scan cycle. Stop within the worker's remaining lease and the 30-second budget at `bucket.go:37`.

1. Commit each complete page's owned entries and next cursor together, even for a page with no matches. Save key and version markers for versions, key and upload-ID markers for multipart uploads. Match echoed cursors to the request and reject duplicate fields. On a dropped connection, retry the interrupted page from the last saved cursor. Use the MinIO signer and existing settings to request individual pages. The public version iterator hides the continuation markers (`minio-go/v7@v7.4.1/api-list.go:515-523`).
2. The claim generation and lease guard progress and completion. PostgreSQL constrains the typed inventories, counts and cursor. A retry compares ownership and the saved inventory with fresh pages, including uploads. An invalid cursor, a changed inventory or a different deletion mode invalidates prior clearance. A changed destination stops cleanup.
3. A cursor can remain valid after earlier pages change. After an interrupted comparison, scan versions and then uploads, keeping each page's starting cursor, listing type and digest of the owned entries and continuation. If this scan spans claims, revisit all pages in reverse order. This puts every version check after the last multipart check, even on restart. Each successful comparison removes one pending page. A changed digest invalidates the inventory.
4. Once the inventory is complete, check legal hold and retention independently for every owned data version in the same attempt as deletion. A hold or deadline can change without changing the version ID. Never persist clearance. On timeout, retry from the first version. A missing version (NoSuchKey or NoSuchVersion) invalidates the inventory. MinIO returns HTTP 400 with `NoSuchObjectLockConfiguration` for an unset policy. This clears only that policy. Unresolved checks, including duplicate policy fields, block the whole file. S3 provides no atomic snapshot across requests.

### Remove data before markers

Use the same complete scan for discovery and verification. Finish listing before mutating that inventory. Abort matching unfinished uploads. After whole-file clearance, delete only data versions in batches of at most 1,000. Scan afresh after the batches. Only a complete scan with no owned data versions permits a separate round of marker deletion. Repeat the scan after marker removal. Complete the request only when no owned versions, markers or uploads remain.

The writer and worker share a checkpoint on the existing obligation. Commit the in-flight flag before each delete batch and clear it only after confirming the outcome. Invalidate the saved inventory before aborting uploads so a retry rediscovers uploads and protection even if an abort response is lost. Acknowledge a successful batch or explicit permission refusal for all outstanding entries by atomically discarding the saved inventory. Resume with fresh discovery after a restart. Limit the cleanup client to a single attempt so it cannot replay a lost delete before discovery. An unacknowledged ordinary batch may have created markers. Persist the requirement for version listing on recovery even if bucket inspection still reports ordinary mode. Complete empty version and multipart listings suffice even when bucket inspection remains denied. After an acknowledged ordinary delete, denied inspection can trigger a fresh version scan. If the service lacks that API, restored ordinary inspection can still confirm absence unless there is independent evidence of versioning or an unknown deletion outcome.

[AWS documents that removing a marker can expose older data](https://docs.aws.amazon.com/AmazonS3/latest/userguide/ManagingDelMarkers.html). Mixing markers with data in [DeleteObjects](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObjects.html) risks exposing a backup on partial failure. Check every batch outcome. The pinned client filters some per-item errors including InvalidArgument in `api-remove.go:283`. Neither HTTP success nor a failed ordinary GET proves absence. Keep failures pending with a sanitized cause and rediscover residue before retrying. Never bypass retention or retry a failed version delete by key.

### Clean up only the current connection probe

Give each probe a random key under the configured prefix. A shared key risks overwrites on unversioned or suspended storage. After verification under `add-s3-compliance-lock`, attempt to remove only the returned version (including literal `null`) or the confirmed unversioned probe without requested protection. Fail verification without deletion if a potentially versioned bucket returns no ID. Tolerate removal refusal after successful verification. Probes stay outside the backup queue.

## Risks / Trade-offs

- Enabling versioning before an ordinary delete can hide data behind a marker. Confirm ordinary mode before each batch. If a batch reports a new marker or marker ID, force version listing for the rest of the request even if bucket inspection still reports ordinary mode. Reconfirm unversioned status after the final ordinary listing, even within the same attempt. Record each confirmed ordinary deletion even when the same batch contains permission refusals. The acknowledgement records a past deletion independently of the current listing mode. Retain it across failed version lookups, subsequent batches and final confirmation until the queue entry is released. Before final confirmation after such a deletion, persist the requirement for a version scan until inspection returns. An interrupted confirmation keeps that requirement. An explicit temporary refusal allows a retry with fresh bucket inspection. If inspection is unavailable on restart, discard ordinary progress and try version discovery even if no delete was acknowledged. A failed inspection alone does not establish version history. Confirmed versioning or a listing with versions or markers requires version discovery for the rest of the request. Discard ordinary checkpoints and start a fresh version scan when the mode changes.
- Slow endpoints or files with many versions can exhaust the attempt budget on every protection check. Leave the file queued until the full check can finish.
- A change made after the last inspection of a page or version can escape detection. S3 does not provide a snapshot across requests. Never bypass server-side protection.

## Migration Plan

Create the checkpoint schema with an independent Goose migration. Ship all three changes together. Before the first worker pass, require destination binding from `add-s3-compliance-lock` and protection checks from `respect-backup-object-lock`. Compare the original endpoint, bucket and prefix with the actual settings before any provider call. Leave mismatches pending.

Verify the original destinations of both published files and queued requests before upgrading. A forward repair cannot recover deleted data.
