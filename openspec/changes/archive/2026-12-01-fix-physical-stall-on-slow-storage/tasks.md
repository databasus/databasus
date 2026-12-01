# Tasks

## 1. The engine tells a stalled source from a stalled output

- [x] 1.1 Give `byteCounter` the spec's clock and record the start of a write in progress and the end of the last write, and run `FlushOutput` inside that marking. Verify with `go -C backend build ./...`.
- [x] 1.2 Rename `StallTimeout` to `SourceStallTimeout`, add `OutputStallTimeout` to `BaseBackupSpec`, rename `BaseBackupStalled` to `BaseBackupSourceStalled` and add `BaseBackupOutputStalled` with its sentinel cause in `errors.go`. Make `watchByteStall` compare a write in progress with `OutputStallTimeout` and the idle time since the last write, or since the start, with `SourceStallTimeout` or `FirstByteTimeout`, as design.md describes. Verify with `go -C backend build ./...`.
- [x] 1.3 Update `TestStreamBaseBackup` and `TestBaseBackupTiming` per design.md: a write held past the source limit completes, a write held past the output limit returns `BaseBackupOutputStalled`, a 50-second hold followed by 30 quiet seconds keeps the stream going, and the source budgets still return `BaseBackupSourceStalled`. Verify with `go -C backend test -count=1 -run 'TestStreamBaseBackup|TestBaseBackupTiming' ./internal/engines/postgresql/physical/`.

## 2. The backup reports a stalled output as a storage upload failure

- [x] 2.1 Move the production limits from `executor.go` into named constants in `backuping/constants.go`, with `OutputStallTimeout` at 10 minutes. Map `BaseBackupOutputStalled` in `runStream` to `STORAGE_UPLOAD_FAILED` with a `StorageFailure` for the storage and the message "storage accepted no data for <limit>", and give `BaseBackupSourceStalled` the message "pg_basebackup sent no data within the stall limit". Verify with `go -C backend build ./...`.
- [x] 2.2 Update `TestRunStream` so a storage that never returns after accepting data, plain and encrypted, ends as `STORAGE_UPLOAD_FAILED` with the storage's ID and the limit in its message, and the cancellation scenario still ends within 10 seconds. Verify with `go -C backend test -count=1 -run TestRunStream ./internal/modules/backups/internal/physical/backuping/`.

## 3. A real storage held past 60 seconds no longer fails the backup

- [x] 3.1 Add a scenario for issue #948 to `TestPhysicalBackupStorageFailure`: hold every upload of a full backup's archive with `HoldUploads` for about 75 seconds of real time, release it, and assert that the backup completes. Run the scenario on the code before groups 1 and 2 change it and confirm that it fails as a network stall. Verify with `go -C backend test -count=1 -run 'TestPhysicalBackupStorageFailure' ./internal/modules/backups/physicalapitests/backuping/`.

## 4. Checks

- [x] 4.1 Format and lint the backend. Verify with `mise run backend:format` and `mise run backend:lint`.
