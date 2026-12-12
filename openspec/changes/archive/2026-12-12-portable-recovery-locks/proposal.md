# Proposal

## Why

A single Databasus process can stop after switching the internal database and before installing its master key. On both Linux and Windows the next start needs a complete journal and the private staged key to finish recovery.

## What Changes

- Keep the single-server journal, application drain and restart procedure from `simplify-recovery-locking`.
- Use the existing journal mutex for reads and updates. A status request can wait for an update, so the server always closes its journal reader before replacement.
- Require local storage that supports atomic replacement and private access. Report failures without branching on filesystem names. Keep recovery directories and key material private from creation through cleanup.
- Keep a resumed publication pending if the server cannot determine whether the internal database switched. A failed restart must preserve the staged key for the next start.
- Stop saving a separate copy of the previous live master key. After replacement the operator can no longer retrieve the old key from recovery staging.
- Install the live key from a fresh copy in the current operation's private directory on each attempt. A restart can ignore incomplete copies and finish from the staged key.
- **BREAKING** for installations that mount recovery state separately. The operation directory and live key must support atomic rename between them. Keep both on the same data volume as in the default layout.
- Test file replacement and access on Linux and on Windows using NTFS. Use the existing Linux recovery tests to verify status polling, normal recovery, interruption after the database switch and retry after key installation fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `databasus-recovery` gains explicit guarantees for complete files after process termination, consistent status reads and private master keys on Windows. Recovery creates no backup copy of the key it replaces.

## Impact

Follow `backend/AGENTS.md`. The instancebackups module owns recovery decisions and journal synchronization. Share the Go file operations in `internal/lib/privatefiles`. Limit `golang.org/x/sys/windows` to private access and atomic replacement. Keep journal encoding, persistent file locations, CLI syntax and HTTP responses unchanged.

Define the internal database in `docs/glossary.md` by the data it holds. In `docs/architecture.md` scope the in-container placement rule to the supplied Docker deployment and document journal synchronization and storage requirements.

## Out of Scope

- Cross-process locking, simultaneous operator actions, installation-busy responses and multiple servers.
- Changes to the PostgreSQL rename transaction, journal format, key digest verification, Apply responses, UI behavior or recovery inputs.
- Windows application and installed-server verification belongs to desktop integration. The NTFS tests alone cannot establish that the Windows server recovers successfully.
- General Windows runtime and test infrastructure ports, image-build locking, installer and Electron behavior.
- Network filesystems and power-loss guarantees.
