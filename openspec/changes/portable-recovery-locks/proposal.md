# Proposal

## Why

A single Databasus process can stop after switching the internal database and before installing its master key. The next start needs a complete journal and the private staged key to finish recovery on local Windows NTFS as it does on Linux.

## What Changes

- Apply after `simplify-recovery-locking`. Both recovery file locks are gone at that point. Keep the existing single-server journal, application drain and restart procedure.
- Replace the journal and master key as complete files on local Linux storage and Windows NTFS. Keep recovery directories and key material private from creation through restart and cleanup.
- Test interruption at every write and replacement boundary in the filesystem tests. In application tests interrupt only between the database switch and key installation. Verify the installed server can start and use recovered credentials.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `databasus-recovery` gains explicit guarantees for complete files after process termination and private master keys on NTFS.

## Impact

Follow `backend/AGENTS.md`. The instancebackups module owns recovery decisions. Put reusable filesystem operations in `internal/lib/privatefiles`. Use the existing Windows bindings in `golang.org/x/sys`. Keep journal encoding, file locations, CLI syntax and HTTP responses unchanged.

Define the internal database in `docs/glossary.md` by the data it holds. Scope the in-container placement rule in `docs/architecture.md` to the supplied Docker deployment.

Run standalone filesystem tests on Linux and the existing Windows VM before the Windows backend builds. Native command tests depend on portable process execution and test fixtures. The real server also needs native bundle discovery and a complete working client installation. The desktop roadmap assigns shared Windows test infrastructure to stage 04 (`native-backend-test-fixtures`). This change consumes that work when available. Start the dependent runtime and fixture work after tasks 1.1–1.3 without waiting for the server checks in group 2.

## Out of Scope

- Cross-process locking, simultaneous operator actions, installation-busy responses and multiple servers.
- Changes to PostgreSQL switch handling, journal evidence, key verification policy, Apply responses, UI behavior or recovery inputs.
- General Windows runtime and test infrastructure ports, image-build locking, installer and Electron behavior.
- Network filesystems and power-loss guarantees.
