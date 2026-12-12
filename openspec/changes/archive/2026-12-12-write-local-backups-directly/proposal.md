# Proposal

## Why

In [#961](https://github.com/databasus/databasus/issues/961), a physical backup runs out of space on the Databasus host before it reaches the mounted NFS share. Local storage stages the entire file in `/databasus-data/temp` and copies it again when the destination is on another mount.

## What Changes

- Stream each local write once into its final name, both in the default folder and under a configured sub-path. Remove backup staging, renaming and cross-mount copying. There is no `.partial` file.
- **BREAKING** for tools watching the filesystem. The destination appears before the first byte and may remain incomplete until cleanup. Only Databasus can say when the file is ready. Existing files, storage settings and API responses keep their formats.
- Use the existing deletion queue to remove the exact file of a failed, canceled or interrupted attempt, including after an ordinary restart. Keep committed files, active writers and pre-existing files safe. Retry an interrupted secondary copy under a fresh name while the primary remains available.
- Create the empty destination exclusively, then register it in the existing queue before reading the stream. Discarding an unpublished local attempt can only take an existing queue entry. The schema and number of writes to the internal database per successful save stay the same.
- Keep the existing deletion checks. An empty local file alone does not block removal of an otherwise unused storage or workspace. If deletion wins, registration fails before the writer reads any payload. A registered file still counts as pending cleanup. For uploads that can lose their storage during a switch, check the selection when registering the file. A superseded attempt stops before it writes payload.
- Leave old staging files to the startup sweep. Log failures, continue with the other entries and retry leftovers on the next startup. Per-file deletion checks only the destination.
- Use one small write-and-delete probe. A connection check runs it on the selected folder. Container startup runs it on both the temporary and backup folders.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-storage-file-lifecycle` covers direct writes, availability, deletion and connection checks.
- `storage-file-cleanup` covers registration, discarding unpublished files and the startup-only cleanup of old staging files. A crash or failed removal before registration can leave an empty file. No backup bytes are written in that interval.
- `storages` clarifies what the local connection result measures.
- `docker-storage-compatibility` requires separate checks of the temporary and backup paths even across mounts.

## Impact

The local provider, deletion queue, catalog callers, storage probe and tests follow `AGENTS.md` and `backend/AGENTS.md`. The split-mount Docker check also verifies both probe directories. The storage can now slow the producer during the write. A mounted destination needs capacity for the file, with no second archive on the host. Local uploads affected by storage switches need an extra configuration check during registration. Existing queue IDs, schema and cleanup counts keep their current rules. An old temporary file that resists removal may occupy space until a later startup. The architecture guide and glossary will explain when a visible file becomes usable and how registration protects its contents.

## Out of scope

- New environment variables, storage settings, UI, dependencies and API changes.
- Changes to other providers, copy scheduling, encryption, retention or lost-server recovery.
- Moving the WAL queue, restore scratch space or the encrypted spool for Databasus snapshots. Only final delivery to local storage changes for these workflows.
