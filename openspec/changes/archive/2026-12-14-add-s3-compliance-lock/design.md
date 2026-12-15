# Design

## Context

Databasus uses the same S3 write options for the connection test file (the probe), simple uploads and both stages of a multipart upload. In `backend/internal/modules/storages/internal/providers/s3/`, `bucket.go:611` defines the options shared by the probe (273), simple upload (355), multipart initiation (499) and completion (465). Databasus writes the manifest separately at `chunked_manifest.go:83`. To publish a stored file, it consumes the write receipt defined at `backend/internal/modules/storages/internal/files/stored_file.go:16`.

The S3 contract is at `backend/api/openapi.yaml:6442`. Settings live at `backend/internal/modules/storages/internal/providers/s3/settings.go:6`.

## Goals / Non-Goals

Enforce a configured minimum when each object is created. Keep ordinary writes free of Object Lock lookups. Give the catalog the original destination and any verified deadline. Keep provider details behind the storage boundary in `docs/architecture.md:323` and `backend/AGENTS.md`. Leave decisions about when backups leave the catalog to `respect-backup-object-lock`.

## Decisions

### One optional duration

Add `objectLockDays` to S3 settings only, with an integer minimum of 1 and a date range check before arithmetic. Use calendar days in UTC from each object's initiation. The pinned MinIO client formats RetainUntilDate with whole-second precision (`api-put-object.go:196`). Round any fractional explicit deadline up to the next second for a bucket without a default. Leave integral seconds unchanged. Reject overflow before arithmetic and check the rounded RFC 3339 range before sending a request. Verify against the full minimum. Absence disables the request on replacement. Reject null and caller-selected modes. A nullable positive database column keeps existing rows unchanged. Regenerate clients, preserve secret omission and address rules. A mode selector would invite an unsupported weaker choice.

### Use one source for the retention period

With a minimum set, read the Object Lock configuration immediately before each PutObject or multipart initiation, including probes, manifests and every retry. Perform the check inside the retry loop. Disable transparent client retries of these creation requests so no attempt skips it. Proceed only if Object Lock is enabled and no default retention is configured. Reject any default, even a longer COMPLIANCE period, and any inconclusive read. Send the configured COMPLIANCE deadline at creation. [Explicit retention overrides the bucket default](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html). This rejects defaults visible at the check without comparing durations.

Without a minimum, omit lock headers and skip all Object Lock lookups, including for probes and WAL. This avoids extra requests on every ordinary write. The bucket may still protect the data. Databasus does not detect a reduction in the bucket default at upload. The first removal check discovers actual protection.

For AWS, uploads with explicit Object Lock need `s3:GetBucketObjectLockConfiguration` on the bucket and `s3:GetObjectRetention` on the storage prefix. Each such upload also needs `s3:PutObjectRetention` on that prefix. Version reads need `s3:GetObjectVersion`. Removal checks on locked buckets need `s3:GetObjectRetention` and `s3:GetObjectLegalHold` even when the minimum is off. Never require bucket mutation or bypass rights.

### Protect at creation

When sending an explicit deadline, attach the lock to PutObject or [CreateMultipartUpload](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CreateMultipartUpload.html) for each independently stored object. Keep checksums on uploads and each part. Do not repeat lock headers at completion. For a configured minimum, evaluate each object separately, including retries and the final manifest. Use the returned version ID to verify COMPLIANCE and the applicable deadline on the committed version. A missing or literal `null` version ID fails protected verification. A separate lock request after upload leaves an unprotected interval. On an ignored header, unavailable verification or partial failure, refuse publication and keep the original cleanup obligation.

For uploads with explicit Object Lock, including probes, prevent transparent replay at both retry layers (`bucket.go:365,636,666`). Use a single-attempt client. Never retry multipart completion. For single objects and manifests with explicit Object Lock keep the ordinary backoff and repeat budget only for conclusively uncommitted temporary refusals. Preserve ordinary upload retries. If a timeout, lost response or ambiguous server failure could hide a commit, stop the write. A subsequent successful response could verify only the retry. Keep cleanup for every owned version and unfinished session. An ambiguous probe fails with the lock code and may need manual cleanup. Part retries within an upload cannot create object versions.

### Keep the original destination and one optional deadline per file

Record a credential-free destination identity with the initial pending write before sending bytes. Include the normalized effective scheme, host, port (including resolved defaults), base path, bucket, prefix and addressing context actually used, excluding secrets and signed parameters. Retain the identity across write failure, publication and removal.

