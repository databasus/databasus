# Design

## Context

The motivation is in `proposal.md`, and the requirements are in `specs/`. This document holds only what shapes the solution.

- **Nothing of Databasus runs on the user's host, except the SQLite reader.** `docs/architecture.md:17` names the rule, and `docs/architecture.md:43-49` explains the SQLite exception: only code on the host can take SQLite's lock. Files have no such lock, so the exception does not need to grow.
- **SQLite already models "a file on an SSH server" as a database type.** Its settings reuse the tunnel settings with `IsEnabled` always true (`backend/internal/modules/databases/internal/providers/sqlite/settings.go:7-13`). Its table keeps the same `ssh_*` columns as the other database tables, so one piece of code encrypts and reads them (`backend/migrations/20261203093700_add_sqlite_databases.sql:1-17`).
- **SSH sign-in exists once, keepalive loops twice.** `lib/sshclient` builds the auth methods, bounds the handshake and offers a one-shot keepalive check (`backend/internal/lib/sshclient/dial.go:18-28`, `keepalive.go:20`). The periodic loop around that check is written twice, once for the tunnel (`backend/internal/lib/sshtunnel/keepalive.go:9-17`) and once for remote commands (`backend/internal/lib/sshexec/session.go:116-177`). Each is tied to its own type. `docs/architecture.md:285` names `lib/sshexec` as the way remote work over SSH is bounded. The SFTP storage has its own dial code inside the `storages` module (`backend/internal/modules/storages/internal/providers/sftp/session_pool.go:54-70`). An engine cannot import a module, so that code is out of reach.
- **`github.com/pkg/sftp` and `github.com/klauspost/compress` are already dependencies** (`backend/go.mod:30`, and `klauspost/compress` per the SQLite design).
- **The logical pipeline maps a type to an engine in one registry** (`backend/internal/modules/backups/internal/pipeline/registry.go:7-18`). An engine declares its stored compression, the file extension, whether the download decompresses, and whether it restores (`pipeline/pipeline.go:92-104`, `pipeline/dump_source.go:47-61`). SQLite shows the shape of an engine without restore (`pipeline/sqlite_engine.go:24-63`). The download decompresses only when the engine asks for it (`pipeline/download_file.go:38`).
- **A dump reports its raw size** through `DumpResult.RawDbSizeMb` (`pipeline/dump_source.go:19-23`), which SQLite fills exactly (`pipeline/sqlite_engine.go:15`, `:75-82`).
- **Connection failure classes are one API enum** (`backend/api/openapi.yaml:6180-6210`). The SQLite engine maps SSH errors to `CONNECTION_FAILED` and `BAD_CREDENTIALS` (`backend/internal/engines/sqlite/connection_error.go:14-36`).
- **Other modules reach a provider's settings only through `databases/module.go`.** SQLite exposes `SqliteConnectionSettings`, `TypeSqlite` and `GetSqliteConnectionSettings` there (`backend/internal/modules/databases/module.go:58`, `:92`, `:134`), and the pipeline and telemetry read them through it.
- **Verification covers only PostgreSQL** (`backend/internal/modules/verification/internal/verifications/verification_method.go:89-92`), so a new type is excluded without a change there.
- **The interface hides restore by type** (`frontend/src/pages/databases/logical-backups/ui/LogicalBackupActions.tsx:17`, `:93`).

The approach is constrained by these module rules:
- `backend/AGENTS.md` "Where code goes": engine code knows no tables, so the SFTP walk and the archive go into `internal/engines/files`. The `databases` provider owns the settings, and the `backups` pipeline owns the registry entry.
- `backend/AGENTS.md` "Engines and providers": the provider adds a package, a migration with a `(id, type)` foreign key, a registry entry, a `oneOf` variant and an `httpapi` conversion. Code outside the family never switches on the type.
- `backend/AGENTS.md` "Migrations": enum values as `TEXT` without `CHECK`, structural bounds kept.
- `frontend/AGENTS.md` and the `feature-sliced-design` skill decide where the form and the model live, and the `frontend-localization` skill covers the seven dictionaries.

