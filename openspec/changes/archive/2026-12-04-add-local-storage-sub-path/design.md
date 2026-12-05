# Design

## Context

See proposal.md for the motivation and the specs for the required behavior.

A local storage has no settings today. `Settings` is an empty struct (`backend/internal/modules/storages/internal/providers/local/settings.go:8`), and `storages_local` holds only `storage_id` (`settings_repository.go:30`). Every local storage works through the two folders of the instance in `providers.LocalFolders` (`backend/internal/modules/storages/internal/providers/provider.go:70`). `DataFolder` is `/databasus-data/backups` and `TempFolder` is `/databasus-data/temp` (`backend/internal/lib/config/load.go:147`).

`SaveFile` writes into `TempFolder/<fileName>`, syncs and closes the file, creates the final directory and moves the file to `DataFolder/<fileName>` (`local/provider.go:59`). `moveFile` falls back to copy and sync when the rename crosses filesystems (`local/provider.go:221`). That fallback already covers a sub-path that is a separately mounted volume. `TestConnection` probes only `TempFolder` (`local/provider.go:202`). The startup storage probe `local.Probe` saves and deletes a file through the same `SaveFile` and `DeleteFile` with empty settings (`local/probe.go:26`).

Stored file names are flat and unique per attempt: `<database>-<time>-<uuid>` for a logical backup (`backend/internal/modules/backups/internal/logical/logical_backup.go:103`) and `<databaseId>-<label>-<uuid>` for a physical artifact (`backend/internal/modules/backups/internal/physical/copying/attempt_service.go:87`). Nothing lists a storage folder; deletion goes by the names in the catalog. Two local storages may therefore share a folder without clashing.

`DataFolder` also holds the local WAL queue of the `backups` module, `DataFolder/wal-queue/<databaseId>`. Before this change `internal/app` derived its path inline and handed it to `backups` as `WalQueueDir`. The WAL streaming manager reads those directories and removes one with `os.RemoveAll` when its stream stops (`backend/internal/modules/backups/internal/physical/walstreaming/manager.go:653`).

Providers refuse a setting with `providers.NewInvalidSettingError(field, detail)`, and the storages service hands that problem to the client (`backend/internal/modules/storages/internal/providers/errors.go:19`, `s3/provider.go:53`). The S3 and Azure Blob prefixes already set the pattern for a setting that names where every file lives. `MergeStoredSettings` refuses another value with `providers.NewFixedSettingError` (`backend/internal/modules/storages/internal/providers/s3/provider.go:85`). The storages service runs that merge both for an update and for a test of unsaved settings that names a saved storage. The S3 form shows the prefix in its advanced settings and disables it for a saved storage (`frontend/src/features/edit-storage/ui/edit/storages/EditS3StorageComponent.tsx:232`).

## Goals / Non-Goals

**Goals:**

- A sub-path can only name a folder inside `DataFolder` by its syntax alone, and never a folder that `internal/app` reserves there, such as the local WAL queue.
- File operations of a local storage stay inside `DataFolder` even when a folder on the way is a symbolic link.
- Existing local storages and the startup storage probe behave as before for an observer, although their file operations move onto `os.Root`.

**Non-Goals:**

- Detecting a missing mount or checking that the storage folder sits on another filesystem.
- Confining the temporary folder, which takes no user input.

## Decisions

### The sub-path is relative to the data folder

The storage folder is `DataFolder/<sub-path>`, so the hint shows `/databasus-data/backups/<sub-path>`.

- *Relative to `/databasus-data`*: rejected. That folder holds `secret.key`, `temp`, the internal PostgreSQL data and the recovery state. A sub-path such as `temp` or `pgdata` would mix backups with them or let a member write next to the master key.
- *An absolute path*: rejected. Any workspace member who may edit storages could then read and overwrite every file the process can reach. The removal of rclone was partly about that exposure (`openspec/specs/storages/spec.md`, "Rclone storage is unavailable").

