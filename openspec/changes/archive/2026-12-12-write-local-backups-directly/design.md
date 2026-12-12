# Design

## Context

See [the proposal](proposal.md) for the failure on NFS. Local storage currently fills a file in the instance temporary folder before it opens the destination. Across mounts it copies the whole file again and writes under the final name during that copy (`backend/internal/modules/storages/internal/providers/local/provider.go:98-173,340-383`). The selected folder already has confined access through the data directory (`backend/internal/modules/storages/internal/providers/local/storage_folder.go:36-83`).

## Goals / Non-Goals

**Goals**

Keep a single bounded stream to the selected volume. Every write of backup bytes must have a durable cleanup obligation until the copy commits.

**Non-Goals**

No filesystem discovery of backups, directory sweeps of mounted storage, mount detection or changes to the semantics of an ordinary restart versus a recovery from a snapshot.

## Decisions

### Write through the selected folder from the first byte

Follow the provider boundary in `backend/AGENTS.md:75-81` and the bounded stream in `docs/architecture.md:309-318`. Change only the local provider's write path. Open or create the confined storage folder and any nested parents before consuming the stream. Create the unique attempt file through that root. Keep the existing sub-path, reserved-folder and symbolic link restrictions. Avoid following a pre-existing leaf link or truncating its target. Use exclusive creation for the fresh attempt name.

Reuse the cancellation-aware copy loop. Check cancellation before starting, between chunks and before reporting success. Always close an opened file, including on early returns. Require EOF, successful sync and a checked close for success. Propagate write, sync and close errors to the caller. Remove the staging path, rename and cross-device copy branch. Keep names and stored bytes unchanged for archives, manifests, WAL, history and secondary copies.

A configurable shared staging directory would still require space for all concurrent archives and could still cross mounts. An adjacent temporary name would avoid the second copy but would require another name to clean up and a rename. A rename cannot establish that the manifest and catalog commit succeeded.

### Let the catalog decide whether a file is usable

Follow `backend/AGENTS.md:101-106` and `docs/architecture.md:322-342`. Each attempt already has its own filename. The file store already protects active writes, commits a deletion record independently and releases that record as part of publication (`backend/internal/modules/storages/internal/files/store.go:65-166`). Physical publication confirms the receipts and plans copies in the same transaction (`backend/internal/modules/backups/internal/physical/catalog/backup_lifecycle_service.go:208-264`).

Keep those entry points. A successful save means the bytes reached storage. Only committed copies qualify for reads by Databasus. A file existence check would admit a growing archive and a closed archive whose manifest failed. Update the File store definition in `docs/glossary.md` with the registration boundary and empty-file exception. Document the visibility distinction in the backup data flow and stored files sections of `docs/architecture.md`, including the fact that choosing a host directory as the destination still consumes space there.

### Register the new file before the first byte

Keep the live-writer set and existing per-file advisory lock from before creation until the writer exits. They keep the deletion worker away from the active file. Resolve the storage and let the local provider call the file store's registration function immediately after exclusive creation. Other providers keep registration before the provider starts saving. A failed lookup or exclusive create returns without registering a new deletion. Keep this distinction inside the storage module.

1. Under write protection, check for a pending deletion for this storage and name before opening the file. A worker that already claimed a deletion can still unlink the destination. Refuse the write if the obligation exists. Open the final file exclusively. A regular file or link already there ends the attempt without touching that entry.
2. Run `InsertIfAbsent` once with the protected ID in an independent transaction. For writes subject to storage switches, check the selection in that transaction as described below. Keep its storage lock and unique key. A missing storage, conflicting row or internal database error stops the save before any source read. Close and try to unlink only the empty file just created. Report cleanup errors alongside the registration error. Leave any prior request and its schedule intact. If the commit succeeded but the reply was lost, the worker can safely find the file absent.
3. Stream through the same open handle. Keep the existing post-save deadline refresh, generation check and transactional receipt confirmation. No extra ownership update or schema change is needed.

A crash before registration can leave an empty file. After restart it is indistinguishable from an existing empty file. Leave it alone. Once the insert commits, the queue covers even an empty file.

### Let registration decide whether cleanup blocks deletion

Keep the storage and workspace deletion checks in `backend/internal/modules/storages/internal/storage/deletion_service.go` unchanged. The existing storage row locks order removal and registration without a new advisory lock on the storage.

