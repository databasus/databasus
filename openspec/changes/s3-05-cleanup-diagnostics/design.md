# Design

## Context

In backend/internal/modules/storages/internal/providers/s3, connection_probe.go:22–76 skips replaceable probes and ignores delete errors. The service already maps provider errors to failed connection results (internal/storage/test_result.go:16–34). The editor approves only successful tests (frontend/src/features/edit-storage/model/useStorageDraft.ts:123–148).

## Goals / Non-Goals

Keep the decision in S3 under backend/AGENTS.md and docs/architecture.md:124–136,201–220. A viewer can test a saved destination without gaining any right to delete backups.

## Decisions

Use the existing test result and keep write, read, protection and abort failures unchanged.

After both reads, delete confirmed immutable versions directly. For key deletes reuse discovery and individual response checks (file_deletion.go:151–216), including marker and version headers and the Garage, Neon and R2 rules. Stop key deletes on conflicting evidence, uncertain history or a mode change. Whole-file cleanup could delete adjacent parts or abort foreign uploads.

Keep explicit COMPLIANCE verification (object_lock.go:38–101). Attempt both safe deletes before interpreting the pair. Early confirmation could exhaust the shared deadline. An accepted delete under verified requested protection takes precedence as a lock error. Only two ordinary 204s or two 403s on confirmed immutable versions can pass.

Only the 403 pair without a requested minimum needs inherited retention checks. Reuse the lookup and strict parsing in version_protection.go:55–89. Require COMPLIANCE or GOVERNANCE with a future deadline on each [exact version](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObjectRetention.html). The deletion check groups active and unknown protection together, so its error alone cannot establish retention.

Only after both ordinary deletes succeed or both refusals have verified protection, confirm both outcomes with fresh paginated listings. Reuse the client and deadline without checkpoints (inventory_scan.go:79–106). Match the exact key or version and the original multipart key and upload ID captured before completion (multipart_upload.go:69–88).

Require both removals or both protected versions still present. Incomplete listings or a surviving upload fail the test. Name the failed operation in a short, safe diagnostic. Distinguish denied access from uncertainty without forwarding provider text.

## Screens

The shared alert claims the storage was unreachable even after successful reads (frontend/src/shared/i18n/locales/en.ts:2828). Use one neutral localized message for generic S3 failures in both views. Reuse the technical details presentation for optional literal diagnostics. Never infer the cause from error text. Keep other providers, success notices and specific lock and multipart failures unchanged.

Saved storage (StorageComponent.tsx:313–326,432–458)

```text
Storage test failed. Check the settings and try again.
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
  Backup lock [     days]
  Set days only if the bucket has no default protection period.
  Leave empty to use bucket rules without checking a minimum.
  Even administrators cannot delete protected files early.
  Clearing this setting or cancelling edits leaves existing locks in place.
  [Remaining advanced fields]
[Test connection] [Cancel]
```

Show the existing translated hint and warning beside the field whenever expanded, including after clearing days. Associate both with the input and remove the redundant Info button (EditS3StorageComponent.tsx:244–301). Translate the failure message in all seven dictionaries under frontend/AGENTS.md and docs/frontend-localization.md.

The storage list, backup configuration, transfer and instance backup dialogs share the creation form. Keep each title, description and close control.

```text
Add storage                                 [Close]
[Existing description]
[Same translated failure guidance]
Technical details
Could not list test files.
Name [draft]
Type [S3]
[Existing fields and same Backup lock hint and warning when expanded]
[Test connection]
```

After success, Save replaces Test connection for a changed draft.

## Risks / Trade-offs

Assume no writer replaces a unique test key after ownership verification. A concurrent overwrite on unversioned storage can be deleted. This assumption applies only to probes. Protected probes remain after the test with no scheduled cleanup. Protection does not prove future delete access.

## Migration Plan

No data migration. Check access to list and delete files or inspect version retention (`s3:GetObjectRetention`) as indicated by the failure. Existing saved settings remain usable. Reverting the change restores best-effort cleanup.
