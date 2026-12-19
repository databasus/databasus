# Design

## Context

In backend/internal/modules/storages/internal/providers/s3, connection_probe.go:22–76 skips replaceable probes and ignores delete errors. The service already maps provider errors to failed connection results (internal/storage/test_result.go:16–34). The editor approves only successful tests (frontend/src/features/edit-storage/model/useStorageDraft.ts:123–148).

## Goals / Non-Goals

Keep the decision in S3 under backend/AGENTS.md and docs/architecture.md:124–136,201–220. A viewer can test a saved destination without gaining any right to delete backups.

## Decisions

Return the existing error or nil from one test. VERIFIED and PROTECTED describe successful outcomes only. Neither needs a response field or a second request. Keep the original write, read, protection and abort failure paths.

After both reads, delete each confirmed immutable version directly. For key deletion reuse inventory discovery and the individual delete checks in file_deletion.go:151–216, including marker and version headers. Apply the existing Garage, Neon and R2 rules. Uncertain history, conflicting evidence or a mode change stops key deletes. Whole-file cleanup could delete adjacent parts or abort foreign uploads.

Run fresh paginated discovery only after ordinary delete success or a 403 under verified active requested protection. Skip confirmation of definitive failures to preserve time for the other safe delete and its mode checks. Reuse the client and deadline without checkpoints (inventory_scan.go:79–106). Match the exact key or version. Capture the multipart key and upload ID before completion clears the ID (multipart_upload.go:69–88). A 204 alone cannot establish absence.

Ordinary tests require both removals. For explicitly requested protection require verified active retention, 403 on each exact delete and both versions still present. An accepted delete under active retention contradicts protection and takes precedence as the existing lock error. Either path fails if the original upload remains or a required listing fails. Return a bounded diagnostic naming the operation. Distinguish access denial from an inconclusive check without forwarding provider text.

In the shared provider cycle, replace immediate fixture removal (object_storage_file_cycle_test.go:41–50) with `findLeftovers` on the probe prefix (object_storage_run_test.go:195–219). Fail before backup writes on listing errors, objects or uploads. Keep the history checks and registered teardown. Cleaning first would hide a failed delete.

## Screens

The shared alert claims the storage was unreachable even after successful reads (frontend/src/shared/i18n/locales/en.ts:2828). For generic S3 failures use one localized message across both views. The response has no cleanup discriminator, so make permission guidance conditional and never parse error text. Render the optional safe diagnostic separately as literal text using the existing technical details presentation. Keep other providers, success notices and specific lock and multipart failures unchanged.

Saved storage (StorageComponent.tsx:313–326,432–458)

```text
Storage test failed. Try again later. If cleanup keeps failing,
ask your storage administrator to check the bucket rules and
permissions to list and delete test files.
Technical details
Permission to delete test files was denied.
[Storage name and settings]
[Test connection] [existing management actions]
```

Editor (EditStorageComponent.tsx:148–160,275–303)

```text
Storage settings
[Same translated failure guidance]
Technical details
Could not confirm removal of both test files.
[Existing fields]
[Advanced settings]
  Backup lock [     days] [Info]
  Set days only on a bucket without a default protection period.
  Leaving this empty uses bucket rules without checking a minimum.
  Those rules must allow deletion of test files.
  [Remaining advanced fields]
[Test connection] [Cancel]
```

Show the hint beside the field whenever expanded. Keep the irreversible lock warning accessible from Info (EditS3StorageComponent.tsx:244–301). Translate both the hint and failure guidance in all seven dictionaries under frontend/AGENTS.md and docs/frontend-localization.md.

The storage list, backup configuration, transfer and instance backup dialogs share the creation form. Keep each title, description and close control.

```text
Add storage                                 [Close]
[Existing description]
[Same translated failure guidance]
Technical details
Could not list test files.
Name [draft]
Type [S3]
[Existing fields and same Backup lock hint when expanded]
[Test connection]
```

After success, Save replaces Test connection for a changed draft.

## Risks / Trade-offs

Assume no writer replaces a unique test key after ownership verification. A concurrent overwrite on unversioned storage can be deleted. This assumption applies only to probes. Protection can leave test files until retention expires and does not prove future delete access.

## Migration Plan

No data migration. Where ordinary tests fail, check listing and deletion access before retesting. Existing saved settings remain usable. Reverting the change restores best-effort cleanup.
