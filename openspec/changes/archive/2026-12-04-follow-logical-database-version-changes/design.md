# Design

## Context

See `proposal.md` for the motivation. The relevant current state:

- A database's version is detected only when it is created or changed: `connectAndDetect` in `backend/internal/modules/databases/internal/userdatabase/service.go:455` runs at creation (line 172) and at a change (line 256).
- Every logical dump picks its client by the recorded version: `Version: connectionSettings.Version` in `backend/internal/modules/backups/internal/pipeline/postgresql_engine.go:144`, `mysql_engine.go:124` and `mariadb_engine.go:125`. MongoDB ships one client for every version, so its dump does not depend on the version.
- The pipeline already opens the source before the dump: `engine.OpenDumpSource` in `backend/internal/modules/backups/internal/pipeline/backup.go:84`. It reads the TimescaleDB version from the open source on line 90 and stores it on the backup.
- Each engine's source already has a version detector that refuses what the product cannot serve: PostgreSQL in `backend/internal/engines/postgresql/logical/version.go:13`, MySQL with the client bundle check in `backend/internal/engines/mysql/server_version.go:25`, MariaDB in `backend/internal/engines/mariadb/source.go:98`, MongoDB with its range check in `backend/internal/engines/mongodb/version.go:64`. The connection test uses the same detectors, so a backup that calls them gives the same reasons.
- The restore guard compares the target with the source database's recorded version: `postgresql_engine.go:84`, `mysql_engine.go:80`, `mariadb_engine.go:80`, `mongodb_engine.go:73`. The restore tool itself is picked by the target's live version, which stays correct.
- Logical backups keep no server version. `backups_logical` has `timescaledb_version` and nothing else about the server (`backend/internal/modules/backups/internal/logical/backup_repository.go:18-20`).
- Logical verification asks `databases.GetPostgresqlLogicalVersions` for the database's recorded major (`backend/internal/modules/verification/internal/verifications/logical_method.go:58`, `:113`, `:244`) and puts it into the assignment on line 148. The agent builds the TimescaleDB image from the backup's extension version and that major.
- A `pg_dump` exit with a version mismatch falls through `classifyDumpConnectionFailure` to its default case, "connection or authentication error" (`backend/internal/engines/postgresql/logical/client_tool_failure.go:146`).
- The `databases` module already offers trusted one-column writes to the `backups` module, such as `RecordBackupSuccess` and `RecordBackupFailure` (`backend/internal/modules/databases/module.go:143-148`). Its audit events go through `lib/audit`, which accepts an event without an author (`backend/internal/modules/databases/internal/userdatabase/audit_recorder.go`).

Constraints: `docs/architecture.md` "Modules" and "How modules talk" (the `databases` module owns the record, and `backups` reaches it only through `module.go`), "Data" and "Migrations" (one transaction per migration, older data repaired, upgrade test), "Audit events" (written in the transaction of the change). `backend/AGENTS.md`: "Where code goes", "Handlers, services, repositories" (one `UPDATE` per column, audit event in the same transaction), "Engines and providers" (no switch on the database type outside a registry), "Errors", "Logging" and "Migrations".

## Goals / Non-Goals

**Goals:**

- One mechanism for the four logical engines, with the engine-specific part limited to calling the detector the engine already has.
- The version stored on a backup is exactly the version whose client wrote the dump.
- No extra round trip to the internal database when the version did not change.

**Non-Goals:**

- Refactoring the connection test or the health check.
- Changing how the restore tool is picked; the target's live version stays the choice.
- Any change to the verification agent. It already takes the major from its assignment.

## Decisions

### 1. Detect the version in the dump source, right after it opens

Each engine's `OpenDumpSource` calls its source's `DetectVersion` through the tunnel it has just opened, before the size estimate and the dump. The detected version replaces the recorded one in the dump spec. The `logicalDumpSource` interface (`backend/internal/modules/backups/internal/pipeline/dump_source.go`) gains the getter `GetDatabaseVersion() string` next to `GetTimescaleDBVersion`, and `runBackup` stores its value on the backup. SQLite's dump source returns an empty string, because SQLite has no server version.

The getter lands on all five dump sources at once. Until an engine detects its version, its dump source returns the version it read from the record, which is what that engine's dump already uses. Each engine then switches to the detected version in its own task.

