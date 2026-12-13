# Design

## Context

Databasus uses the same S3 write options for the connection test file (the probe), simple uploads and both stages of a multipart upload. In `backend/internal/modules/storages/internal/providers/s3/`, `bucket.go:748` defines the options shared by the probe (399), simple upload (484), multipart initiation (647) and completion (606). Databasus writes the manifest separately at `chunked_manifest.go:83`. To publish a stored file, it consumes the write receipt defined at `backend/internal/modules/storages/internal/files/stored_file.go:16`.

The S3 contract is at `backend/api/openapi.yaml:6442`. Settings live at `backend/internal/modules/storages/internal/providers/s3/settings.go:6`.

## Goals / Non-Goals

Protect each upload from the moment the provider creates the object. Give the catalog evidence of the protection the provider confirmed. Keep provider details behind the storage boundary in `docs/architecture.md:323` and `backend/AGENTS.md`. Leave decisions about when backups leave the catalog to `respect-backup-object-lock`.

## Decisions

### One optional duration

Add `objectLockDays` to S3 settings only, with an integer minimum of 1 and a date range check before arithmetic. Use calendar days in UTC from each object's initiation. The pinned MinIO client formats RetainUntilDate with whole-second precision (`api-put-object.go:196`). Round any fractional explicit deadline up to the next second after choosing the later minimum. Leave integral seconds unchanged. Reject overflow before arithmetic and check the rounded RFC 3339 range before sending a request. Verify against the full minimum. Absence disables the request on replacement. Reject null and caller-selected modes. A nullable positive database column keeps existing rows unchanged. Regenerate clients, preserve secret omission and address rules. A mode selector would invite an unsupported weaker choice.

### Preserve bucket protection

Because [explicit retention overrides the default](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html), a shorter request could weaken the bucket's protection. When the user sets a minimum, inspect the bucket's effective default without changing it. If there is no default, request COMPLIANCE directly. If the default already provides COMPLIANCE for at least the requested period, inherit it. Otherwise, request COMPLIANCE until at least the later of the two deadlines, accounting for defaults expressed in calendar years. If the policy is unknown, varies or cannot safely be combined with the requested minimum, fail before sending a potentially weaker override. Verify the resulting mode and deadline in every successful case. No permission to change bucket settings is required. With the setting off, omit lock headers and leave provider rules intact.

For AWS, scope `s3:PutObjectRetention`, `s3:GetObjectRetention`, `s3:GetObjectLegalHold` and version reads to the storage prefix. Allow `s3:GetBucketObjectLockConfiguration` on the bucket to inspect defaults. Never require permission to change that configuration. Other providers may expose equivalent capabilities under different permission names.

### Protect at creation

Attach the lock to PutObject or [CreateMultipartUpload](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CreateMultipartUpload.html) for each independently stored object. Keep checksums on uploads and each part. Do not repeat lock headers at completion. Use a fresh deadline for each new object including the final manifest. Capture the returned version ID and verify the actual committed version. A separate lock request after upload leaves an unprotected interval. On an ignored header, unavailable verification or partial failure, deny protected publication and keep the original cleanup obligation.

### Keep evidence separate from user settings

Record a credential-free destination identity with the initial pending write before sending bytes. Include the normalized effective scheme, host, port (including resolved defaults), base path, bucket, prefix and addressing context actually used, excluding secrets and signed parameters. Retain the identity across write failure, publication and removal. Persist inspection results even for unpublished files. For each file, aggregate the evidence from all its objects. Record the latest verified deadline, whether a legal hold applies, whether any protection remains unknown and enough version information to verify the results again. A file can have a known minimum deadline, a held chunk and another chunk whose protection is unknown. Rediscover versions after retries. In the publication transaction, use the write receipt to confirm that the evidence belongs to the storage ID and immutable file name. Missing evidence on existing S3 files means unknown. Keep evidence through deferred removal and drop it on confirmed cleanup or explicit abandonment. Rebuilding from current settings would shorten older locks or miss provider defaults. Read actual [retention and legal hold](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-managing.html) with the necessary rights. Missing headers alone are inconclusive. An ordinary write still works when inspection is denied. Other providers need no S3 calls.

Compare that identity against the settings snapshot used for every inspection and delete. The storage ID alone is mutable in meaning (`backend/internal/modules/storages/internal/providers/s3/provider.go:86`). On mismatch, send no request to the replacement, keep the old evidence and obligation and report that the original location must be restored. Recheck the identity and generation before accepting results. Credentials can rotate at the same address. Never retain old credentials or treat a replacement's empty inventory as proof.

### Check the real write path

