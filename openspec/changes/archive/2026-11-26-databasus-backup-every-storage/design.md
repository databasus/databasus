# Design

## Context

The reason for the change is in the Why section of proposal.md. This document covers only what shapes the implementation.

In these artifacts, a destination is the Databasus backup destination from `docs/glossary.md`: a storage that receives the copy of the next run. Code and the API use the same word, destination.

- Today destinations live in one table, `instancebackups_destinations` (`backend/migrations/20261114100000_instance_backups.sql:55`). Each row means "root admin chose this storage" and also holds the delivery state: `selection_generation`, `selected_at`, `outstanding_due_at`, `last_successful_snapshot_at`, `last_error` (`backend/internal/modules/instancebackups/internal/configs/config.go:94`). The foreign key to `storages` uses `ON DELETE RESTRICT` (`backend/migrations/20261114100000_instance_backups.sql:69`).
- Saving the settings first locks the config row (`getForUpdate`). Then it takes a share lock on the selected storages through `storages.GetStoragesBlockingChanges` (`backend/internal/modules/instancebackups/internal/configs/service.go:366`). It writes `OutstandingDueAt = now` for each added destination, so the first deadline falls 15 minutes after the selection. Any addition sets `is_run_requested`, which requests a backup at once (`configs/service.go:400`–`450`).
- Deleting a storage or a workspace locks the storage rows `FOR UPDATE` and calls the `StorageDeleting` subscribers in its own transaction (`backend/internal/modules/storages/internal/storage/deletion_service.go:35`, `:99`, `:128`). The `instancebackups` subscriber refuses if the storage is selected (`configs/service.go:142`). It also unlinks the historical copies (`backend/internal/modules/instancebackups/internal/catalog/service.go:185`).
- Publishing a copy calls `configs.RecordDelivery`. That function first locks the destination row through `getCurrentForUpdate` (`configs/service.go:194`, `configs/destination_repository.go:70`). Then it locks the config row through `MarkProtected` (`configs/service.go:156`).
- The production job runs once a minute. It reads destinations twice. The first read decides whether a run is due (`backend/internal/modules/instancebackups/internal/catalog/production_service.go:51`). The second plans the copies after the dump (`production_service.go:116`).
- `assessDestination` computes the health of one destination (`backend/internal/modules/instancebackups/internal/health/service.go:131`). `combineHealth` assembles the health of the installation (`health/service.go:156`). An incident opens for any health other than "healthy" and the waiting states (`health/incident.go:77`, `health/incident_service.go:78`).
- The API already returns the status of each copy and `storageId: null` for a copy whose storage was deleted (`backend/api/openapi.yaml`, schema `InstanceBackupCopy`). The circles in the backup row therefore need no new data.

`backend/AGENTS.md` and `frontend/AGENTS.md` set these constraints:

- a domain rule lives in the module that owns the data, and other modules reach it only through `module.go`;
- migrations use `RESTRICT` between modules, and enum values are stored as `TEXT`;
- names state intent, boolean fields start with `is`, `can`, `has` or `should`, and the client keeps the words of the API;
- interface copy comes only from the dictionaries of all languages.

The "Databasus backups and recovery" section of `docs/architecture.md` describes the `instancebackups` module.

## Goals / Non-Goals

**Goals:**

- Destinations are computed from the mode, the exclusions and the manual selection. The "Destinations reference storages" rule from `docs/architecture.md` still holds: a destination is a reference to a storage, not a copy of its settings.
- A storage created by anyone shows up in the status as a destination at once. It receives its first copy no later than the next run. No separate event between modules is needed for this.
- Protection of the last destination holds under concurrent deletions, settings changes and publications, and it causes no deadlocks.

**Non-Goals:**

- Erasing archives when a storage is deleted or excluded.
- Changing the format of `instancebackups_copies` or the delivery and retry logic.

## Decisions

### 1. Mode, exclusions and manual selection are stored separately, and destinations are computed