For uploads with explicit Object Lock, advance the file's deadline after each verified object, even if a later chunk fails. For ordinary writes leave it unset. In the publication transaction check the receipt against the storage ID, immutable file name and generation. Require the destination for every S3 file and a verified deadline for writes that requested protection. A later settings edit cannot change these facts. Keep them through deferred removal until confirmed cleanup or explicit abandonment.

When discarding unpublished files, take existing registrations only. The cleanup worker waits for the latest recorded deadline before inspecting the provider. Discard version IDs after write verification. A stored list could miss retries, hidden versions or later holds. Reuse the inventory and protection checks in `file_deletion.go:169` and `version_protection.go:16` at removal. A missing or elapsed deadline always needs a check. Only `respect-backup-object-lock` tracks holds and unresolved checks for retry once discovered. Uploads keep no per-object protection history.

Compare the original destination against the settings snapshot used for every inspection and delete. The storage ID alone is mutable in meaning (`backend/internal/modules/storages/internal/providers/s3/provider.go:86`). On mismatch, send no request to the replacement, keep the original binding, deadline and obligation and report that the original location must be restored. Recheck the identity and generation before accepting results. Credentials can rotate at the same address. Never retain old credentials or treat a replacement's empty inventory as proof.

### Check the real write path

Use the same class, prefix, checksum and protection decision as for a backup. With a minimum set, report any default or unreadable configuration as lock verification failures before writing the probe. Read the exact uploaded version back. The collision test deliberately has an independent writer put identical bytes at that key between upload and verification. Generate a unique key for every probe. Read an immutable returned version directly. Reject missing or literal `null` IDs on protected probes before any object read or delete. For an ordinary suspended probe address the literal `null` version. Allow a key-only read only on confirmed unversioned storage without explicit protection. Otherwise missing version identity fails verification. Both test operations retain HTTP 200 for connection outcomes. Add optional `failureCode` to their result with `OBJECT_LOCK_VERIFICATION_FAILED` for lock verification failures, distinct from other connection failures. Map typed provider errors, never parse messages. Both views select the same localized translation by code. Keep existing error handling for unrelated outcomes. For an ordinary replaceable probe (unversioned or literal `null`), attach a random per-write ownership value as object metadata. Check it on the content response. A mismatch or missing value fails verification without deletion. A key, null ID or matching ETag cannot distinguish identical replacements. Attempt removal only if the service can atomically restrict it to the verified write. Without that guarantee leave the probe in place. Never fall back to unconditional removal. An exact clone including metadata is indistinguishable on a replaceable key. Only an immutable ID gives exact version isolation. Removal refusal alone preserves success. A successful test confirms that Databasus can write and read the probe. It does not establish permission to delete historical versions. Warn users that they may need to remove the file themselves after protection expires, especially because scheduled cleanup cannot be relied on for an unsaved destination. A bucket-only check would miss per-object permission failures.

### Bind the saved test to the displayed settings

The saved operation currently sends only an ID (`backend/api/openapi.yaml:1976`) and loads settings at `backend/internal/modules/storages/internal/storage/connection_test_service.go:43`. Return an opaque `probeRevision` with saved S3 storage representations, derived from the storage ID and canonical non-secret settings including endpoint, bucket, prefix, addressing, region, class and minimum days, including absence. Do not hash credentials into a public value. Require that revision in the saved S3 test request even when protection appeared disabled. After authorization compare it with the same immutable settings snapshot used for the provider call. Never reload between comparison and write. After authorization return 400 `invalid_request` with a `probeRevision` field error for omission and 409 `storage_test_changed` for a stale value. Neither refusal contacts storage. Keep HTTP 200 for actual test outcomes. No revision is required on other providers. A UI-only comparison could miss a concurrent change.

Freeze the displayed revision on opening confirmation. While the saved S3 test runs, block opening the settings editor and submitting a rename. On conflict discard the stale confirmation, reload and show “Storage settings changed. Review them before testing again.” Show this as a quiet notice next to the refreshed settings. If refresh fails, show the error with Retry and keep testing and both edit actions disabled until fresh settings arrive. Never automatically replay the request. Require a new click and confirmation for the refreshed minimum. For unsaved tests freeze the confirmed draft and invalidate confirmation on edit.

## Screens

