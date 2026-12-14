# Design

## Context

Logical selection runs at `backend/internal/modules/backups/internal/logical/backup_retention_service.go:38`. Manual removal locks the row at `logical/service.go:187` and queues stored copies at line 526. Physical removal at `backend/internal/modules/backups/internal/physical/chains/service.go:183` can commit a WAL batch before touching incrementals. The incremental subtree is selected at line 140. Instance archives expire per destination at `backend/internal/modules/instancebackups/internal/catalog/retention_service.go:26`. The current queue can advance a repeated request at `backend/internal/modules/storages/internal/files/pending_deletion_repository.go:169`.

## Goals / Non-Goals

Preserve restore access through known protection and make successful administrative changes independent of storage availability. Keep existing ownership, transaction and access boundaries in `docs/architecture.md:323`, `backend/AGENTS.md` and `frontend/AGENTS.md`. This does not provide an atomic transaction between an external storage service and PostgreSQL.

## Decisions

### Select first, then protect the removal set

Use the existing time, count, GFS, chain, full-only and combined selectors. Never reduce their ordinary retained set to make room for protected extras. Follow existing minimum age, active restore, running backup, source cluster, grace, ownership and newest-instance-copy guards. Manual deletion ignores policy age but respects current conflict precedence. Protect a logical backup as one unit. Evaluate each instance archive separately in each destination. Filter protected and unresolved copies before batching eligible IDs and preserve the newest successful archive in each destination. For a physical removal, derive the actual affected subtree, copies, manifests, owned WAL spans and orphaned timeline history before even the first budgeted batch. Include every segment selected by `deleteUnreferencedTimelineWal` when orphan history disappears, even WAL before the full's start (`backend/internal/modules/backups/internal/physical/chains/service.go:504`). Exclude protected siblings outside the subtree, a retained full in dependents-only cleanup and shared recovery data that must survive. Check standalone orphan sweeps too. Checking only the selected full backup could destroy a locked incremental's recovery path.

### Inspect on removal without holding database locks over the network

`add-s3-compliance-lock` supplies the original destination and an optional deadline per S3 file. A future deadline can postpone removal. An ordinary upload and a legacy file can both lack one. Treat them as unchecked until a removal decision needs inspection. Restart, list reads and policy passes that retain the file need no initial lookup. This avoids scanning every WAL segment on upload or startup.

Reuse version discovery and protection checks in `backend/internal/modules/storages/internal/providers/s3/file_deletion.go:169` and `version_protection.go:16`. Confirm absence of protection from provider capabilities or exact version retention and legal hold responses. Treat inherited protection as binding regardless of mode. Never infer absence from a 403 or missing metadata. Non-S3 providers retain their existing path.

Before a potentially destructive decision, authorize and snapshot the candidate and references. Check eligible versions outside the catalog transaction with bounded concurrency. Include retries, hidden versions and the actual destination. A confirmed absent file needs no lock. Advance the file deadline to the latest verified expiry. Keep only the outstanding hold and failed-check flags needed for reporting and bounded retries. They can coexist with a deadline and each other. Clear each flag only on a conclusive recheck. Recheck after expiry. A completed check can serve one catalog decision. Keeping a permanent inventory could miss later holds. Use summaries scoped to the actual removal set. Keep ordinary policy selection summary-only. Read individual references in bounded batches only after selection when inspection is due. A future deadline on an excluded file cannot delay cleanup. For large sets perform bounded inspection in the background, defer mutation until complete and reject unresolved manual attempts with a retryable explanation. Limit the physical cleaner to 100 file references per database per pass, shared by cascades and independent orphan inspection. Rotate candidates fairly, checkpoint the next reference, retry only due unresolved references and release a set only when all checks permit it. Back off unreachable entries.

Recheck a published hold only on a fresh authorized delete request or when ordinary retention selects the backup and inspection is due. Apply bounded backoff to repeated policy checks and stop them when the backup leaves the selection. A manual retry checks the held versions even during policy backoff. The stored hold alone must never short-circuit that check. Clear it only after confirming release and apply the remaining protection rules. Never replay a refused deletion.

A separate hold scan would keep querying backups retained forever. Instead, list reads and restart show the last known state. A bounded inspection already requested can finish, but a confirmed hold ends that attempt without starting another check. Deferred cleanup for files already removed from the catalog or never published continues on its own schedule.

For a large manual request persist inspection progress against the target, exact removal set, storage identities, generations and protection summaries. Return 409 `backup_protection_unknown` without a date while incomplete, subject to known hold precedence. Continue only inspection. Repeated requests join the same check. Keep a completed clearance for a fresh authorized request, including across restart. A refusal due to a hold cannot be reused as a clearance or as a substitute for rechecking the hold. Revalidate the snapshot, current conflicts and eligibility under the catalog locks. Reject changed results and resume inspection for the new set. On an unchanged clear set consume the result once in the removal transaction. Never enqueue deletion from inspection alone. Starting over on every request could prevent a large cascade from ever completing. An external hold that changes after inspection can still block physical cleanup.

