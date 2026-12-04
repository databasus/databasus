# Design

## Context

The motivation is in `proposal.md`, and the requirements are in `specs/`. This document holds only what shapes the solution.

- **Databasus runs dump tools only on its own side.** This is one of the three decisions that `docs/architecture.md:17` describes ("nothing of ours runs on the database host"). The explanation in `docs/architecture.md:43` gives two reasons: managed databases forbid installing anything on the host, and an agent on the host would double the release and test surface.
- **SSH currently only forwards a port.** `lib/sshtunnel` opens a local port to a database behind an intermediate server (`backend/internal/lib/sshtunnel/forwarder.go:65-136`). Nothing in the code runs remote commands. Sign-in with a password or with a key and passphrase is implemented in `lib/sshtunnel/auth.go:9-44`. The host key is not checked (`forwarder.go:112`, `ssh.InsecureIgnoreHostKey()`), and that is a recorded, accepted risk.
- **Database SSH secrets are already stored.** The encrypted `ssh_*` columns (`modules/databases/internal/providers/ssh_tunnel_settings.go:156-200`) and the merging of stored secrets by address (`ssh_tunnel_settings.go:89-119`) are already written for the tunnel.
- **The logical pipeline is a registry of engines.** A database type maps to an engine only in `modules/backups/internal/pipeline/registry.go:7-17`. An engine provides the dump source, the restore target, the storage form and the file extension (`pipeline/pipeline.go:88-96`). The compression of the stored file is set by `storedCompression` (`pipeline/dump_source.go:37-50`).
- **A download sends the stored file decrypted, in its compression format.** It takes the length from `BackupSizeMb` (`modules/backups/internal/download/service.go:206-210`). Next to it the backup stores `BackupRawDbSizeMb` (`modules/backups/internal/logical/logical_backup.go:45-46`).
- **The verification agent is already built in the image for two architectures.** `Dockerfile:52-72` cross-compiles it with `CGO_ENABLED=0` for amd64 and arm64, `Dockerfile:163` puts both files into the image, and the server finds them through `AgentBinariesDir` (`backend/internal/app/environment.go:28`). This is a direct model for the SQLite reader. Nobody checks these files at startup.
- **A connection test answer** carries the failure class `DatabaseConnectionFailure` (`backend/api/openapi.yaml:6092-6120`), and the frontend translates it by value.
- **Dependency boundaries** are held by two tools: `depguard` checks direct imports (`backend/.golangci.yml:114-117` for the agent), and `backend/tools/archlint` checks a binary's whole dependency graph (`mise-tasks/backend/lint:20`).

## Goals / Non-Goals

**Goals:**
- One execution path: always our own program on the server, one copy format, no branching on what the user has installed.
- No value the user entered reaches the remote shell's command line.
- After any operation, including a lost connection, no Databasus files or processes remain on the server.
- Backup data touches neither the Databasus disk nor the user's disk.

**Non-Goals:**
- Several requests in one SSH session: each operation, that is a test, a copy or a healthcheck, is one SSH session with one command.
- Optimizing repeated deliveries of the reader, such as a cache on the server.
- Resuming an interrupted backup from the middle.

## Decisions

### 1. The copy is taken by the SQLite reader, which Databasus delivers for the duration of the operation

The SQLite reader (`sqlite-reader`) is built from `backend/cmd/sqlite-reader` for `linux/amd64` and `linux/arm64`, like the verification agent. Both builds lie in the image, and the server finds them through a directory in the environment config, like `AgentBinariesDir`. The build is chosen by the server's `uname -sm` answer, which arrives in the same session (decision 5).

Rejected:
- **`sqlite3` installed on the server.** It is often missing, and every version met in the wild would widen the test matrix. It returns raw pages only as hex, which doubles the traffic, and `sqlite_dbpage` may be disabled in distribution builds.
- **The host's `sqlite3` first, otherwise our own program.** Three outcomes instead of one and two test matrices, while the user sees no difference. The user agreed to one path.
- **Copying the file over SFTP.** SFTP cannot take a SQLite lock, and a copy of a live database can come out torn.
- **A permanent agent on the server.** Exactly what `docs/architecture.md:43` warns against: a separate release, updates and a daemon.

The decision changes an architecture rule, so `docs/architecture.md` gets an exception. The reasons behind the old rule hardly apply to SQLite. Managed SQLite does not exist. The reader is not installed and does not outlive the operation, and it comes from the same image and commit as the server.

### 2. The copy is the database's pages from `sqlite_dbpage`, read in one read transaction