## Goals / Non-Goals

**Goals:**
- One read path: SFTP from Databasus. No program and no command on the user's server.
- The archive streams from SFTP through tar and gzip into the pipeline, with nothing written to the Databasus disk.
- A completed backup never holds a partial file or misses an unreadable one.

**Non-Goals:**
- Reading several files at once. One backup reads one file at a time; a large file is read with SFTP's pipelined requests.
- Resuming an interrupted backup.
- Sharing the SSH dial code of the SFTP storage. That needs moving it out of `storages`, which this change does not touch.

## Decisions

### 1. Files is a database type with its own engine

A new type `FILES` gets the provider `files` in `databases`, the engine `internal/engines/files` and an entry in the logical engine registry. `databases/module.go` gains `TypeFiles`, the alias `FilesConnectionSettings` and the contract method `GetFilesConnectionSettings`, which the pipeline engine and the telemetry registry use as they use the SQLite ones. Backup configs, storages, retention, encryption, notifications, the download and the backup list then need no change outside the `files` provider, the engine and their registry entries. The healthcheck needs the provider's liveness probe, and telemetry needs the type in its method registry.

Rejected:
- **A separate entity and module, such as "file sources".** Every piece listed above would need a second copy or a generalization from "database" to "source" across five modules, the API and the interface. The cost is a stretched glossary term "Database", which this change extends.
- **A setting on an existing database, such as "also back up these paths".** The files would share the database's schedule, outcome and retention, and a failed file read would fail the database backup.

### 2. Databasus reads over SFTP; nothing runs on the server

The engine signs in with `lib/sshclient.Dial`, opens `pkg/sftp` over that connection and only stats, lists, reads links and reads files. An SFTP-only chroot account works, and the spec "Databasus only reads on the user's server" holds by construction, because no write request is ever sent.

Rejected:
- **Our own reader on the host, as for SQLite.** It would compress before the network and walk faster over a slow link. It would also need Linux on amd64 or arm64, a home directory where files may run, a shell account, a wider exception in `docs/architecture.md` and two more builds in the image. Files need no lock, so none of that buys consistency.
- **The host's `tar`.** GNU tar and busybox tar differ in flags and exit codes; GNU tar returns 1 for "file changed as we read it". zstd or gzip on the host is not guaranteed, and a path would have to reach a shell command line.
- **rsync.** It needs rsync on both ends and a shell account, and produces a tree, not an archive.

### 3. The archive is PAX tar compressed with gzip, made by the engine

The engine writes `archive/tar` entries in PAX format into a `klauspost/compress/gzip` writer and hands the compressed stream to the pipeline. The engine declares no stored compression, the extension `.tar.gz` and no decompression on download. The stored file is therefore the downloaded file, and its exact length comes from the backup's size as for other engines.

PAX keeps UTF-8 names and paths longer than 255 bytes. Entries carry mode bits, numeric `uid` and `gid` and the modification time from the SFTP attributes. User and group names stay empty, because SFTP version 3 carries only numbers. `tar` run as root then restores the numeric owners, which is what a Docker volume needs.

Rejected:
- **zip.** It keeps no owner, and `unzip` restores symbolic links only on Unix. A Docker volume extracted from zip belongs to whoever extracted it.
- **7z.** Its writer patches a header at the start after writing the data, so it cannot stream into a storage without a temporary copy. Go has no maintained 7z writer.
- **tar.zst.** It is faster and smaller, but the built-in macOS archive tool does not open it. The user chose `.tar.gz` for familiarity.
- **A plain tar that the pipeline compresses.** `storedCompression` knows only zstd (`pipeline/dump_source.go:47-61`). Adding gzip there splits one format decision between the engine and the pipeline.

### 4. The gzip level is `BestSpeed`

Compression runs on the Databasus CPU, one stream per backup, at `gzip.BestSpeed`. The largest data in the use cases of `proposal.md` is photos, video and other media, which no gzip level shrinks, so a higher level would spend CPU for little gain. The SQLite reader chose the fastest zstd level for the same reason, and its measurement showed 8% more size for 22% less time (`openspec/changes/archive/2026-12-04-add-sqlite-backups-over-ssh/design.md`, Open Questions).

