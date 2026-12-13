# Design

## Context

Logical selection runs at `backend/internal/modules/backups/internal/logical/backup_retention_service.go:38`. Manual removal locks the row at `logical/service.go:187` and queues stored copies at line 526. Physical removal at `backend/internal/modules/backups/internal/physical/chains/service.go:183` can commit a WAL batch before touching incrementals. The incremental subtree is selected at line 140. Instance archives expire per destination at `backend/internal/modules/instancebackups/internal/catalog/retention_service.go:26`. The current queue can advance a repeated request at `backend/internal/modules/storages/internal/files/pending_deletion_repository.go:169`.

## Goals / Non-Goals

Preserve restore access through known protection and make successful administrative changes independent of storage availability. Keep existing ownership, transaction and access boundaries in `docs/architecture.md:323`, `backend/AGENTS.md` and `frontend/AGENTS.md`. This does not provide an atomic transaction between an external storage service and PostgreSQL.

## Decisions

### Select first, then protect the removal set

Use the existing time, count, GFS, chain, full-only and combined selectors. Never reduce their ordinary retained set to make room for protected extras. Follow existing minimum age, active restore, running backup, source cluster, grace, ownership and newest-instance-copy guards. Manual deletion ignores policy age but respects current conflict precedence. Protect a logical backup as one unit. Evaluate each instance archive separately in each destination. Filter protected and unresolved copies before batching eligible IDs and preserve the newest successful archive in each destination. For a physical removal, derive the actual affected subtree, copies, manifests, owned WAL spans and orphaned timeline history before even the first budgeted batch. Include every segment selected by `deleteUnreferencedTimelineWal` when orphan history disappears, even WAL before the full's start (`backend/internal/modules/backups/internal/physical/chains/service.go:504`). Exclude protected siblings outside the subtree, a retained full in dependents-only cleanup and shared recovery data that must survive. Check standalone orphan sweeps too. Checking only the selected full backup could destroy a locked incremental's recovery path.

### Use evidence without holding database locks over the network

Use the storage module's evidence from `add-s3-compliance-lock`. A known future deadline is a lower bound. Aggregate maximum dates and outstanding holds across the affected set. Missing historical S3 evidence requires lazy inspection. Confirm a lack of protection from provider capabilities or exact version retention and legal hold responses. Treat inherited protection as binding regardless of mode. Never infer absence from a 403 or missing metadata. Non-S3 providers retain their existing path.

Before a potentially destructive decision, authorize and snapshot the candidate and references. Check eligible versions outside the catalog transaction with bounded concurrency. Include retries, hidden versions and the actual destination. A confirmed absent file needs no lock. Persist verified evidence, recheck after expiry, and retry unknown states and holds with bounded backoff. Use summaries scoped to the actual removal set. Keep ordinary policy selection summary-only. Read individual references in bounded batches only after selection when inspection is due. A future deadline on an excluded file cannot delay cleanup. For large sets perform bounded inspection in the background, defer mutation until complete and reject unresolved manual attempts with a retryable explanation. Limit the physical cleaner to 100 file references per database per pass, shared by cascades and independent orphan inspection. Rotate candidates fairly, checkpoint the next reference, retry only due unresolved references and release a set only when all checks permit it. Back off unreachable entries. The separate background check of stored holds runs even for backups kept forever, using bounded pages, fair scheduling and a one-hour retry ceiling per hold. Refresh the action on the next list read after clearance. Never resubmit an earlier manual request. Per-minute remote scans of every segment would overload large installations.

Reacquire existing catalog locks, recheck eligibility, copies, destination identity, generation and dependency membership. If any changed, discard the decision and re-evaluate. Never hold the transaction open across a provider call. Preserve current interruption rules only for accepted operations. Serialize logical deletion and retention with secondary publication using the same database and config locks before locking the backup and copy rows in a consistent order. Re-read all stored copies under that guard. If publication won, discard stale clearance. If removal won, refuse publication and keep the unpublished file queued.

