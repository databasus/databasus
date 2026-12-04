# Proposal

## Why

Many self-hosted applications keep their data in SQLite: Vaultwarden, Uptime Kuma, Actual Budget and others. Databasus currently backs up only PostgreSQL, MySQL, MariaDB and MongoDB, so users back up such databases with their own scripts, often by simply copying the file. While the application writes to the database, such a copy can turn out corrupted.

SQLite has no network protocol, so Databasus cannot connect to the database the way it connects to server engines. The file can be reached only over SSH on the server where it lies. That is why SSH is the main path for SQLite, not an additional setting.

## What Changes

- A new database type, **SQLite**. The user gives SSH access to the server (host, port, user, a password or a private key with an optional passphrase) and the absolute path to the database file. The SSH fields sit in the main part of the form, not in "Advanced settings".
- A backup takes a **consistent binary copy of the database file** at one moment. The result is the same as `sqlite3 .backup` gives, but the copy streams straight to Databasus, without a temporary file on the user's server. In WAL mode, writes to the database are not blocked during the backup.
- The copy is taken by the **SQLite reader** (`sqlite-reader`), Databasus's own program. Databasus uploads it to the server over SSH for the duration of the operation, and after it starts it deletes its own file. The server needs no `sqlite3`: a POSIX shell and the basic utilities present in both coreutils and busybox are enough. Linux servers on amd64 and arm64 are supported.
- The copy is compressed on the user's server and then goes through the existing pipeline: encryption, storages, copies to other storages, retention, notifications, retries.
- A SQLite backup is **not restored through Databasus**. The user downloads the finished `.db` file with a button in the interface and puts it in place of the database themselves. An attempt to start a restore through the API is refused.
- The healthcheck for SQLite checks the SSH sign-in and that the file is readable, without uploading the reader to the server.
- Documents: `docs/architecture.md` gets an exception to the rule "nothing of ours runs on the database host" with its reasons, and a rule for remote commands over SSH in "Long-running work". `docs/glossary.md` extends the terms "Engine" and "Logical backup" and gets new ones, and `docs/testing.md` describes the SQLite test environments. `README.md` and its six translations list SQLite among the supported databases.

There are no breaking changes. The API gets a new `oneOf` variant for database settings, and the frontend is updated in the same change. The agent API does not change.

## Capabilities

### New Capabilities
- `sqlite-databases`: SQLite databases reached over SSH: the connection settings and their test, the Databasus program on the user's server and the requirements on it, the consistent copy of the database, its integrity control, cancellation and a lost connection, the healthcheck, and the safety of the file path.

### Modified Capabilities
- `databases`: SQLite SSH secrets are not returned in responses; SQLite has no limited user. The SQLite type, its settings and their test are described by the new spec `sqlite-databases`.
- `secret-handling`: the resource address of a SQLite database is the SSH host and port, to which the SSH secrets are bound.
- `backup-configs`: a SQLite database has a logical backup config.
- `logical-backups`: a downloaded SQLite backup is an uncompressed `.db` database file with an exact `Content-Length`.
- `logical-backup-outcome`: the rules about cancellation, a storage failure, a tool failure and a stop during preparation apply to SQLite.
- `restores`: a restore of a SQLite backup is refused before connecting to the target, and the interface offers only the download with a hint about replacing the file.
- `database-version-support`: SQLite is accepted by its file format, not by the version of programs on the server.
- `frontend-database-connection`: the SQLite form shows the SSH connection in the main part, and a failed test shows the translated name of the step.
- `anonymous-telemetry`: the record about a SQLite database holds no version and no file path.

## Impact

- **Backend.** A new engine `internal/engines/sqlite`; the provider `sqlite` in the `databases` module with the table `databases_sqlite` and its migration; an entry in the logical engine registry of `backups`; decompression on download; healthcheck and telemetry. A new program `backend/cmd/sqlite-reader` and its package `internal/engines/sqlite/reader`, built in the image for amd64 and arm64, like the verification agent. A new dependency, `modernc.org/sqlite`, SQLite in pure Go, needed only by this program: `depguard` and `archlint` keep it out of the server.
- **API.** `backend/api/openapi.yaml`: `SqliteSettings` in `DatabaseSettings`, regenerated servers, clients and frontend types.
- **Frontend.** The SQLite type in the engine choice, the connection editor, the settings view, the download hint, no restore action, the dictionaries of all seven locales.
- **Docker.** The `Dockerfile` builds the reader for both architectures and puts it into the image.
- **Tests.** The test SSH image becomes the environment for SQLite: glibc, musl, busybox. Engine tests, end-to-end backup tests and tests of the `databases` module, a migration test and frontend tests are added.
- **Rules.** The change answers to `AGENTS.md`, `backend/AGENTS.md`, `frontend/AGENTS.md` and `assets/readme/AGENTS.md`, because the README and its translations change. `backend/AGENTS.md` gets the import boundaries of the new program next to those of the verification agent.

### Out of scope

- restoring a SQLite backup through Databasus;
- using `sqlite3` installed on the server, and an SQL dump as a second format;
- a copy to the server's disk to shorten the lock on databases in rollback mode, and a warning about the journal mode;
- choosing individual tables for a backup;
- checking the SSH host key: neither tunnels nor the SFTP storage have it now, and it deserves a separate change for all SSH connections;
- verification of SQLite backups by the verification agent;
- servers other than Linux and architectures other than amd64 and arm64;
- access to a file mounted straight into the Databasus container, without SSH;
- a SQLite landing page on the website and a test SQLite database in `mise run run`.
