# Design

## Context

Apply `simplify-recovery-locking` first. One server owns the journal. Startup resolves unfinished work before opening the application, and live publication follows shutdown (`backend/cmd/databasus/main.go:133–153`). The publisher switches databases, reads the staged key, installs it and checks the recovery marker before recording completion (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:71–90`).

The Recovery section of `docs/architecture.md` assigns persistent recovery state to instancebackups. Under `backend/AGENTS.md`, domain decisions stay there, application wiring stays in `internal/app` and independent filesystem operations belong in `internal/lib/privatefiles`.

## Goals / Non-Goals

Keep the existing recovery sequence and on-disk format on Linux and NTFS. Limit platform differences to file operations. A single operator recovers one Databasus installation at a time. No Windows component needs to negotiate access with a second publisher or a console command.

## Decisions

### Replace files in their destination directory

Use the same replacement primitive for the journal, staged and retained keys and live key. Write and flush a private temporary file before replacing its destination. Keep the Linux rename and parent directory sync (`backend/internal/modules/instancebackups/internal/recovery/journal_store.go:86–120`). Deleting the destination first would leave a gap if the process stopped. Copying over it could expose partial contents.

On local NTFS use a same-volume rename by handle (`FileRenameInfoEx` with `FILE_RENAME_FLAG_REPLACE_IF_EXISTS` and `FILE_RENAME_FLAG_POSIX_SEMANTICS`). Open the rename handle with delete access. Allow read, write and delete sharing on that handle and journal reads so the UI can poll status during background preparation. Propagate unsupported-operation and I/O errors. Keep the server's existing journal mutex. A separate lock protocol would only serve unsupported overlapping operators.

### Keep the key private from the first byte

The current Unix path creates restricted directories and files (`backend/internal/modules/instancebackups/internal/recovery/directory.go:31–38`, `journal_store.go:89`). Keep those permissions. On NTFS, inheriting a broadly readable parent's permissions and narrowing them later would expose key bytes. At creation set the owner to the runtime token's user SID, including for elevated tokens, and use a protected DACL granting access only to that user. Apply inheritance inside private directories. Verify ownership and restrict existing recovery and operation directories and staged files before reuse. Check the installed key's permissions before completing publication. Refuse on failure.

Use the existing sibling temporary path for live key installation. Configuration pairs the archive and source key paths but does not reserve the temporary name (`backend/internal/lib/config/validate.go:30–45`). Before touching that name on either first publication or restart, check it against both configured inputs, including during pending UI publication. Pass those paths from startup into the publication check. Detect equivalent paths and compare file identities for existing aliases. A collision or inability to establish safe ownership stops publication before removing or overwriting anything. Never use configured inputs in place of a pending operation's staged key.

On NTFS inspect the entry without following links. Only discard a private regular file owned by the runtime identity with exactly one hard link and no input conflict. Preserve unsafe entries, including files with multiple hard links and runtime-owned files readable by another account. Report the specific cause and keep the application closed. Do not repair permissions on a suspect temporary key. Recreate an eligible partial file exclusively with private access and write the exact bytes from staging.

### Resume the existing operation

Reuse the publisher's existing database switch decision and marker check (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:195–233`). On a key installation error after the switch, leave the operation pending and preserve the staged key. Startup runs the same publisher again. Adding a platform-specific retry path or recording new database evidence would change the recovery protocol and journal format.

### Test each failure where its effect is observable

The file tests own the interruption matrix for first creation and overwrite. Only they need to stop a writer during a temporary write and on either side of replacement. One application interruption after the database switch and before key installation exercises the gap between the two resources (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:71–82`). Reuse that pending state for key error and staging permission cases. The installed server starts from an interrupted installation and proves that a saved credential works. Repeating every write boundary with a running database would add restarts without testing another recovery decision.

## Risks / Trade-offs

- A cross-build cannot demonstrate NTFS privacy or replacement. Run standalone filesystem tests on native NTFS first, then test the real executable once the dependencies in `tests.md` are available.
- Stopping a process on a timer could miss the intended write. Synchronize file tests at the write boundaries. In the application test verify the database marker and old live key before restarting. These checks cover process termination only.
- The process runner uses Linux facilities (`backend/internal/lib/process/process.go:71`). Command tests also import Linux process suspension and fixture-image locking (`backend/internal/app/apptest/physical_backup_process.go:38`, `backend/internal/lib/testcontainers/fixture_image.go:43`). Desktop stage 04 owns the shared VM runner and these fixtures. Use the existing VM directly for the independent filesystem tests. The command checks wait for the required fixtures.

## Migration Plan

Keep journal and key locations unchanged. Neither obsolete recovery lock file requires cleanup. There is no schema migration. Use the same startup path after an interruption on either filesystem.