The reader opens the database read-only, begins a transaction, reads the page size and page count inside it, then runs `SELECT data FROM sqlite_dbpage ORDER BY pgno` and emits the pages in order. `sqlite_dbpage` reads each page through the pager (`sqlite3PagerGet` in `src/dbpage.c` of the SQLite sources), and inside a transaction the pager returns the page as it was at the start of the transaction, including from the WAL journal. The concatenated pages are the database file at that moment. The official `sqlite3_rsync` utility uses the same technique: `BEGIN`, then reading `sqlite_dbpage('main')`. The moment of the copy is the start of the reader's read transaction, that is after the SSH sign-in and the delivery. That is why the spec defines consistency relative to that moment, not to the moment the backup was recorded in the list.

Rejected:
- **An SQL dump (`.dump`).** The choice here is about the copy's format, not about whose program takes it: the reader could emit a dump too. A dump can be streamed, since `.dump` writes SQL to stdout as it reads. It was rejected for three reasons:
  - The result is SQL text, not a database. The user must get a finished `.db` from the button, and to build one from a dump SQLite needs a file: it does not write a database into a pipe. Building it on the Databasus side would put backup data on the Databasus disk, which is forbidden. Handing over the dump itself shifts the build to the user: `sqlite3 new.db < dump.sql`, and for that they must have `sqlite3`.
  - The copy is not exact. By default `.dump` does not preserve the `rowid` of tables without an `INTEGER PRIMARY KEY`, the page size and other file settings, and as far as is known also `user_version` and `application_id`. Many applications use `user_version` to tell which migrations they have already applied, and a database rebuilt from a dump can make them run migrations again or refuse to open it.
  - The restore is slow. A dump reinserts every row and rebuilds every index, which takes hours for a database of tens of gigabytes. A binary copy only needs to be put in place.
- **The Online Backup API or `VACUUM INTO`.** Both write to a temporary file on the server: they need space the size of the database and cleanup after failures. `VACUUM INTO` also rebuilds the database instead of copying it.
- **Building the `.db` from a dump on the Databasus side.** SQLite cannot write a database into a pipe, so a temporary file is needed, and that breaks the rule "backup data does not touch the Databasus disk".

The database is opened with `mode=ro`. The reader never creates `-wal` and `-shm` and never runs a checkpoint. Otherwise it could create these files as its own user, and an application running as another user would lose access to them. The check in task 1.4 showed that SQLite in `mode=ro` still creates `-wal` and `-shm` when they are missing and leaves them behind. So the reader first reads the file header itself and looks at the neighbouring files:
- A database in rollback mode is opened with `mode=ro`, and SQLite creates nothing next to it.
- A database in WAL mode with `-wal` and `-shm` files is opened with `mode=ro`. If `-shm` or `-wal` cannot be read, or if SQLite cannot open the database without writing to `-shm`, the reader reports the class `WAL_SHM_NOT_ACCESSIBLE`.
- A database in WAL mode with `-wal` but without `-shm` is refused with the class `WAL_SHM_NOT_ACCESSIBLE`: opening it would create `-shm` as the SSH user.
- A database in WAL mode without `-wal` means nobody has it open right now. It is read with `immutable=1`, without locks and without new files. After the copy the reader checks that `-wal` never appeared and that the file's size and modification time stayed the same. Otherwise the copy is rejected and the backup gets `FAILED`, and the next one takes the copy the usual way.

A writing application in rollback mode keeps readers out while it commits a transaction, so the reader waits up to 60 seconds for the lock (`busy_timeout`) instead of failing at once with `database is locked`. Task 3.2 checks the exact behaviour for different permissions.

### 3. SQLite in pure Go: `modernc.org/sqlite`, isolated in its own package

The `modernc.org/sqlite` build already includes `SQLITE_ENABLE_DBPAGE_VTAB` (checked in the build flags of `lib/sqlite_linux_amd64.go` in module v1.64.0). With `CGO_ENABLED=0` it cross-compiles into a static binary that runs on both glibc and musl, just like the agent.

The packages are split so that the dependency does not reach the server:
- `internal/engines/sqlite/reader` is the only package that imports `modernc.org/sqlite`. Only `cmd/sqlite-reader` imports it.
- `internal/engines/sqlite/readerprotocol` holds what both sides need: the request to the reader, the failure classes, the error text. It does not import SQLite.
- `internal/engines/sqlite` is the server side: delivery over SSH, the test, the copy source, the healthcheck. It imports `readerprotocol` but not `reader`.

