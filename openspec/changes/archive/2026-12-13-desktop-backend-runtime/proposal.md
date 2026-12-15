# Running the Databasus backend in Desktop and Docker

## Why

Users should be able to open Databasus Desktop without installing Docker, setting environment variables or choosing ports. Electron will start local PostgreSQL and the backend and display the UI in its own window.

The backend listens on all interfaces, looks for resources relative to its working directory and expects physical backup tools that Desktop will omit. It can miss a broken `pg_restore` until someone needs a restore.

This change covers backend startup with a prepared profile and running local PostgreSQL. A profile holds one Desktop installation's settings and data. A test runner prepares it and starts PostgreSQL until Electron is available.

## What Changes

### Installation modes

Each target platform gets one backend binary. The launcher prepares access to the internal database that stores accounts and backup settings.

- Desktop runs without arguments on Windows x64, Linux x64 and Linux arm64. Electron or the test runner starts PostgreSQL 17 and writes the HTTP port, PostgreSQL port and password to owner-only `desktop.json`. The backend builds its connection string in memory for `postgres` on the local `databasus` database. This keeps it out of the environment inherited by user database clients. Both HTTP and PostgreSQL use `127.0.0.1`. Console commands read the same file.
- The image sets `DATABASUS_INSTALLATION=docker`. Docker, Compose and Helm retain all server features even on personal computers. The backend listens on port 4005 inside the container. Network settings determine external access. The startup script supplies `DATABASE_DSN` and publishes generated credentials for `docker exec`. Development through mise gets the selector from the root `.env.example`. Existing local files need no edits unless they override it.

**BREAKING** Direct server launches outside the image and mise require `DATABASUS_INSTALLATION=docker` in the process environment. An absent or empty selector chooses Desktop even with `DATABASE_DSN` and `ENV_MODE` set. Desktop runs in production mode, ignores server settings and fails if it cannot load its profile.

### Profiles and updates

Windows uses `%LOCALAPPDATA%\Databasus`. Linux uses `$XDG_DATA_HOME/databasus` with an absolute XDG path and `$HOME/.local/share/databasus` otherwise. Use `--desktop-profile <directory>` for a separate installation.

An update replaces the application directory, including the UI, clients and SQLite readers. The profile keeps the settings, internal database, local backups, master key and recovery journal. Temporary credentials remain private to the current user and are removed after use.

### Anonymous reporting

Reports are enabled by default. To opt out, add `IS_DISABLE_ANONYMOUS_TELEMETRY=true` to `.env` beside `desktop.json` and restart. This survives updates without changing the Electron command. Desktop also honors a process opt-out. It reads no other settings from that file. Docker retains its existing controls.

### Required clients

**BREAKING** Both modes require every local client for the selected platform and distribution. Any failure stops the backend before its first database connection attempt or migration, even for an unused engine.

- PostgreSQL requires `pg_dump`, `psql` and `pg_restore` for every supported major. Linux already ships `pg_restore`. Docker also needs `pg_basebackup`, `pg_receivewal`, `pg_combinebackup` and `pg_waldump` for PostgreSQL 17 and later.
- MySQL requires `mysqldump` and `mysql`. Linux arm64 excludes MySQL 5.7 because the vendor never shipped that client.
- MariaDB requires `mariadb-dump` and `mariadb` for each shipped version.
- MongoDB uses one pair of `mongodump` and `mongorestore` for all supported server versions.

Startup checks files, runs `--version` and verifies designated release lines. Health returns 503 if a required file later disappears. The backend exposes the same inventory to a future package builder. Physical source checks protect the profile's actual PostgreSQL port for both new and saved sources.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runtime-configuration` covers installation mode, profile settings, resources, credentials and reporting.
- `host-console-commands` covers profile selection and storage checks before PostgreSQL starts.
- `client-tool-bundles` defines required clients, startup checks and health.

## Impact

The change touches `Dockerfile`, `.env.example`, startup, configuration, client execution, diagnostics and tests under the root and backend agent rules. See `backend/README.md` for launch instructions, `assets/tools/README.md` for bundles and `docs/architecture.md` and `docs/glossary.md` for responsibilities and terms. HTTP contracts, database schema and application dependencies stay unchanged.

### Outside this change

- Electron, profile creation, port allocation, PostgreSQL management, installers, vendor packaging and a native runner.
- A native server distribution, macOS, alternative layouts, a CI mode or incomplete bundles.
- Changes to the container script, Compose, Helm or Docker connection string precedence.
- Exposing installation mode to the UI, changing screens or restricting API operations.
- Desktop physical backups, WAL streaming and automatic backup verification through Docker restores. Server restore tests remain in the [test plan](tests.md).
- Archive format changes and platform-specific recovery procedures.
