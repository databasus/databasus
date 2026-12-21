# Proposal

## Why

Databasus checks a physical PostgreSQL backup by restoring it in a disposable container on the verification agent's machine. Today the container keeps the downloaded TAR, its compressed contents, the unpacked backups and a second, assembled database through recovery. Even a single full backup (FULL) gets copied again.

Before assigning work, the server reserves space for all those copies. In the example below, an idle agent configured for 24 GiB never receives the job. Reducing temporary storage on the agent alone would leave the job in the queue.

## What Changes

- Pass each download directly to the shared recovery script from part 02. Clean up between retries and preserve command diagnostics, idle cancellation and disk enforcement.
- Let the agent declare this behavior when requesting work. Use the server estimate from part 01.
- For example, a 4,000 MiB FULL representing 10,000 MiB of data, a 500 MiB incremental and 300 MiB of archived WAL can require an estimated 23,134 MiB instead of 34,482 MiB under the segment assumptions in the part 01 spec. The 24 GiB agent now qualifies. These are forecasts. Growth, compression and changes between assignment and download can affect actual usage. Keep the running disk limit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `physical-backup-verification` covers agent support for staged restores and retry handling. The shared allocation rule in `backup-verification` stays unchanged.

## Impact

Change baseline: 3e2ef6aa35ec5c374d4a367b7664e1540487fe50

Owned paths:
- backend/internal/agent/api/api.go
- backend/internal/agent/api/api_linux_test.go
- backend/internal/agent/container/dockerengine.go
- backend/internal/agent/e2e/engine_test.go
- backend/internal/agent/e2e/gateway_linux_test.go
- backend/internal/agent/e2e/verify_physical_backup_linux_test.go
- backend/internal/agent/physicalrestore/paths.go
- backend/internal/agent/physicalrestore/script.go
- backend/internal/agent/runner/fake_cluster_container_linux_test.go
- backend/internal/agent/runner/fakes_linux_test.go
- backend/internal/agent/runner/job_execution_linux.go
- backend/internal/agent/runner/physical_verification_linux.go
- backend/internal/agent/runner/physical_verification_linux_test.go
- backend/internal/agent/runner/runner_linux.go
- backend/internal/app/apptest/physicaltest/restore_token_linux.go
- backend/internal/app/apptest/physicaltest/team_linux.go
- backend/internal/app/apptest/physicaltest/verification_source_linux.go
- docs/architecture.md

Part 03 needs the generated client from part 01 and the script from part 02 to build. Use the matching server and PostgreSQL images for verification. The root and backend rules apply to the agent, fixtures and tests. Update the isolation boundary in the architecture guide. No migration or additional service is required.

Estimate 360 handwritten additions across the agent, tests and architecture guide.

Size rationale: The runner keeps preparation and extraction local to the download and shares one retry loop. Combining the operations would obscure which failures must stop a request before it opens. The interrupted stream test covers admission, workspace cleanup and retry with one real restore. A successful restore alone would miss a stale first download.

Out of scope:

- Logical restore changes, host free-space discovery, new backup metadata, changes to storage or download formats and direct agent access to storage.
- Custom PostgreSQL binaries, hard links, rewriting incrementals in place, skipping incrementals or fetching WAL on demand.
- Changes to manual restore commands, user files, or the choice of recovery target.
