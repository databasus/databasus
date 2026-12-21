# Proposal

## Why

Databasus checks a physical PostgreSQL backup by restoring it in a disposable container on the verification agent's machine. Today the container keeps the downloaded TAR, its compressed contents, the unpacked backups and a second, assembled database through recovery. Even a single full backup (FULL) gets copied again.

Before assigning work, the server reserves space for all those copies. In the example below, an idle agent configured for 24 GiB never receives the job. Reducing temporary storage on the agent alone would leave the job in the queue.

## What Changes

- Extract the outer TAR as it arrives. Check the transfer, unpack and verify each backup in order, then release its temporary archive. Keep the original backups and the user's manual recovery workflow intact.
- Use the verified FULL directly when there are no incremental backups, including when recovery needs later write-ahead log (WAL) segments. Require equivalent recovery and rejection checks before enabling this path. Keep PostgreSQL's native chain assembly for incrementals. Release its inputs before preparing WAL and remove staged WAL after preparation.
- Let the agent declare this behavior when requesting work. Estimate its largest simultaneous disk use across stages. Include assembly only when the selected chain contains incrementals. Keep the existing estimate for agents without this capability and the shared reservation rules for all jobs.
- For example, a 4,000 MiB FULL representing 10,000 MiB of data, a 500 MiB incremental and 300 MiB of archived WAL can require an estimated 23,134 MiB instead of 34,482 MiB under the segment assumptions in the spec. The 24 GiB agent now qualifies. These are forecasts. Growth, compression and changes between assignment and download can affect actual usage. Keep the running disk limit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `physical-backup-verification` covers the lifetime of temporary copies, verification integrity, the agent capability and physical disk estimates. The shared allocation rule in `backup-verification` stays unchanged.

## Impact

The verification agent, shared recovery script, restore set estimate, physical disk planner and agent claim contract change under `backend/AGENTS.md` and the root rules. The catalog already resolves the chain and can tell the planner whether it contains incrementals. This information stays on the server. The optional claim field describes only the agent's capability and preserves existing requests. Regenerate the agent bindings. Update the verification architecture and disk terminology. No database migration or new dependency is needed.

Estimate about 450 handwritten additions or replacements across the agent and script (145), restore set estimate, planner and agent contract (60), tests and fixtures (235) and guides (10). This excludes generated files and OpenSpec artifacts. The requester approved one change even if implementation exceeds 500 lines.

Size rationale: Reuse the transfer format, recovery script, PostgreSQL tools and reservation logic. Check claim compatibility in the existing API tests. One interrupted response with an extra file and one real restore under the reduced budget cover streaming, cleanup and local retry without building a second chain. The script tests check when each copy disappears because a successful restore alone cannot establish the peak.

Out of scope:

- Logical restore changes, host free-space discovery, new backup metadata, changes to storage or download formats and direct agent access to storage.
- Custom PostgreSQL binaries, hard links, rewriting incrementals in place, skipping incrementals or fetching WAL on demand.
- Changes to manual restore commands, user files, or the choice of recovery target.
