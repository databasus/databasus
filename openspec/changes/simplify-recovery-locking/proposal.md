# Proposal

## Why

One operator recovers one Databasus installation at a time. The single backend still runs background work during an upload, but neither recovery file lock needs to coordinate separate processes under this operating model.

## What Changes

- Reuse one journal store for the lifetime of the server. Replace the journal file lock with a mutex covering each complete read-modify-write operation.
- Remove the lifecycle file lock, its handles and shared/exclusive transitions from server startup, console startup and live publication. Keep the existing journal checks before opening the application and the existing drain before live publication.
- Before opening the database for a console command, read the journal and check the recorded key without building server recovery services. A command that passes these checks still uses normal application initialization and migrations.
- **BREAKING** Concurrent recovery and console commands that open the internal database become unsupported. Operators must run those commands outside recovery. Delete the lifecycle-lock exclusion and contention behavior without replacing it with another cross-process protocol.
- Keep the durable journal, its format, publication phases, existing published-key check and restart behavior.
- Document the timing restriction for commands that open the internal database. On mounted-file recovery targets, defer account provisioning until recovery succeeds because any account makes the target ineligible.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `databasus-recovery`: remove cross-process exclusion guarantees while preserving eligibility checks, application drain and the existing recovery protocol. Keep the existing limit of one pending import. Simultaneous imports have no guaranteed outcome. Storage probes and healthchecks remain supported.
- `host-console-commands`: require operators to keep database-opening commands outside recovery and retain checks for recorded unfinished publication and the published key before initialization.
- `root-admin-account`: qualify provisioning instructions for mounted-file recovery targets.

## Impact

The implementation touches the instancebackups module, application composition and binary entry points under `backend/AGENTS.md`. Application composition owns wiring. Persistent recovery behavior remains inside instancebackups. Update `docs/architecture.md`, the README provisioning instructions and their six translations, and the website password guide and home-page FAQ in all seven languages, including visible answers and JSON-LD. Website edits follow `website/AGENTS.md`. README translations follow `assets/readme/AGENTS.md`.

API shapes, HTTP statuses, CLI syntax and the on-disk journal format do not change. Existing volumes need no migration. Obsolete lock files can remain unused. This removes the recovery locks that would otherwise need a Windows port. The follow-up `portable-recovery-locks` ports private file creation and replacement only.

## Out of Scope

- New handling or reconciliation of a lost PostgreSQL COMMIT response.
- New database/key verifiers, installation evidence or legacy-journal repair.
- Same-process service resumption after a PostgreSQL switch rejection.
- Expanded repeated-Apply behavior, HTTP 200 terminal replay or recovery-dialog changes.
- New cleanup protocols, fallback inputs for interrupted UI imports or changes to archive consumption.
- Native Windows filesystem work, multiple backend servers, PostgreSQL advisory locks and arbitration of simultaneous operator actions, including console commands and competing uploads.
