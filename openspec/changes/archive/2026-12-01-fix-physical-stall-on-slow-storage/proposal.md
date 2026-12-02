# Proposal

## Why

A full or incremental physical backup fails as a network stall when its storage holds one write for longer than 60 seconds, although PostgreSQL and the network to it are healthy. The stall limit counts the time the storage spends uploading, and the S3 provider uploads one 16 MiB part at a time with its own retries, so a single slow part ends a backup that has run for hours. A user with a 175 GB full to Backblaze B2 lost five of nine fulls this way (issue #948).

## What Changes

- The stall limit of a physical backup separates waiting for `pg_basebackup` from waiting for the storage.
- While the backup waits for `pg_basebackup`, the limits stay as they are: 10 minutes before the first byte and 60 seconds after it. A trip still fails the backup as `NETWORK_STALL_TIMEOUT`.
- While the backup waits for the storage to accept a write, a separate limit of 10 minutes applies to that write. A storage that accepts the write within it, however slowly, no longer fails the backup.
- A storage that holds one write past 10 minutes fails the backup as `STORAGE_UPLOAD_FAILED`. The fail message says that the storage accepted no data for that time, and the failed-backup notification names the storage.
- The limits stay fixed. No setting or environment variable is added.

### Out of scope

- Uploading S3 parts concurrently or reading ahead of the upload. The one-part-in-flight rule bounds a backup's memory, as "Backup data flow" in `docs/architecture.md` explains.
- A watcher of the bytes each storage provider sends over the network.
- A limit on the total duration of a physical backup, and a limit on a storage that accepts every write within 10 minutes but stays slow.
- The limits of logical backups, WAL streaming and restores.
- Changing the S3 provider's timeouts or retry budget.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-streaming`: the requirement "A backup waits for the storage after the dump tool exits" changes the stalled-stream limits of a physical backup. The 60-second and 10-minute limits measure only waiting for the tool's output. Time the storage spends accepting a write counts against a separate 10-minute limit, which fails the backup as a storage upload failure.

## Impact

- Code: the byte-stall watcher and the byte counter in `backend/internal/engines/postgresql/physical`, and the physical backup stream and its limits in `backend/internal/modules/backups/internal/physical/backuping`.
- API: no change. `STORAGE_UPLOAD_FAILED` and `NETWORK_STALL_TIMEOUT` already exist, and the frontend already shows both.
- Behavior a user sees: a backup that used to fail with `NETWORK_STALL_TIMEOUT` on a slow storage now completes, or fails with `STORAGE_UPLOAD_FAILED` naming the storage after 10 minutes without progress. During such a wait the backup's replication slot keeps WAL on the source for up to 10 more minutes.
- Rules: the change answers to the root `AGENTS.md` and `backend/AGENTS.md`.
