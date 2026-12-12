# Proposal

## Why

Cancelling a backup just as its tool starts must leave Databasus available and stop all work against the source. The current launcher only builds on Linux, and the Windows prototype can let a child start outside its control or lose the result of a command that exits immediately.

## What Changes

- Give each local client tool its own process group on Linux and a Job Object on Windows. Establish control before the tool can launch children. Keep unrelated processes and concurrent operations running.
- Keep each tool's output private to its invocation. Preserve the exit status and complete output of short commands. On both platforms, distinguish an idle output pipe left open by a child from storage that is still accepting data. On Linux, signal the entire group and wait for the main tool. Workers may still be exiting when the caller receives the result. On Windows, wait for the job to empty.
- Preserve the Linux interrupt and forced stop sequence for physical backups and WAL. Before replacing a WAL receiver, wait for the previous receiver's entire group to exit. Verify the distinct operating system guarantees when the backend dies.
- Exercise the same tool scenarios locally on Linux x64 and Windows x64 and in CI on Linux arm64, with platform-specific tests for kernel behavior. Check cancellation through the existing Linux API tests.

## Capabilities

### New Capabilities

- `external-tool-lifecycle` covers ownership from startup, isolation between runs, exit results and cleanup of local client tools on Linux and Windows.

### Modified Capabilities

- `backup-streaming` requires cleanup of the processes holding a dump's output open when the existing idle limit expires.

## Impact

The implementation follows `AGENTS.md` and `backend/AGENTS.md`. It changes `backend/internal/lib/process`, its tests, the PostgreSQL WAL receiver's wait in `backend/internal/engines/postgresql/physical`, cancellation and logical pipeline tests in `backend/internal/modules/backups` and the external tool rule in `docs/architecture.md`. Database clients, internal database backups, version checks and verification agent upgrades share this launcher. Existing call signatures, HTTP operations, configuration, database schemas and dependencies stay unchanged.

### Out of scope

- New physical storage stall or notification scenarios. Run the existing tests for these behaviors separately.
- Desktop packaging, Electron, the native server startup path, client discovery and bundles.
- Windows physical backups and WAL, macOS support, remote SSH commands and the detached verification agent daemon.
- Porting the full API test environment to Windows or changing CI runners. The package tests must work independently of those later steps.
