# Proposal

## Why

Deleting a backup from the catalog takes away its restore action even if S3 Object Lock keeps its files. Users need to be able to restore those backups.

## What Changes

- **BREAKING** An otherwise valid manual deletion returns 409 `backup_deletion_blocked` if S3 protects a stored file or Databasus cannot confirm that deletion is safe. The user can retry. A manual check has 30 seconds in total. Large or slow selections may consistently exceed that limit.
- Retention skips that backup and tries again on the next eligible pass. Each expired Databasus archive copy is checked separately.
- Out of scope are managing locks, background inspections, cached results, schema changes, new screens, changes to database deletion, storage configuration, transfers and the cleanup worker.

## Capabilities

### New Capabilities

- `backup-deletion-protection` defines the check before catalog removal.

### Modified Capabilities

- `logical-backups` and `physical-backups/operations` apply the check to manual deletion and retention.
- `backup-copies` stops active copying only after removal succeeds and keeps unfinished files in cleanup.
- `databasus-backups` keeps protected archive copies downloadable.
- `storage-file-cleanup` distinguishes unavailable S3 at selection time from an outage after removal.

## Impact

The storage and backup modules follow backend/AGENTS.md. The existing error notification uses one new translated message under frontend/AGENTS.md. Clients must handle the new conflict. Large S3 chains can take longer to delete. Missing inspection permissions can keep backups beyond retention and increase storage costs.