Reacquire existing catalog locks, recheck eligibility, copies, destination identity, generation and dependency membership. If any changed, discard the decision and re-evaluate. Never hold the transaction open across a provider call. Preserve current interruption rules only for accepted operations. Serialize logical deletion and retention with secondary publication using the same database and config locks before locking the backup and copy rows in a consistent order. Re-read all stored copies under that guard. If publication won, discard stale clearance. If removal won, refuse publication and keep the unpublished file queued.

For manual physical deletion, retention batches and standalone orphan removal take the physical-history lock first, then the database and config locks shared with `LockBackupConfigForPublication` at `backend/internal/modules/backups/internal/physical/copying/publication_service.go:22`. Publication continues to take only the database and config guards before its copy locks, without acquiring the history lock, per `docs/architecture.md:399`. A full backup row alone cannot serialize shared or orphan WAL and timeline history. Revalidate the exact artifact and copy set under these locks. For manual deletion keep the single transaction in `backend/internal/modules/backups/internal/physical/backup_deletion_service.go:42`. Use the complete deletion path without a WAL budget. Commit every selected catalog change and cleanup request together before returning 204. A conflict before commit rolls back everything. A later hold defers physical cleanup. Committing a partial manual cascade could leave no accurate response if a later batch were blocked.

Only retention persists cascade membership with its first budgeted batch. A copy published first invalidates the snapshot and forces a complete recheck. When adding a storage, plan every remaining committed artifact in the same save, including marked artifacts. Preserve existing rows and insert missing PENDING rows as required by `docs/architecture.md:426`. Once the first batch commits, exclude marked artifacts from delivery and reject late publication under those shared database and config locks. Keep new rows pending. For a copy that failed before the exclusion, retain FAILING, the attempt count and the last sanitized error. Suspend retries without recording new failures and restore eligibility only if the artifact survives release. Apply the exclusion when choosing a recovery probe, claiming delivery after a successful probe, resuming after restart and reassigning a cleared list. Clear retry delays for eligible copies without changing cascade membership. Skip excluded rows before choosing the next eligible WAL so an excluded segment never blocks an unrelated chain. Defer cleanup of any protected unpublished bytes. Remove pending rows with their artifacts or resume delivery if the exclusion ends while an artifact survives. Skipping planning would leave a destination without a copy row. Persist exclusions and resume committed cascades before new selections. Recompute remaining membership under the shared locks after storage or policy edits, on restart and before each batch. If retention now keeps the chain, end its policy cascade, invalidate outstanding inspection and stop automatic hold checks. Resume eligible delivery immediately, even during a hold. Never recreate already removed artifacts. Release surviving artifacts outside the set and wake eligible delivery. If the root no longer exists or the cascade finishes, retire its exclusions for all survivors. An old cascade cannot claim newly unrelated files. Do not mark retained ancestors or independent branches. A check only between batches cannot recover already removed WAL. Recheck the remaining set before each subsequent batch. Remove all eligible orphan WAL before or in the same transaction as the orphaned history. Removing history first would make leftover segments appear to be waiting for history. A concurrent external extension after the decision can still prevent cleanup. The queue retains the obligation, but previously committed removal cannot restore a catalog entry. Recheck at physical deletion and never promise stronger cross-system atomicity.

Exclude the full remaining WAL set of every unresolved and active retention cascade from the standalone orphan sweep. Include segments before the full on orphaned timelines, even before the first batch and during backoff. Preserve this membership separately from the delivery exclusion that begins at the first commit. Recheck overlap under the history lock before orphan removal. Keep unrelated orphans eligible and release the reservation when a cascade completes or leaves selection. A refused manual request alone leaves no reservation. The next sweep can reclaim independently eligible orphans after release.

### Distinguish an explicit backup delete from administrative removal

Use a shared decision in the owning modules via `module.go`. Return 409 `backup_protected` with optional RFC 3339 UTC `protectedUntil` on a known lock. Resolve mixed evidence in this order for both the API and interface. A confirmed hold wins even over incomplete inspection. Otherwise an unresolved check wins over dates. Return a date only for the remaining timed case, using the latest verified expiry. Use 409 `backup_protection_unknown` on inspection failure. Extend the Problem contract and expose known protection on backup list/detail entries without per-row remote reads. On both the conflict and list item expose `inspectionState` as `PENDING` during an ongoing check or `FAILED` after failure. Omit it otherwise. Distinguish timed protection and indefinite hold as before. Show no warning or date for an unchecked file. Its delete action lets the server perform the first check. Refresh after conflicts and expiry. Recheck on the server even when the action was enabled. A manual refusal never creates a delayed manual request.