When the detected version differs from the recorded one, the engine calls the new `databases` method from decision 2 before the dump starts. A detection error fails the backup with the detector's error, which is the same refusal the connection test gives. Nothing is recorded in that case.

Alternatives rejected:

- Detection in the scheduled health check. Many databases have it switched off, and a server upgraded between the check and the backup still breaks the backup.
- Retrying after `pg_dump` reports a mismatch. It depends on the text of one tool's error output and helps PostgreSQL only. A downgrade produces no error to react to at all.
- Letting the `databases` module detect the version itself, through its own `Connect`. That opens a second connection per backup, including a second SSH tunnel, for a value the pipeline can read through the connection it already holds.

### 2. A trusted compare-and-set write in the `databases` module

`module.go` of `databases` gains one method, `RecordDetectedVersion(ctx, DetectedVersionChange) (bool, error)`. `DetectedVersionChange` has the fields `DatabaseID`, `RecordedVersion`, the version the backup read from the record, and `DetectedVersion`, the version it found on the server. In one transaction the service:

1. updates the version column of the database's settings row only where it still holds the version the backup read, with one `UPDATE`;
2. when a row changed, writes an audit event of the database's workspace without an author: `Server version of database "<name>" changed from <old> to <new>`.

It returns whether the record changed. The provider registry maps the database's type to the settings repository that owns the version column, so no code switches on the type. The settings repositories of SQLite and physical PostgreSQL answer `ErrVersionNotDetected`: SQLite has no server version, and a physical database's version changes only with its cluster identity.

The compare-and-set keeps a version that a user's concurrent change saved, when it differs from the one the backup read: the update then touches nothing and no audit event is written. When the user's change saved the same version the backup read, the update matches and records the detected version, as the spec's second concurrency scenario states. The next backup detects the version on the new address and records it again, and every dump uses the version detected on its own connection, so the recorded value is wrong only until then. The user's other settings are never touched, because the update writes the version column alone. The backup still dumps with the version it detected, because that version describes the server its own connection reached.

A marker that changes on every save, such as an update counter on the settings row, would close the remaining window. The settings tables have no such column, and adding one to five tables for a value that the next backup corrects is not worth it.

Alternatives rejected:

- One method per engine, like the settings getters. The four methods would share their whole body and differ only in the table. The getters are per engine because their return types differ; this write takes the same shape for every engine.
- An unconditional write. It would let a running backup put back the version of a server the user has just replaced.
- Writing the version in the backup's own completion transaction. A failed or cancelled dump would then leave the record stale, though the server's version was read correctly.

### 3. The backup's version is a column of `backups_logical`

A migration adds `database_version TEXT NOT NULL DEFAULT ''` to `backups_logical`. The backup's completion writes it together with the TimescaleDB version (`backup_repository.go:211`). The `backups.LogicalBackup` type in `module.go` gains `DatabaseVersion`, which the verification module reads.

The migration fills the column of every existing backup from the version column of its database's settings table: `databases_postgresql_logical`, `databases_mysql`, `databases_mariadb` and `databases_mongodb`. Backups of SQLite databases keep the empty default. This is the version the old code already assumed for those backups, so the restore guard and verification of old backups behave exactly as before the upgrade.

A database with a completed backup always has a recorded version: a backup needs the database name, and saving a PostgreSQL database with a name records its version. `Detect` in `backend/internal/modules/databases/internal/providers/postgresqllogical/connected_database.go:41` leaves the version empty only while no database name is set, and the other engines record a version on every save. So after the migration every completed backup of the four engines has a version, and new backups get one before the dump starts.

Alternatives rejected:

- Reading the version from the archive's header at restore time. The restore start would have to download, decrypt and decompress the beginning of the file before it answers, which adds storage failures to a request that today only connects to the target. MongoDB archives and plain SQL dumps would each need their own header parser.
- Leaving old backups empty and falling back to the database's version. That is a compatibility layer the project does not keep, and it would make the guard read two sources forever.
- A backfill that reads every old archive. It costs a download per backup to improve only backups taken before an upgrade that happened before this release.

### 4. The restore guard and verification read the backup's version

`OpenRestoreTarget` receives the backup's version in its spec and compares it with the target's live version. The source database's settings are still read for the database name and the other source options the restore uses.

The PostgreSQL guard learns to report an unreadable version. Today `pgshared.IsBackupVersionHigherThanRestoreVersion` (`backend/internal/engines/postgresql/shared/version.go:90`) returns `false` for a version it cannot parse, so the restore goes ahead unchecked. It returns an error instead, as the MySQL, MariaDB and MongoDB comparisons already do, and the restore start answers `500` with `code` `internal`, as the modified `restores` requirement states for all four engines.