Rejected:
- **`gzip.DefaultCompression`.** Smaller archives for text, at several times the CPU time per byte.
- **A measurement before choosing.** It would choose between two constants that a later change can swap without touching a spec.
- **Standard library `compress/gzip`.** `klauspost/compress/gzip` writes the same format faster and is already a dependency.
- **Parallel gzip (`pgzip`).** It is a new dependency for a speed-up that only matters on links faster than one core compresses.

### 5. The walk: deterministic, links not followed, errors sorted into three kinds

The engine processes the listed paths in the saved order. It uses `Stat` for a listed path, so a listed link is followed, and `Lstat` for everything below, so inner links are stored as links and the walk can never loop. Each directory listing is sorted by name, so the same tree gives the same archive, which keeps tests exact. A directory entry is written before its content, so empty directories survive.

Skipped without an error: sockets, FIFOs and device files, which are recognized by mode and never opened; `/proc`, `/sys`, `/dev` and `/run` by their absolute path; entries matched by an exclusion pattern.

A listed path is checked first, with `Stat`. A missing listed path fails the backup with that path. An unreadable listed path joins the collected unreadable paths below. A listed path that is a socket, a FIFO or a device file fails the backup with that path, and is never opened.

Errors on entries below a listed path fall into three kinds:
- **Not found** between listing and reading: the entry is skipped. Temporary files disappear all the time.
- **Permission denied** on open or list: the path is recorded. The walk goes on, and after the last path the backup fails with the count and at most 20 of the paths. The user gets the full picture from one attempt and fixes the rights or adds an exclusion.
- **Any other error**, a lost connection included: the backup stops at once and fails with that error.

Rejected:
- **Stop at the first unreadable file.** A tree with ten such files would take ten failed attempts to clear.
- **Skip unreadable files and complete, as restic and borg do.** Databasus has no "completed with warnings" outcome, and a quietly incomplete backup is worse than a failed one.

### 6. A file is archived with the size it had when opened

The engine opens the file, takes its size from the open handle's `Stat`, writes the tar header with that size and copies exactly that many bytes with `io.CopyN`. A file that grew contributes its first bytes. A file that ends sooner makes `io.CopyN` return `io.EOF`, and the backup stops at once and fails with the file's path, even if unreadable paths were collected before. Padding with zeros, which GNU tar does, would complete a backup that holds bytes the file never had.

Rejected:
- **Read the whole file into memory or a temporary file first, to learn its final size.** Memory or disk would grow with the largest file.
- **Re-read files that changed.** The file may change again. Retries of the whole backup already exist in the config.

### 7. Exclusion patterns: a small matcher of our own

