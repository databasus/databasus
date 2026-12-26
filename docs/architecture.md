# Architecture

This guide explains how Databasus fits together and why its components work this way. When updating it, describe the boundary or rule that other components must respect and explain why. Leave implementation details in the code, exact behavior and limits in [OpenSpec](../openspec/specs), and operating instructions in program READMEs.

See the [glossary](glossary.md) for shared terms and the [testing guide](testing.md) for how we verify the system.

## System

Databasus backs up user databases and files to storage the user chooses. The backend serves the web interface, runs scheduled work and records the results in its own PostgreSQL database. This internal database holds the backup catalog and credentials. The backup files themselves live in the selected storages.

```text
     Browser                         Verification agent
        │ user API                        │ agent API
        ▼                                 ▼
   ┌──────────────────── Backend ────────────────────┐
   │  HTTP server, background jobs and client tools  │
   └──────┬──────────────┬─────────────┬─────────┬───┘
          ▼              ▼             ▼         ▼
     Internal DB    User databases   Storages   Notifiers
                    and file hosts
```

A scheduled backup streams data from the source to the primary storage. Once the backend commits the backup to the catalog, other jobs can copy it to additional storages. The backend reports the outcome through the configured notifiers. A [verification agent](#verification-agent) can test a PostgreSQL restore in an isolated container.

**One backend process runs each installation.** It owns the cache, rate limits, task cancellation and PostgreSQL write-ahead log (WAL) streams. A second backend would have an independent view of running work and could start competing jobs.

### Deployment

Docker packages the backend, UI, internal PostgreSQL server and client tools in one image. Users upgrade them together without managing a separate database service. We keep versioned client binaries in the repository so builds can reproduce the tool set offline.

The [Desktop distribution](how-to-upgrade-deps.md#desktop-tool-bundles) bundles Electron, the backend, UI, local PostgreSQL and logical backup tools. Application files can move or be replaced without affecting the [private profile](#configuration). Desktop does not ship the physical backup tools.

### Access to user data

The backend connects to PostgreSQL, MySQL, MariaDB and MongoDB directly or through an SSH tunnel. It runs the client tools locally, so it can back up and restore managed databases without installing software on their hosts.

SQLite is the only engine that runs a Databasus program on the source host. Copying a live database over SFTP can mix pages from different transactions. A temporary reader sent over SSH takes SQLite's read lock and streams a consistent snapshot. Shipping the reader with each operation avoids a dependency on the host's SQLite build.

File backups use read-only SFTP operations and work with SFTP-only accounts. Scans and backups walk the same paths so they agree on what to include. Users restore files and SQLite databases themselves.

## Backend layout

The Go backend has one dependency direction.

```text
cmd → app → modules → engines → lib
```

Only commands import `app`. It reads configuration, constructs dependencies, connects event handlers and owns startup and shutdown. Dependencies enter through constructors. Global variables and package initialization cannot hold or start application services.

Engines know database protocols but have no knowledge of modules, application tables or HTTP. Shared code in `lib` has no domain rules. Production binaries must stay independent of test support and test libraries, including indirect dependencies.

The verification agent and SQLite reader run outside the backend and have narrower dependencies.

- The verification agent shares engine code, libraries and the generated agent client. It has no dependency on the server's modules, database framework or HTTP server.
- The SQLite reader alone depends on the SQLite driver in production. A small protocol connects it to the server, keeping the driver out of the server binary.

The [backend guide](../backend/AGENTS.md) covers package placement, dependency injection and binary boundaries.

## Modules

A module owns a domain and its tables. Its only production file at the package root, `module.go`, defines its public interfaces, types, events and constructor. Go's `internal/` boundary hides the implementation.

Export aliases and constants only for use outside the module. This includes dependencies of externally used declarations. A module's own tests do not justify expanding its contract.

A module can depend only on modules with a lower number. Modules at the same level are independent.

| Level | Module            | Responsibility                                                             |
| ----- | ----------------- | -------------------------------------------------------------------------- |
| 1     | `users`           | Identity, global roles, instance settings and proof of root admin identity |
| 2     | `workspaces`      | Membership, workspace authorization and every audit log view               |
| 3     | `notifiers`       | Notification delivery                                                      |
| 3     | `storages`        | Storage access and the lifecycle of stored files                           |
| 4     | `databases`       | Source connections, checks and scans                                       |
| 5     | `backups`         | User backups, restores and retention                                       |
| 5     | `instancebackups` | Backup and recovery of Databasus itself                                    |
| 6     | `verification`    | Restore verification and agent assignments                                 |
| 6     | `healthcheck`     | Scheduled source availability checks                                       |
| 7     | `telemetry`       | Anonymous usage reporting                                                  |

### How modules talk

Call another module through its public interface. Fetch related records in batches and combine them in Go. If two domains routinely need SQL joins across their tables, reconsider the boundary between them.

To ask a dependent module to act, a module publishes an event. Handlers run synchronously in registration order within the publisher's transaction. External effects such as dropping a replication slot wait for commit unless they remain correct after rollback.

Within a module, HTTP handlers translate requests and responses, services enforce rules and open transactions, and repositories own SQL. [Backend conventions](../backend/AGENTS.md#handlers-services-repositories) describe each role.

### Authorization and audit

`users` identifies the caller by user ID and global role. The module that owns a requested object looks it up first. Only `workspaces` decides whether the caller can access it. A non-member gets the same response as for a missing object, so the API does not reveal its existence. A member with insufficient privileges gets a permission error.

Audit events commit with the operation they describe. For external effects, the service records the event immediately after the effect. Each event captures the author's identity so later account changes cannot rewrite history. `workspaces` serves all audit views because it knows both the workspace names and who may see them.

## Data

Each module accesses only its own tables through its repositories. The main table takes the module name and related tables use it as a prefix. A shared library can own tables under `lib_<name>_`, accessible only through that library.

Enforce structural constraints in PostgreSQL wherever possible. A bug in one caller should never create an invalid relationship.

- Foreign keys across modules use `RESTRICT`. Cascades stay inside a module. Even there, deleting a backup must never silently erase the record of a file that needs cleanup.
- Historical records that must survive deletion keep the original ID without a foreign key. Readers must allow for a missing source row.
- A provider's settings must match its parent's type. A reference with several possible targets uses typed foreign keys and a constraint that selects exactly one.
- Use UUIDs for row identity and reuse the parent's ID for one-to-one extensions. Store times in UTC and lists in typed arrays. Reserve JSONB for opaque, unencrypted data.

### Transactions

Services open transactions through an injected transactor. The request context carries the transaction across repositories and modules. Each query still respects its own deadline and cancellation. Work that outlives the caller detaches from its transaction.

The outermost commit runs deferred effects in order, outside the transaction. A rollback discards them. This keeps changes in the catalog and actions on external systems consistent.

### Migrations

The server runs embedded SQL migrations before accepting requests. Each migration runs in one transaction so a failed upgrade can resume on the next start. Migrations within one release may arrive out of order and must work independently.

A migration must work on fresh and upgraded installations. Repair existing rows before tightening constraints and preserve encrypted values byte for byte. The [migration rules](../backend/AGENTS.md#migrations) cover schema conventions.

Upgrades are one-way. If the newest applied migration is newer than the binary supports, the server refuses to start. Restart with the newer image to preserve the data. Older unknown versions can belong to retired migrations. [Instance recovery](#recovery) restores a compatible snapshot without migrating it.

### Secrets

The backend encrypts database and provider credentials field by field with the master key and decrypts them only where needed. It hashes account passwords and agent tokens. [Root-only export](#databasus-backups-and-recovery) is the sole way to retrieve the master key from the server.

## Engines and providers

Database engines, storage providers and notifier providers each have a registry. Only a registry maps a type to its implementation. This keeps type-specific decisions out of consumers.

### Engines

A consumer defines the engine capabilities it needs and registers implementations in one place. A restore target, for example, has connection settings but may have no database record. The restore service can therefore choose an engine independently of the `databases` module.

The backend and verification agent share restore command construction and result handling. Each caller decides which privileges it needs and which errors it can tolerate.

### Providers

Each provider owns its behavior and settings. Common fields live in a parent row. Each provider keeps its own typed columns so PostgreSQL can enforce constraints and supply defaults. The parent and provider settings commit together and load in batches by type. Backup configurations follow the same model for logical and physical methods.

## HTTP API

We generate server interfaces and client types from two OpenAPI contracts, [one for the browser](../backend/api/openapi.yaml) and [one for verification agents](../backend/api/agent.yaml). The server rejects requests to routes missing from their contract so they cannot bypass access checks.

Three public GET resources sit outside the contract's `/api/v1` base so the documentation has a stable address across API versions. `/api/docs` renders the user contract with the bundled `/api/docs/scalar.js`. Scripts can fetch the embedded YAML at `/api/docs/openapi.yaml` or read `/app/openapi.yaml` in Docker. All three routes reject mixed credentials without signing users in or renewing sessions. Interactive requests go directly to the same instance and follow the usual API access checks.

Modules implement operations by tag. The `system` tag belongs to `app` because it describes the running installation. Transport adapters pass the HTTP request context to application code. Gin reuses its own contexts after requests finish, so those stay inside adapters and middleware.

- **User requests** use the browser session cookie or a [personal API token](glossary.md) as Bearer. After the cross-site check, `users` rejects requests carrying both, even on public routes. On protected routes it resolves the active account and current role and enforces instance admin requirements. [Workspace authorization](#authorization-and-audit) stays with `workspaces`. Emailed confirmations bind to the requesting credential's digest. Only browser sessions have a device and renew a cookie.
- **Agent requests** use a separate route group. The verification module authenticates each request with the agent's token.

Clients use stable error codes for translation. Internal errors stay on the server. The [API guide](../.agents/skills/api-design/SKILL.md) describes the contract conventions.

Long operations normally return a resource the client can follow. A physical backup start returns an empty `202` because it records a request. One dispatcher handles every trigger and can wait for an earlier process to finish before creating the next backup.

### Compatibility

The frontend ships with the backend, so a change can update both sides of the user API together. Installed agents update independently. Their discovery and download paths, `/api/v1/system/version` and `/api/v1/system/verification-agent`, must remain stable.

Keep agent operations compatible with the previous release unless an approved proposal explicitly allows a breaking request change. An older agent may then lose contact until its next update.

## Long-running work

A request can start work that continues after the client disconnects. The backend tracks backups, restores and verifications by ID so an explicit cancellation can stop the right operation. Application shutdown waits for active work before closing its dependencies.

### Jobs and health

The shared runner never overlaps two runs of the same job. A wake-up during a run schedules another pass afterwards. An error or panic in one pass leaves later runs scheduled.

Health checks read snapshots so they can report a blocked job. Exceeding a monitoring threshold neither cancels work nor changes its schedule. Version checks and agent downloads remain available independently of instance health.

[Backend rules](../backend/AGENTS.md#long-running-work) keep goroutines tied to a context and use one injected clock for application and database decisions.

### External processes

Each invocation through `lib/process` owns the tool, its workers and its output. The verification agent's detached daemon is the sole exception because it must outlive the command that starts it.

Linux stops a process group. Workers can still be exiting when the main tool returns. A WAL receiver must wait for the old group to disappear before starting a replacement, even if this blocks shutdown indefinitely. Windows waits for the entire job to exit. The [tool lifecycle specification](../openspec/specs/external-tool-lifecycle/spec.md) defines each platform's guarantees on cancellation and crashes.

A slow destination must be able to finish reading tool output. A worker that silently holds a pipe open after the tool exits must eventually be stopped.

SSH and SFTP sessions close on cancellation or loss of contact. The remote SQLite reader exits when its input closes, releasing the database lock.

### Shutdown

Shutdown stops new requests and job runs, drains active requests and interrupts outstanding work. The server marks interrupted backups and restores as failed and schedules their files for cleanup. WAL streams keep their replication slots so they can resume. Logs flush before the embedded database stops.

At startup the backend reconciles work left in progress by a crash. Each job must be able to recover from its durable state without relying on a final shutdown callback.

## Backup data flow

Backups and restores stream bounded chunks. A slow destination slows the producer, keeping memory use independent of database size.

When [backup encryption](../openspec/specs/backup-encryption/spec.md) is enabled, the backend encrypts each file before sending data to storage. It derives a separate key for each file from the master key, file ID and a random salt. Readers authenticate the stream one chunk at a time.

Local storage writes directly to the final file to avoid needing space for a second copy. A file can appear on disk before the catalog commits it. Downloads, restores and copy jobs use only committed copies.

Three operations need local working space.

- Some [PostgreSQL restores](../openspec/specs/restores/spec.md) require a seekable archive or a client that reads from a file. The backend checks available space first.
- WAL receivers queue segments locally until the primary storage accepts them.
- [Databasus backups](#databasus-backups-and-recovery) stage one encrypted archive for delivery to several destinations.

## Stored files

PostgreSQL cannot roll back a write to external storage. The `storages` module therefore tracks every file from the first byte until publication or confirmed deletion. Backup code uses its file store and reader. Only `storages` calls providers directly.

### Publication and cleanup

1. Each attempt gets a unique name. Before sending data, the writer records a pending deletion. A retry must never reuse a name that cleanup might delete.
2. The writer protects the file from cleanup until the provider finishes and the writer prepares a receipt. Cancellation keeps that protection until the write returns.
3. The transaction that publishes the backup consumes the receipt and cancels the pending deletion. A failed write, crash or rollback leaves the cleanup request intact.
4. Removing a published copy records its deletion in the same transaction. The cleanup worker retries until it confirms absence or an administrator explicitly abandons cleanup.

Local storage must first create the file exclusively. Only the writer that created it can register it for cleanup. A crash before registration can leave an empty file. Cleanup leaves it alone because it cannot distinguish that file from one the user already owned.

Writers and cleanup coordinate through PostgreSQL advisory locks on the storage and file name. Losing the lock session cancels its writers and invalidates their receipts. A crash releases the locks while the deletion requests survive. Committed deletions and completed writes wake the worker. Periodic runs recover missed work.

S3 connection tests reserve a fresh `connection-test-{uuid}/` prefix under the configured prefix. Other writers must leave that prefix untouched through cleanup. After deleting `single` and `multipart`, the test requires a single complete, empty listing. A same-content overwrite can pass readback and a key-only delete can remove a replacement. Tests leave protected versions in place without scheduling cleanup.

A provider must remove the whole file, including its parts and unfinished uploads. For S3, cleanup stays bound to the original destination. New credentials can restore access, but checking a different bucket cannot establish that the original file is gone.

Before upgrading a storage with an invalid S3 endpoint or AWS region, pause writes. Let pending cleanup finish only if the original address is trusted. Correct the settings and rotate any credentials embedded in old URLs, which remain visible to workspace members. Changing the endpoint requires both keys again.

Correcting a URL can change its checkpoint hash even when the recorded destination matches. Leave the request pending. Never rewrite its checkpoint or restore an unsafe URL. Before manual cleanup, verify the account, bucket, prefix, exact keys and versions against live and retained backups. Leave uncertain or protected objects alone. Manual removal does not release the request.

The store records verified protection deadlines even for writes that later fail. [Cleanup](../openspec/specs/storage-file-cleanup/spec.md) waits for those deadlines, then checks protection and versions again. Uncertain deletions stay pending.

Cloudflare R2 enforces native bucket locks at deletion. A lock can block removal after the catalog entry and some parts are already gone. The backup is then unavailable for restore. Cleanup retries at the original destination after a confirmed lock refusal.

### Backup copies

The first storage in a backup configuration is the primary. Publishing a logical dump or physical backup artifact there also schedules copies to all other selected storages. Adding a storage schedules copies of existing data.

Copying after publication costs an extra read. It also lets the source release its snapshot without waiting for the slowest destination. WAL segments leave the local queue as soon as the primary accepts them. Otherwise a failed secondary could fill the queue and interrupt WAL reception.

Copy jobs stream the original bytes from an available copy, preserving any encryption. Separate capacity for WAL and large backups keeps a long transfer from delaying WAL. Secondary copies may lag, so each storage can have a different recovery window.

Repeated target failures raise a [storage write incident](../openspec/specs/storage-write-incidents/spec.md). The catalog records the incident so restarts preserve its timing and notification history. Databasus never changes the primary automatically. The configured order remains the single authority for where new backups and WAL go.

### Storage switches

Changing the storage list takes effect in one transaction. File cleanup follows asynchronously. Several rules keep concurrent operations safe.

- **Authorize the current state.** Recheck access and ownership under the database and configuration locks. A concurrent workspace transfer must never let a stale permission check authorize a change.
- **Commit related changes together.** Update the configuration, workspace and notifier assignments, planned copies and deletion requests together. Removing a destination also removes backups left without a stored copy and incrementals that depend on them.
- **Reject stale writes.** Publication checks the attempt and the original storage selection. Reordering preserves that selection. Removing and re-adding a storage creates a new one. Physical writes also check that the backup history has not reset. A rejected WAL upload leaves its local segment for the current primary.
- **Protect downloads.** A restore stream selects its files at the start. Refuse changes that would remove physical copies while the stream runs. Writers can stop after commit instead. Blocking removal during every WAL write would make a busy primary impossible to replace.
- **Keep cleanup accountable.** Deletion requests retain their original scope even after a database or workspace disappears. Ordinary storage removal refuses outstanding work. Workspace removal applies that check to every storage. Explicit abandonment records an audit event and can leave files behind.

Scheduling and configuration changes lock physical history before the database and configuration. Publication locks the database and configuration without waiting for the history lock. This prevents a cycle between publication and a change waiting for active work.

The specifications cover [storage assignment](../openspec/specs/backup-storage-assignment/spec.md) and [physical copies](../openspec/specs/physical-backup-copies/spec.md).

## Physical backups

Databasus uses PostgreSQL's native tools and archive format for full backups, incremental backups and WAL replay. The [backup method](../openspec/specs/physical-backups/backup-method/spec.md) requires PostgreSQL 17 or later and excludes custom tablespaces. Incremental backups require WAL summarization.

A base backup streams directly to storage with its own WAL. A replication slot retains that WAL until the backup ends. Compression on the source reduces network traffic, but `pg_basebackup` cannot embed the manifest with server compression. Databasus rebuilds the manifest from the stream and stores it separately so the next incremental backup can use it.

### Concurrent work

Only one physical backup can run per database. The dispatcher rechecks the chain under the same history lock that protects WAL cleanup. Cancellation and deletion commit before the process stops, and the database stays busy until the old run ends.

A committed artifact always has at least one stored copy. Each selected storage also has a record of its copy, even while delivery is pending. Restore, retention and monitoring can rely on the same catalog without independently deciding which artifacts exist.

A restore can read different artifacts from different storages. It can switch copies only before reading the first byte of an artifact. To report what one storage alone can restore, the backend applies the same rules using only copies available there.

Changing storages preserves history while a chain can continue. If a change breaks the last chain, a new history starts with a full backup. Clearing the list interrupts WAL archiving, so reassigning storage cannot bridge that gap. A reset invalidates old writes and discards the old local WAL queue.

### Source identity

A network address can start routing to a different cluster between connections. The engine verifies cluster identity on the same session that receives WAL, reads timeline history or changes a replication slot. A separate preflight check cannot protect that session.

A major upgrade can restart WAL numbering. When both the system identifier and major version change to a supported combination, Databasus records a [new source cluster](../openspec/specs/physical-backups/source-clusters/spec.md) and requests a full backup. A different cluster on the same major or an unsupported major stays blocked.

Each backup, WAL segment and history file belongs to one source cluster. Its queue, restore sets and retention decisions stay separate from those of other clusters. A restore uses the major version of its source cluster.

### Recovery after promotion

Promoting a replica creates a new timeline. Its history file records where it diverged from its parent. Databasus archives completed WAL segments and verifies timeline history before publishing it. A promotion alone does not reset backup history.

Restores, incremental backups and retention follow the same path through the recorded timelines. Missing or conflicting history stops replay at the fork. The backend tries to recover missing history from the source and protects WAL while it waits. A full backup remains usable on its own because it includes its WAL.

Point-in-time recovery uses timestamps of complete source transactions on that path. The time Databasus received a segment tells us how quickly it was archived. It cannot establish which transactions are recoverable. WAL written on the old primary after the fork cannot extend the new timeline's recovery window.

Users restore a downloaded set with the supplied recovery script. See [recovery around a promotion](postgresql-patroni.md) and the [physical backup specifications](../openspec/specs/physical-backups).

## Databasus backups and recovery

A Databasus backup protects the installation itself. It includes accounts, settings, encrypted credentials and the catalog. The backup files referenced by that catalog remain in their original storages.

The `instancebackups` module produces one encrypted archive on the data volume. Each destination receives that archive independently. Staging lets a failed delivery retry without repeating the dump or delaying other destinations.

Destinations refer to existing workspace storages, so workspace editors retain their usual rights. A late upload cannot publish after its destination leaves and rejoins the list. Removing the last destination is forbidden. [Protection alerts](../openspec/specs/databasus-backup-alerts/spec.md) reach the root admin through instance mail independently of workspace notifiers.

### Master key

The archive authenticates its source release, schema identity and end of file. It never contains the master key. Anyone with both the archive and the key can decrypt the installation's stored credentials, so the owner must keep the key separately.

Only the root admin can [export the key](../openspec/specs/master-key-export/spec.md). Downloads require a short-lived, single-use token. Export and replacement through the UI require a second factor when the installation requires one. The server never logs the key or verification code.

### Recovery

Recovery requires the exact source release and a compatible schema. Recover first, then upgrade normally. Two entry points protect different kinds of installations.

- **Startup recovery** runs before modules access the database. It accepts only fresh or automatically initialized installations. A refusal stops startup and leaves the target unchanged.
- **UI import** can replace existing user data. It requires root admin's session or personal API token and explicit confirmation. The server drains active work, replaces the state and rebuilds the application in the same process.

PostgreSQL switches databases in one transaction. If the switch fails, the original database and key stay in place. The filesystem cannot participate in the transaction, so a journal outside the database records progress. After a crash the server can resume without importing the same archive twice.

If the key cannot be installed after the database switch, the server refuses requests and retains the staged key for the next start.

Console commands do not read the recovery journal or compare the master key with its recorded value. Run commands that open the internal database only outside recovery. After an interruption, start the server and let recovery finish first. Otherwise, a command could update a database about to be replaced or use the wrong key.

Both paths restore personal API tokens with their owners as of the snapshot. Tokens deleted later work again, and tokens created later disappear. Recovery clears browser sessions, temporary credentials and verification agent tokens and marks unfinished work as interrupted. The snapshot's deletion requests may be stale, so recovery drops them instead of risking deletion of files still in use. Physical backups start a new chain because the old local WAL queue is gone.

The [recovered instance](../openspec/specs/databasus-recovery/spec.md) resumes schedules and writes immediately. The old instance must be stopped first, or both can write to the same storages and databases.

## Verification agent

The agent runs on a machine the user provides. It reports capacity, claims work from the backend and restores backups into disposable PostgreSQL containers through Docker or Podman. It has no HTTP server or database of its own.

A recent accepted heartbeat makes an agent eligible for new work. Losing contact stops new assignments. The server tracks ownership of each attempt so a late result cannot replace another agent's result.

A restore can execute code from a backup as a database superuser. Containers have only loopback networking and publish no ports. The agent runs commands inside them through the container API, keeping the host network out of reach.

- [Logical verification](../openspec/specs/backup-verification/spec.md) skips ownership and grants. When the archive contains row-level security policies or enables them, the agent skips those entries and object comments too. A successful restore says nothing about skipped entries.
- [Physical verification](../openspec/specs/physical-backup-verification/spec.md) uses the same restore set and recovery script as a user. The server fixes the target when the agent starts reading the set and checks that WAL replay reached it. The agent checks transfer integrity and backup manifests inside measured disposable storage. Cleanup applies only to agent-owned copies. Manual recovery preserves user inputs.

Both sides redact diagnostics before storing or sending them. SQL bodies and row values can imitate diagnostic messages, so they are excluded. Only authorized readers can see details. Lists and notifications show a summary.

The agent periodically downloads a matching binary from the backend and replaces itself atomically. Its account needs write access to the executable's directory.

## Configuration

The backend selects Docker or Desktop from the process environment before reading files. It validates required settings once at startup and gives each module only the values it needs.

Docker accepts server configuration from the environment and an optional settings file. Desktop uses a private profile shared by the backend and console commands. The launcher controls access to the profile and prepares connection settings for the local services.

The Desktop launcher waits up to two minutes for the backend it started to confirm [readiness](glossary.md). Another process listening on the same port cannot make startup appear successful.

Each Desktop profile has separate browser storage and one sandboxed window. Closing the window keeps scheduled backups running. A stable local origin preserves sessions across port changes. The backend checks identity and access.

Installed Desktop checks GitHub and downloads the matching release package in the main process. The isolated preload passes progress to the page and forwards trusted button clicks. Only the current local main frame can request that the launcher open or reveal the current package. The launcher owns the path and checks the private directory, file type and size before use.

On ordinary exit, the launcher stops the backend before PostgreSQL. Once the OS accepts an installer request, the launcher exits immediately and skips this cleanup. If the launcher exits during an update or crashes, the backend retains the profile lock while it cancels startup or tries to finish active work. It has 15 seconds to exit. Package replacement can interrupt that work. During normal shutdown the launcher forces termination after 16 seconds.

The launcher claims the Electron instance lock in the verified profile root before taking the profile lock. A second launch forwards its intent and exits. A manual launch requests the window even during startup. The launcher must hold the profile lock before preparing browser storage and settings. The backend inherits this lock so that a new launcher cannot write until it exits. On both platforms the single-user PostgreSQL probe and WAL reset also inherit the lock. If ordinary recovery fails on an idle cluster, the launcher logs the data loss risk before one forced WAL reset. Windows requires evidence of a WAL recovery error from the current probe because termination codes alone are ambiguous. A reset can leave inconsistent data. Check the database log. Recovery from backup may be necessary.

Linux checks file ownership and permissions. Windows requires a local profile with an owner-only access control list and rejects redirected storage. Both check the process account, executable, data directory and listening socket before reusing or stopping PostgreSQL. If the launcher cannot confirm shutdown, it exits unsuccessfully and keeps the profile settings. Check the process using the profile and close it normally before retrying. Never remove a live server’s PID file.

The launcher requires exclusive access to change service settings or data. Unsafe storage stops preparation. Damaged settings stay untouched. Port changes preserve the database password and take effect atomically once the affected services can safely switch. Checking a port does not reserve it.

## Logs

The server assigns its own request IDs so clients cannot attach activity to someone else's trace. Request, job and entity IDs travel with the operation. The log handler masks email addresses, secret fields and recognizable secrets in messages before any destination sees them.

Logs go to standard output and a rotating file on the data volume. The `--create-api-token` command sends console logs to standard error so scripts can capture the token alone on standard output. The file includes audit events with user IDs so investigators retain a record even if the internal database is lost. An unavailable OpenTelemetry collector can lose records without blocking requests.

## Frontend

The backend serves a single-page application. Dependencies point down through the following layers.

```text
app → pages → widgets → features → entities → shared
```

A slice groups code for one page, interaction or domain concept. Slices on the same layer cannot import one another. Cross-slice imports use the target's public API. Within a slice, use direct imports. Segments within `app` or within `shared` can depend on one another.

### Where code lives

Start with the page. It owns its UI, requests, validation and state. A large page can group related code into local areas without creating new slice boundaries. Extract a feature when an interaction has independent consumers and an entity when several consumers need the same domain model.

`app` composes providers, navigation and screens. Widgets receive content and callbacks. The shell can control its layout without importing pages. Pages compose domain editors and decide what happens after a save.

Domain APIs keep URLs, filters, request bodies and product decisions with the owning page, feature or entity. Shared code handles transport, generated types, query defaults and generic pagination. These boundaries take precedence over alternatives in the [Feature-Sliced Design guide](../.agents/skills/feature-sliced-design/SKILL.md). The [frontend conventions](../frontend/AGENTS.md#architecture-and-skills) cover imports and types.

### Sessions and navigation

The browser holds the session in a cookie the application cannot read. The first protected request establishes whether the session is valid. Only the active sign-in attempt can accept its callback and return to a validated local destination in the same tab.

When the account changes, the application cancels reads and clears cached requests, selections and confirmations before showing the next account. A late response cannot restore an old account's data or sign out a newer session. Language and theme belong to the browser and survive the change.

The URL takes precedence over saved preferences. The application owns navigation and the page checks whether a requested resource belongs to the selected workspace. Temporary failures preserve the requested destination. A stale response cannot redirect a newer visit. See [sessions](../openspec/specs/frontend-session/spec.md) and [navigation](../openspec/specs/frontend-navigation/spec.md).

### Editors and resource pages

TanStack Query manages server reads. Screens decide when to refresh, which permissions apply and how to handle failures. Unused reads and polling stop when their last consumer leaves. Explicit operations never enter an offline queue or retry automatically.

Check whether a response still applies when it arrives. For example, a user can edit a field while a save is in flight. The editor records which values the server accepted and preserves later edits. Background refreshes must also leave drafts intact.

A reusable connection form tracks which settings passed a connection test. Any edit invalidates that result. The enclosing screen owns saving and navigation. Separate draft types keep restore targets from requesting stored secrets.

The [request rules](../openspec/specs/frontend-api-requests/spec.md) and [database screens](../openspec/specs/frontend-database-screens/spec.md) specify cancellation, polling and editing behavior.
