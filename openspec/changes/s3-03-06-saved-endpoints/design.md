# Design

## Context

Part 03.04 hides invalid addresses while returning the current probe revision.

## Goals / Non-Goals

Preserve authentication on valid addresses and keep invalid ones hidden.

## Decisions

Test a path-style MinIO storage created by the previous release on the upgrade network. Read probeRevision from the current list for this probe only. Keep both upgrade and retirement snapshots limited to stable fields. Follow backend/AGENTS.md, frontend/AGENTS.md and the storage boundary in docs/architecture.md. Use the existing storage page and session revision guards.

## Screens

A rename resubmits the endpoint and disables settings editing until cancelled (StorageComponent.tsx:198–215,356–402). Use the public storage API from 03.05. Shared normalization preserves validated field names before discarding error details (shared/api/requireData.ts:29–35). In the storage adapter distinguish `invalid_request` for `settings.s3Endpoint` and `name`. On an active name rejection keep the draft, show the localized name correction beside Name and allow retry after correction. Keep generic handling for unrelated errors. Avoid parsing server text or echoing the URL. Keep saved Test connection disabled for a known flag. If a probe already in flight returns HTTP 200 disconnected while the current storage is flagged, show only the role-specific correction. Preserve stale revision handling. The generic provider error (StorageComponent.tsx:317) incorrectly implies contact. Show the same role-specific guidance in details instead of the hidden URL. Show it once.

Keep rename entry disabled on flagged reads as in 03.04. If a flag arrives during editing or the server rejects the endpoint, disable rename Save even after further name edits. Keep the draft and replace the details guidance with the rename instruction. Ignore late errors after cancellation. Cancel clears only the rename state and restores settings access.

```text
Storage details or saved test failure
  Endpoint
    Editor: Edit Storage settings to correct the S3 address.
    Viewer: Ask a workspace editor to correct the S3 address.
  [Test connection disabled]
  Storage settings [Edit for editors only]

Rename with an invalid name
  Name [draft]
    Enter a valid storage name.
  [Cancel] [Save enabled after correction]

Rename with an endpoint rejection
  Invalid S3 endpoint. Cancel the rename and edit Storage settings.
  Name [draft] [Cancel]
  [Save - disabled]
  Storage settings [Edit - disabled]

```

## Risks / Trade-offs

A successful write still updates the saved name after cancellation. A late rejection cannot reopen a cancelled edit.

## Migration Plan

Follow the recovery procedure in 03.04. Finish before S3 04 (R2 compatibility).