The schema changes as follows:

- `instancebackups_configs` gets the column `should_back_up_every_storage BOOLEAN NOT NULL DEFAULT TRUE`.
- A new exclusions table appears: `instancebackups_excluded_storages (storage_id, excluded_at)`.
- The manual selection moves to `instancebackups_selected_storages (storage_id, selected_at)`. The `instancebackups_destinations` table is no longer needed. Its state moves as described in decision 2.

One function in `configs` computes the set of destinations:

- in every-storage mode: `storages.GetAllStorages` minus the exclusions;
- in manual mode: the manual selection.

Rejected:

- **Add every new storage to the manual selection.** The list would then have to stay in sync with the creation, transfer and recovery of storages. The user also explicitly asked not to materialize "every storage".
- **One list whose meaning flips**, where the list means exclusions while the mode is on and the selection while it is off. Switching the mode would then erase the manual selection or the exclusions, and the spec requires them to survive the switch.
- **Keep the name `instancebackups_destinations` for the manual selection.** A destination can now come from every-storage mode without a row in that table, and the name would no longer say what the table holds.

### 2. Delivery state is separate from the selection

The new table `instancebackups_destination_states` keeps the records for each current destination. Its fields:

- `storage_id`;
- `destination_generation`, formerly `selection_generation`;
- `destination_since`;
- `outstanding_due_at`;
- `last_successful_snapshot_at`;
- `last_error`.

A row decides nothing. A storage has a row while it is a destination, and the row disappears when it stops being one. One function, `reconcileDestinations`, reconciles the rows with the computed set. It only creates and deletes rows, and it returns how many rows existed before and after the reconciliation. The calling code makes the protection transition through `applyProtectionTransition` (`configs/service.go:459`) and requests the backup through `updateIsRunRequested`. These call the reconciliation:

- saving the settings;
- the start of a production pass;
- the `planCopies` transaction after the dump.

The reconciliation creates rows only for storages its transaction locked before the config row (decision 4). A storage that appears later is left to the next reconciliation. The storage deletion subscriber creates no rows. It only deletes the rows of the storages being deleted. The next production pass or `planCopies` creates the missing rows of other storages.

The last call is needed because a storage created during the dump is in the computed set but has no row or generation yet. The reconciliation in `planCopies` creates that row in the same transaction as the copies. The destinations of a run are therefore the reconciled rows at the moment the dump is ready for delivery, as the spec requires. Each copy gets the generation of its row. Protection against a late publication through `getCurrentForUpdate` works as before, except that it reads the new table.

A new row gets the next generation from `next_destination_generation` and `destination_since = now`. The counter and the generation columns are renamed, because the generation now counts appearances of a destination rather than selections. `outstanding_due_at` depends on the path:

- saving the settings writes `now` and sets `is_run_requested`, as it does today for any added destination;
- the reconciliation in a production pass or in `planCopies` writes `now` if there were no rows before it and there are rows after it; in that case the calling code sets `is_run_requested`;
- otherwise the reconciliation leaves `NULL`, and the first deadline is the next scheduled run after `destination_since` plus 15 minutes, through `GetOutstandingDueAt`.

So with an hourly schedule, a second storage created by a member waits for its first copy until the next run plus 15 minutes. It does not become overdue after 15 minutes.

While a destination has no row, the status shows it with health `INITIALIZING`. If protection is in the `NOT_CONFIGURED` state and the computed set is not empty, the status shows installation health `INITIALIZING`. This is a read only. The section leaves its empty state right after a storage is created, and the next production pass writes the protection state.

Rejected:

- **Compute the state from the copy history.** The overdue deadline needs the moment the storage became a destination, and storages do not even have a creation date. Protection against a late publication needs the generation. The copy history holds neither.
- **Skip storages without a row in `planCopies`.** A new storage would then get no copy until the next run, although the spec counts it among the destinations of the run.

### 3. A new storage is picked up by reconciliation, not by an event

