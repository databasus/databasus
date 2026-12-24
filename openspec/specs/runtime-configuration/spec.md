# Runtime Configuration Specification

## Purpose

Defines where Databasus takes its settings from in the published Docker image and in a development checkout, and how startup behaves when no environment file is present.

## Requirements

### Requirement: The published image carries no preset settings

The image SHALL NOT include environment files or presets beyond `DATABASUS_INSTALLATION=docker`, application mode, version and the embedded database connection prepared at startup. Other settings come from the operator or application defaults. Defaults enable `info` logging, log files and database installation verification output. Instance mail, OAuth, bot protection and log export default to off.

#### Scenario: Operator sets nothing optional

- **WHEN** an operator starts the published image without any optional setting
- **THEN** the settings screen reports the mail server as not configured, the sign-in screen offers neither GitHub nor Google sign-in nor a bot check, informational messages are logged, a log file is written, and the database installation verification output appears in the startup log

#### Scenario: Image built on a developer machine

- **WHEN** a developer whose checkout contains environment files for the backend and the frontend, including local and production variants, builds the image locally
- **THEN** the resulting image contains none of those files, and the built frontend contains none of their values

#### Scenario: Image on a personal computer

- **WHEN** a user runs the published image directly or through Compose or Helm on a personal computer
- **THEN** startup, storage checks and container commands use Docker mode with all server features regardless of any Desktop profile

#### Scenario: The API reports architecture

- **WHEN** the published image starts
- **THEN** the image sets no `CONTAINER_ARCH` and browser configuration omits that key even if an operator supplies it
- **AND** the architecture in `installationType` matches the running backend

### Requirement: The environment file is optional

In Docker mode the backend SHALL read `.env` when present and log its absence otherwise. Nonempty process values SHALL take precedence. The file supplies missing values. If `DATABASE_DSN` is still unset, the backend SHALL use the connection string published by the container startup script. If all applicable sources lack a required setting, it SHALL log its name and stop.

#### Scenario: Container without an environment file

- **WHEN** the published image starts with only the variables the operator passed in
- **THEN** the application starts and logs that no environment file was loaded

#### Scenario: Development checkout without an environment file

- **WHEN** a developer starts the backend with `DATABASUS_INSTALLATION=docker` from a checkout that has no environment file, with neither the application mode nor the database connection set in the shell
- **THEN** the log says that no environment file was loaded, startup stops with a message saying a required setting is missing, and the process exits with a non-zero status

#### Scenario: Operator value wins over the file

- **WHEN** a variable is set in the process environment to a non-empty value and the environment file sets it to a different value
- **THEN** the application uses the value from the process environment

#### Scenario: Empty process value is filled from the file

- **WHEN** Docker receives `SMTP_PORT` set to an empty value and the environment file sets it to a value
- **THEN** the application uses the value from the file

### Requirement: An empty setting value means the setting is not set

The backend SHALL treat empty values as absent. After exhausting applicable sources it SHALL use defaults for optional settings or log the missing required setting and exit nonzero.

#### Scenario: Empty mail server port

- **WHEN** the operator sets `SMTP_PORT` to an empty value
- **THEN** the application starts the same way as without this variable

#### Scenario: Connection string only in the environment file

- **WHEN** Docker receives empty `DATABASE_DSN`, the script publishes no connection string and `.env` supplies one
- **THEN** the backend connects to the database selected by the file

#### Scenario: Empty connection string with a published one

- **WHEN** Docker receives empty `DATABASE_DSN`, the environment file supplies no value and the container startup script has published a connection string
- **THEN** the application connects with the published string and starts

#### Scenario: Empty connection string to the internal database

- **WHEN** Docker receives empty `DATABASE_DSN`, the environment file supplies no value and no connection string is published
- **THEN** startup stops with a log message saying that a required setting is missing, and the process exits with a non-zero code

#### Scenario: Empty connection string in Desktop

- **WHEN** Desktop has a valid profile, empty `DATABASE_DSN` and no published connection string
- **THEN** the backend connects using the selected profile

### Requirement: The application does not change the environment of the tools it starts

