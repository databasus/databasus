# Design

## Context

backend/internal/modules/storages/internal/providers/s3/connection_probe.go:16–72 leaves replaceable probes alone and ignores removal errors. The UI accepts isConnected in frontend/src/features/edit-storage/model/useStorageDraft.ts:123–154 and frontend/src/pages/storages/ui/StorageComponent.tsx:124. A real backup needs listing and deletion.

## Goals / Non-Goals

Show the limit of each successful test without granting a viewer permission to delete backups. Keep the existing editor approval and access rules.

## Decisions

Extend StorageTestResult (backend/api/openapi.yaml:6417) with optional cleanupStatus and generate bindings. Keep the existing provider interface for other services. Keep authorization, revision checks and credential merging separate. Consolidate the identical provider calls (internal/storage/connection_test_service.go:68–75,95–101) and map the optional detailed result once. Use one probe sequence. A second request could evaluate changed credentials.

After both readbacks, delete each confirmed immutable version directly. Readback already identifies the version, so listing first would waste the connection deadline. Preserve early failures and aborts. Whole-file cleanup could remove neighboring parts and uploads.

Run discovery before deleting by key. Reuse the ordinary deletion checks in file_deletion.go:151–216, including the existing Garage, Neon and R2 rules. A key read, a 200 without an ID or a later listing alone cannot authorize deletion. Confirm unversioned mode before each individual delete and after fresh listings. Stop key deletion on conflicting version or marker evidence.

After each delete attempt, including a refusal, run fresh bounded discovery with the same client and deadline, without a checkpoint (inventory_scan.go:79–106). Match the exact key or confirmed version. Keep the multipart key and original upload ID before completion clears it (multipart_upload.go:69–88). A surviving pair blocks confirmation even after both files disappear. Ignore other uploads, versions and adjacent keys. A 204 alone proves nothing about absence.

Preserve HTTP status through discovery (inspection.go:83–86). Explicit access denial takes priority. A 403 deleting an exact version under verified active requested retention counts as expected protection. A timeout, 429, 503, surviving upload or unexpected leftover yields UNVERIFIED unless access was denied. With only expected retention remaining report PROTECTED. Confirmed removal yields VERIFIED. Skip lock inspection on ordinary tests. Return one status to the API and provider checks. Cleanup alone cannot undo successful readback.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Screens

S3 editor after testing, above the existing primary Save action. Keep Test connection until approval. Preserve existing failures and Cancel.

```text
Storage settings
  [existing S3 fields]
  Writing and reading succeeded, but the storage denied cleanup.
  Expired backups may remain.
  Ask your storage administrator to check permissions to list and delete files.
  [Save] [Cancel]
```

The storage list, backup configuration, database transfer and instance backup destination dialogs share this creation form. Keep each dialog’s title and description. The instance backup dialog uses “Create a destination storage”. Show the localized result above Save after approval.

```text
Add storage                                 [Close]
  [existing description]
  Name [draft]
  Type [S3]
  [existing S3 fields]
  Databasus wrote and read both test files but could not confirm cleanup.
  Expired backups may remain. Ask your storage administrator to check for
  leftover files and unfinished uploads.
  [Save]
```

Saved storage, with Test connection as the check action. Keep existing management actions.

```text
Storage settings
  [saved S3 details]
  Databasus wrote and read both test files but could not confirm cleanup.
  Expired backups may remain. Ask your storage administrator to check for
  leftover files and unfinished uploads.
  [Test connection]
```

All views use the same warnings for DENIED and UNVERIFIED. For VERIFIED show “Databasus wrote, read and deleted both test files.” For PROTECTED show “Databasus wrote and read both test files. They cannot be deleted until their protection period ends.” Show both as normal feedback. Translate all outcomes in seven dictionaries.

## Risks / Trade-offs

Each probe has a fresh UUID. After verifying bytes and ownership we accept that a concurrent write at that exact unversioned key could be deleted. Skipping deletion would leave two test files on every successful check. This trade-off applies only to probes.

Suppress duplicate success notifications. Keep one localized status with the tested revision. Replace it on retest, clear on edits or context changes and ignore late results. Follow frontend/AGENTS.md and docs/frontend-design.md.

## Migration Plan

An additive response preserves callers. Revert UI before removing the field. No saved data changes.