For database deletion, storage removal or replacement and workspace transfer, preserve the current catalog transaction and the existing set of removed files. Do not query an unavailable old destination during that transaction. Warn before confirmation. Extend `BackupConfigStorageRemovalImpact` (`backend/api/openapi.yaml:8294`) with required boolean `hasCopiesToRemove` computed from the complete removal plan, including when the current config is empty. For physical changes combine directly removed stored copies with all stored copies of cascaded backups in `StorageRemovalPlan.Backups` (`backend/internal/modules/backups/internal/physical/chains/storage_removal_plan.go:16`). Counting removed destinations alone misses descendants in retained storages. Count stored WAL and timeline history copies even without a completed full or incremental. For physical configurations bypass both completed-count shortcuts at `frontend/src/pages/databases/backup-config/ui/EditBackupConfigSection.tsx:125` and line 144. When reassigning after clearing, resolve candidate dropped destinations from workspace storages even at zero completed backups. Request impact whenever physical candidates exist. Do not silently save on a failed estimate. If no destination is a candidate, save without a request or warning. Return required `affectedStorageIds` as the distinct authorized IDs with actual dropped copies, empty when none are visible. From the same post-removal plan return required `retainedBackupStorageIds` for visible destinations retaining completed backup copies. A retained destination can appear in both the loss and survival lists. Ignore pending or failing copies. Count dropped WAL and history copies directly from the removal plan without looking up where other copies of those files remain. Resolve names through the visible storage list. Candidate IDs alone include unused destinations. Where a name is inaccessible, use a generic warning and preserve existing access limits. In `frontend/src/pages/databases/backup-config/ui/EditBackupConfigSection.tsx:150`, require confirmation if that flag is true even with zero lost backups and segments. Pure reordering, additions and clearing an assignment that keeps all history need no new warning. A blanket ban could force users to maintain a decommissioned database for years.

### Separate the lock deadline from retry timing

Reuse the original destination and optional deadline from `add-s3-compliance-lock`, including for unpublished writes. Keep one summary per file and use the queue for scheduling. Have `PendingDeletionRepository.ClaimDue` join that summary by immutable file reference and honor both `not_before` and the verified minimum. Use the existing retry schedule for due reinspection. Count every obligation as pending. For overdue counts use the same later eligibility time as ClaimDue, including future deadlines. If an administrative removal or an interrupted write bypassed catalog inspection, the worker performs the first check. Compare the original credential-free destination identity with the actual settings snapshot before any lookup and again at acceptance. A mismatch blocks the attempt without contacting the replacement, preserving the original binding, deadline and request. For legacy records lacking identity, bind the migration-time destination as the best available address and disclose that earlier address changes cannot be reconstructed. Duplicate requests, lease recovery and restart cannot move the protection floor earlier. Track holds and unknowns for bounded reinspection, keeping existing sanitized diagnostics and generation checks. A future known date is waiting, not a series of failed attempts. Update the worker at `backend/internal/modules/storages/internal/files/deletion_job.go:103` to refresh protection on provider refusal. Before the worker or immediate cancellation cleanup deletes any committed version, inspect the entire logical file. Abort unfinished multipart sessions separately. If a deadline, hold or uncertain result prevents removal, update the deadline and retry flags and make no committed-object deletion calls. Resume version-aware batches only after full clearance. Use the temporary checkpoints from `delete-s3-object-versions` for long inventories. Keep version IDs only for the active scan and deletion work. The scan cycle belongs to the immutable obligation ID and destination, independently of the lease generation that changes on every claim at `pending_deletion_repository.go:234`. Within a transaction compare the current generation and lease before every checkpoint update, batch acknowledgement or completion. Only discovery and inventory comparison resume at page boundaries after a new claim or restart. Start protection checks again at the first owned version. The attempt that deletes must clear every version in that attempt, even if the inventory has not changed. A timeout defers the whole file. A hold can change without a new version. A stale claim cannot write. Reset on a new obligation, a changed inventory or invalid continuation, never on a lease change alone. A generic permission failure remains an error. Release only after permanent absence. Unpublished uploads need cleanup even if no receipt was spent. Keep intentional cleanup abandonment and lost-server recovery exceptions intact.

## Screens

Use existing localized actions and confirmations. The following sketches show changed areas in display order. Render dates in the user's locale with a time zone. Show only the applicable message. Avoid exposing another workspace's destination.