The shared test helper `RequireRestoreVersionCheck` (`backend/internal/app/apptest/enginetest/team.go:193`) makes the compared version unreadable or newer through SQL. It writes the database's settings table today; it writes the backup's `database_version` instead, and takes the newer version as a field, because PostgreSQL compares a bare major. A PostgreSQL test joins the MySQL, MariaDB and MongoDB ones that already use it.

Logical verification puts `backup.DatabaseVersion` into the assignment instead of the database's recorded major. The three `GetPostgresqlLogicalVersions` lookups in `logical_method.go` change as follows:

- `getScheduledVerifications` (line 58) and `planClaims` (line 113) are reached only through the verification module's `methodRegistry` (`backend/internal/modules/verification/internal/verifications/verification_method.go:83`), which already maps the logical PostgreSQL type to this method. Their lookup filters nothing that the registry has not filtered, so it is dropped.
- `getAfterBackupVerification` (line 244) is called directly from `scheduleVerificationForCompletedLogicalBackup` (`after_backup_service.go:30`) for every completed logical backup, whatever its engine, and today its empty-version lookup is the only thing that keeps MySQL, MariaDB and MongoDB out. The after-backup service reads the database with `databases.GetDatabases` and resolves its method through `methodRegistry.getForDatabase`. It skips a database whose type has no method or whose method is not the logical one. `logicalMethod` itself compares no database type.

With no caller left, `GetPostgresqlLogicalVersions` is removed from the `databases` contract and its module implementation, together with the application wrapper in `internal/app/app.go:461`, the test-application helper in `internal/app/apptest/verification_reads.go:12` and the test `internal/modules/databases/postgresql_logical_versions_test.go`.

Alternative rejected: keeping the database's version and checking the backup's only for TimescaleDB. After a downgrade a plain PostgreSQL backup would still be verified on an older `pg_restore` that cannot read its archive.

### 5. A version mismatch gets its own message

`classifyDumpConnectionFailure` gets a case before the generic ones for the `pg_dump` output `server version mismatch`. Its message says that the server and the client versions do not match, keeps the tool's error output, and says that the next backup picks the matching client. With decision 1 this happens only when the server changes between detection and dump. The other engines' clients do not refuse a newer server this way, so they need no new case.

Matching the tool's text is the existing pattern of this classifier. The `Errors` rule about comparing by type applies to Go errors, and `pg_dump` reports this one only as text.

## Risks / Trade-offs

- [A backup that finds an unsupported version fails, while the old client would sometimes have worked, for example `mysqldump` 8.0 against a server of an unserved newer line.] → The spec already forbids dumping an unserved line with an older client. The backup now fails with the same reason the connection test gives, instead of producing a dump from a client that does not know the server.
- [Each backup opens one extra short connection for detection.] → The detector runs one query. The cost is small next to the dump, and it goes through the tunnel that is already open.
- [The MySQL version detector does not recognize a MariaDB server. `mapServerVersion` in `backend/internal/engines/mysql/server_version.go:43` reads a MariaDB 5.5 server as MySQL 5.7 and refuses MariaDB 10 and later only as an unsupported MySQL major.] → This change keeps that detector as it is, and the spec names the refusal it gives. A MariaDB 5.5 server behind a MySQL database is backed up with the MySQL 5.7 client today as well, so the change makes nothing worse. The main `database-version-support` spec promises a message that directs the user to the MariaDB type, which no code produces; that gap predates this change.
- [Backups made before the upgrade of Databasus but after a server upgrade that the user handled by saving the database get the new version from the migration.] → Their guard and verification behave as they do today, so the change makes nothing worse for them. The exact version of such backups cannot be known without reading the archives.
- [The audit event has no author, and a reader may not know where it came from.] → The message names the database and both versions, and the absence of an author already marks system events such as a password reset code.

## Migration Plan

One goose migration, created with `goose -dir migrations create`, adds the column and fills it in the same transaction. Old binaries do not start against the new schema, as for every migration. The migration test checks the filled versions and that each backup's status, size, time and copies stay as they were. The upgrade test runs every migration against data of the previous release and restores its backups, which now pass through the guard that reads the filled version.

## Open Questions

None.
