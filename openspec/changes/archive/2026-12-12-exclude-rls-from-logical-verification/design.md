# Design

## Context

See [the proposal](proposal.md) for the failure and [the verification requirements](specs/backup-verification/spec.md) for the boundary of the check. On PostgreSQL 17.12, a grant alone restored with exit code 0 under the agent's flags. Adding a policy for the absent grantee produced exit code 1 after both rows loaded. This experiment ran the PostgreSQL tools directly. It does not establish which command failed in the reporter's database.

The agent already lists the staged archive to prepare owner roles for data such as TimescaleDB job owners (`backend/internal/agent/restore/archiveownerroles.go:18-66`). The runner does this before the logical restore (`backend/internal/agent/runner/job_execution.go:258-265,328-343`). The agent disables ownership and privilege restoration and supplies an empty list path (`backend/internal/agent/restore/restorer.go:52-65`). The shared argument builder already accepts a selection file (`backend/internal/engines/postgresql/logical/pgrestore/args.go:38-51`).

## Goals / Non-Goals

**Goals**

Use one archive listing on PostgreSQL 12 through 19, including for backups made before the agent update. Preserve parallelism and existing error classification.

**Non-Goals**

Do not infer role names from policy expressions, rewrite the archive or change the shared restore defaults. The agent cannot certify access control from a single-database dump.

## Decisions

### Select objects before the disposable restore

Keep selection in the agent under `backend/internal/agent/restore`. Execution policy belongs to the caller (`docs/architecture.md:218`). The agent uses the container engine API and stays independent of server modules (`backend/AGENTS.md:161-171`, `docs/architecture.md:515`).

Use the [PostgreSQL restore list](https://www.postgresql.org/docs/17/app-pgrestore.html) across all versions. PostgreSQL 17 lacks the [PostgreSQL 18 policy switch](https://www.postgresql.org/docs/18/app-pgrestore.html). Branching by version would require maintaining two selection rules. Parsing policy SQL would introduce identifier and expression handling for objects outside the verification scope. Ignoring errors after the restore could hide missing roles in data.

### Use one listing and skip comments only when filtering RLS

Use the existing successful listing for owner discovery and selection. Match the exact entry kind following the dump ID and two catalog IDs. Remove only `POLICY` and `ROW SECURITY` entries from the list, including row security activation on a table with no policies. Preserve the order and contents of the other entries. A search for the word `POLICY` anywhere in a line would drop ordinary objects with that name.

If either entry kind occurs, use the filtered list with `-L` and add [`--no-comments`](https://www.postgresql.org/docs/12/app-pgrestore.html) to the agent's restore command. This keeps comments on skipped policies from failing the restore and avoids a second listing to resolve comment dependencies. The trade-off is that all object comments go unchecked for that archive. With neither kind present, skip list creation and use neither option. This preserves comment checks for other backups.

### Keep preparation local to each job

The runner already gives each logical job a unique archive path (`backend/internal/agent/runner/job_execution.go:130-139`). Derive the list path by appending `.list` to that path in the restore package. Return the existing owner names and a per-job flag, `hasFilteredList`, from preparation. Set it only after writing the entire list successfully. Pass only this flag alongside the existing restore inputs (`backend/internal/agent/runner/interfaces.go:36-51`, `backend/internal/agent/restore/dto.go:8-14`). This avoids passing a second path, probing the container for a file or storing state on a shared restorer. Keep owner discovery independent of filtering and retain the TimescaleDB preparation order.

Write the list through standard input inside the disposable container, following the archive staging pattern (`backend/internal/agent/restore/restorer.go:22-40`). The container owns cleanup. Keep archive contents and object names out of shell commands, host files and new log messages.

### Keep command construction in the shared builder

Add `ShouldExcludeComments` to `pgrestore.ArgsSpec`. Only the agent sets it to true, using `hasFilteredList` to select both this option and the derived list path. Only `pgrestore.BuildArgs` emits `--no-comments`, before the archive operand. Assembling extra flags in the agent would split command construction across callers (`docs/architecture.md:218`). Keep the option independent of the list path because ordinary restores also pass a list (`backend/internal/engines/postgresql/logical/restore.go:163-177`). They retain the default false value and restore comments.

### Preserve failure classification

If the listing returns a nonzero exit code, discard partial output and let the normal restore judge the archive, as in `backend/internal/agent/restore/archiveownerroles.go:58-66`. Failure to launch the listing or write the list is a setup failure without a restore exit code. Never use a partial list. Preserve cancellation and disk budget handling. The restore still decides failures for retained objects under the existing rules (`backend/internal/agent/runner/job_execution.go:346-400`). Suppressing missing-role errors would hide failures during data loading.

### Check restored rows independently of report statistics

Compare the restored fixture rows directly before container cleanup. The report uses estimates for at most 100 tables and can omit them when statistics collection fails (`backend/internal/agent/verifier/verifier.go:42-48,94-116`). Only check the reported estimate in a small fixture with available statistics. Using that estimate as proof of data completeness would make the test depend on optional statistics.

## Risks / Trade-offs

- A successful check of a filtered archive leaves RLS and all object comments unverified. Document this limit in `docs/architecture.md`. On PostgreSQL 17, restore the same archive into a user target with the required roles to verify that policies and comments remain available.
- Listing formats can vary. Exercise the agent on PostgreSQL 12, 17 and 19 with policy comments and unrelated quoted names. Keep the selection independent of the owner parser, which skips ownerless entries (`backend/internal/agent/restore/archiveownerroles.go:69-86`).

## Migration Plan

Deploy the updated agent through the existing distribution path (`docs/architecture.md:510`). Existing backups need no conversion. A rollback restores the previous verification behavior, including possible failures for absent policy roles.