Follow `frontend/AGENTS.md` and reuse the S3 form at `frontend/src/features/edit-storage/ui/edit/storages/EditS3StorageComponent.tsx:295`. Use the existing Advanced settings disclosure for the optional period. Start collapsed for new storage and expand for configured protection or field errors. Disable the disclosure and keep the section open while the duration is invalid. Keep the irreversible warning outside the disclosure whenever a minimum is selected or being cleared. Keep existing fields and actions. Put protection failures and the requirements link next to the test action. Show the warning next to both test actions even with an empty duration. Confirm an explicit protected test in either view before issuing any request. Use the actual bucket and minimum in the dialog. Cancel sends nothing.

```text
Add storage / Edit storage
  [Existing address, credentials, prefix and class]
  Advanced settings [expanded and disabled for invalid days]
    Protect new backups from deletion (days) [        ]
    Set days only if the bucket has no default protection period.
    Leave empty to use the bucket's rules without checking a minimum.
  Even administrators cannot delete files protected by this
  setting early. Clearing it leaves existing locks in place.
  The bucket may keep the test file. You may need to delete
  it after protection ends.
  Before testing or after any settings edit
                                      [Test connection]

  After the current draft passes
                                      [Save]
```

```text
Storage settings
  [Existing S3 details]
  Deletion protection    At least 30 days / Bucket rules
  The bucket may keep the test file. You may need to delete
  it after protection ends.
  [Test connection]                    [Edit]
```

```text
Create a protected test file in prod-backups?
  Destination   s3.example.org / prod-backups / daily
  Even an administrator cannot delete this file for at least
  30 days. Cancelling an edit later will not remove it.
  [Cancel]                       [Create protected test file] (primary)

While refreshing after a conflict or retrying (replaces the error and Retry button)
  Refreshing storage settings…
After a settings conflict
  Storage settings changed. Review them before testing again.
  [Test connection]
If the refresh fails
  Could not load settings. [Retry]   [Edit name, Edit settings and Test connection disabled]
```

Show only one editor action at a time. Changing or clearing the duration revokes approval and restores Test connection. A stale response cannot enable Save.

The saved view retains viewer access to Test connection and restricts Edit to editors. On either test failure with the lock code show the following message immediately above Test connection. Display “Could not verify 30 days of deletion protection. Clearing the days field stops this check. First make sure the bucket’s rules provide the protection you need or ask your storage administrator to check the settings and permissions.” Use the confirmed duration. For viewers replace the editing advice with “Ask your storage administrator to check the bucket’s default protection period and permissions for 30 days of protection.” Link “S3 requirements” to `https://github.com/databasus/databasus#s3-object-lock-requirements`. Show “Enter a whole number of days greater than zero.” for zero, negative or fractional input. For an out-of-range duration show “This protection period is too long. Enter fewer days.” Localize dates, plural forms and messages in all seven dictionaries.

## Risks / Trade-offs

- The configuration check and object creation are separate requests. A default enabled between them can be overridden by the explicit date even when verification passes. Operators who need to prevent this must pause new uploads and probes and let in-flight writes finish before changing bucket retention.
- A provider may accept headers silently. Verify a concrete version before reporting success. Compliance is irreversible until expiry even if verification fails.
- Probes may accumulate versions. Use a small object, disclose the consequence and document scoped lifecycle cleanup.
- Permission to set retention can extend storage costs. Document least privilege and avoid any bypass permission.

## Migration Plan

Apply after permanent removal. Create the nullable setting and complete per-file summary in one Goose migration. Include the destination, optional deadline and two false-by-default flags for holds and failed removal checks. Only removal checks set those flags. A separate migration adding columns to a table created in the same release would depend on migration order. Existing rows need no remote lookup during migration. Test rollback only on isolated data. A down migration must refuse atomically when configured protection, a destination binding, a verified deadline or pending check state would be lost. Release all three changes in one build. Bind existing references and outstanding obligations without recorded identity to the migration-time destination before any worker runs. An earlier address change cannot be reconstructed. Warn operators before upgrade to reconcile destinations and pending files. Otherwise matching versions at the current address could be permanently deleted while the old files survive. An address edit after that point cannot redirect pending deletion. Under the one-way upgrade rule in `docs/architecture.md:195`, older binaries refuse the newer schema. Repair production forward with a compatible build preserving settings, destinations, deadlines and obligations. No migration can undo provider protection.