A pattern without `/` matches one name with `path.Match` semantics for `*` and `?`. A pattern starting with `/` is split into segments. Each segment matches by `path.Match`, and a `**` segment matches zero or more segments. The matcher runs on every entry below a listed path, never on the listed path itself. A match on a directory prunes it, so its content is never listed. `[...]` character classes are not part of the syntax. The validation rejects `[` and `\` as special characters, so a later version can give them a meaning without changing what saved patterns do.

The matcher and the validation of paths and patterns live in the engine package, and the `databases` provider calls them to answer `400`. One package owns the syntax, and the engine needs no knowledge of HTTP.

Rejected:
- **gitignore syntax from a library.** Negation, relative anchoring and directory-only suffixes are hard to explain in a one-line form hint, and the library is a new dependency.
- **Regular expressions.** Users write `.*\.log$` wrongly more often than `*.log`.

### 8. Settings storage

A migration adds `databases_files` with the same `ssh_*` columns as `databases_sqlite`, `paths TEXT[] NOT NULL` and `exclusion_patterns TEXT[] NOT NULL DEFAULT '{}'`. `CHECK` constraints bound `cardinality(paths)` to 1–50, `cardinality(exclusion_patterns)` to at most 100 and the SSH port to 1–65535. These are structural bounds, which `backend/AGENTS.md` keeps in the schema. The foreign key `(database_id, type)` references `databases` with `ON DELETE CASCADE`, as for SQLite. The settings struct reuses `providers.SSHTunnelSettings` with `IsEnabled` always true, so secret merging by address and encryption come from the existing code, and `secret-handling` needs only one list entry.

### 9. Connection failure classes

The engine reuses `CONNECTION_FAILED`, `BAD_CREDENTIALS`, `FILE_NOT_FOUND` and `FILE_NOT_READABLE`, and adds `SFTP_UNAVAILABLE` for a server that refuses the `sftp` subsystem. The API description of the enum says that the file classes also cover a path of a Files database. The frontend chooses its explanation by database type and class, as it already does for SQLite.

Rejected:
- **New `PATH_NOT_FOUND` and `PATH_NOT_READABLE`.** They mean the same steps and would add two enum values and two more translations per locale.

### 10. An SFTP session in `lib`, bounded like a remote command

A new package `lib/sftpsession` dials through `lib/sshclient`, starts the `sftp` subsystem through `pkg/sftp` and owns the session's lifetime. It closes the SFTP client and the SSH connection when the operation's context ends, which makes a pending read return at once, because `pkg/sftp` calls take no context. It also runs the keepalive loop, so a link that dies without a TCP reset ends the backup instead of hanging it. A test, a backup and a healthcheck each open one session and close it at the end. `logical-backup-outcome` then decides the outcome of a stopped backup, as for every engine.

The keepalive loop moves into `lib/sshclient` as one function that sends the check on a ticker and calls back when it goes unanswered. `lib/sshtunnel` and `lib/sshexec` switch to it without a change in behavior, and `lib/sftpsession` uses it too. Its goroutines start inside `lib`, as `docs/architecture.md` "Long-running work" requires. That section then names `lib/sftpsession` next to `lib/sshexec`.

Rejected:
- **The session and keepalive inside the engine.** An engine would start goroutines and repeat a ticker loop that `lib` already has twice.
- **A third copy of the loop in `lib/sftpsession`.** The two existing copies already differ only in what they close.
- **`lib/sshexec` with `sftp-server` as the command.** It would run a command on the server, which the Files spec forbids, and needs the path of `sftp-server`, which differs between distributions.

### 11. Healthcheck without reading

`ProbeLiveness` signs in, starts SFTP and runs `Stat` on every listed path. It neither lists a directory nor opens a file, so a check every minute costs a few round trips.

### 12. Interface

The Files type joins the engine choice with its own icon and label. The connection editor has the SSH fields, path rows with add and remove controls, and an exclusion field with chips. A paste with several lines becomes several rows or chips, so a list copied from a terminal still goes in at once.

The exclusion field is a `TagsInput`, as the excluded tables of PostgreSQL and MySQL already are (`frontend/src/features/database-connection/ui/EditPostgresqlLogicalConnectionComponent.tsx:269-279`). Its dropdown of common patterns is the `TagsInput` dropdown itself: `data` holds the six patterns, `renderOption` adds the translated description, and `splitChars` with a line break splits a multi-line paste. `TagsInput` already hides chosen values, so the `mantine-combobox` skill's advice to prefer a ready component holds, and no custom `Combobox` is needed. The common patterns are a fixed list in the frontend.

The form checks that each path starts with `/` and checks the pattern rules of the `file-backups` spec, so an invalid chip is marked before any request. The pattern rules are short, and repeating them in the form gives a reason next to the chip instead of a refused test. The server stays the authority: a path it refuses still appears inside the connection failure text, as every refused request does.

A change to a path, an exclusion pattern or an SSH setting withdraws the test's approval. The test itself does not use the patterns, but the scan that follows it does, and approving settings the shown scan did not read would leave a result that no longer describes them. The backup list hides restore for this type and shows a download tooltip with extraction instructions. The settings view shows the paths and patterns. Placement follows the existing SQLite components in `features/database-connection` and `entities/databases/model`, and the scan panel goes into `features/database-connection` next to the test feedback.

Rejected:
- **Textareas, one entry per line.** They take a paste as well, but cannot mark one invalid pattern, offer common ones or show per-pattern numbers next to the pattern.

### 13. A file scan is a long operation of the `databases` module, kept in memory

`POST /file-scans` takes the same `DatabaseSettingsTarget` as `/database-tests` (`backend/api/openapi.yaml:2135-2170`) and answers `202` with the scan. `GET /file-scans/{fileScanId}` returns its state and counters, and `POST /file-scans/{fileScanId}/cancel` answers `200` with the scan, cancelled or, if it already ended, unchanged. This is the long operation shape of the `api-design` skill. Starting follows `testDatabaseSettings`: `WORKSPACE_MEMBER` or higher, and stored secrets only under the same address rules.

The `databases` module owns the scans, because it owns connection tests and stored secrets. Scanning is an optional capability of a provider: the scan service asks the provider registry for the provider of the settings' type and refuses with `400` when it offers no scanner. Only the `files` provider offers one, so no code outside the family switches on the type.

Scans live in a map in memory keyed by ID. Each holds the starting user, the workspace, the cancel function and the counters under a mutex. That is allowed because one process owns all in-memory state (`docs/architecture.md:42`). Reading or cancelling first looks the scan up for the calling user and answers `404` otherwise, then calls `workspaces.Authorize` for its workspace with the action of testing unsaved settings, as "How modules talk" in `docs/architecture.md` requires. A starter who left the workspace therefore gets `404`.

A scan runs in a goroutine group of the module, like the `runs` group of `backups` (`backend/internal/modules/backups/module.go:202-204`). Its context ends on cancellation, after 30 minutes, when the same user starts another scan, and at shutdown, when `internal/app` stops the group. Finished scans expire lazily: starting, reading or cancelling drops every scan that finished more than 10 minutes ago, by the clock from `Deps`. The map holds at most one running scan per user, and no periodic job is needed. Nothing is written to the internal database. A scan is a preview, and a restart losing it costs one more click.

Rejected:
- **A synchronous scan inside the connection test with a time limit.** It is simpler, but it shows no live counters. The user chose live counters.
- **Server-sent events or a streaming response.** The SPA, the generated clients and the API conventions all assume request and response. A poll every second is cheap next to the SFTP walk.
- **A table of scans.** It would need a migration, cleanup and an upgrade story for data that matters for minutes.
- **A `background.Runner` job that drops expired scans.** Expiry on access gives the same `404` without a job, its registration and its health budget.
- **A type check in the scan service.** It would switch on the database type outside the provider family.

### 14. The scan reuses the walk and counts instead of archiving

The walk of decision 5 runs against a visitor. The archive visitor writes tar entries. The scan visitor adds sizes to counters and does not read content. The two therefore agree on what is included, skipped and excluded, and one set of walk tests covers both.

For counting by pattern, the scan visitor also descends into excluded directories, but there it only lists directories and adds sizes. Everything below goes to the pattern that excluded the directory, and an entry that several patterns match goes to the first of them. Below an excluded directory, nothing is opened, and a directory that cannot be listed adds nothing and is not reported, because a backup would never touch it. Directory listings come with their attributes from one `READDIR` round trip, so sizes cost one round trip per directory, not per file.

Unreadable files can only be found by opening them, because SFTP does not tell the SSH user's groups. For entries a backup would include, the scan opens each regular file and closes it at once, without a read, with up to 32 opens in flight through `pkg/sftp`. A tree of many small files then does not pay one round trip per file in sequence. Sockets, FIFOs and devices are never opened. The counters, the per-pattern sums and at most 20 unreadable paths are all the scan keeps, so its memory does not grow with the tree. A missing or special listed path and a lost connection end the scan as they end a backup.

Rejected:
- **Reading readability from mode bits and owners.** The SSH user's groups, ACLs and root access are invisible over SFTP, so the guess would be wrong exactly where it matters.
- **Skipping excluded directories.** The scan would be faster, but it could not report what a pattern leaves out, which the API returns.
- **Keeping the list of files to recount on a pattern change.** Memory would grow with the tree. A rescan prunes nothing new and costs the same walk.

### 15. The form polls the scan every second

The form starts a scan after a successful test and reads it every second with `useFixedQueryPolling` (`frontend/src/shared/api/useFixedQueryPolling.ts:43`) until it ends. The form cancels the scan and removes its result when it unmounts and when a path, a pattern or an SSH setting changes, and the user runs the test again. One rule for every setting replaces an "outdated result" state with its own warning and rescan control. Saving belongs to the containers, as "Editors and resource pages" in `docs/architecture.md` says. A save that closes the editor unmounts the form, and that ends the scan without the form observing the save. Answers that arrive after the settings changed are ignored, as connection test answers are.

The one-click exclusion adds a whole-path chip only for a shown path that is not a listed path and holds none of `[`, `\`, `*` and `?`. Such a chip matches exactly that file. The control is hidden when no shown path qualifies. Adding chips asks for a new test, and its scan shows what is still unreadable, so the panel needs no count of what it added.

The finished result shows only what leads to an action: the size and the file count of the backup, one number per line; when anything is excluded, the excluded size, files and folders, so the user sees what the patterns cost; the patterns that matched nothing as likely typos; and the unreadable entries. The total under the paths, the sums of each pattern, the skipped special files and a compression note change nothing the user does next, so the panel leaves them out. The API still returns them for scripts.

## Risks / Trade-offs

- **[No snapshot]** A file written during the backup may be archived in an intermediate state, and files of one application may come from different moments. → The form shows no warning about this; a database is backed up as its own database type. Commands before and after a backup, such as stopping a container, are out of scope.
- **[Uncompressed traffic]** SFTP carries raw bytes, so a WAN link carries several times the archive size for text data. → Media, the largest data, does not compress anyway. The user chose SFTP over a program on the host knowing this.
- **[Many small files over a slow link]** Each file costs several round trips: stat, open, read, close. A tree of 100,000 files over a 50 ms link spends minutes on latency alone. → Accepted for the first version. Parallel reads of small files are a later optimization that changes no spec.
- **[Huge directories]** `pkg/sftp` returns a directory listing whole, so a directory with millions of entries takes memory in proportion. → Accepted. Such directories are rare in the use cases of `proposal.md`.
- **[Root-only files]** Docker volumes under `/var/lib/docker/volumes` are readable only by root, and OpenSSH defaults to `PermitRootLogin prohibit-password`. → The `FILE_NOT_READABLE` explanation in the form says to sign in as root with a key or to grant read access.
- **[Sparse files and hard links]** SFTP shows neither. A sparse file is archived at its full apparent size, and a hard-linked file once per name. → Recorded in the proposal's out-of-scope list. They are rare outside VM images.
- **[Timestamps in whole seconds]** SFTP version 3 carries modification times in whole seconds. → Extracted files keep the second, which is enough for these use cases.
- **[Names that are not valid UTF-8]** Linux allows any bytes in names. → The entry is archived with its bytes in the PAX `path` record, and GNU `tar` extracts it under the same bytes; a test of task 2.2 pins this. `bsdtar` converts names to the current locale and may refuse such a name, so a user on that tool sees an extraction error rather than a missing file.
- **[The host key is not checked]** The same accepted risk as for tunnels, the SFTP storage and SQLite.
- **[Scan load on the server]** A scan lists every directory under the paths, the excluded ones included, and opens every file a backup would include. → It reads no content, keeps at most 32 opens in flight, runs one per user and stops after 30 minutes. It starts only after a test the user asked for.
- **[A scan and a backup disagree]** Files change between the scan and the backup. → The panel shows a preview, not a promise, and the spec ties the backup's outcome only to the backup's own walk.
- **[CPU of Databasus]** gzip runs in the Databasus container. → One stream per backup at `gzip.BestSpeed`. Parallel backups compete for cores as dumps already do.

## Migration Plan

A migration creates the table `databases_files` and touches no existing data. The rollback drops the table, and until the first Files database is created nothing is lost. There are no new environment variables and no new files in the image.
