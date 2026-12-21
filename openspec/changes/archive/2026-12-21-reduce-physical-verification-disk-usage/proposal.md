# Proposal

## Why

Databasus checks a physical PostgreSQL backup by restoring it in a disposable container on the verification agent's machine. Today the container keeps the downloaded TAR, its compressed contents, the unpacked backups and a second, assembled database through recovery. Even a single full backup (FULL) gets copied again.

The lower estimate in part 01 depends on removing temporary files before later recovery stages need that space. Part 03 enables this path in the agent.

## What Changes

- Extract the outer TAR as it arrives. Check the transfer, unpack and verify each backup in order, then release its temporary archive. Keep the original backups and the user's manual recovery workflow intact.
- Use the verified FULL directly when there are no incremental backups, including when recovery needs later write-ahead log (WAL) segments. Require equivalent recovery and rejection checks before enabling this path. Keep PostgreSQL's native chain assembly for incrementals. Release its inputs before preparing WAL and remove staged WAL after preparation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `physical-backup-verification` covers the lifetime of temporary copies and verification integrity. The shared allocation rule in `backup-verification` stays unchanged.

## Impact

Change baseline: 3e2ef6aa35ec5c374d4a367b7664e1540487fe50

Owned paths:
- backend/internal/engines/postgresql/physical/recoveryscript/recovery_script.sh
- backend/internal/engines/postgresql/physical/recoveryscript/recovery_script_linux_test.go

Part 02 implements the storage bounds used in part 01. The shared recovery script and its tests follow the root and backend rules. Build and verify with the repository PostgreSQL images. The script can run independently of the server change. Part 03 connects the agent to this entry point.

Estimate 462 handwritten additions for the recovery script and its fixtures. Agent orchestration, assignment and backup format changes stay outside this part.

Size rationale: The tests share stream preparation and manual chain recovery. A single container command prepares each FULL and the script goes directly into the container. Keep independent sources for the corruption, replay and transfer cases. Dropping the inode comparison or the checks during assembly would allow extra copies to escape detection.