- If deletion commits first, the storage lookup or the registration insert finds no storage. A writer that already opened its destination closes it and tries to remove that empty file through the same confined folder. If removal fails, it reports both errors. Only an empty file can remain. No payload, receipt or queue entry survives.
- If registration takes the row lock first, deletion waits for that short transaction. A committed registration counts as pending cleanup. Ordinary storage or workspace deletion returns `cleanup_pending` when no higher-priority refusal applies. Explicit storage abandonment keeps its existing behavior.

### Discard unfinished attempts without claiming a filename

For committed files keep `InsertOrTake` (`backend/internal/modules/storages/internal/files/pending_deletion_repository.go:65-132`). For discarded local attempts apply only its update to an existing row in the catalog transaction. Preserve generation invalidation, retry backoff, original cleanup scope and the wake after commit. A missing row is a successful no-op. Inserting a deletion from a planned name could destroy a file after a collision, including on a repeated cleanup request.

Use the copy state in the transaction that removes or invalidates it. Separate stored and unfinished copies in mixed removals, including physical database deletion and storage changes. Apply the same rule to the archive and manifest independently. Keep provider selection in storages and leave remote cleanup unchanged.

For caller cleanup of a write attempt, require the matching pending ID. A successful save has it on the receipt. On an error after registration the store can return that ID in a typed error, without a receipt. A failure before registration or a conflicting insert grants no such ID. Skip that discard entirely, including the WAL error branch and the deferred history discard (`physical/walstreaming/wal_upload.go` and `physical/timelines/history_upload.go` under `backend/internal/modules/backups/internal`). Never fall back to a name-only update for these calls. If the registration outcome is uncertain, any committed row remains subject to its own deadline.

### Reject a stale destination at registration

Use the config locks a save already takes (`backend/internal/modules/backups/internal/config/backup_config_lock_service.go`). Declare a local file registration event in `backend/internal/modules/storages/module.go`. Direct and background writes carry the captured database ID, selection ID and, where applicable, history generation as data. Subscribe the backups handler in `backend/internal/app/wiring.go` following "How modules talk" in `docs/architecture.md`. Storages publishes the event synchronously inside its independent registration transaction before inserting the pending row. The backups handler checks the selection in that transaction. An error aborts registration. Release the locks before streaming and repeat the existing publication check at commit.

- For physical FULL, INCR, manifest, WAL and history files, reuse `CheckStoragePublication` with the captured selection ID and history generation. For logical and physical secondary copies, use `LockBackupConfigForPublication` and check the claimed selection ID. A reorder keeps that ID. Removing and adding the same storage creates a new one.
- Primary logical dumps already prevent removal of their active destination. Keep the existing rules for clearing the list. Databasus instance backups use their own destination rules. Neither path needs a new config check. Remote writes keep their existing registration order.
- If the switch commits first, reject the obsolete selection before inserting anything. Close and try to remove the empty target. Propagate the stale selection error through the stream and copy callers before classifying provider errors. Follow existing cancellation and stale publication rules, including returning a retained secondary copy to waiting. Superseded work does not count as a failed write and neither opens nor extends a storage write incident. Do not publish the file or send a success notification. If the switch rolls back, registration can proceed. A genuine failure to read the config still fails the attempt.
- A failure during lookup or exclusive creation can bypass the event. Before counting a local target error as a failed write, WAL, history and copy callers recheck the captured selection and applicable generation under the same config locks in a short transaction. Record a failed write only for a still-current attempt, within that transaction. Use a transaction-aware entry point for this path because `RecordWriteFailure` detaches its context from the transaction. Reuse the incident repository's existing operation. A reset can invalidate a generation while retaining the same selection. Preserve the underlying error for diagnostics. If validation itself fails, report that failure and leave incident state unchanged. Keep existing cancellation and source-read exclusions.
- If registration commits first, a switch can take the row under the existing cleanup rules. Keep the current attribution of requests and the lookup in `GetOriginalCleanupScopes`. A file known only to a running copy can remain outside the switch count when no attributed request is left to identify its workspace. Its independent queue row still guarantees removal. Never guess a workspace from a later transfer.

