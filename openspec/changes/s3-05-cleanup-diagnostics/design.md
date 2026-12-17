# Design

## Context

backend/internal/modules/storages/internal/providers/s3/connection_probe.go:22–75 ignores removal errors. The UI accepts isConnected in frontend/src/features/edit-storage/model/useStorageDraft.ts:123–154 and frontend/src/pages/storages/ui/StorageComponent.tsx:124. A real backup needs listing and deletion.

## Goals / Non-Goals

Show the limit of each successful test without granting a viewer permission to delete backups. Keep the existing editor approval and access rules.

## Decisions

Extend StorageTestResult (backend/api/openapi.yaml:6417) with optional cleanupStatus and generate bindings. Keep the existing provider interface for other services. Keep authorization, revision checks and credential merging separate. Consolidate the identical provider calls (internal/storage/connection_test_service.go:68–75,95–101) and map the optional detailed result once. Use one probe sequence. A second request could evaluate changed credentials.

After both readbacks, reuse `fileDeletion.discover` as CheckDeletion does (file_deletion.go:58–76,159–162,375–402). Start a fresh scan per probe with the existing client, exact key, versioning decision from 04, bounded context and nil checkpoint. This shares pagination and XML validation without saving progress or running backup deletion.

Filter the complete inventory by exact key and verified version or upload identity. Ignore neighboring keys, including manifest and part names (inventory.go:190–211). Preserve early failure handling. Only the version-specific probe path may remove an owned immutable version. Confirm absence with a fresh complete scan. Leave replaceable keys and foreign uploads untouched. Discovery alone cannot prove delete permission.

Classify 403 on the exact verified probe under active requested retention as expected protection. An independent discovery denial or ordinary delete refusal yields DENIED even alongside a protected or replaceable probe. Otherwise uncertainty, including a 204 with a surviving version, yields UNVERIFIED. Only expected retention remaining yields PROTECTED. Confirmed absence yields VERIFIED. Keep an internal distinction between complete discovery with unsafe replacement risk and incomplete discovery for the hosted checks. Do not query lock configuration for ordinary probes. Keep all work within the existing deadline. A cleanup timeout after readback cannot erase that success.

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
  Databasus wrote and read both test files but could not confirm their removal.
  Check the bucket for expired backups and test files.
  [Save]
```

Saved storage, with Test connection as the check action. Keep existing management actions.

```text
Storage settings
  [saved S3 details]
  Databasus wrote and read both test files but could not confirm their removal.
  Check the bucket for expired backups and test files.
  [Test connection]
```

All views use the same warnings for DENIED and UNVERIFIED. For VERIFIED show “Databasus wrote, read and deleted both test files.” For PROTECTED show “Databasus wrote and read both test files. They cannot be deleted until their protection period ends.” Show both as normal feedback. Translate all outcomes in seven dictionaries.

## Risks / Trade-offs

Suppress duplicate success notifications. Keep one localized status with the tested revision. Replace it on retest, clear on edits or context changes and ignore late results. Follow frontend/AGENTS.md and docs/frontend-design.md.

## Migration Plan

An additive response preserves callers. Revert UI before removing the field. No saved data changes.