`depguard` allows `modernc.org/sqlite` only in the `reader` package and limits the imports of `cmd/sqlite-reader` to its own package, `readerprotocol`, `lib` and `klauspost/compress`. `archlint` checks the whole graph: `modernc.org/sqlite` is not reachable from `cmd/databasus`, and the graph of `cmd/sqlite-reader` has no GORM, Gin or goose. `backend/AGENTS.md` gets these boundaries next to those of the agent.

Rejected:
- **The C amalgamation, statically built with musl.** It needs a C cross toolchain for both architectures in the image build. The binary would be smaller, but the build noticeably more complex.
- **`mattn/go-sqlite3`.** It is cgo, so the same problem.
- **`depguard` alone.** It sees direct imports and would miss the dependency arriving through a shared engine package.

### 4. No user value reaches the command line

The remote shell's command line is built only from Databasus constants. The build size, the file path and the kind of operation go through stdin (decision 5). The healthcheck, which does not deliver the reader, reads the path in the shell with `IFS= read -r` from stdin. So no shell escaping is needed at all. A line feed and other control characters in the path are refused by validation (`400 invalid_request`), because `read -r` and a JSON string would understand them differently.

Rejected:
- **Escaping the path on the command line.** It works, but one escaping mistake means running an arbitrary command on the user's server. The stdin channel removes this whole class of errors.

### 5. Platform, delivery, start and cleanup are one command in one SSH session

The session runs one constant shell command:

```
uname -sm
find "$HOME" -maxdepth 1 -name '.databasus-*' -type d -mmin +1440 -exec rm -rf {} + 2>/dev/null
IFS= read -r n || exit 95
case $n in ''|*[!0-9]*) exit 96 ;; esac
d=$(mktemp -d "$HOME/.databasus-XXXXXX") || exit 97
head -c "$n" > "$d/r" && chmod 700 "$d/r" && "$d/r"; s=$?
rm -rf "$d"; exit $s
```

The exchange goes like this:
1. The shell prints `uname -sm`, deletes `.databasus-*` directories older than a day and waits for the size.
2. Databasus reads the first line of stdout. If the platform is not supported, it closes stdin, the shell exits, and the test reports `HOST_PLATFORM_UNSUPPORTED`. Otherwise it writes to stdin the size of the chosen build and the build itself, and nothing else.
3. On start the reader deletes its own file and prints a ready line to stdout. Only after reading it does Databasus write the JSON request line to stdin. This way nothing follows the build in the channel until `head` has finished: busybox `head` reads through a stdio buffer and could take the start of the request if it came right after the build. If the ready line did not arrive and the shell exited, the operation fails.
4. If the reader could not be started, for example because of `noexec`, the shell exits with code 126 and deletes the directory, and the test reports `READER_NOT_STARTED`.

The shell's built-in `read` reads one byte at a time from a pipe, so `head -c` gets the build from its first byte. The end of the build is protected by the ready line from step 3.

Rejected:
- **A separate session for `uname`.** A connection lost between sessions would leave the operation in an unclear state, and the extra session gains nothing.
- **A cache of the reader in `~/.cache` with a hash check.** A foreign file would always lie on the server. The user chose deletion after the operation.
- **The database's directory as the place to run.** It is the application's directory, and it requires write permission.

### 6. The copy stream is one zstd frame, compressed on the server

After the ready line the reader writes exactly one zstd frame to stdout: the content size is recorded in the frame header (`ResetContentSize` with `page_count × page_size`), and the content checksum is enabled. Exactly this frame goes to the storage. On the way, Databasus passes the stream through a `klauspost/compress/zstd` decoder. The decoder checks the checksum, rejects a frame whose length does not match the recorded one (`ErrFrameSizeMismatch`), and counts the decompressed bytes. A backup becomes `COMPLETED` only when the frame ended without an error and the reader exited with code 0.

The reader writes errors to stderr as one line. A file access error looks like `cannot read <path>: permission denied`: the reader first opens the file itself and builds this text, because SQLite would only report `unable to open database file`. Databasus puts stderr into the backup's error message, like for other engines.

Rejected:
- **A custom header before the frame.** It would repeat what the zstd frame already proves and add one more format to maintain and test.
- **Compression on the Databasus side, as for MySQL.** Then uncompressed pages would travel over SSH, which is tens of gigabytes for large databases.
- **SSH's built-in compression.** zlib is noticeably slower than zstd.

The SQLite engine declares that the stored file is already zstd-compressed by the source, and the pipeline does not compress it again. Compression uses `github.com/klauspost/compress`, which is already in `backend/go.mod:24`.

### 7. The download decompresses a SQLite backup and takes the length from `BackupRawDbSizeMb`

