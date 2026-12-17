# Design

## Context

backend/internal/modules/storages/internal/providers/s3/connection_probe.go:22–75 ignores removal errors. The UI accepts isConnected in frontend/src/features/edit-storage/model/useStorageDraft.ts:123–154 and frontend/src/pages/storages/ui/StorageComponent.tsx:124. A real backup needs listing and deletion.

## Goals / Non-Goals

Show the limit of each successful test without granting a viewer permission to delete backups. Keep the existing editor approval and access rules.

## Decisions

Extend StorageTestResult (backend/api/openapi.yaml:6417) with optional cleanupStatus and generate bindings. Keep the existing provider interface for other services. Keep authorization, revision checks and credential merging separate. Consolidate the identical provider calls (internal/storage/connection_test_service.go:68–75,95–101) and map the optional detailed result once. Use one probe sequence. A second request could evaluate changed credentials.

Extract read-only page retrieval and validation from fileDeletion (inventory.go:106–211). Share the rules from 03, XML and prefix checks, pagination and completeness checks for objects, versions and uploads. Divergent parsers could accept a listing in diagnostics that cleanup rejects. Keep checkpointing, revalidation across claims and selection of manifests and parts in backup cleanup.

After both readbacks, run bounded discovery for the exact probe names. Match only each verified write, even if a neighboring key resembles a backup part. Never run the backup worker on a probe prefix. Preserve the existing early failure and safe disposal rules. Remove only immutable owned versions. Confirm each exact version absent with fresh complete inventories. Replaceable keys stay untouched unless atomic ownership is available. Discovery alone cannot prove delete permission.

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

Saved storage, with Test connection as the check action. Keep existing management actions.

```text
Storage settings
  [saved S3 details]
  Write and read passed. Cleanup could not be verified.
  Check the bucket for expired backups and test files.
  [Test connection]
```

Both views use the same warning for each status. For VERIFIED show "Write, read and removal of test files passed." For PROTECTED show "Write and read passed. Test files stay protected until expiry." Translate all outcomes in seven dictionaries.

## Risks / Trade-offs

Suppress duplicate success notifications. Keep one localized status with the tested revision. Replace it on retest, clear on edits or context changes and ignore late results. Follow frontend/AGENTS.md and docs/frontend-design.md.

## Migration Plan

An additive response preserves callers. Revert UI before removing the field. No saved data changes.