```text
Logical backups / Physical backups
  [Existing row and restore or download action]
  [Delete disabled]  Protected until Dec 30, 2026, 14:00 UTC
  [Delete]           At the last check, storage prevented deletion
                     of this backup. Try again after your storage
                     administrator removes the restriction.
  [Delete]           Could not check deletion protection.
                     Try again or ask your storage administrator
                     to check access.
  [Delete disabled]  Checking deletion protection. Please wait.
```

Disable Delete for a future deadline only when there is no hold or unresolved check. A failed check permits a confirmed retry even with a known deadline. Disable Delete while inspection is pending.

First-page polling alone leaves older rows stale (`frontend/src/shared/hooks/usePolledPagedList.ts:26`, `frontend/src/shared/lib/PagedListController.ts:138`). While any loaded row is pending, follow the current filtered list's fresh cursors on the visible refresh cycle until all pending IDs are found or the list ends. Update matching rows by ID without losing other loaded pages, pagination position or selection. Drop missing rows only after a complete successful traversal. Keep pending status on transient errors and retry on the next cycle. Avoid overlapping scans. Stop on completion, unmount or context change and reject stale responses. After clearance enable Delete and require fresh confirmation. Keep Delete available on a recorded hold, including a hold with a deadline. Always show the deletion confirmation on retry. Distinguish an in-progress inspection from a failed check with the inspection state on the conflict and refreshed list. In a stale confirmation replace the action with the server's reason and Close. Preserve the existing primary restore or download action. In physical rows include dependent protection when known.

```text
Delete backup?
  This backup is protected until Dec 30, 2026, 14:00 UTC.
                                                    [Close]

Delete full backup from Dec 10, 2026, 14:00 UTC?
  At the last check, storage prevented deletion of this backup.
  Try again after your storage administrator removes the restriction.
  If protection has ended, confirming will delete the backup
  and all incremental backups that depend on it.
                              [Cancel] [Delete backup]

Delete database prod-db?
  [Existing consequences]
  You will lose access to these backups in Databasus.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Delete database]

Remove storage A from backups?
  [Existing loss counts and retained completed backups]
  Copies in A will become unavailable immediately.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Remove storages and save]

Change backup storage to B?
  [If copying is incomplete and backups or WAL will be lost]
  Sync has not finished. Anything stored only in the removed
  storage will be lost.
  [Existing logical backup count or physical loss summary]
  Full backups to delete: 1
  Incremental backups to delete: 2
  WAL segments to delete: 4
  Periods of lost WAL, newest first:
  Dec 10, 2026, 14:00 UTC - Dec 10, 2026, 14:30 UTC
  Copies in A will become unavailable immediately.
  [If B also loses dependent copies]
  B will lose copies that depend on the removed backups.
  [If completed backups survive]
  Other backups in B will be kept.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Change storage and save]

Transfer database prod-db?
  [Existing destination and loss summary]
  Copies in A will become unavailable immediately.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Transfer database]
```

For a hold retry use the selected backup type and localized date, retaining the existing dependency warning for physical backups. Omit that warning for logical backups. For replacement keep the existing incomplete-sync warning, applicable loss counts and localized lost WAL periods from `StorageRemovalDescription.tsx`. For storage changes show the dependent-copy warning for retained destinations in `affectedStorageIds`. Show the backup survival line only for destinations in `retainedBackupStorageIds`. Omit it when the list is empty. On estimate failure show “Could not check which copies would be removed. Try again.” Keep the draft and send no save. Use the same warning for logical and physical configuration confirmations. Preserve existing controls and destructive styling. Update retention hints for time, count, GFS and physical policy controls in place, retaining policy explanations.

```text
Backup settings
  Retention  [Existing policy and values]
  Protected backups can stay longer than this policy requires.
                                             [Save changes]
```

## Risks / Trade-offs

- Stricter checks can retain more data when inspection rights are absent. Expose a distinct check failure and document the needed rights. Preserve other databases' progress.
- A released hold can remain visible until the next removal attempt. Label it as the last check and keep a confirmed retry available.
- Long-lived locks increase storage charges. Retaining all copies avoids surprising partial restores. Administrative removal still ends application access immediately.
- A release with upload settings alone can hide protected backups. Deploy all three changes together. The version-aware worker must never run without destination binding and the catalog guards.

## Migration Plan

Use an independent Goose migration for cascade membership and inspection progress. It must work before or after the single summary migration in `add-s3-compliance-lock`, which creates the destination, deadline and both check flags together. Avoid cross-migration references within the release (`docs/architecture.md:189`). Reuse existing scheduling fields. Start with no known holds or failed checks. Leave missing deadlines unset and inspect on removal. Test upgrade and restart with pending work. Reserve down migrations for isolated tests. Older binaries refuse a newer schema under `docs/architecture.md:195`. Repair production forward using a compatible build preserving file summaries, cascade progress, generations and cleanup obligations.
