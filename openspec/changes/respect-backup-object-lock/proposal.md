# Proposal

## Why

Removing a catalog entry before checking Object Lock leaves the protected bytes in storage but takes away the user's restore action. One locked copy or dependent incremental can affect a whole deletion.

## What Changes

- **BREAKING** Refuse manual backup deletion with HTTP 409 while protected or when S3 protection cannot be established. Show the protection deadline when known. A protected backup stays available for restore.
- Discover protection on ordinary S3 uploads and older files when removal is considered. A missing deadline gives no permission to delete. Keep only the latest verified deadline and the state needed to explain and retry blocked checks at the original destination.
- Recheck a published backup’s legal hold only when retention selects it or a user tries deletion again. A refreshed list shows the last known hold. A confirmed retry can delete the backup once protection ends. Existing cleanup requests keep their retry schedule.
- For large removal sets, finish inspection in the background. A fresh authorized request can use the completed check. Never replay a refused deletion. Once cleared, a manual physical deletion removes the entire cascade from the catalog in one transaction. Only automatic retention commits the cascade in batches.
- Apply automatic cleanup only after both the ordinary policy and protection allow it. Check all affected copies and dependencies before removing any.
- Keep database deletion and storage changes available with a warning. Commit durable, deferred cleanup for files they remove. Unpublished uploads also remain the cleanup worker's responsibility.
- Out of scope are scheduling a refused manual delete, changing which files a storage switch owns, recovering hidden historical versions, managing provider locks and changing explicit cleanup abandonment.

## Capabilities

### New Capabilities

- `backup-deletion-protection` defines the common decision across copies, lifecycle operations and provider failures.

### Modified Capabilities

- `logical-backups` applies protection to time, count, GFS and manual deletion.
- `backup-copies` keeps the whole logical backup while any stored copy is protected.
- `physical-backups/operations` checks the affected chain before manual deletion.
- `physical-backups/wal-retention` checks unreferenced WAL outside the normal span before removing orphaned history.
- `physical-backups/background-load` limits retention work on protected chains.
- `physical-backup-copies` preserves protected artifacts and recovery dependencies.
- `databasus-backups` delays expiry separately in each destination.
- `storage-file-cleanup` distinguishes a refused catalog change from deferred physical deletion and limits removal of replaceable connection probes to verified writes.
- `databases` warns before deleting the database.
- `backup-storage-assignment` identifies the visible destinations losing copies and warns when a configuration or workspace change drops copies.

## Impact

Implement after `delete-s3-object-versions` and `add-s3-compliance-lock`. Deploy all three in one release so permanent deletion never runs without original destination checks and protection guards. The catalog, file store, API, database and backup screens and seven locales change under `backend/AGENTS.md` and `frontend/AGENTS.md`. Protected backups can exceed count or time targets and use more space. S3 credentials may need inspection rights for removal even when uploads request no protection. A backup can upload successfully and later remain in the catalog if the provider refuses inspection. Existing callers must handle new conflict reasons.