Use the configured class, prefix, checksum and lock for the small probe. Read the exact uploaded version back. The collision test deliberately has an independent writer put identical bytes at that key between upload and verification. Generate a unique key for every probe. With a returned version ID, read that version even for a suspended bucket's null ID. Allow a key-only read only on confirmed unversioned storage without explicit protection. Otherwise missing version identity fails verification. Both test operations retain HTTP 200 for connection outcomes. Add optional `failureCode` to their result with `OBJECT_LOCK_VERIFICATION_FAILED` for lock verification failures, distinct from other connection failures. Map typed provider errors, never parse messages. Both views select the same localized translation by code. Keep existing error handling for unrelated outcomes. Under `delete-s3-object-versions`, Databasus attempts to remove the probe, but removal can fail without failing the test. A successful test confirms that Databasus can write and read the probe. It does not establish permission to delete historical versions. Warn users that they may need to remove the file themselves after protection expires, especially because scheduled cleanup cannot be relied on for an unsaved destination. A bucket-only check would miss per-object permission failures.

### Bind the saved test to the displayed settings

The saved operation currently sends only an ID (`backend/api/openapi.yaml:1976`) and loads settings at `backend/internal/modules/storages/internal/storage/connection_test_service.go:43`. Return an opaque `probeRevision` with saved S3 storage representations, derived from the storage ID and canonical non-secret settings including endpoint, bucket, prefix, addressing, region, class and minimum days, including absence. Do not hash credentials into a public value. Require that revision in the saved S3 test request even when protection appeared disabled. After authorization compare it with the same immutable settings snapshot used for the provider call. Never reload between comparison and write. After authorization return 400 `invalid_request` with a `probeRevision` field error for omission and 409 `storage_test_changed` for a stale value. Neither refusal contacts storage. Keep HTTP 200 for actual test outcomes. No revision is required on other providers. A UI-only comparison could miss a concurrent change.

Freeze the displayed revision on opening confirmation. On conflict discard the stale confirmation, reload and show “Storage settings changed. Review them before testing again.” Never automatically replay the request. Require a new click and confirmation for the refreshed minimum. For unsaved tests freeze the confirmed draft and invalidate confirmation on edit.

## Screens

Follow `frontend/AGENTS.md` and reuse the S3 form at `frontend/src/features/edit-storage/ui/edit/storages/EditS3StorageComponent.tsx:295`. Use the existing Advanced settings disclosure for the optional period. Start collapsed for new storage and expand for configured protection or field errors. Keep the irreversible warning outside the disclosure whenever a minimum is selected or being cleared. Keep existing fields and actions. Show the warning next to both test actions even with an empty duration. Confirm an explicit protected test in either view before issuing any request. Use the actual bucket and minimum in the dialog. Cancel sends nothing.

```text
Add storage / Edit storage
  [Existing address, credentials, prefix and class]
  Advanced settings [expand]
    Protect new backups from deletion (days) [        ]
    Leave empty to use the bucket's rules.
  Even administrators cannot delete files protected by this
  setting early. Clearing it leaves existing locks in place.
  The bucket may keep the test file. You may need to delete
  it after protection ends.
  [Test connection]                   [Save]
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
  [Cancel]                       [Create protected test file]
```

The saved view retains viewer access to Test connection and restricts Edit to editors. On either test failure with the lock code show “Could not verify deletion protection. Check the bucket settings and permissions.” Show “Enter a whole number of days greater than zero.” for zero, negative or fractional input. For an out-of-range duration show “This protection period is too long. Enter fewer days.” Localize dates, plural forms and messages in all seven dictionaries.

## Risks / Trade-offs

- A provider may accept headers silently. Verify a concrete version before reporting success. Compliance is irreversible until expiry even if verification fails.
- Probes may accumulate versions. Use a small object, disclose the consequence and document scoped lifecycle cleanup.
- Permission to set retention can extend storage costs. Document least privilege and avoid any bypass permission.

## Migration Plan

Apply after permanent removal. Add the nullable setting and evidence storage with Goose. Existing rows need no remote lookup during migration. Test rollback only on isolated data. A down migration must refuse atomically when configured protection or evidence would be lost. Release all three changes in one build. Bind existing references and outstanding obligations without recorded identity to the migration-time destination before any worker runs. An earlier address change cannot be reconstructed. Warn operators before upgrade to reconcile destinations and pending files. Otherwise matching versions at the current address could be permanently deleted while the old files survive. An address edit after that point cannot redirect pending deletion. Under the one-way upgrade rule in `docs/architecture.md:195`, older binaries refuse the newer schema. Repair production forward with a compatible build preserving settings, evidence and obligations. No migration can undo provider protection.