The reporter of the issue mounts the share at `/databasus-data/nfs_layer`. With this decision the mount moves into `/databasus-data/backups/`, which the form's hint says.

### The sub-path is validated by its syntax and never normalized

`Validate` of the local provider refuses the sub-path with `providers.NewInvalidSettingError("subPath", ...)` when any of the following holds:

- it starts with `/`;
- it has an empty segment, so a doubled or trailing `/` counts too;
- a segment is `.` or `..`;
- it holds a character outside `[A-Za-z0-9._-]` and `/`;
- it is longer than 255 characters;
- its storage folder is a reserved folder or lies inside one.

The empty string means no sub-path. The form trims surrounding whitespace, as it does for the S3 prefix.

- *Clean the path with `filepath.Clean` and accept the result*: rejected. `team/../other` would silently become `other`, and two different strings would name one folder. A fixed setting has to mean exactly what the user typed.
- *Allow any Unicode name*: rejected. The narrow set covers folder names people use for mounts and avoids separators and control characters, which behave differently across filesystems and NFS servers.
- *Allow a sub-path inside the local WAL queue*: rejected. The WAL streaming manager removes a queue directory with `os.RemoveAll` when a stream stops, so backups under `wal-queue/<databaseId>` would be deleted with it.

### `internal/app` hands the reserved folders to the provider

`providers.LocalFolders` gains `ReservedFolders`, a list of absolute paths inside `DataFolder` that no local storage may use. `lib/config` derives the local WAL queue path once as `WalQueueFolder`, next to the other paths of the data volume, and `internal/app` passes that one value both to `storages` in `ReservedFolders` and to `backups` as `WalQueueDir`. `Validate` refuses a sub-path whose storage folder equals a reserved folder or lies below one.

- *Hard-code `wal-queue` in the local provider*: rejected. `storages` sits below `backups` in the module order, and `docs/architecture.md` ("Configuration") derives every path inside the data volume once in `internal/app` and hands it to modules through `Deps`. A literal in `storages` would duplicate the path and carry knowledge of a higher module's layout.
- *Move the local WAL queue out of `DataFolder`*: rejected. It would move existing queues of running WAL streams on upgrade, which is a migration of its own and outside this change.

### File operations go through `os.Root`

Each operation opens `os.OpenRoot(DataFolder)` and then works in the storage folder through that root:

- `SaveFile` and `TestConnection` call `MkdirAll(subPath)` on the root and then `OpenRoot(subPath)`.
- `OpenFile` and `DeleteFile` call `OpenRoot(subPath)` without creating anything. A missing storage folder means a missing file: `OpenFile` answers `providers.ErrFileNotFound`, and `DeleteFile` counts the file as absent.
- With an empty sub-path, the data root itself is the storage root.

The startup storage probe calls `SaveFile` and `DeleteFile`, so its code path moves onto `os.Root` as well. With its empty settings it still saves into and deletes from `DataFolder` itself, so its outcome does not change. `probe_test.go` in the provider package and `TestBinary` in `backend/cmd/databasus`, which runs `--test-storage`, cover that path. A symbolic link that escapes makes the operation fail with the `os.Root` error, which says that the path escapes from its parent; the provider wraps it so the message says the path escapes the data folder.

Reads, removals and the copy fallback's `Create` go through the storage root. `os.Root` refuses any path that escapes it, through `..` or through a symbolic link.

The rename from the temporary folder cannot run inside the root, because the source is outside it. It uses the path of the storage root that was just opened. Swapping a folder for a symbolic link between those two steps needs shell access to the host, and someone with that access can already read every file.

- *Syntax validation alone*: rejected as the only layer. A host administrator's symbolic link inside `/databasus-data/backups`, or a future validation bug, would let a member's storage write anywhere the process can. The project treats security as layered (`AGENTS.md`, "Security").
- *`filepath.EvalSymlinks` plus a prefix check*: rejected. It is the hand-written version of `os.Root`, with the same race and more ways to get the prefix check wrong.