The engine registry gets a property "whether to decompress the file on download". For SQLite the download decrypts, decompresses and sends the `.db`. For a SQLite backup, `BackupRawDbSizeMb` records the number of decompressed bytes the decoder counted, divided by 2^20. Division by a power of two in `float64` is exact for any integer below 2^53 bytes, so `int64(BackupRawDbSizeMb × 2^20)` returns the exact byte count. The SQLite download takes `Content-Length` from this field, not from `BackupSizeMb`. The other engines do not change, and no `backups_logical` migration is needed.

Rejected:
- **A new column with the size in bytes.** A migration for a value that the existing field already stores exactly.
- **Storing the database uncompressed.** The download would not need to change, but the storage and the copies to other storages would take several times more space.
- **Sending `.db.zst`.** The user asked for a finished `.db` from the button.

### 8. Cancellation and a lost connection: the reader watches its stdin

Databasus keeps the reader's stdin open until the end of the operation. The reader reads it in a goroutine started through a `lib` helper that ties it to a context and turns a panic into an error, as `docs/architecture.md` ("Long-running work") requires. On EOF the reader exits at once, closing the read transaction. Cancellation, a Databasus stop and the time limit close the SSH session through the operation's context, the channel closes, and stdin gets EOF. A lost network is noticed by keepalive: a request every 30 seconds with up to 15 seconds to wait for the answer, as in `lib/sshtunnel/keepalive.go`. This is a new rule for external work: `docs/architecture.md` ("Long-running work") gets it next to the rule for local tools through `lib/process`.

Rejected:
- **Relying on SIGPIPE when writing to stdout.** Under backpressure from a slow storage the reader may not write for a long time and miss the lost connection, and the transaction would hold `-wal` or the lock all that time.
- **A signal to the process over SSH (`signal` in the channel).** Not every SSH server supports it, and without a pty it is unreliable.

### 9. A shared SSH client for the tunnel and for remote commands

The sign-in, the handshake timeouts and the keepalive move from `lib/sshtunnel` to a new package, `lib/sshclient`. The tunnel and the new `lib/sshexec`, which runs one command with its own stdin, stdout and stderr, both use it. This is a refactoring within the task: otherwise the sign-in and the keepalive would have to be copied.

Rejected:
- **Adding command execution to `lib/sshtunnel`.** The package would no longer match its name and purpose.
- **Copying the sign-in and the keepalive.** Two implementations of one piece of security logic would drift apart.

### 10. SQLite settings: a separate SSH connection schema, columns shared with the tunnel

`openapi.yaml` gets `SqliteSettings` (`type: SQLITE`, `sshConnection`, `filePath`) and `SshConnectionSettings`: host, port, user, sign-in method and three `writeOnly` secrets, without `isEnabled`. `SshTunnelSettings` does not change. `SqliteSettings` has no version. The table `databases_sqlite` embeds the same `ssh_*` columns as the other engines. Validation, merging and encryption of the SSH secrets reuse the tunnel's functions with a connection that is always enabled. The resource address is the SSH host and port.

`DatabaseConnectionFailure` gets the values `HOST_PLATFORM_UNSUPPORTED`, `READER_NOT_STARTED`, `FILE_NOT_FOUND`, `FILE_NOT_READABLE`, `WAL_SHM_NOT_ACCESSIBLE` and `NOT_SQLITE_DATABASE`. Sign-in errors use the existing `CONNECTION_FAILED` and `BAD_CREDENTIALS`. The word "reader" in `READER_NOT_STARTED` matches the glossary term "SQLite reader" and the spec's words "SQLite reader".

The check and the creation of a limited user for SQLite answer without connecting: `isAdvisable: false` with an empty `privileges`, and `400 invalid_request`, respectively.

Rejected:
- **`SshTunnelSettings` with an `isEnabled` that is always `true`.** The contract would get a state "SQLite without SSH" that cannot exist.
- **`SshTunnelSettings` through `allOf` from a shared schema.** That would change the generated types of every engine for the sake of one new one.

### 11. A healthcheck without the reader

The healthcheck runs `IFS= read -r p; test -f "$p" && test -r "$p"` in the session and passes the path through stdin. The check runs every few minutes, and there is no point delivering a reader of several megabytes each time.

Rejected:
- **A full check by the reader.** Too expensive for a frequent check, and the backup finds file damage anyway.

### 12. No startup check: a missing build fails the operation

Both builds are copied into the image the same way as the agent's builds, and nobody checks them at startup. If a build file is missing, a SQLite connection test or backup fails with an error that names the missing file.