The reconciliation in a production pass finds a storage created after the previous pass. The transition "there were no destinations, now there are" is judged by the rows of `instancebackups_destination_states` before and after the reconciliation, not by the computed set. Right after an upgrade the computed set is already non-empty while there are no rows yet. So on an installation in `NOT_CONFIGURED`, the first pass after startup moves protection to `INITIALIZING` and requests a backup. The `STOPPED` state moves to `RESUMING` in the same way. The calling code makes both transitions through `applyProtectionTransition`, using the row counts the reconciliation returned. The first copy is requested no later than one minute after the storage is created.

Rejected:

- **A `StorageCreated` event from the `storages` module.** The event would have to cover every way a storage appears, including Databasus transfer and recovery, and a one-minute delay does not matter for a backup. The deletion check and the status compute destinations directly anyway.
- **Also reconcile in the incident pass.** It would repeat the work of the production pass in the same minute. The threshold ignores pending destinations, and a deletion cannot leave zero destinations, so the incident pass has no extra case to handle.

### 4. One lock order: storages, config, state rows

The `StorageDeleting` subscriber locks the config row and computes the destinations before and after the deletion.

- If there were destinations before the deletion and none remain after it, the subscriber returns `ErrDatabasusBackupInUse`.
- If there were no destinations at all, or at least one remains after the deletion, the subscriber removes the storages being deleted from the manual selection, the exclusions and the state rows. The catalog unlinks the copies, as it does today.

All of this happens in the deletion transaction. If the deletion is later rejected for `in_use` or `cleanup_pending`, everything rolls back.

The config lock is needed so that two concurrent deletions of the last two destinations do not each see the other as still alive. To keep that lock from causing a deadlock, every transaction takes locks in one order: first the storage rows, then the config row, then the `instancebackups_destination_states` rows, then the `instancebackups_copies` rows.

- The deletion already holds the storages `FOR UPDATE` when it calls the subscriber. After the config row, the subscriber locks no other storage. It creates no state rows, because inserting a row with a foreign key would take `KEY SHARE` on another storage.
- Saving the settings, a production pass and `planCopies` first compute the set of destinations and take a share lock on all of its storages. Saving also locks the selected and excluded storages. Only then do they call `getForUpdate`. Today saving does it the other way round.
- The reconciliation inside these transactions creates rows only for storages that are already locked. It skips a storage that disappeared before the lock. A storage created after the lock waits for the next reconciliation.
- `RecordDelivery` first takes the config, then the state row through `getCurrentForUpdate`. Today the order is reversed, and it would deadlock with a deletion that holds the config and deletes the state row. Publications are rare, so serializing them on the config row costs nothing.
- Publishing (`publish`) and retrying (`retry`) in `catalog/delivery_service.go` call `RecordDelivery` before they change the copy row. Today `retry` first writes `scheduleRetry` to the copy row (`delivery_service.go:179`). A deletion unlinks the copies after the state rows (`catalog/service.go:185`). With the old order, a failed attempt and the deletion of a destination that is not the last could deadlock each other.

The races behave as the `storages` spec requires:

- **Two deletions of the last two destinations.** The second waits for the config. After the first commits, it sees one destination and gets 409.
- **Saving an exclusion of A against deleting B.** If the save commits first, the deletion of B sees B as the only destination and gets 409. If the deletion commits first, the save sees one destination A, excludes it and stops protection. Root admin is allowed to do this, so the save is not rejected.
- **Two deletions while a storage has no state row.** Neither deletion locks that storage, so the second deletion simply waits for the config row and does not deadlock. The storage without a row still counts as a destination in the last-destination check, because the set is computed from storages, not from rows.
- **Publishing against deleting a destination that is not the last.** If the publication commits first, the deletion unlinks its copy. If the deletion commits first, the publication finds no row with its generation and is rejected.
- **Retrying against deleting a destination that is not the last.** If the retry commits first, the deletion unlinks the copy, and the next attempt finds no row with its generation. If the deletion commits first, the retry finds no row and records only the end of the copy.

