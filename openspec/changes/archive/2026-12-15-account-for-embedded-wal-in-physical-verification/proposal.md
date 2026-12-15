# Proposal

## Why

Physical PostgreSQL verification can stop even when the agent has enough free disk. In the [example from #968](https://github.com/databasus/databasus/issues/968), the server underestimates disk usage by 8 GiB because it misses the extracted copies of the write-ahead log (WAL).

## What Changes

- Count embedded WAL in every unpacked backup and one more copy from the final backup in the assembled cluster for manual and automatic verification.
- Estimate whole files from each backup's start and stop log positions (LSNs) and the source cluster's segment size. This also covers existing backups.
- Reserve the agent's remaining free disk when the estimate is unknown. If a known estimate exceeds that remainder, leave the verification pending without spending an attempt.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `physical-backup-verification` — extend the disk estimate to account for embedded WAL independently of separately archived segments.

## Impact

The `backups` module supplies embedded WAL counts to `verification` through the existing internal contract. A verification may receive a higher budget or wait longer for disk. [AGENTS.md](../../../../AGENTS.md) and [backend/AGENTS.md](../../../../backend/AGENTS.md) apply.

### Out of scope

- Shared disk allocation, logical backups and agent enforcement.
- Backup creation, chain selection, bundle contents, recovery script and storage reads during assignment.
- Exact counts of files with the same segment number across timelines, migrations and new dependencies.
- HTTP API, user interface and agent settings.
