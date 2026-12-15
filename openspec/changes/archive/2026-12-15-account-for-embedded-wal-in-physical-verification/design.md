# Design

## Context

See [motivation](proposal.md#why). Paths here are relative to `backend/internal/`.

- `engines/postgresql/physical/base_backup.go:191-202` uses `--wal-method=fetch` for FULL and INCREMENTAL. `modules/backups/internal/physical/backuping/backuper.go:312-316` records both LSNs. The database sizes summed in `engines/postgresql/physical/source.go:65-73` exclude WAL.
- `engines/postgresql/physical/recoveryscript/recovery_script.sh:450-502,566-576` unpacks the chosen chain into separate directories and assembles another directory. [PostgreSQL walks the last backup](https://github.com/postgres/postgres/blob/REL_19_STABLE/src/bin/pg_combinebackup/pg_combinebackup.c#L351-L354) and [copies ordinary files](https://github.com/postgres/postgres/blob/REL_19_STABLE/src/bin/pg_combinebackup/pg_combinebackup.c#L1038-L1050), including WAL.
- `modules/backups/internal/physical/chains/restore_set_estimate_service.go:89-111` already visits the backups and reads the source cluster's segment size. Only separate segments reach the doubled WAL term in `modules/verification/internal/verifications/physical_restore_plan.go:26-33`.

## Goals / Non-Goals

Estimate the selected set at claim for automatic checks, chosen backups and WAL range targets. The [verification rules](../../../../docs/architecture.md#verification-agent) still fix the set at stream start. Existing assignments keep their budgets.

## Decisions

### Catalog counts and restore copies

Following [module boundaries](../../../../docs/architecture.md#how-modules-talk) and [backend rules](../../../../backend/AGENTS.md#where-code-goes), backups owns the catalog and verification owns disk planning. Extend the existing batch result in `backend/internal/modules/backups/module.go:113-118,395` with an optional pair of uint64 counts for all backups and the final one. Absence means unknown.

Compute both during the existing traversal in restore order. This avoids cross-module table reads and per-backup queries. Doubling the last count in the catalog would couple it to reconstruction.

### Whole segments

Use the source cluster's segment size in bytes. Return unknown for the whole set before division or subtraction if the size is missing or nonpositive, a boundary is missing or stop is at or before start. An unavailable restore set still fails under `backend/internal/modules/verification/internal/verifications/physical_method.go:179-183`.

Use `backend/internal/engines/postgresql/physical/walmath/wal_segment_no.go:10-12` to compute `segment(stop - 1) - segment(start) + 1` per backup, following [PostgreSQL](https://github.com/postgres/postgres/blob/REL_19_STABLE/src/include/access/xlog_internal.h#L99-L107). Rounding the length alone misses two adjacent bytes across a boundary. Count repeated numbers across backups because each has its own directory.

### Peak disk only

Add both counts times segment size before [rounding once](specs/physical-backup-verification/spec.md). For a standalone FULL the counts match. Compressed sizes already include WAL. Increasing them would distort unpacking and transfer size in `backend/internal/modules/verification/internal/verifications/physical_method.go:190-196`.

Use all free disk for unknown counts as for unknown FULL size. Zero would underestimate disk. Preserve the fit check and shared allocation in `backend/internal/modules/verification/internal/verifications/physical_method.go:185-188` and `backend/internal/modules/verification/internal/verifications/claim_service.go:55-57,89-98`. A fixed allowance would ignore write volume during backup.

## Risks / Trade-offs

- [PostgreSQL can include different timelines with matching segment numbers](https://github.com/postgres/postgres/blob/REL_19_STABLE/src/backend/backup/basebackup.c#L420-L441). LSNs alone may undercount those files. Keep the 1536 MiB reserve and agent enforcement. Exact counts would require recording more metadata during backup or reading archives at claim. Old backups lack such metadata.
- A large disk share can mask #968. With two slots on 64 GiB, the 32768 MiB share lies between both estimates. Also test withholding with only 32768 MiB free.
- An unknown estimate can occupy the entire remainder. This avoids assigning an artificially low limit. Completion releases the reservation.