The application SHALL read its settings without changing the environment variables of its process. The database client tools and other programs the application starts SHALL get the variables the operator set unchanged, including variables with an empty value. Values the application loaded for itself SHALL NOT reach the environment of its process, and so of the tools: the values from the environment file and the connection string the process read from the file published at container startup. Variables the application adds for a particular tool, such as a password file or a client encoding, are outside this requirement. Desktop also restricts inherited connection settings for internal database tools as specified below.

#### Scenario: Operator set a variable empty

- **WHEN** the operator passes a variable with an empty value to the container and a backup runs
- **THEN** the dump tool the backup starts sees this variable with an empty value

#### Scenario: Values from the environment file do not reach the tools

- **WHEN** a developer starts the application with an environment file that sets a variable absent from the process environment, and a backup runs
- **THEN** the dump tool does not see this variable

### Requirement: Times from the internal database stay in UTC whatever the server's time zone

Every time the application reads back from its internal database SHALL be in UTC, whatever time zone the operator sets for the container. The API SHALL return such times in UTC, with the `Z` designator. Showing a time in a user's local time is the interface's job. The tools the application starts keep the operator's time zone setting, as the requirement on their environment says.

#### Scenario: A stored time keeps its UTC calendar

- **WHEN** the container runs with `TZ=America/Sao_Paulo` and the application reads back a time it stored as 04:00 UTC on November 25
- **THEN** the date and time of day it works with are November 25 and 04:00, not November 25 and 01:00

#### Scenario: A time in an API response

- **WHEN** the container runs with `TZ=America/Sao_Paulo` and root admin reads the Databasus backup status after a successful copy
- **THEN** the destination's `lastSuccessfulSnapshotAt` ends with `Z`, not with `-03:00`

### Requirement: Installation mode is selected before reading files

For operations needing settings or storage the backend SHALL read `DATABASUS_INSTALLATION` from the process environment. `docker` selects Docker, unset or empty selects Desktop and any other value causes a nonzero exit. The OS, container detection and database settings SHALL NOT influence selection.

#### Scenario: Development server

- **WHEN** a developer starts with the repository's standard development environment without a local environment file
- **THEN** Docker mode uses development settings, server resources and data locations and port 4005 by default even if a Desktop profile exists.

#### Scenario: Existing local settings

- **WHEN** a developer runs through mise with an older `.env` containing a custom `LOG_LEVEL` and no installation selector
- **THEN** `.env.example` supplies `DATABASUS_INSTALLATION=docker` and the unchanged local file supplies the log level.

#### Scenario: Direct launch precedes local file loading

- **WHEN** the process selector is absent or empty and a file outside the profile contains `docker` and valid server settings
- **THEN** the backend selects Desktop and ignores that file.

#### Scenario: Unknown mode

- **WHEN** an operation requiring settings or storage receives an unknown nonempty mode such as `server`
- **THEN** the error names `DATABASUS_INSTALLATION` before reading settings, accessing storage, connecting to a database or opening a port.

#### Scenario: Desktop profile in Docker mode

- **WHEN** Docker receives `--desktop-profile`
- **THEN** the process explains the conflict and exits nonzero without reading or changing either installation's data.

### Requirement: Desktop defaults to the current user's local profile

Desktop SHALL use the current user's local application data on Windows and the `databasus` directory under the user's XDG data home on Linux. `--desktop-profile <directory>` overrides the location for one operation. An explicitly empty override or an unavailable default without an override SHALL fail before database access or listening.

#### Scenario: Windows default

- **WHEN** Desktop starts on Windows without a profile argument
- **THEN** it selects local Databasus data even when a roaming installation exists.

#### Scenario: Linux default

- **WHEN** Desktop starts on Linux without a profile argument
- **THEN** it uses the databasus profile under absolute `XDG_DATA_HOME` or the standard home data directory when the variable is missing, empty or relative.

#### Scenario: Isolated native launch

- **WHEN** a runner specifies a profile
- **THEN** only that profile is used even if the default cannot be determined or contains another installation.

#### Scenario: Explicitly empty profile

