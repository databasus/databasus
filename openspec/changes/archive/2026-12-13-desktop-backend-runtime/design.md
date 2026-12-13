# Desktop and Docker backend startup

## Responsibilities

Electron chooses ports, prepares a profile and starts PostgreSQL 17. Until then a runner performs those steps. The backend opens the database and serves the UI and API. API restrictions come later. The [system boundaries](../../../../docs/architecture.md#system) and [backend dependency rules](../../../../backend/AGENTS.md#dependencies) apply. Go paths below are relative to `backend/`.

## Decisions

### Select installation mode before reading settings

Linux uses one binary for both installations. A developer can have both sets of files and credentials. Neither the OS nor those files identify the intended installation.

After handling `healthcheck`, help and argument validation, `lib/config` reads `DATABASUS_INSTALLATION` from the process environment. Keep the decision throughout the operation, including application recreation during recovery.

- Empty or absent selects Desktop. `--desktop-profile` overrides its default location.
- `docker` selects Docker and conflicts with a profile argument.
- Any other value fails with the variable name and without its value.

Set `ENV DATABASUS_INSTALLATION=docker` in the final image stage. Storage probes, server startup and `docker exec` must agree. Changes to the startup script's environment cannot reach a separate exec process.

For development mise loads the root `.env.example` then local `.env` overrides. An older file without the key still works. An explicit empty value selects Desktop. `ENV_MODE` still selects development or production. Electron and native runners remove the selector from their child environment when running under mise.

### Preserve Docker settings

`docker/start.sh` starts PostgreSQL. When the operator supplies no `DATABASE_DSN`, the script exports a generated value and publishes it at `/dev/shm/databasus-database-dsn` for console commands.

Keep the priority in `internal/lib/config/load.go`. Use nonempty process values, then `.env`, then the published string for a missing DSN. Only operations requiring a database fail without one. The standard image has no environment file. A manually mounted conflicting file can still redirect a console command. Changing this behavior is outside the Desktop work.

### Separate packaged resources and mutable data

Use the [default profiles](proposal.md#profiles-and-updates). Windows keeps large databases and backups out of roaming data. Resolve an override to an absolute path once. Reject an empty override or an unknown default without an override. The working directory could belong to another installation.

```text
Application directory (read and execute)
  databasus or databasus.exe
  ui/build/                  web interface
  assets/tools/<platform>/   database clients
  sqlite-reader-binaries/    remote SQLite readers

User profile (writable)
  desktop.json               launcher ports and password
  .env                       optional user opt-out
  internal-postgresql/       PostgreSQL data
  logs/                      Electron logs
  databasus-data/
    backups/                 local backups
    temp/                    operation files
    secret.key               master key
    instance-recovery/       journal and recovery files
    databasus.log            backend log
```

Resolve executable symlinks before locating the UI, tools and optional agent. Keep the process working directory unchanged and avoid parent searches that could select another version. Docker retains server lookup, `:4005` and its health probe address.

Pass the profile to the existing data path calculation. Keep the key and recovery directory on one local volume for atomic key replacement. Retain the paths and HTTP address when rebuilding after recovery.

### Share settings between Electron and console commands

Electron writes owner-only `desktop.json`. Once PostgreSQL accepts connections, it starts the backend, waits for a response and displays the UI. This example serves HTTP on `127.0.0.1:4105` and uses PostgreSQL on `127.0.0.1:5438`.

```json
{
  "backendPort": 4105,
  "postgresPort": 5438,
  "postgresPassword": "<example password>"
}
```

Require distinct integer ports from 1 to 65535 and a nonempty password without NUL. Report missing, unreadable or invalid settings before connecting or listening. Never repair the launcher's file.

| Operation | Prerequisites |
|---|---|
| Server | Profile settings, running PostgreSQL and packaged resources |
| Account and settings commands | Same settings, running PostgreSQL and recovery checks. No UI or tools needed |
| `--test-storage` | Writable profile only. Skip both settings files |
| Help | No profile |

A terminal command cannot inherit the environment of Electron's child. A shared file avoids a second password channel. JSON carries two numbers and a string without environment variable interpolation.

### Connect to the internal database

Following the [configuration rules](../../../../docs/architecture.md#configuration), build an in-memory URI in `lib/config` for local `databasus` as `postgres` with TLS disabled. Encode the password as a URI component so it cannot change connection options. Use the same connection details for the driver and internal tools across recovery.

Exporting `DATABASE_DSN` would expose credentials to user database clients. Supply connection parameters only to internal tools. Diagnostics identify the operation or field without printing the password, URI or raw parser error.

Setting `PGHOST` alone cannot guarantee the destination. For Desktop internal dump and restore remove `PGHOSTADDR`, `PGSERVICE` and `PGSERVICEFILE` through `UnsetEnv` with Windows case handling. Include staging restores. Set the driver address explicitly. Fail if the cluster is unreachable. Leave the parent environment intact for concurrent operations.

### Isolate Desktop settings and recovery

Desktop runs in production mode and honors only application version and telemetry opt-out from inherited application settings. Otherwise an invalid `SMTP_PORT` could block startup or `OPEN_TELEMETRY_URL` could redirect logs.

Ignore inherited recovery archive and key paths. Inspect the selected journal on startup. Discard files and staging databases for an unconfirmed preparation. After Apply acceptance finish outstanding database and key replacement or cleanup.

### Disable reporting per profile

Keep the [user setting](proposal.md#anonymous-reporting) separate from the launcher file. A flag would require a different launch command. Only Desktop server startup calls `readEnvFile` for the selected profile. Leave that file under user control.

A true value in either source disables reports throughout the process, including recovery. Treat an unreadable setting as an opt-out, including a dangling link. The loader returns a reason without values and the application logs the warning. This [configuration exception](../../../../docs/architecture.md#configuration) applies only to Desktop. Docker rejects invalid values.

Keep the [telemetry behavior](../../../specs/anonymous-telemetry/spec.md) and Docker notice. When enabled Desktop displays this notice.

> Databasus sends anonymous usage reports, including the app version, operating system and CPU architecture. To disable reporting, set IS_DISABLE_ANONYMOUS_TELEMETRY=true in the .env file next to desktop.json in the selected profile, then restart Databasus.

### Protect the internal cluster

A fixed check for 5437 would miss an internal server on 5438. Missing physical tools cannot prevent an API connection attempt. Use the validated profile port for Desktop and 5437 for Docker. Apply [internal PostgreSQL protection](../../../specs/internal-postgresql-protection/spec.md) on source validation and before opening a tunnel or connection. The port can change after saving.

Inject the port per installation through application dependencies, including after recovery. Source settings are user-controlled and global state would couple installations. Preserve logical database name checks and SSH locality rules.

### Protect temporary files

Route the installation's private temporary directory to PostgreSQL connection checks, password and TLS files, MySQL and MariaDB defaults files, compression probes, dumps and restores. Docker retains system temporary storage because some mounted volumes cannot enforce private access. Changing the process temporary directory would affect unrelated operations.

Unix filesystems may silently ignore requested modes. Verification after writing comes too late. In `privatefiles` create a private directory per operation, verify its owner and permissions, then exclusively create a new file. Verify the empty open file before writing through that same descriptor. Require the current user and 0700 on the directory and 0600 on a regular file. On Windows check ownership and protected owner-only ACLs for both. Preserve other callers' rules. If verification fails, stop before secrets or client execution. Close and remove partial files on every outcome including cancellation.

A recovered installation may contain a physical backup chain. Incremental preparation downloads and decrypts the parent manifest before checking `pg_basebackup`. Pass the same private directory through backup module dependencies into `backupExecutionSpec` separately from archive storage. Stage `backup_manifest` in its own subdirectory and remove it after success, failure or cancellation. Docker retains system storage.

Reject symlinks at the data or temporary directory before logging, recovery or storage operations. On normal Desktop startup clean crash leftovers in that profile before starting modules or HTTP. Log ordinary cleanup errors and continue. Console commands leave temporary contents intact.

### Check and run the same client

The [engines](../../../../docs/architecture.md#engines) use `clienttools` for checks and execution. Independent path construction or system lookup could run a different version.

- Map Linux amd64 to `x64`, Linux arm64 to `arm` and Windows amd64 to `windows-x64`. Reject other Desktop targets with OS and architecture before inspecting files or connecting.
- Check regular files and actual execution, plus execute bits on Linux. Use exactly one `.exe` suffix on Windows and logical names in errors.
- Select SQLite readers by remote Linux architecture for SSH. Never execute them locally.

### Check all clients at startup

Discovering configured engines would require opening the database first. Remove `IsFatal`, warning-only startup and health filters. The engines define [required commands](proposal.md#required-clients), including `pg_restore` and the arm64 MySQL 5.7 exclusion. Derive a single inventory without disk access for startup, health and a future builder. A separate manifest could drift.

Check before the backend's first connection. The Docker script may already have queried PostgreSQL. Report missing bundles or the engine, command, reason, required line and any mismatched version. MongoDB needs only a successful version probe. Skip client checks for console commands.

[Health checks](../../../specs/instance-health/spec.md) reuse version results and check files again. A lost file returns HTTP 503 with `CLIENT_TOOLS` and `TOOLS_UNUSABLE`.

## Risks and trade-offs

- Even a PostgreSQL-only installation will refuse startup with broken `mongorestore`. Operators can still roll back before migrations.
- The launcher owns the three-field format and permissions documented in `backend/README.md`. Test decoding separately.
- Use isolated temporary PostgreSQL 17 clusters for the fixed database name. Keep unique names in ordinary application tests. A test-only override would weaken profile guarantees.
- A native Windows helper exercises executable handling. Vendor compatibility and installed application checks belong to packaging and the native runner.

## Migration

No database conversion or Desktop data migration is needed. Verify all clients before deployment. Replace incomplete bundles or roll back the image. Docker, Compose, Helm and mise keep their commands and data locations. Direct server launches and isolated server test processes must set `DATABASUS_INSTALLATION=docker`. Setting only `ENV_MODE` and `DATABASE_DSN` selects Desktop. Remove the selector when launching native Desktop.