For physical cascade batches and standalone orphan removal take the physical-history lock first, then the database and config locks shared with `LockBackupConfigForPublication` at `backend/internal/modules/backups/internal/physical/copying/publication_service.go:22`. Publication continues to take only the database and config guards before its copy locks, without acquiring the history lock, per `docs/architecture.md:399`. A full backup row alone cannot serialize shared or orphan WAL and timeline history. Revalidate the exact artifact and copy set under these locks before committing the first batch and persisting cascade membership together. A copy published first invalidates the snapshot and forces a complete recheck. When adding a storage, plan every remaining committed artifact in the same save, including marked artifacts. Preserve existing rows and insert missing PENDING rows as required by `docs/architecture.md:426`. Once the first batch commits, exclude marked artifacts from delivery and reject late publication under those shared database and config locks. Keep new rows pending. For a copy that failed before the exclusion, retain FAILING, the attempt count and the last sanitized error. Suspend retries without recording new failures and restore eligibility only if the artifact survives release. Apply the exclusion when choosing a recovery probe, claiming delivery after a successful probe, resuming after restart and reassigning a cleared list. Clear retry delays for eligible copies without changing cascade membership. Skip excluded rows before choosing the next eligible WAL so an excluded segment never blocks an unrelated chain. Defer cleanup of any protected unpublished bytes. Remove pending rows with their artifacts or resume delivery if the exclusion ends while an artifact survives. Skipping planning would leave a destination without a copy row. Persist this exclusion across restarts, resume committed cascades before considering new selections, and retire it with the last affected row. Do not mark retained ancestors or independent branches. A check only between batches cannot recover already removed WAL. Before each subsequent batch recheck the remaining set. A concurrent external extension after the decision can still prevent cleanup. The queue retains the obligation, but previously committed removal cannot restore a catalog entry. Recheck at physical deletion and never promise stronger cross-system atomicity.

### Distinguish an explicit backup delete from administrative removal

Use a shared decision in the owning modules via `module.go`. Return 409 `backup_protected` with optional RFC 3339 UTC `protectedUntil` on a known lock. Resolve mixed evidence in this order for both the API and interface. A confirmed hold wins even over incomplete inspection. Otherwise an unresolved check wins over dates. Return a date only for the remaining timed case, using the latest verified expiry. Use 409 `backup_protection_unknown` on inspection failure. Extend the Problem contract and expose known protection on backup list/detail entries without per-row remote reads. Include a discriminated state for timed protection, indefinite hold and failed verification. Absence of a cached decision allows a server check. Refresh after conflicts and expiry. Recheck on the server even when the action was enabled. A manual refusal never creates a delayed manual request.

For database deletion, storage removal or replacement and workspace transfer, preserve the current catalog transaction and the existing set of removed files. Do not query an unavailable old destination during that transaction. Warn before confirmation. Extend `BackupConfigStorageRemovalImpact` (`backend/api/openapi.yaml:8294`) with required boolean `hasCopiesToRemove` computed from actual stored copies outside the proposed retained set, including when the current config is empty. Count stored WAL and timeline history copies even without a completed full or incremental. For physical configurations bypass both completed-count shortcuts at `frontend/src/pages/databases/backup-config/ui/EditBackupConfigSection.tsx:125` and line 144. When reassigning after clearing, resolve candidate dropped destinations from workspace storages even at zero completed backups. Request impact whenever physical candidates exist. Do not silently save on a failed estimate. If no destination is a candidate, save without a request or warning. Include only authorized affected storage IDs in the estimate, resolving their names through the visible storage list. Where a name is inaccessible, use a generic warning and preserve existing access limits. In `frontend/src/pages/databases/backup-config/ui/EditBackupConfigSection.tsx:150`, require confirmation if that flag is true even with zero lost backups and segments. Pure reordering, additions and clearing an assignment that keeps all history need no new warning. A blanket ban could force users to maintain a decommissioned database for years.

### Separate the lock deadline from retry timing