- **WHEN** startup, an account or settings command or a storage probe receives an explicitly empty path
- **THEN** the backend rejects it before storage access, database connection or listening even with a valid default.

#### Scenario: Unavailable default

- **WHEN** the user's data directory cannot be determined and no override is given
- **THEN** the process reports a profile error and exits nonzero without falling back to the working directory or server defaults.

### Requirement: Private Desktop profile preparation

The launcher MUST establish owner-only storage for settings, logs and browser data before writing secrets. It SHALL preserve an owner-controlled regular `.env` with one link inside the private profile, including mode `0644`. The backend handles telemetry read failures.

#### Scenario: Refuse unsafe storage
- **WHEN** the selected profile, browser session data directory or sensitive destination is redirected or accessible to another account
- **THEN** refuse access before writing through it and leave the destination unchanged

#### Scenario: Reject damaged settings
- **WHEN** settings are unreadable, invalid or ambiguous, including duplicate or incorrectly cased fields
- **THEN** name the settings problem without displaying secrets or replacing the file

### Requirement: Desktop selects free ports

The launcher SHALL prefer saved free ports and choose distinct replacements from 47300 through 47499 on IPv4 loopback for stopped services. It MUST NOT contact a competing listener.

Every reassignment MUST preserve the password and publish the settings atomically only after confirming the switch is safe.

#### Scenario: First launch
- **WHEN** the launcher prepares a fresh profile and is authorized to publish
- **THEN** atomically save the selected ports and a random nonempty password in `desktop.json`

#### Scenario: An application owns a saved port
- **WHEN** one stopped service's saved port is occupied
- **THEN** retain the other free port and password, and propose a free replacement without publishing it until safe to switch

#### Scenario: No pair is available
- **WHEN** there are too few free ports
- **THEN** report the conflict before launching services or changing settings

### Requirement: Windows Desktop runs under an ordinary account

Windows x64 Desktop SHALL provide the same single-instance and shutdown protections as Linux under an ordinary account. Installation and profile paths MUST support spaces and Unicode.

#### Scenario: Open and reopen from a Unicode path
- **WHEN** the installation and profile paths contain spaces and Unicode and the user starts the relocated application, quits and reopens it
- **THEN** run the bundled services and reopen the same private workspace without writing beside the executable

#### Scenario: Reopen after the launcher exits
- **WHEN** the launcher exits while the backend finishes an accepted request
- **THEN** refuse competing launches before changing the profile or starting services and explain that the profile is in use and the user can try again shortly
- **AND** allow reopening once the profile is released

### Requirement: Windows Desktop uses private local resources

The Windows launcher MUST require a fully qualified local application data root and owner-only access to private profile data.

#### Scenario: Reject an invalid default location
- **WHEN** the launcher's `LOCALAPPDATA` is missing, empty, relative, drive-less or nonlocal
- **THEN** refuse startup before changing the filesystem

#### Scenario: Reject insecure Windows storage
- **WHEN** the profile, browser session directory or a sensitive destination is redirected or accessible to another account
- **THEN** refuse before creating secrets and leave the destination, any redirection target and their permissions untouched

### Requirement: The launcher manages one private PostgreSQL server

Desktop SHALL initialize PostgreSQL 17 only in a fresh profile with a random password, password authentication and IPv4 loopback access only. Desktop MUST disable JIT on every managed start. It MUST protect and remove temporary credentials even on failure or cancellation.

#### Scenario: Start after an interruption
- **WHEN** a completed installation reopens
- **THEN** reuse its verified surviving process or try ordinary crash recovery on the stopped cluster
- **AND** keep the data and password when reuse or ordinary recovery succeeds

#### Scenario: Ordinary recovery fails to open the stopped cluster
- **WHEN** PostgreSQL cannot open the stopped cluster during ordinary recovery
- **THEN** follow `desktop-wal-recovery`. On both platforms a forced reset can lose data.

### Requirement: Refuse uncertain process ownership

Desktop MUST restrict shutdown to the verified process for its data directory. Before every new server start or database port change, it MUST confirm that no PostgreSQL process is using that directory.

#### Scenario: Conflicting ownership evidence

