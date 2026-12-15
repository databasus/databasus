# Design

## Context

The S3 worker checks versions before deleting data (backend/internal/modules/storages/internal/providers/s3/file_deletion.go:172). By then the catalog entry is gone. Logical deletion queues files in its transaction (backend/internal/modules/backups/internal/logical/service.go:536). Physical removal already selects WAL by ownership and limits automatic deletion per pass (backend/internal/modules/backups/internal/physical/chains/service.go:220).

## Decisions

- Run the existing S3 discovery and protection checks before the catalog transaction. Use the original destination as the worker does (backend/internal/modules/storages/internal/files/deletion_job.go:222). A saved deadline alone misses external extensions, hidden versions and legal holds. Keep provider access inside the store per docs/architecture.md and backend/AGENTS.md.
- After an ordinary listing, call `confirmOrdinaryMode` even if it returned no files (backend/internal/modules/storages/internal/providers/s3/file_deletion.go:157). The version check skips unversioned listings (backend/internal/modules/storages/internal/providers/s3/version_protection.go:17). A changed or unknown mode can hide protected versions, so stop the attempt and start fresh on retry.
- Check every stored copy selected for removal. Check the physical cascade, including its manifests, exclusive WAL and orphaned history, before spending any of the existing WAL deletion budget. A retained full or shared WAL outside the deletion does not block it. Check standalone orphan segments separately. Before a budgeted pass deletes any WAL, take the physical history and publication locks in order and compare the entire current selection with the inspected files. This covers copies outside the first batch without holding locks during S3 requests. For manual deletion and retention, reject any request to delete a stored file outside the checked set. Unfinished writes keep their existing cleanup path.
- Check expired archives together per destination, then lock the storage before the settings and destination, in the same order as storage deletion. Recheck the retention cutoff under the settings lock. Skip a missing storage or a changed destination generation. This keeps excluded archives available even after a slow check.
- Check permissions and running restores first. Recheck restore activity inside the deletion transaction. Give manual inspection one 30-second deadline across selection, all storages, pages and versions. This caps the whole check at the existing single-file S3 timeout (backend/internal/modules/storages/internal/providers/s3/bucket.go:40). Propagate cancellation to database reads and S3. Check the deadline before accepting the result. If it expires, return the same conflict and discard progress. No operation continues after refusal, so there is no in-progress resource to poll under docs/architecture.md:264. Per-file timeouts alone would let request time grow without bound.
- Large chains can exceed the deadline on every manual attempt. Retention uses its existing job context and can inspect larger selections. Each attempt reads protection afresh. Persisting results or replaying requests would require background work and could reuse stale permissions. The worker checks independently because protection can change after catalog removal.
- Report one conflict without storage names or provider errors. A detailed status would need refresh rules and new read contracts. The existing notification uses the error dictionary under frontend/AGENTS.md.

## Screens

Both backup lists keep their Delete action and confirmation. A refusal leaves the row in place and shows the same notification.

```
Backup                                      Delete
Could not delete the backup. Try again. If the problem continues, check deletion protection and storage permissions.
```
