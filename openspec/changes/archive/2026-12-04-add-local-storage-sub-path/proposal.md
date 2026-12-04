# Proposal

## Why

Every local storage writes to the same folder, `/databasus-data/backups`. A user who mounts an NFS share or a second disk into the container cannot point one local storage at it and keep another on the main disk. Rclone used to fill that gap and is gone. The reporter of issue #949 asked for a sub-path inside the mounted folder to keep backups of different databases and workspaces apart on one share.

## What Changes

- A local storage gets an optional sub-path, a folder inside the data folder `/databasus-data/backups`. With an empty sub-path, a local storage keeps writing straight into the data folder, as every existing one does now.
- The storage form shows the sub-path field in its advanced settings. A hint under the field shows the resulting folder inside the container, `/databasus-data/backups/<sub-path>`. It also says that files meant for another disk need that disk mounted at this folder, and that otherwise they stay on the Databasus disk.
- The sub-path is fixed when the storage is created, like the S3 and Azure Blob prefixes, because every stored file of the storage lives under it.
- The backend refuses a sub-path that could reach outside the data folder or into the local WAL queue the instance keeps there. Files of a local storage never leave the data folder, even through a symbolic link.
- The folder of the sub-path is created on the first write and by the connection test when it is missing.
- The connection test of every local storage also writes and removes a probe file in the folder where its files are published. Until now it checked only the temporary folder.
- The storage details show the sub-path of a local storage that has one.

Nothing breaks. Existing local storages get an empty sub-path, and API clients that do not send the field keep their current behavior.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages`: a local storage gains an optional sub-path with its validation, its fixed value after creation, its confinement to the data folder and its presentation in the form and the details.
- `local-storage-file-lifecycle`: saving, reading and deleting work in the folder of the storage's sub-path, missing folders are created on save, and the connection test also probes that folder.

## Out of scope

- Absolute paths or any folder outside `/databasus-data/backups`. Letting a workspace member name an arbitrary server path would expose every file the process can read, which is part of why rclone was removed.
- A native NFS or SMB client inside Databasus. The share is mounted by Docker, Kubernetes or the host.
- Detecting that a volume is not mounted. When the mount is missing, files land in the folder on the Databasus disk.
- Changing the sub-path of a saved storage or moving its files.
- Moving configuration between Databasus instances, which the reporter also asked about.
- New behavior of the startup storage probe. It keeps testing the data folder itself; only its code path moves with the shared file operations.

## Impact

- API: optional `subPath` in `LocalStorageSettings` of `backend/api/openapi.yaml`, regenerated server, test clients and frontend types.
- Database: a migration adds `sub_path` to `storages_local`.
- Backend: the local storage provider in `backend/internal/modules/storages/internal/providers/local`, its settings, repository, validation, merge rule, file operations and connection test, and the folders `internal/app` hands to it.
- Frontend: the local storage editor, a new local storage details view and the interface dictionaries of every locale.
- Docs: `docs/glossary.md` gains the sub-path and the storage folder.
- The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.