- **WHEN** a process has a mismatched executable, data directory or port
- **THEN** report the conflict, preserve settings and neither reuse nor stop that process or start a second writer

#### Scenario: The PID file is missing and the saved port is free or occupied

- **WHEN** a PostgreSQL process still uses the data directory or its status is uncertain
- **THEN** leave the settings unchanged, start no second writer and report how to retry

#### Scenario: Quit or startup failure

- **WHEN** the Desktop backend has exited or never started and the OS has not accepted a request to open the update installer
- **THEN** stop the verified PostgreSQL process within a bounded wait or report uncertain shutdown and exit unsuccessfully

#### Scenario: The OS accepts the request to open the update installer

- **WHEN** the OS accepts the update request, even if installation is later cancelled
- **THEN** the launcher exits immediately without waiting for the backend or stopping PostgreSQL
- **AND** the backend keeps the profile locked until it exits under the existing shutdown deadline
- **AND** the next launch must verify ownership before reusing a surviving server or starting another one

### Requirement: Desktop reads ports and password supplied by Electron

The Desktop server SHALL require the internal launcher mode and an open control pipe. After argument validation, managed Desktop startup and database-opening commands SHALL read the selected profile's `desktop.json`. `backendPort` and `postgresPort` SHALL be distinct integers from 1 through 65535. `postgresPassword` SHALL be a nonempty string without NUL. The backend builds its connection string and runs in production mode. The storage probe needs only the directory.

#### Scenario: Electron starts the backend without arguments

- **WHEN** a backend integration fixture supplies `backendPort=4105` and `postgresPort=5438` in the default profile and launches the installed backend in Electron mode with a control pipe and no arguments or `DATABASE_DSN`
- **THEN** the backend uses the profile password for `databasus` at `127.0.0.1:5438` and serves the UI and API at `127.0.0.1:4105`.

#### Scenario: Electron has not created settings

- **WHEN** the default profile lacks `desktop.json` but valid Docker database settings exist
- **THEN** startup reports a profile error before listening or connecting and creates no settings file.

#### Scenario: Invalid settings

- **WHEN** startup or a database command encounters unreadable or malformed `desktop.json`, a missing field or an invalid value
- **THEN** it reports a profile error and exits nonzero before connecting or listening.
- **AND** The file remains unchanged and server settings are ignored.

#### Scenario: Standalone invocation
- **WHEN** someone starts the Desktop server without the internal mode or without its control pipe
- **THEN** refuse before database access and explain how to open Desktop through the launcher

### Requirement: Desktop reports service lifetime to its launcher

The managed server SHALL signal readiness only for its own bound loopback address after checking logical clients and starting the application. The launcher MUST bound startup and shutdown waits and keep credentials out of diagnostics.

#### Scenario: Startup fails
- **WHEN** a required logical client fails or another application takes the selected HTTP port
- **THEN** identify the failed stage and affected tool or port without declaring readiness or contacting the other application

#### Scenario: Control is lost
- **WHEN** the launcher exits or closes the channel during startup or ordinary service
- **THEN** cancel remaining startup, stop accepting work and drain active operations within the shutdown deadline
- **AND** keep competing launches excluded through shutdown and exit within the deadline, releasing the profile on exit

### Requirement: Server settings cannot affect Desktop

After mode and profile selection Desktop SHALL honor only `APP_VERSION`, `DATABASUS_INSTALLATION_METHOD` and the `IS_DISABLE_ANONYMOUS_TELEMETRY=true` opt-out as application settings from the process environment. It SHALL ignore server environment files, the Docker connection file and server settings including `DATABASE_DSN`, `ENV_MODE`, `RECOVERY_DUMP_PATH` and `RECOVERY_MASTER_KEY_PATH`.

#### Scenario: Unrelated server settings

- **WHEN** Desktop inherits `APP_VERSION`, invalid `SMTP_PORT` and a collector in `OPEN_TELEMETRY_URL`
- **THEN** it starts, reports the supplied version, leaves instance mail unconfigured and sends no logs to the collector.

#### Scenario: Inherited recovery paths

- **WHEN** the selected database and key are known, no recovery is pending and both paths identify valid recovery files from another installation
- **THEN** startup leaves the database and key intact without importing the archive.

