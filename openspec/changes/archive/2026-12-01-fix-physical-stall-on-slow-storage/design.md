# Design

## Context

See `proposal.md` (Why) for the failure and `specs/backup-streaming/spec.md` for the required limits.

A physical backup runs `pg_basebackup` with its standard output going to a `byteCounter` (`backend/internal/engines/postgresql/physical/base_backup.go:69,99-102`). The counter writes into the output chain that `runStream` owns: optional encryption, then an `io.Pipe` whose other end the storage's background upload reads (`backend/internal/modules/backups/internal/physical/backuping/stream.go:42-64`). `byteCounter.Write` counts bytes only after the downstream write returns (`backend/internal/engines/postgresql/physical/byte_counter.go:13-20`).

`watchByteStall` polls that count every `StallPollInterval` and cancels the stream once the count has not changed for `StallTimeout`, or for `FirstByteTimeout` while it is still zero (`backend/internal/engines/postgresql/physical/byte_stall.go:15-42`). Production sets 10 minutes, 60 seconds and a 10-second poll (`backend/internal/modules/backups/internal/physical/backuping/executor.go:90-92`). A trip becomes `BaseBackupStalled` (`base_backup.go:135-137`) and then `NETWORK_STALL_TIMEOUT` (`stream.go:91-93,144-153`).

The S3 provider reads one 16 MiB part from the pipe and stops reading until `PutObjectPart` and its retries finish (`backend/internal/modules/storages/internal/providers/s3/bucket.go:44-48,560-583,656-698`). That retry chain is long by design:

- Our layer retries a part up to 10 times after its first failure, waiting from 1 to 30 seconds (`backend/internal/lib/iox/request_retry.go:26-58`, `backend/internal/lib/iox/transfer_retry_policy.go:9-11,77-81`).
- minio-go retries each of those attempts up to 10 more times, timeouts included (`retry.go:34,138-142` in minio-go v7).
- Each request may wait 30 seconds for its response (`bucket.go:34`, `transport.go:43`).

One part can therefore keep the pipe blocked for close to an hour, and a TCP connection that hangs takes the kernel about 15 minutes per attempt. The watcher sees all of it as a silent `pg_basebackup`.

The archived change `2026-11-02-fix-dump-slow-storage-drain` added `ReleaseOutput` and `FlushOutput` to `BaseBackupSpec` (`base_backup.go:37-42`) and moved the flush of the last encrypted chunk inside the stream (`base_backup.go:111-113`). Its design left the mid-run limit to a later product decision, which this change makes.

The approach is constrained by `backend/AGENTS.md`: the engine package knows the database engine but no storage, goroutines start only through the `lib` helpers, and time comes from the clock passed in. `docs/architecture.md` (Backup data flow) keeps one part in flight and is unchanged.

## Goals / Non-Goals

**Goals:**

- The watcher knows whether the stream waits for `pg_basebackup` or for the output, and applies a separate limit to each.
- A trip on the output side reaches the user as a storage upload failure with a message that states the limit.

**Non-Goals:**

- Measuring bytes the storage sends over the network, inside any provider.
- Any change to the storage providers, their timeouts or their retries.
- Any change to the drain after the tool exits, which `lib/process` owns.

## Decisions

### The counter records when a write to the output is in progress

`byteCounter` takes the clock from the spec. On entry to `Write` it stores the time the write started. On return it clears that time, adds the bytes and stores the time the write ended. The watcher reads both values on each tick:

- A write in progress is compared with `OutputStallTimeout`, measured from its start.
- With no write in progress, the time since the last write ended is compared with `SourceStallTimeout`. Before any write has ended, the time since the start of the stream is compared with `FirstByteTimeout`.

Timestamps replace the byte comparison, so a write that starts and ends between two ticks is still seen. Waiting for the storage therefore never counts against the source's limit, and the scenario "A slow write does not shorten the tool's limit" holds: the source's 60 seconds start again when the held write returns.

Alternatives rejected:

- Counting bytes read from `pg_basebackup` with a bounded buffer before the output, as the issue suggests. Backpressure fills the buffer within seconds, and then reading stops just as it does now. The buffer only delays the false stall, while what matters is which side the stream is waiting for.
- Uploading S3 parts concurrently. A read-ahead of N parts covers only N times one part's normal upload, so a part held for minutes still stops the stream, and it breaks the one-part-in-flight rule of "Backup data flow".
- Raising `StallTimeout` to 10 minutes. A real source stall would then take ten times longer to detect, and a slow storage would still be reported as a network stall.
- A user setting or environment variable for the limits. The user would have to guess a number, and a large one would also weaken detection of a source stall. With the two sides separated, each limit has a known right value.

### The storage gets 10 minutes per write

`OutputStallTimeout` is 10 minutes in production, the same value as `FirstByteTimeout`. A storage incident of a few minutes fits within it. A write the storage has not accepted after 10 minutes means the storage is effectively down. During the wait the backup's replication slot keeps WAL on the source, so the limit also bounds that cost.

Alternatives rejected:

- No limit, as for logical backups. The S3 chain alone can hold a write for about an hour, and a physical backup holds a replication slot that keeps WAL on the source all that time, unlike a logical backup.
- 5 minutes. An incident of a few minutes would fail a full that had run for hours, and the rerun keeps WAL for hours again.
- 30 minutes. It keeps WAL for half an hour behind a storage that is already dead, and S3's own chain does not end within it either.
- A limit above S3's own retry budget, so that the storage always reports first. That budget is close to an hour and differs by provider.

### The engine reports a stalled output, and the backup maps it to a storage failure

`BaseBackupStalled` becomes `BaseBackupSourceStalled`, and a new kind `BaseBackupOutputStalled` is added in `backend/internal/engines/postgresql/physical/errors.go`. Their sentinel causes are `errSourceStall` and `errOutputStall`. The engine says "output" because it knows no storage. `StallTimeout` becomes `SourceStallTimeout` and `OutputStallTimeout` is added to `BaseBackupSpec`. The renames keep the two limits from being mistaken for each other at the call site. They touch only the engine package and its one caller.

`runStream` maps `BaseBackupOutputStalled` to `STORAGE_UPLOAD_FAILED` with `StorageFailure` set to its storage. The error says "storage accepted no data for 10m0s", built from the spec's limit. That error is used instead of `saveErr`, which only reports the cancelled upload. The failed-backup notification already names the storages of a `StorageFailure` (`backuping/backuper.go:467,481`). `BaseBackupSourceStalled` keeps `NETWORK_STALL_TIMEOUT`, and its message becomes "pg_basebackup sent no data within the stall limit", without the name of the watcher.

The production limits move from literals in `executor.go` to named constants in `backuping/constants.go`, so the 10-minute value reads as one decision.

Alternatives rejected:

- A new error reason such as `STORAGE_STALL_TIMEOUT`. It needs an API enum value, frontend copy in every dictionary and notification text, while the user's action is the same as for any storage upload failure.
- Reporting the storage's own error. After the stall the upload ends with a cancellation, which tells the user nothing.

### The flush of the last encrypted chunk counts as a write to the output

`FlushOutput` writes past the counter, straight into the pipe. `StreamBaseBackup` runs it inside the counter's write marking, so the storage limit covers that last write, as the modified requirement says. Without the marking, a slow storage at the flush would be measured against the source's 60 seconds, which is the defect this change removes.

Alternative rejected: stopping the source limits once the tool exits. The drain after exit still writes through the counter and is marked anyway, and that rule would add a second path for the same purpose.

### `ReleaseOutput` ends a stalled output as it ends a stalled source

Both trips cancel the stream context with their own cause. `releaseOutputWhenStreamEnds` already closes the pipe and cancels `runStream`'s context on any early end (`base_backup.go:166-174`, `stream.go:66-70`), so a write blocked in the storage returns and the upload is abandoned. Nothing new is needed there.

Alternative rejected: letting the output stall wait for the storage's own failure after the watcher trips, so that its error reaches the user. The S3 chain can take close to an hour to fail, which is the wait the limit exists to cut.

### Tests pin each side with a manual clock and the issue with a real storage

- `TestStreamBaseBackup` (`base_backup_test.go:92`) holds a write while the manual clock passes the source limit but not the output limit, and the backup completes. A write held past the output limit returns `BaseBackupOutputStalled`. The existing scenario "reports a stalled stream when the output accepts nothing more after the tool exits" now expects `BaseBackupOutputStalled` after the output limit. A new scenario holds a write for 50 seconds of clock time and then keeps the tool quiet for 30, and the stream goes on.
- `TestBaseBackupTiming` keeps the source budgets and expects `BaseBackupSourceStalled`.
- `TestRunStream` (`stream_test.go:34`) expects `STORAGE_UPLOAD_FAILED` with the storage's ID for a storage that never returns after accepting data, plain and encrypted.
- `TestPhysicalBackupStorageFailure` in `backend/internal/modules/backups/physicalapitests/backuping` gets a scenario for issue #948. A full backup runs against the MinIO storage. `HoldUploads` (`backend/internal/app/apptest/storage_upload_hold.go:108`) holds every upload of the backup's archive for about 75 seconds of real time and then releases them, and the backup completes. Every retry is held as well, so the S3 client's 30-second response timeout does not end the hold early. The hold also shows that the PostgreSQL server keeps `pg_basebackup`'s connection while the client does not read for longer than the server's default `wal_sender_timeout` of 60 seconds. This test takes real time because it observes a real hold, which `docs/testing.md` (Time targets) allows.

Alternative rejected: an API test for the 10-minute limit. It would take more than 10 minutes, while the manual-clock tests pin the same decision.

## Risks / Trade-offs

- [A storage that accepts every write just under 10 minutes lets a backup crawl for hours] → It is slow, not dead, and the spec says so. The proposal keeps a duration limit out of scope.
- [The source retains up to 10 more minutes of WAL behind a dead storage than before] → That is the price of not failing on a few-minute incident. The 60-second limit used to hide the same retention only by failing healthy backups.
- [The PostgreSQL server could drop a client that stops reading for minutes on some configurations] → The real-storage test holds the output past the default `wal_sender_timeout`. A server that still drops the connection fails the backup as a tool failure with its own message, not silently.
- [The counter takes the clock, so a test that passes a nil clock panics] → Every `BaseBackupSpec` already carries a clock, and the existing tests set one.