The cost is that a symbolic link from the data folder to another place stops working as a storage folder. Mounting a volume at that path still works, because a mount point is not a symbolic link. The form hint describes mounting.

### The sub-path is stored as a non-null column and sent as an optional field

The migration adds `sub_path TEXT NOT NULL DEFAULT ''` to `storages_local`. Existing rows get the empty sub-path. `Settings` gains `SubPath string`, and `settingsRow` maps it. `LocalStorageSettings` in `backend/api/openapi.yaml` gains an optional `subPath`, which is absent when empty and documented as fixed at creation, like `s3Prefix`.

- *A nullable column, as `s3_prefix` is*: rejected. NULL and `''` would both mean "no sub-path", and every reader would need to treat them alike.
- *A required API field*: rejected. Existing clients that create local storages without it would start getting `400`.

### The sub-path is fixed through the existing merge rule

`MergeStoredSettings` of the local provider refuses a different incoming sub-path with `providers.NewFixedSettingError("subPath")`. The storages service already calls it for an update and for a test of unsaved settings that names a saved storage, so both cases in the spec get `400` without new service code.

- *Allow changing it and move the files*: rejected. A move across mounts can take hours and fail halfway, and the proposal leaves it out.

### The connection test probes both folders for every local storage

`TestConnection` keeps its temporary-folder probe. It then creates the storage folder and creates, closes and removes a uniquely named probe file there. A read-only or full mount therefore fails the test instead of the first backup.

- *Probe the storage folder only when a sub-path is set*: rejected. The data folder can be read-only too, and two kinds of local storage would then answer the same test differently.

### The storage folder is created on demand

Saving and the connection test create a missing storage folder, as `SaveFile` already creates missing parents. The user chose this in the exploration over requiring the folder to exist.

- *Require the folder to exist*: rejected by the user. It would catch a forgotten mount on the first setup, but it adds a manual `mkdir` for a sub-path used only to sort backups. Docker also creates the mount point inside the data folder, so after the volume is removed from the compose file the folder still exists and the check catches nothing.

### The hint shows the container path from a frontend constant

The form builds the hint from the fixed container path `/databasus-data/backups` and the typed sub-path, through a dictionary entry with safe interpolation. The note under it says that files meant for another disk need it mounted at that folder and otherwise stay on the Databasus disk, so a sub-path used only to sort backups is not presented as an error. The details view of a local storage shows the sub-path when it is set; local storages have no details view today.

- *Send the absolute data folder from the backend*: rejected. The Docker image and the Helm chart both use `/databasus-data`, and a new endpoint field for one hint costs more than it gives. Volumes are declared with the container path, so that is the path the user needs.
- *Show the host path `./databasus-data/backups/...`*: rejected. It is right only for the compose file in the README, while the volume target is always the container path.

## Risks / Trade-offs

- [A missing mount sends backups to the Databasus disk without an error] → The hint says that files meant for another disk need it mounted at the shown folder, and otherwise stay on the Databasus disk. The user accepted the risk when choosing automatic creation.
- [Two workspaces choose the same sub-path and share a folder] → File names are unique and nothing lists the folder, so neither storage reads or deletes the other's files. A host administrator who needs separation mounts separate volumes.
- [A symbolic-link setup on a bare-metal host stops working] → No existing storage has a sub-path, so nothing breaks on upgrade. A new storage with such a link fails its connection test with an error that names the escape.
- [The connection test now writes into the storage folder] → It writes one uniquely named probe file and removes it, as the S3 and Azure Blob tests already do in their buckets.

## Migration Plan

The goose migration adds the column with its default, so existing local storages get the empty sub-path and keep their files where they are. The migration is safe on a fresh install, an upgraded one and an internal database restored from an older dump, because it only adds a column with a default. Upgrades are one-way (`docs/architecture.md`, "Migrations"), so there is no release rollback to plan for. The down migration drops the column for development use.
