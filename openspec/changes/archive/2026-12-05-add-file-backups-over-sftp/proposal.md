# Proposal

## Why

Self-hosted applications keep part of their state outside the database: configuration files, `.env` files, uploaded files and Docker volumes. Databasus users back up the database with Databasus and these files with a second tool or their own scripts, and issue #952 asks to cover both in one place. Comparable tools for self-hosters, such as Coolify, Dokploy and Easypanel, already archive volumes and directories next to their database backups, mostly as plain `.tar.gz` files that are downloaded rather than restored.

## What Changes

- A new database type, **Files**. The user gives SSH access to a server (host, port, user, a password or a private key with an optional passphrase), one or more absolute paths and optional exclusion patterns. Each path is a file or a directory, and Databasus tells which one by itself.
- Databasus reads the files over **SFTP**, the file transfer part of SSH, with the same sign-in. It runs no command on the server, installs nothing there and writes nothing there. An SFTP-only account without a shell is enough.
- A backup is one **`.tar.gz` archive** of every listed path. It keeps directories, file modes, numeric owners, modification times and symbolic links. Databasus builds and compresses it while it reads, and streams it into the existing pipeline: encryption, storages, copies to other storages, retention, notifications and retries.
- **Exclusion patterns** leave out matching files and directories inside the listed paths, such as `node_modules`, `*.log` or `/srv/app/cache`. The form takes them as chips and offers common ones, such as `node_modules`, `.git` and `*.log`, from a dropdown.
- A **file scan** starts after a successful connection test and counts, with live counters, what a backup would hold: files, directories and bytes. The form shows the size and the file count, what the exclusions left out, the exclusion patterns that match nothing, and which files the SSH user cannot read, before the first backup fails on them. Unreadable files can be excluded in one click. The scan reads only metadata, never file content, and does not hold up saving.
- A file the SSH user cannot read, or a directory it cannot list, makes the backup **fail** with a reason that names such paths. Sockets, FIFOs and device files are skipped, because they hold no data.
- A file backup is **not restored through Databasus**. The user downloads the `.tar.gz` and extracts it. An attempt to start a restore through the API is refused.
- The healthcheck of a Files database checks the SSH sign-in, the SFTP subsystem and that every listed path exists.
- Documents: `docs/architecture.md` describes the Files type and how it reads over SFTP. `docs/glossary.md` extends "Database", "Engine", "Logical backup" and "SSH connection" and adds "Files database", "File backup", "Listed path", "Exclusion pattern" and "File scan". The "Long-running work" section of `docs/architecture.md` names the new SFTP session next to remote commands, and the file scans join what the `databases` module owns and the long operations of the API. `docs/testing.md` says that the SQLite test host also serves file backups. `README.md` and its six translations list file backups.

There are no breaking changes. The API gets a new `oneOf` variant of the database settings, a new connection failure class and three new operations for file scans, and the frontend is updated in the same change. The agent API does not change.

## Capabilities

### New Capabilities
- `file-backups`: Files databases reached over SFTP: their settings and connection test, paths and exclusion patterns, what the archive holds and in which format, unreadable and changing files, read-only access to the server, the healthcheck, the safety of the paths, and the file scan: its counters, per-pattern sums, unreadable entries, failures, access and lifetime.

### Modified Capabilities
- `databases`: the SSH secrets of a Files database are not returned in responses; a Files database has no limited user.
- `secret-handling`: the resource address of a Files database is its SSH host and port, to which its SSH secrets are bound, and starting a file scan follows the address rule.
- `backup-configs`: a Files database has a logical backup config.
- `logical-backups`: a downloaded file backup is the `.tar.gz` archive with an exact `Content-Length`.
- `logical-backup-outcome`: the rules about cancellation, a storage failure and a stop during preparation apply to file backups.
- `restores`: a restore of a file backup is refused before connecting to the target, and the interface offers only the download with a hint about extracting it.
- `database-version-support`: a Files database has no version.
- `frontend-database-connection`: the Files form shows the SSH connection, path rows and exclusion chips with a dropdown of common patterns, syntax help and invalid chips; a failed test shows the translated name of the step; a successful test starts a file scan with live counters, whose result shows the backup size, patterns that match nothing and unreadable files, and excludes unreadable files in one click where it can; any change to the paths, patterns or SSH settings asks for a new test.
- `anonymous-telemetry`: the entry of a Files database holds no version and no path.

## Impact

- **Backend.** A new `lib/sftpsession` that bounds an SFTP session like a remote command, and the keepalive loop moved into `lib/sshclient` and shared by tunnels, remote commands and SFTP sessions. A new engine `internal/engines/files` that walks the paths over SFTP, writes the archive and counts a scan; the provider `files` in the `databases` module with the table `databases_files` and its migration, and the file scans that module keeps in memory while they run and for a short time after; an entry in the logical engine registry of `backups`; healthcheck and telemetry. The engine uses `github.com/pkg/sftp` and `github.com/klauspost/compress`, which are already in `backend/go.mod`. No new dependency is expected.
- **API.** `backend/api/openapi.yaml`: `FilesSettings` in `DatabaseSettings`, the connection failure class `SFTP_UNAVAILABLE`, and three operations for a file scan: start it (`202`), read its progress and cancel it. Regenerated servers, clients and frontend types.
- **Frontend.** The Files type in the engine choice, the connection editor with path rows and exclusion chips with a dropdown of common patterns, the scan with live counters and its statistics panel, the settings view, the download hint, no restore action, the dictionaries of all seven locales.
- **Website.** A Files card next to SQLite on the home page, FAQ item 11 `files-backup` with its JSON-LD copy, a `featureList` entry and a Files line in `public/llms.txt`, in all seven languages.
- **Tests.** The Debian SQLite test host gains SFTP and `bsdtar`, and the existing SFTP test container serves the SFTP-only account. Engine tests, end-to-end backup tests, tests of the `databases` module, a migration test and frontend tests.
- **Rules.** The change answers to `AGENTS.md`, `backend/AGENTS.md`, `frontend/AGENTS.md`, `assets/readme/AGENTS.md`, because the README and its translations change, and `website/AGENTS.md`, because the home page and `llms.txt` change.

### Out of scope

- restoring a file backup through Databasus, into the same server or another one;
- incremental backups and deduplication: every backup is a full archive;
- browsing the content of a backup or downloading one file out of it;
- commands before and after a backup, such as stopping a container, and filesystem snapshots;
- raising privileges with `sudo`: the SSH user must be able to read the files;
- extended attributes, ACLs and hard links, which SFTP does not expose: a hard-linked file is stored once per name;
- files inside the Databasus container itself, without SSH;
- other archive formats, such as `.zip`, `.7z` or `.tar.zst`;
- checking the SSH host key, as for the other SSH connections;
- changing how SQLite databases are backed up;
- verification of file backups by the verification agent;
- a dedicated website page for file backups, beyond the home page card and FAQ item, and a test Files database in `mise run run`.