Rejected:

- **An advisory lock instead of the config row.** It needs the same lock order, and one more entity adds nothing.
- **A check without a shared lock.** At the READ COMMITTED isolation level, the check "does another destination remain" misses the race of two deletions.
- **Reject a settings save that left zero destinations in a race.** Root admin can reach the same result without a race, and the notifications spec calls it stopping protection.

### 5. Archives stay in the storage

When a storage is deleted, Databasus archives are not erased, and the copies in the history are unlinked, as they are today. When a storage is excluded, the copies in it remain and can be downloaded while the storage exists. This is the user's choice.

Rejected:

- **Two-phase deletion** with a "storage being deleted" state, where a background job erases the archives first. This adds a new storage state that lists, transfer and "in use" checks must handle, and an unavailable provider needs its own way out.
- **A deletion queue with immediate storage deletion.** This is not possible, because the queue needs the storage keys, and they are deleted together with the storage.

### 6. The notification threshold is a separate decision on top of health

Health and `combineHealth` do not change. The section still shows `PARTIAL`, `FAILED` and `OVERDUE`. A new function decides whether to open an incident:

1. It counts destinations with health `HEALTHY` and `OVERDUE`, and their number is N. Destinations with health `FAILED` and `INITIALIZING` are not counted, because their deadline has not passed yet: `assessDestination` assigns `OVERDUE` before `FAILED` (`health/service.go:131`). Each failed attempt writes `last_error` (`catalog/delivery_service.go:184`). The section sees `FAILED` at once, while the threshold waits for the deadline. `GetOutstandingDueAt` (`configs/config.go:110`) keeps the earliest uncovered run. A destination that keeps failing therefore becomes `OVERDUE` 15 minutes after its deadline, whether or not a retry is pending. Retries run with a pause of one to 15 minutes until the local backup file expires after 24 hours (`delivery_service.go:25`, `production_service.go:21`). By then the destination is already overdue.
2. A `FAILED`, `PARTIAL` or `OVERDUE` incident opens when `N > 0` and `healthy * 3 <= N`. The comparison uses integers without division, so there are no rounding errors.
3. An open incident of one of these three kinds closes when the condition no longer holds.

`STOPPED` opens in the settings transaction, as it does today, and the threshold does not apply to it. While health is `RESUMING`, this incident stays open, as `updateIncident` does today.

Rejected:

- **Change the meaning of `PARTIAL`.** The status block would then stop showing a failed storage until the threshold is reached, and the spec requires showing it.
- **A configurable threshold.** It is out of scope.
- **Count a destination as failed after its first failed attempt, as today.** A short network outage on an installation with one storage would then open an incident and send an email, although the retry a minute later succeeds.
- **Recognize permanent provider failures separately and count them at once.** Copy delivery does not distinguish kinds of errors today and retries any of them. The overdue deadline already catches a persistent failure after 15 minutes.
- **Ask the catalog whether a destination has an unfinished copy.** The overdue deadline already separates a temporary failure from a persistent one, and the health package does not need to read the state of copies.

### 7. API contract

`InstanceBackupSettings` gets two required fields:

- `shouldBackUpEveryStorage`;
- `excludedStorageIds`, with the same `maxItems: 50` limit as the manual selection.

The `storageIds` field is renamed to `selectedStorageIds`. It now holds only the manual selection, not every storage the backup goes to.

`InstanceBackupDestinationChoice` gets `isExcluded`. The description of `destinations` in `InstanceBackupStatus` changes to "all current destinations". The `databasus_backup_in_use` code stays, but it now means deleting the last destination. The descriptions of the settings, storage deletion and workspace deletion operations are updated. The change is breaking: the old request shape without the new fields is rejected as `invalid_request`, and the frontend is updated in the same change.

Rejected:

- **A new code `last_databasus_backup_destination`.** The meaning "the storage is in use by Databasus backups" stays the same, and the client and the dictionaries already distinguish this code.
- **Raise `maxItems` for exclusions.** Large installations stay in manual mode by default. Excluding more than 50 storages is easier after switching to manual mode.

### 8. The frontend builds the circles from existing copies

`InstanceBackupRow` draws one marker per element of `backup.copies`, in the order of the API response:

- `PENDING`, `UPLOADING`, `RETRYING`: blue;
- `STORED`: green;
- `FAILED`, `INTERRUPTED`: red;
- `DELETED` or `storageId: null`: empty gray.

A marker has an accessible name and a tooltip with the storage, workspace, state and error. The colors come from theme tokens, like the result icons. The list of failed copies under the row stays, because a tooltip is unavailable on a touch screen.

Rejected: **replace the list of failed copies with circles.** The error would then be visible only on hover.

### 9. Tests of other modules run with the mode off

Each backend test takes a new database from the template, and a new installation starts with the mode on. Without changes to the test harness, the only storage of any test becomes the last destination. Deleting it would then get 409, and live jobs would start putting Databasus archives into test storages. This affects storage and workspace deletion tests in the `storages`, `workspaces`, `backups`, `databases` and `notifiers` modules.

So the test application (`backend/internal/app/apptest`) turns the mode off by default before it builds the application. It does this with an SQL query to its own database, because no account exists at startup and the root admin settings API is not available. The `WithEveryStorageDatabasusBackups` option keeps the product value, and the every-storage mode tests in `instancebackups` turn it on. The other `instancebackups` tests check manual mode, as before. The migration test and the upgrade test check the real default without this harness. The `ShouldBackUpEveryStorage` field is not part of `Config.IsDefault`, because the migration sets it from the number of storages, and recovery onto a fresh installation must not depend on this value. The deletion tests for the last and not-last destination from the `storages` spec live in `instancebackups`, next to the current `destination_deletion_test.go`.

The browser suites need no harness:

- `frontend/browser` (`suite browser-ui`) runs on HTTP fixtures, so only the fixtures change for the new contract;
- the `e2e/browser` scenarios on the real stack do not delete storages, and `test_databasus_recovery.py` sets the settings explicitly and moves to the new request shape.

Rejected:

- **Edit every backend test that deletes its only storage.** That is dozens of tests in five modules, and all of them would get background Databasus uploads unrelated to them.
- **An environment variable that changes the default only in tests.** That is production-code behavior that exists only for tests.

### 10. The Databasus backup check in the public instance status

The `instancebackups` module exposes the predicate `IsDatabasusBackupFailing(ctx)` in `module.go`. It answers "yes" while a `FAILED`, `PARTIAL` or `OVERDUE` incident is open, and it reads that incident with one `getOpen` query (`internal/health/incident_repository.go`). The incident pass already writes the threshold decision from decision 6 to this incident once a minute. So the status and the email read the same row and do not diverge, and a status request does not recompute the health of all destinations. The cost is that the status lags behind the incident pass by at most one minute, which is small next to the 15-minute overdue window. For `STOPPED`, `RESUMING` and when there is no incident, the predicate answers "no".

`systemhttpapi` (`backend/internal/app/systemhttpapi/health_service.go:13`) adds a fifth check, `DATABASUS_BACKUPS`, next to the disk, database, tools and agents checks. In the contract, `HealthCheck.name` gets `DATABASUS_BACKUPS`, and `failureCode` gets `DESTINATIONS_FAILING`. If reading the incident fails, the check fails with the existing `QUERY_FAILED`, like the agents check. The response holds no storage names or errors, as the `instance-health` spec requires. That spec's requirement "Local dependencies and stale agents determine health" changes in this change. The Docker healthcheck (`backend/cmd/databasus/healthcheck.go`) asks only `/api/v1/system/version` and stays as it is.

Rejected:

- **Recompute the threshold on every status request.** That is a full health computation for all destinations on every monitor poll. The status could also diverge from the email between passes.
- **A separate, stricter threshold for the status (more than a third failed).** The user chose the same threshold as for emails.
- **Fail the status while the backup is stopped.** Root admin stops the backup themselves, and the stop is already visible in the section and in the incident.
- **Include Databasus backups in the Docker healthcheck.** Docker would restart the container because of an unavailable storage, and a restart does not fix the storage.

## Risks / Trade-offs

- [The public status tells anyone who can reach the server that Databasus backups are failing] → It reveals only the fact of the failure and the code, without names or errors, just as it reveals the number of stale agents today.

- [The test harness turns the mode off, so tests of other modules do not see how it interacts with their scenarios] → The `instancebackups` tests with the product value check the interaction with storage and workspace deletion. The upgrade test checks the real default.
- [On a fresh installation, an ordinary member cannot delete their only storage without root admin, because it is the last destination] → This is intended. The 409 response explains whom to contact, and root admin gets a direct link to the section.
- [A snapshot of the whole installation ends up in the storages of any members] → It is encrypted with the master key, and the API gives no access to anyone except root admin. The settings dialog warns about the risk. Exclusions or manual mode can limit it. A leak of the master key would expose all such copies. This is a separate security requirement in the `databasus-backups` spec.
- [A storage that fails for a long time while most are healthy triggers no email] → The status block in the section and the red circles keep showing it.
- [For a real failure, including wrong keys, the email arrives 15 minutes after the destination's deadline rather than at once. The deadline is the scheduled run, or the moment of appearance for a destination added in the settings and for the first destination] → This is the price of not waking root admin for short network outages. The section shows the error of the last attempt at once.
- [Many storages in every-storage mode mean many uploads every hour and room for 30 days of archives in each] → This is why installations with more than 5 storages stay in manual mode after the upgrade. Root admin can also switch to manual mode on a small installation.
- [Changing the lock order in saving the settings and in `RecordDelivery` is easy to get wrong] → Tests from the `storages` and `databasus-backups` specs pin the races "deletion against deletion", "deletion against saving the settings" and "publication against deletion".

## Migration Plan

One goose migration in `backend/migrations`:

1. Create `instancebackups_destination_states` with a foreign key to `storages` using `ON DELETE RESTRICT`, and move the state from `instancebackups_destinations` into it. `selected_at` becomes `destination_since`, and `selection_generation` becomes `destination_generation`. Rename `next_selection_generation` in `instancebackups_configs` to `next_destination_generation`, and `selection_generation` in `instancebackups_copies` to `destination_generation`.
2. Create `instancebackups_selected_storages` with an `ON DELETE RESTRICT` foreign key, and move `storage_id` and `selected_at` from `instancebackups_destinations` into it. Then drop `instancebackups_destinations`.
3. Create `instancebackups_excluded_storages` with an `ON DELETE RESTRICT` foreign key.
4. Add `should_back_up_every_storage` with the default `TRUE`, then write `FALSE` if `storages` has more than 5 rows. A new installation has zero rows, and the mode stays on.
5. The migration creates no other rows. The first production pass after startup reconciles the destinations. If there were no state rows, it moves protection to `INITIALIZING` and requests a backup (decision 3).

The rollback (`down`) recreates `instancebackups_destinations` for the storages of the manual selection:

- the state comes from `instancebackups_destination_states`;
- for a selected storage without a state row, such as one excluded while the mode is on, the generation comes from `next_destination_generation` and increments the counter, and `selected_at` equals the time of the rollback.

The rollback then restores the old names of the generation columns and drops the new tables and the column. The state of destinations outside the manual selection is lost on rollback.

In the "Producing and delivering a Databasus backup" section of `docs/architecture.md`, the sentence "A selected storage cannot be deleted" is replaced with the rule about the last destination. `docs/glossary.md` changes the definition of "Databasus backup destination" and defines every-storage mode, excluded storage and manual selection.