#### Scenario: Another installation's settings

- **WHEN** the profile is valid but the shell and server environment file select a different database and development mode
- **THEN** only the selected installation opens, in production mode.

### Requirement: Desktop resumes only confirmed recovery

Desktop SHALL consult the selected profile's recovery journal at startup. Preparation may use a separate database. Only an accepted Apply SHALL authorize replacing the active database and master key.

#### Scenario: Restart before confirmation

- **WHEN** the journal records preparation but the root administrator has not confirmed replacement
- **THEN** Desktop drops the staging database and removes prepared files while preserving the active database and key.

#### Scenario: Restart after acceptance

- **WHEN** Apply was accepted but database or key replacement or cleanup is unfinished
- **THEN** Desktop completes outstanding steps from the journal without repeating imports or completed replacements.

### Requirement: Desktop creates a missing internal database

On every managed launch, after resolving pending recovery, Desktop SHALL create `databasus` if absent from the selected profile's PostgreSQL cluster. It MUST reuse an existing database. Both paths SHALL use the same schema migrations and master key handling as Docker.

#### Scenario: The cluster has no application database
- **WHEN** Desktop starts with a fresh cluster or reopens a valid profile whose cluster lacks `databasus`
- **THEN** it creates the database and reaches readiness without manual setup

#### Scenario: Reopen an existing installation
- **WHEN** Desktop restarts after a user creates an account
- **THEN** the account remains available and the master key is unchanged

#### Scenario: Database setup fails
- **WHEN** Desktop cannot check for or create the database
- **THEN** startup fails without reporting readiness or switching to another cluster

### Requirement: Users can disable anonymous reporting in the Desktop profile

Desktop startup SHALL read only `IS_DISABLE_ANONYMOUS_TELEMETRY` from the selected profile's optional `.env`. A true value there or in the process environment disables reports for the process lifetime. While disabled the backend SHALL omit the notice, leave the telemetry identifier untouched and send no reports. Otherwise it SHALL explain how to opt out.

#### Scenario: First launch without telemetry settings

- **WHEN** neither a profile file nor a process opt-out exists
- **THEN** reporting is enabled and the notice explains how to add `IS_DISABLE_ANONYMOUS_TELEMETRY=true` to `.env` beside the selected `desktop.json` and restart.
- **AND** The backend neither creates the file nor looks elsewhere.

#### Scenario: Following the notice

- **WHEN** a user adds that line and reopens the same default profile without arguments
- **THEN** reports stay disabled across launches even with a false process value. Health checks and other jobs continue.
- **AND** The settings files and process environment remain unchanged.

#### Scenario: Explicit profile

- **WHEN** only the profile selected by `--desktop-profile <directory>` opts out and the process value is empty
- **THEN** reporting is disabled there and remains enabled for the default profile.

#### Scenario: Server settings in the profile

- **WHEN** the file includes an opt-out, `DATABASUS_INSTALLATION=docker`, `DATABASE_DSN`, `APP_VERSION`, mail, log export and import settings
- **THEN** only the opt-out applies. Other file values cannot affect startup, database selection, version or recovery and do not reach child environments.

#### Scenario: Process opt-out

- **WHEN** the process disables reporting and the profile value is absent, empty or false
- **THEN** reporting stays disabled.

#### Scenario: Unreadable telemetry setting

- **WHEN** an existing profile file cannot be read or parsed or either source supplies an invalid telemetry value
- **THEN** Desktop starts with reporting disabled and warns without revealing file contents or variable values.

### Requirement: Desktop protects internal PostgreSQL against physical backups

Desktop SHALL apply `internal-postgresql-protection` to the profile's actual PostgreSQL port both when saving a source and before connecting. Docker keeps its embedded port. Existing local address, remote address, SSH and logical database name rules still apply.

#### Scenario: New source targets Desktop's internal cluster

- **WHEN** a physical source uses a local address and the current profile's PostgreSQL port other than 5437
- **THEN** validation rejects it before any connection attempt.

#### Scenario: Saved source now matches the internal cluster