Rejected:
- **A non-fatal startup check item that turns SQLite off.** The builds come from the same image and commit as the server. A start check on the Databasus architecture also does not check the build that a server of another architecture receives.

### 13. Interface: SSH fields without a switch

`EditSshTunnelComponent` splits into the SSH fields themselves and a wrapper with the switch for the tunnel. The new `EditSqliteConnectionComponent` shows the SSH fields and the file path in the main part of the form. A failed test shows the translated name of the step by its class and the literal error text. In the list of SQLite backups there is no restore action, and the download button has its own tooltip (`title`), like the other engines in `LogicalBackupActions.tsx`. The SQLite icon is taken with the logo's license in mind. If its terms do not fit, a neutral database file icon is used.

Rules the change answers to:
- `backend/AGENTS.md`: a new provider is added by the steps in "Engines and providers"; the migration is created with goose; a type maps to its implementation only in registries; no external process starts on the Databasus side, and the remote command lives in an SSH session tied to the operation's context; goroutines start only through `lib` helpers.
- `frontend/AGENTS.md`: copy only through the dictionaries of all seven locales, types only from `schema.gen.ts`.
- The root `AGENTS.md`: the README and its six translations change together, and the documentation stays consistent.

## Risks / Trade-offs

- **[Permissions in WAL mode]** Even reading a database in WAL mode requires access to `-wal` and `-shm`. → Task 3.2 checked the permission matrix on Debian with `sqlite3` while the application keeps the database open (`TestReaderPermissions`). The reader reads the database as the owner, as a group member and as an outsider, provided they have read permission on `-wal` and `-shm`. Write permission on `-shm` is not needed for this. Without read permission on either of the two files the test answers `WAL_SHM_NOT_ACCESSIBLE`. The main trap is the group. SQLite creates `-wal` and `-shm` with the primary group of the application's process, not with the group of the database file. So a member of a shared group is refused unless the database directory has the setgid bit. The hint for `WAL_SHM_NOT_ACCESSIBLE` advises signing in as the application's user or giving the group read permission on `-wal` and `-shm` through setgid on the directory.
- **[Rollback mode blocks writes]** During the backup the application cannot commit transactions. → The user decided not to warn about this. Cancellation and a lost connection release the database at once.
- **[`-wal` growth during the backup]** In WAL mode a checkpoint cannot move changes past the snapshot, and `-wal` grows by the volume written during the backup. A slow storage lengthens the backup through backpressure, and the growth with it. → Recorded as the price of consistency. Compression on the server shortens the transfer time.
- **[Hot journal]** If the application crashed in the middle of a write in rollback mode, a hot journal lies next to the database, and a read-only connection cannot roll it back. → The backup fails with a clear reason. The application rolls the journal back on its next open, and the next backup succeeds.
- **[Reader size]** A binary with pure-Go SQLite weighs about 16 MB and is sent for every backup and every connection test. → Next to a backup this is negligible, and the healthcheck does not send the reader. On a slow link this makes the connection test take a few seconds.
- **[The host key is not checked]** A man-in-the-middle attacker gets the password with a password sign-in. → The same accepted risk as for tunnels and SFTP. Host key checking is moved to a separate change for all SSH connections.
- **[Server resources]** zstd and reading the database load the CPU and disk of the user's server during the backup. → A fast compression level. The backup runs on the user's schedule.
- **[A retry starts from zero]** A connection lost at 90% of a large database costs a whole attempt. → Other engines work the same way. Retries follow the config's rules.
- **[Other architectures are not checked live]** Neither the local machine nor a CI job runs an arm64 server from Databasus on amd64. → The spec requires choosing the build by `uname`, and an engine test checks that. Each build runs on its own architecture in native CI jobs.

## Migration Plan

A migration creates the new table `databases_sqlite`. It does not touch existing data. The rollback is dropping the table, and until the first SQLite database it loses nothing. There are no new environment variables. The image grows by two builds of the reader.

## Open Questions

There are no open questions. The zstd level was chosen by a measurement in task 1.4: a 947 MB database with text, an index and random bytes, one encoder thread, a 24-core development machine.

| Level | Copy size | Copy time |
|---|---|---|
| `SpeedFastest` | 457 MB | 5.4 s |
| `SpeedDefault` | 422 MB | 6.9 s |

`SpeedFastest` was chosen: the middle level saves 8% of traffic but spends 28% more CPU on the user's server, and on a weak VPS the CPU, not the network, limits the copy speed. The reader build without debug information weighs 16.7 MB for amd64 and 15.8 MB for arm64.
