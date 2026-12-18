# Design

## Context

backend/internal/modules/storages/internal/providers/s3/connection_probe.go:16–72 leaves replaceable probes alone and ignores removal errors. The UI accepts isConnected in frontend/src/features/edit-storage/model/useStorageDraft.ts:123–154 and frontend/src/pages/storages/ui/StorageComponent.tsx:124. A real backup needs listing and deletion.

## Goals / Non-Goals

Show the limit of each successful test without granting a viewer permission to delete backups. Keep the existing editor approval and access rules.

## Decisions

Extend StorageTestResult (backend/api/openapi.yaml:6417) with optional cleanupStatus and generate bindings. Keep the existing provider interface for other services. Keep authorization, revision checks and credential merging separate. Consolidate the identical provider calls (internal/storage/connection_test_service.go:68–75,95–101) and map the optional detailed result once. Use one probe sequence. A second request could evaluate changed credentials.

After both readbacks, reuse the read-only discovery in inventory_scan.go:20–106. Start one fresh scan per probe with the existing client, bounded context and no checkpoint. Use the same versioning evidence as backup cleanup. Neither a key read nor a 200 without a response ID under 04-01 establishes ordinary mode. Apply the R2 inventory rules from 04-02 independently.

Retain the probe key and upload ID for diagnosis before completion clears the active ID (multipart_upload.go:69–88). Preserve abort behavior. Match that pair in the final inventory even after both versions disappear (inventory.go:190–211). A surviving pair prevents verification. Ignore neighboring keys, manifests, parts and unrelated uploads. Preserve early failure handling. Remove only an immutable version verified by its ID and confirm absence with fresh discovery. A later listing cannot supply the version identity missing from readback.

For 06 distinguish complete discovery blocked solely by replaceable probes from any incomplete scan. Both yield UNVERIFIED. A mixed pair with one incomplete scan cannot qualify for the hosted exception.

Preserve the HTTP status during discovery. Inspection groups 403, 429 and server failures (inspection.go:101–102). Only access refusals can yield DENIED. Throttling and service failures yield UNVERIFIED absent another denial. Classify 403 on the exact verified probe under active requested retention as expected protection. An independent discovery denial or ordinary delete refusal yields DENIED even alongside a protected or replaceable probe. Otherwise uncertainty, including a 204 with a surviving version, yields UNVERIFIED. Only expected retention remaining yields PROTECTED. Confirmed absence yields VERIFIED. Do not query lock configuration for ordinary probes. Keep all work within the existing deadline. A cleanup timeout after readback cannot erase that success.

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

Suppress duplicate success notifications. Keep one localized status with the tested revision. Replace it on retest, clear on edits or context changes and ignore late results. Follow frontend/AGENTS.md and docs/frontend-design.md.

## Migration Plan

An additive response preserves callers. Revert UI before removing the field. No saved data changes.