- **WHEN** after restart the internal cluster uses a saved physical source's local port
- **THEN** connections and backup attempts fail before contacting the cluster.

#### Scenario: Another local instance

- **WHEN** a local physical source uses a different port
- **THEN** this rule alone does not block it.

### Requirement: Desktop serves and connects only on loopback

Desktop SHALL serve the UI and API only on `127.0.0.1` at the chosen HTTP port and connect as `postgres` to `databasus` only on `127.0.0.1` at the chosen PostgreSQL port. The password SHALL be interpreted solely as a password.

#### Scenario: Loopback listener

- **WHEN** Desktop serves requests
- **THEN** requests to `127.0.0.1` succeed and external network interfaces refuse connections on that port.

#### Scenario: Port in use

- **WHEN** the selected HTTP port is unavailable
- **THEN** startup fails without selecting another port or address.

#### Scenario: Unavailable cluster

- **WHEN** the selected cluster refuses the connection and server settings could reach another database
- **THEN** startup fails without contacting that database.

### Requirement: Internal Desktop tools cannot inherit another destination

Desktop SHALL exclude inherited `PGHOSTADDR`, `PGSERVICE` and `PGSERVICEFILE` from internal dump and restore commands without changing the parent environment. Both operations SHALL use the selected local cluster, including restores to staging.

#### Scenario: Conflicting PostgreSQL service

- **WHEN** inherited address and service settings point to another cluster during internal backup and restore
- **THEN** both operations contact only the selected cluster and the parent retains its settings.

### Requirement: Desktop protects internal database credentials

Desktop SHALL keep the assembled connection string only in memory. Neither it nor the profile password SHALL appear in process arguments, logs, console output, HTTP diagnostics or the backend environment. Only internal dump and restore tools may receive the necessary connection parameters.

#### Scenario: User database tools

- **WHEN** Desktop checks a client version, dumps a user database or restores a user backup
- **THEN** the client receives neither the profile password nor the assembled connection string.

#### Scenario: Configuration or connection failure

- **WHEN** settings are malformed or PostgreSQL rejects authentication
- **THEN** diagnostics explain the cause without exposing settings or credentials.

### Requirement: Application updates preserve user data

Desktop SHALL resolve the UI, client tools and remote SQLite readers from the installation regardless of the working directory. Read and execute access SHALL suffice there. All local state except the current user's OS startup entry SHALL stay in the selected profile with the recovery journal and master key on the same local volume. Both locations support spaces and Unicode.

#### Scenario: Foreign working directory

- **WHEN** the working directory has competing resources and the installation is read-only
- **THEN** the backend serves the installed UI and runs installed tools.
- **AND** Local backups, temporary files, queues, logs, recovery state and keys stay in the profile.

#### Scenario: Register startup at sign-in

- **WHEN** Desktop registers itself with the OS
- **THEN** the startup entry contains only launch information, with no profile data or secrets.

#### Scenario: Incremental backup after recovery

- **WHEN** a recovered Desktop installation decrypts the previous physical backup manifest without `pg_basebackup` installed
- **THEN** it creates `backup_manifest` only in the profile's temporary area.
- **AND** Failure removes the file and its temporary subdirectory.

#### Scenario: Updated application directory

- **WHEN** Electron launches a new version from another directory with the original profile
- **THEN** the backend uses the new UI and tools and retains access to the master key, accounts and local backups.

### Requirement: Only the Desktop profile owner can access temporary credentials

Desktop SHALL keep temporary PostgreSQL password and TLS files and MySQL and MariaDB settings files inside the profile. Before writing secrets it SHALL verify ownership and exclusive access for the current user on both the directory and the new empty file. The operation SHALL fail if privacy cannot be established. Success, failure and cancellation SHALL all remove temporary credentials. Docker retains system temporary storage.

#### Scenario: Requested permissions did not take effect

- **WHEN** Desktop creates a file or directory but permissions are too broad or unverifiable
- **THEN** the operation fails before writing secrets or starting the client and cleans up without falling back to system storage.

#### Scenario: Live credential files

- **WHEN** a Desktop client uses temporary credentials with system temporary storage outside the profile
- **THEN** the protected files stay in the profile during execution.
- **AND** The operation removes them on completion.

