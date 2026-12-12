# Design

## Context

One server owns the recovery journal. Startup resolves unfinished work before migrations, and UI publication follows application shutdown (`backend/internal/app/lifecycle.go:19–39`, `backend/cmd/databasus/main.go:128–154`). The publisher switches the internal database, installs the staged key and checks the recovery marker before recording completion (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:53–98`).

Under the Recovery section of `docs/architecture.md` and the module boundaries in `backend/AGENTS.md`, instancebackups owns recovery state and decisions. Keep application wiring in `internal/app` and independent filesystem operations in `internal/lib/privatefiles`.

## Goals / Non-Goals

Keep the order of the internal database switch and key installation and preserve the journal format. Limit platform differences to file operations. A single operator recovers one installation at a time. No cross-process lock or platform-specific retry protocol is needed.

## Decisions

### Leave the original key in place until replacement

The publisher copies the live key to `previous.key` before switching the internal database (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:66–68,172–190`). Restart installs the staged key (`publisher.go:74–81`). Keeping a second copy of the original key adds a secret and a write that can stop recovery. Remove that copy. The original remains in place until atomic replacement. Afterwards, an operator who needs the old key must have saved it separately.

### Install a fresh copy from the operation directory

The current writer truncates a fixed sibling temporary file (`backend/internal/modules/instancebackups/internal/recovery/journal_store.go:70–96`). A leftover file beside the live key could belong to the operator. Reusing that name would require identifying the file and checking it against configured inputs on every restart.

For each live key installation, exclusively create a unique private file in the current operation directory. Copy the exact staged key bytes into it, flush it and atomically rename it over the live key. Moving the staged key itself would lose the retry source if the process stopped before recording completion.

On restart, ignore partial copies and start from the staged key again. If installation fails after the switch, preserve the pending operation and refuse service. Successful cleanup removes the entire operation directory, including abandoned copies (`publisher.go:101–116`, `directory.go:42–56,66–71` in the same package). Never search for or remove temporary keys beside the live key.

### Preserve a publication across a failed restart

`Publisher.Publish` currently returns to `IMPORTED` on any error from `swapDatabasesOnce`, including a failed lookup of the staging name (`backend/internal/modules/instancebackups/internal/recovery/publisher.go:59–72,161–170,194–210`). An imported startup operation has no accepted Apply, so the next start discards its staged key (`journal.go:99–105`, `startup.go:145–166`). The internal database may already have switched.

Remember whether the operation entered publication in `PUBLISHING`. On a resumed switch error, return the error with the journal still in `PUBLISHING` and keep staging intact. A later start can repeat the existing staging lookup and marker check (`publisher.go:194–230`). Keep the first attempt's refusal path and the PostgreSQL transaction unchanged. The existing phase is sufficient without a new journal field or retry loop.

### Serialize journal access within the server

The application shares one journal store (`backend/internal/app/environment.go:166`). Writers already hold its mutex across each read, check and update. Status requests and background preparation can read independently (`backend/internal/modules/instancebackups/internal/recovery/service.go:56–80,183–203`, `upload_service.go:113–129,291–337`). On Windows a reader can block replacement while the file is open.

Use the existing mutex for standalone reads on both platforms. Keep `os.ReadFile` inside the lock so it closes the journal before the next update. Callers that already hold the mutex use the same read implementation without locking again. Keep writes under the caller's lock, including the publisher's sequence of writes. This avoids recursive locking in startup, publication, Apply and upload updates. Keep the upload transfer and background import outside the lock. A status request can wait for a journal update, so Windows needs no special reader or support for replacing an open file.

### Replace complete files on one volume

Use the same atomic replacement operation for the journal, staged key and live key. Write temporary files for the journal and staged key in their respective destination directories. Only the live key moves between directories. Both paths are under the data directory by default (`backend/internal/lib/config/load.go:146–153`). Propagate rename failures. Deleting the destination first leaves a gap and copying across volumes can expose partial contents.

Share the write, flush and error handling in Go. On Linux use `os.Rename` and sync both changed directories afterwards, once when they coincide. Go's [rename contract](https://pkg.go.dev/os#Rename) gives no atomicity guarantee on Windows. In `*_windows.go` use the existing Windows bindings to rename the temporary file by handle with delete access and [`FileRenameInfo` with `ReplaceIfExists`](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_rename_info). No POSIX sharing flags are needed. Propagate unsupported operations and I/O errors without testing the filesystem name or retrying with a weaker operation.

### Keep the key private from the first byte

Keep the Unix directory and file restrictions (`backend/internal/modules/instancebackups/internal/recovery/directory.go:11–14,25–35`). On Windows [Go file modes](https://pkg.go.dev/os#Chmod) cannot restrict who reads a file. Create private directories and files with the runtime user's SID as owner, including for elevated tokens, and a protected DACL granting access only to that user. Apply inheritance inside private directories. Verify ownership and private access before writing key bytes, so a filesystem that ignores permissions cannot expose a key. Restrict existing recovery and operation directories and staged files before reuse. After replacement verify the installed key's owner and permissions before recording completion. A failed check returns an installation error, leaving the publication pending and the staged key available. Refuse service until a retry installs and verifies the key.

### Exercise each failure at the layer that handles it

Use standalone filesystem tests on Linux and Windows for interrupted writes and access control. NTFS is the Windows test volume. Test status polling in recovery, where the journal mutex lives. The Apply test currently waits for expiry to read the journal while Apply holds the mutex (`backend/internal/modules/instancebackups/internal/recovery/upload_test.go:51–66`). Start expiry with an already selected operation so it can recheck eligibility after Apply releases the lock (`upload_service.go:370–401`).

On Linux reuse the existing normal and post-switch cases (`backend/internal/modules/instancebackups/internal/recovery/startup_test.go:17–39`, `publisher_test.go:26–34,57–86`). Both installed-server failure tests currently block a fixed temporary name (`backend/internal/modules/instancebackups/e2e/recovery_cycle_test.go:259–270,314–327`). Instead, bind-mount the existing live key as a writable file for the failing run only. The server can open the key, but Linux refuses to replace a mount point. Restart without the extra mount. This exercises the production executable without a failure switch in production code.

## Risks / Trade-offs

- A separate mount under the data directory can prevent atomic rename. Document the shared filesystem requirement in the Recovery section of `docs/architecture.md`. A failed installation leaves the staged key available for retry.
- A timed interruption could miss the intended write. Synchronize filesystem tests at the write boundaries. In recovery tests verify the internal database marker and original live key at the interruption.
- The process runner uses Linux facilities (`backend/internal/lib/process/process.go:71`). Native NTFS tests verify file behavior only. Desktop integration owns the Windows server restart and saved credential check once the native runtime and client tools are available.

## Migration Plan

The default layout needs no migration. If recovery state is mounted separately, finish any pending recovery before upgrading. With the server stopped, move the entire recovery directory onto the data volume at its existing path, preserving contents and private permissions. Keep the existing journal format and key locations.
