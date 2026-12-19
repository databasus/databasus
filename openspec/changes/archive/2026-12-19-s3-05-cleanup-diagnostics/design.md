# Design

## Context

In backend/internal/modules/storages/internal/providers/s3, connection_probe.go:22–76 skips replaceable probes and ignores delete errors. The service already maps provider errors to failed connection results (internal/storage/test_result.go:16–34). The editor approves only successful tests (frontend/src/features/edit-storage/model/useStorageDraft.ts:123–148).

## Goals / Non-Goals

Keep the decision in S3 under backend/AGENTS.md and docs/architecture.md:124–136,201–220. A viewer can test a saved destination without gaining any right to delete backups.

## Decisions

Generate one UUID per test. Write `single` and `multipart` under the configured prefix plus `connection-test-{uuid}/`. Separate UUIDs force separate scans or a listing across unrelated runs. Keep byte and version checks. Remove `X-Amz-Meta-Probe-Owner`, its UUID, check and diagnostic (connection_probe.go:79–105,176–179, upload.go:223–242, multipart_upload.go:23–42). The token cannot guard the interval between readback and deletion. Pass abort timeouts from callers to preserve two seconds for probes and the normal backup timeout (multipart_upload.go:95–109,159).

Use one [GetObjectRetention](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObjectRetention.html) reader for an exact key and version (object_lock.go:76–101, version_protection.go:55–89). Validate the mode and XML against the caller's policy and return the deadline. A zero deadline means unset and an error means unreadable. A boolean would lose the deadline needed for publication.

- Writes and probes requesting a minimum still require COMPLIANCE through that deadline and tolerate extra fields as today. Record backup deadlines. Reuse explicit probe verification during cleanup.
- Without a minimum, inspect each confirmed immutable probe version before removal, even after multipart failure. Require strict parsing and a future COMPLIANCE or GOVERNANCE deadline to count as protected.
- Backup deletion keeps strict parsing and separate legal hold checks. Active or uncertain protection still blocks removal. Never cache results across versions or attempts.

Skip deletion for every version with verified active retention. A refusal can also mean missing permissions, and [AWS](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) and [MinIO](https://github.com/pgsty/minio/blob/d88f46ccee345a9c2fabe2d221d9a9e56bc11aec/cmd/api-errors.go#L1053-L1057) report locked objects differently. If only one version qualifies, attempt safe removal of the other and fail. Without evidence of active inherited retention, success requires confirmed removal of both probes.

If multipart fails, preserve the original error and the missing-version safeguard (connection_probe.go:40–76). When safe, give retention inspection and removal of the first confirmed version one shared two-second cleanup context using `context.WithoutCancel`. This runs independently of the abort and the ten-second connection deadline, which the upload can exhaust.

After both reads pass, attempt both safe ordinary deletes before confirmation so an early listing cannot exhaust the deadline. Delete confirmed versions directly by ID. Confirm unversioned storage once before the pair of key deletes. Reuse individual response checks (file_deletion.go:151–216), including marker and version headers and the Garage, Neon and R2 rules. On R2, request revalidation with `Cache-Control: no-cache` because versioning checks within a second can share a signed URL. Stop if the initial mode check fails or a delete response signals a marker or unexpected version. Whole-file cleanup could delete adjacent parts or abort foreign uploads.

Only the two written keys can be targets. A preliminary listing cannot authorize either deletion. When just one read confirms an immutable version, attempt to remove only that version if unprotected and fail. Combining object and version listings would accept inconsistent evidence from the same bucket.

Only after two successful deletions, reuse page validation (inventory.go:161–268) for one fresh [object](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectsV2.html) or [version](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectVersions.html) listing. Require a complete, empty first page. The prefix is reserved, so any entry, including another version or a marker, rules out success. Following a cursor cannot prove that the first page was empty. Trust completed multipart writes after readback. The test does not verify permission to list unfinished uploads or detect a provider leaving an upload open. Backup cleanup keeps its full inventory and checkpoints.

Two verified locks end the test successfully. A version listing would require extra permission without proving that the provider enforces the locks. For ordinary cleanup, incomplete listings fail the test. The backend names the failed operation, including versioning checks, and distinguishes permission denial from uncertainty without forwarding provider text.

## Screens

The shared prefix claims the storage was unreachable even after successful reads (frontend/src/shared/i18n/locales/en.ts:2828). Both views already insert the diagnostic into the same message (StorageComponent.tsx:313–321, EditStorageComponent.tsx:102–110). Change only `storages.connectionTestFailed` in all seven dictionaries under frontend/AGENTS.md and docs/frontend-localization.md. Keep `{{error}}`. An S3-specific alert would duplicate the existing path. Object Lock and multipart failures keep their own messages.

Saved storage

```text
Storage test failed: permission to delete test files was denied.
Check the storage permissions before testing again
[Storage name and settings]
[Test connection] [Existing management actions]
```

Edit storage

```text
Storage settings
Storage test failed: could not confirm removal of both test files.
Check the storage before testing again
[Existing fields]
[Test connection] [Cancel]
```

Shared creation dialog

```text
Add storage                                 [Close]
[Existing description]
Storage test failed: permission to list test files was denied.
Check the storage permissions before testing again
Name [draft]
Type [S3]
[Existing fields]
[Test connection]
```

## Risks / Trade-offs

Reserve the entire test prefix from write through cleanup. A same-content overwrite before readback can go undetected. On unversioned storage, deletion can remove a replacement written before or after readback. This assumption applies only to probes.

Checking the mode once before the pair avoids repeated requests. If versioning changes during deletion and neither response signals it, the test may miss a delete marker. Backup deletion keeps its per-key checks.

After both reads pass, checking inherited retention adds up to two requests within the connection deadline. Protected probes remain after the test with no scheduled cleanup. The test trusts reported retention and cannot detect a provider that allows early deletion. The protected path does not check listing or deletion permissions or detect a later disappearance.

## Migration Plan

No data migration. Leave earlier flat probes untouched. Adjust external filters that assume flat test keys to match the two nested keys. Check access to list and delete files or inspect version retention (`s3:GetObjectRetention`) as indicated by the failure. Existing saved settings remain usable. Reverting restores flat keys and best-effort cleanup.