Keep the existing transfer and storage row locks. There is no new batch of storage locks, process-wide synchronization or workspace handoff. A removal without a switch can still invalidate a running attempt. If it cannot take a registration yet, the catalog rejects late publication and the unclaimed row remains due even if the caller stops. Preserve an identifiable earlier scope through the existing lookup. Otherwise leave the request unscoped.

### Delete the exact target through the current queue

Delete the registered name through the same confined folder without creating parents. Remove the temporary-path unlink from `backend/internal/modules/storages/internal/providers/local/provider.go:228-245`. Confirmed absence succeeds. On any other error, propagate it so the deletion job retries. Avoid scanning by age, extension or backup ID because workspaces and concurrent attempts can share a directory.

- A failed save after registration requests immediate eligibility. Today the internal database context still carries cancellation (`backend/internal/lib/database/transaction.go:94-99`, `backend/internal/modules/storages/internal/files/store.go:97-122`). Give the scheduling update a fresh two-second timeout detached from cancellation and the caller transaction, retaining the generation check. Keep the write error primary and log a scheduling failure. The original durable record remains due at its existing deadline if the update fails, normally within the 15-minute commit window. Leaving the live set wakes the job.
- On ordinary startup, primary logical backups left running become `FAILED` and physical backups become `ERROR` with `APPLICATION_RESTART`. Both paths request deletion of known files, including the physical manifest (`backend/internal/modules/backups/internal/logical/startup_recovery_service.go:15-38`, `backend/internal/modules/backups/internal/logical/backup_run_service.go:282-293`, `backend/internal/modules/backups/internal/physical/catalog/backup_lifecycle_service.go:124-139,182-188,299-308`).
- Interrupted secondary attempts return to pending. The queue covers their registered files. An unregistered empty file may remain. Delivery retries with fresh names independently of when the old deletion runs (`backend/internal/modules/backups/internal/logical/startup_recovery_service.go:31-38`, `backend/internal/modules/backups/internal/physical/copying/copy_repository.go:214-226`).
- The first background pass handles due records. Other unconfirmed writes remain covered by their commit window and failed deletions keep their retry schedule (`backend/internal/modules/storages/internal/files/pending_deletion_repository.go:116-126`, `backend/internal/modules/storages/module.go:94-103`, `backend/internal/lib/background/runner.go:32-35`). Do not block startup on a network share or bypass live-write protection with a second remover.

### Use one probe for each folder

Replace the separate probe implementations in `backend/internal/modules/storages/internal/providers/local/provider.go:248-286` and `probe.go:21-45` with one operation on a confined folder. Save a small payload through the direct writer under a unique `.databasus-storage-test-` name. Sync, close and delete through the same confined path. Arrange cleanup as soon as exclusive creation succeeds. Preserve the primary error and report any removal error. Never remove an entry the probe did not create.

Saved and unsaved connection checks run this operation once at the destination. For `--test-storage`, prepare both directories and run it separately in the instance temporary folder and default backup folder. Keep the command independent of the internal database. Preserve path, operation, identity and permissions guidance. The split-mount test inspects both paths inside the live container. File-based restores still need temporary space (`backend/internal/engines/postgresql/logical/restore.go:83-93`).

## Risks / Trade-offs

- [External consumers can read incomplete bytes] → Document the visibility change. Consumers must rely on the committed copy in Databasus.
- [A slow share holds the source open longer] → Preserve bounded backpressure, cancellation and existing timeouts. Never switch to a host copy when a mount reports a write error.
- [A disconnected share delays reclamation] → Keep retryable errors visible. As with existing reads and deletions, operators must keep the correct volume mounted. An absent mount exposing an empty underlying directory is indistinguishable from an empty destination.

## Migration Plan

Keep the queue schema, ID generation and existing files in place. The worker resolves old and new local requests against the destination only. The dedicated temporary folder already gets a full sweep before modules start (`backend/internal/app/server.go:40-54`). It is the sole owner of cleanup for staged archives from earlier releases.

In `backend/internal/app/startup_cleanup.go`, continue after a removal failure and report the errors to the existing startup logger. A failed directory read also gets logged. Startup continues. Leftovers may occupy host space until the next successful startup sweep. The worker never inspects temporary namesakes or waits for temporary access. Do not retry a sweep during normal operation because restores may then be using that directory.