#### Scenario: Files left after a crash

- **WHEN** a console command runs against the same profile after a crash
- **THEN** it leaves temporary contents intact.
- **AND** The next normal Desktop startup cleans that profile before starting modules or listening on HTTP and leaves other profiles untouched.

#### Scenario: Redirected data or temporary directory

- **WHEN** `databasus-data` or its `temp` child is a symbolic link
- **THEN** startup and console commands including `--test-storage` fail before file logging, journal processing or storage probes and leave the target intact.

#### Scenario: Desktop cleanup fails

- **WHEN** the backend cannot remove leftovers or finds a regular file instead of the temporary directory
- **THEN** it logs the error and continues starting modules and HTTP.

#### Scenario: Docker without a Desktop profile

- **WHEN** a Docker database client needs temporary credentials or settings
- **THEN** the backend uses system temporary storage with existing access restrictions and needs no profile.

#### Scenario: Docker incremental backup

- **WHEN** Docker downloads a previous physical backup manifest
- **THEN** it still creates a dedicated subdirectory in system temporary storage.

### Requirement: Installation type combines mode, architecture and method

At startup the application SHALL determine one `installationType` in the form `<mode>-<architecture>-<method>`. Docker mode uses `server` and Desktop uses `desktop`. The executable architecture maps amd64 to `x64` and ARM64 to `arm64`. Only the process environment supplies `DATABASUS_INSTALLATION_METHOD`. This includes launcher exports and excludes files the backend reads itself.

#### Scenario: Direct image, Compose or older Helm chart

- **WHEN** the method in Docker mode is missing, empty or `docker`
- **THEN** the type is `server-x64-docker` or `server-arm64-docker` according to architecture

#### Scenario: Environment source

- **WHEN** only the backend's own `.env` contains `DATABASUS_INSTALLATION_METHOD=helm` and the Docker process marker is absent or empty
- **THEN** the method remains `docker` in both cases
- **WHEN** a launcher exports the same marker from its own file before starting Docker mode
- **THEN** the method is `helm`

#### Scenario: Updated Helm chart

- **WHEN** an operator installs the same image through the updated Databasus Helm chart
- **THEN** the chart sets `DATABASUS_INSTALLATION_METHOD=helm` and preserves the image's `DATABASUS_INSTALLATION=docker`
- **AND** the installation reports `server-x64-helm` or `server-arm64-helm` with all server features available

#### Scenario: Installed Desktop

- **WHEN** the launcher supplies `windows` on Windows x64
- **THEN** the type is `desktop-x64-windows`
- **WHEN** it supplies `deb` or `rpm` on Linux x64 or ARM64
- **THEN** the type includes the matching architecture and package format, such as `desktop-arm64-deb` or `desktop-x64-rpm`

#### Scenario: The pacman marker is valid only on Linux x64

- **WHEN** the launcher supplies `pacman` on Linux x64
- **THEN** the type is `desktop-x64-pacman`
- **WHEN** the launcher supplies `pacman` on Linux ARM64
- **THEN** the type is `desktop-arm64-dev`

#### Scenario: Desktop without a package marker

- **WHEN** the method is missing or empty, including when set only in the profile's `.env`
- **THEN** Desktop reports `desktop-x64-dev` or `desktop-arm64-dev` according to architecture

### Requirement: Installation markers cannot grant access or disclose arbitrary text

The application SHALL accept only methods valid for the selected mode and platform. Unknown or incompatible markers SHALL behave as absent, without changing mode, profile, permissions or allowed operations. Responses, reports and diagnostics SHALL NOT include the original invalid string.

#### Scenario: Incompatible format

- **WHEN** Docker receives `deb`, Linux Desktop receives `windows` and Windows Desktop receives `helm`
- **THEN** the methods are `docker`, `dev` and `dev` respectively and the modes stay unchanged

#### Scenario: Unexpected text in the marker

- **WHEN** the marker contains an unrecognized string with a server address
- **THEN** startup proceeds as for an empty marker and the address is absent from API responses, telemetry and startup messages