Reuse the single durable per-file evidence record from `add-s3-compliance-lock`, including for unpublished writes. Do not duplicate protection fields in the queue. Have `PendingDeletionRepository.ClaimDue` join evidence by immutable file reference and honor both `not_before` and the verified minimum. Use the existing retry schedule for due reinspection. Count every obligation as pending. For overdue counts use the same later eligibility time as ClaimDue, including future deadlines. Absence of S3 evidence means inspection is needed. Compare the original credential-free destination identity with the actual settings snapshot before any lookup and again at acceptance. A mismatch blocks the attempt without contacting the replacement, preserving the original evidence and request. For legacy records lacking identity, bind the migration-time destination as the best available address and disclose that earlier address changes cannot be reconstructed. Duplicate requests, lease recovery and restart cannot move the protection floor earlier. Track holds and unknowns for bounded reinspection, keeping existing sanitized diagnostics and generation checks. A future known date is waiting, not a series of failed attempts. Update the worker at `backend/internal/modules/storages/internal/files/deletion_job.go:103` to refresh protection on provider refusal. Before the worker or immediate cancellation cleanup deletes any committed version, inspect the entire logical file. Abort unfinished multipart sessions separately. If a deadline, hold or uncertain result prevents removal, persist the combined evidence and make no committed-object deletion calls. Resume version-aware batches only after full clearance. Use the checkpoints from `delete-s3-object-versions` for long inventories. The scan cycle belongs to the immutable obligation ID and destination, independently of the lease generation that changes on every claim at `pending_deletion_repository.go:234`. Within a transaction compare the current generation and lease before every checkpoint update, batch acknowledgement or completion. A new claim resumes the last complete page even after restart. A stale claim cannot write. Reset on a new obligation, a changed inventory or invalid continuation, never on a lease change alone. A generic permission failure remains an error. Release only after permanent absence. Unpublished uploads need cleanup even if no receipt was spent. Keep intentional cleanup abandonment and lost-server recovery exceptions intact.

## Screens

Use existing localized actions and confirmations. The following sketches show changed areas in display order. Render dates in the user's locale with a time zone. Show only the applicable message. Avoid exposing another workspace's destination.

```text
Logical backups / Physical backups
  [Existing row and restore or download action]
  [Delete disabled]  Protected until Dec 30, 2026, 14:00 UTC
  [Hold]             This backup cannot be deleted until your storage
                     administrator releases the hold.
  [Check failed]     Could not check protection. Try again.
```

Keep a failed check retryable through the existing delete action. In a stale confirmation replace the action with the server's reason and Close. Preserve the existing primary restore or download action. In physical rows include dependent protection when known.

```text
Delete backup?
  This backup is protected until Dec 30, 2026, 14:00 UTC.
                                                    [Close]

Delete database prod-db?
  [Existing consequences]
  You will lose access to these backups in Databasus.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Delete database]

Remove storage A from backups?
  [Existing counts of lost backups and surviving copies]
  Copies in A will become unavailable immediately.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Remove storages and save]

Change backup storage to B?
  Copies in A will become unavailable immediately.
  Backups in B will remain available.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Change storage and save]

Transfer database prod-db?
  [Existing destination and loss summary]
  Copies in A will become unavailable immediately.
  Protected files may incur charges until cleanup finishes.
                                [Cancel] [Transfer database]
```

Show the surviving-copy line only for confirmed remaining copies. On estimate failure show “Could not check which copies would be removed. Try again.” Keep the draft and send no save. Use the same warning for logical and physical configuration confirmations. Preserve existing controls and destructive styling. Update retention hints for time, count, GFS and physical policy controls in place, retaining policy explanations.

```text
Backup settings
  Retention  [Existing policy and values]
  Protected backups can stay longer than this policy requires.
                                             [Save changes]
```

## Risks / Trade-offs

- Stricter checks can retain more data when inspection rights are absent. Expose a distinct check failure and document the needed rights. Preserve other databases' progress.
- Long-lived locks increase storage charges. Retaining all copies avoids surprising partial restores. Administrative removal still ends application access immediately.
- A release with upload settings alone can hide protected backups. Deploy all three changes together. The version-aware worker must never run without destination binding and the catalog guards.

## Migration Plan

Add durable cascade membership with Goose independently of migration order, reusing existing evidence and scheduling fields. Backfill no inferred dates. Inspect existing references lazily. Test upgrade and restart with pending work. Reserve down migrations for isolated tests. Older binaries refuse a newer schema under `docs/architecture.md:195`. Repair production forward using a compatible build preserving evidence, cascade progress, generations and cleanup obligations.
