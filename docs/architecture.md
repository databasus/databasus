# Architecture

Databasus backs up and restores the user's PostgreSQL, MySQL, MariaDB and MongoDB databases. It also backs up SQLite databases and files and directories of the user's servers, which it does not restore itself. It keeps the backups in storages the user picks, such as S3 or a local disk. It reports results through notifiers, such as Slack or email. Docker delivers the server in one container. In Desktop mode a launcher starts the backend and a local PostgreSQL 17 cluster on the same computer. The backend serves the installed interface and runs logical backup tools from the application directory. The private profile holds settings and mutable data.

A backup in Docker follows these steps.

1. A schedule makes a background job start the backup.
2. The backend connects to the user's database over the network or through an SSH tunnel. It runs the dump or replication tool from its own container. A SQLite database and the files of a Files database live on the user's server, so the backend reaches that server over SSH instead, as [Engines](#engines) describes.
3. The data streams into the storage in small chunks.
4. The backend records the outcome and sends a notification.
5. Later, a separate verification agent can restore the backup into a disposable container to prove that it works.

The architecture follows three rules.

- The Docker image includes the backend, UI, database and client tools.
- One backend process owns all in-memory state.
- SQLite is the only engine that runs a Databasus program on the database host.

This document explains the system's boundaries, data flow and the reasons behind them. Review checks plans and changes against these rules. Terms follow the [glossary](glossary.md). [testing.md](testing.md) describes the tests. `openspec/specs` specifies product behavior, including its exact limits.

## System

The diagram shows the Docker installation.

```
            browser (SPA)                         verification agent (user's VM)
                 │ /api/v1                                  │ agent API
                 ▼                                          ▼
 ┌──────────────── Databasus container ────────────────────────────┐
 │  backend process: HTTP API, background jobs, static SPA          │
 │  embedded PostgreSQL 17: the internal database                   │
 │  client tools of every supported engine version (assets/)        │
 └───────┬───────────────────────────┬──────────────────┬───────────┘
         ▼                           ▼                  ▼
  user databases               storages            notifiers
  (dump, replication)   (S3, local, SFTP, ...)  (email, Slack, webhook, ...)
```

- **One Docker image, one container.** Installing is one `docker run`, and upgrading is pulling a newer image.
  - A separate database service was rejected. Users managed two images and two volumes and never upgraded the database.
  - A single static binary was rejected, because users would have to install a dozen client tool versions.
- **The internal database is PostgreSQL.** In the supplied Docker deployment it runs inside the container, and the image pins its version.
- **Client tools are vendored** under `assets/`: the repository keeps a copy per engine, major version and architecture. The build is therefore reproducible and works offline. The `client-tool-bundles` skill covers adding and refreshing them.
- **Desktop ships a movable [Desktop tool bundle](glossary.md)** alongside the backend. Local builds and CI use `mise run desktop:build` to assemble all three [Desktop distributions](glossary.md) under `temp/desktop/`. Each contains the target's tool bundle, UI and icon beside the backend in Electron's `resources/` directory. The [builder](../scripts/desktop_tools.py) takes its logical client list from the engine registry. It reuses the Linux clients in `assets/tools` and takes Windows clients, PostgreSQL 17 and runtime dependencies from `assets/desktop`. Only dependency updates use package records and vendor archives. The builder adds both Linux SQLite readers from the current source tree. Only staged copies receive relative library paths. Docker keeps the original clients and supplies server and library dependencies from its image. Desktop needs neither the image nor the physical backup tools.
- **One process per installation** (spec `single-instance-runtime`). It owns the cache, the rate-limit counters, task cancellation and the WAL streamers, which receive PostgreSQL's write-ahead log (WAL). So there is no worker process and no shared cache service.
- **Backups run remotely**, over the network or through an SSH tunnel to a jump host. Managed databases forbid host installs. An agent on the host would also double the release and test surface.
- **SQLite is the one exception.** A SQLite database has no server to connect to. It is a file, and only code on its host can take SQLite's lock to read it consistently. Databasus therefore sends its own SQLite reader over SSH for each check or backup and runs it in the user's home directory. The reasons for the rule above hardly apply here:
  - there is no managed SQLite service that forbids it;
  - the reader is not installed and does not outlive the operation: it deletes its own file as it starts, and the shell that started it removes its directory;
  - each operation sends the build from the running image, so there is no second release to keep in step.

  The `sqlite3` shell of the host was rejected. Many servers lack it, every version met would widen the test matrix, and distribution builds may lack the page access a binary copy needs. Copying the file over SFTP was rejected too, because it takes no SQLite lock and can copy a torn database.
- **File backups need no exception.** Plain files have no lock to take, so reading them over SFTP gives what a program on the host would read. Databasus therefore runs nothing on the server for them and works with an account restricted to SFTP.

## Backend layout

The backend is one Go module that builds the server and the verification agent. Its directories form layers, and dependencies between them point one way.

```
backend/
  api/                         openapi.yaml, agent.yaml and the package that embeds them
  cmd/databasus/               the server and its console commands
  cmd/verification-agent/      the verification agent binary
  cmd/sqlite-reader/           the SQLite reader, which Databasus sends over SSH
  internal/app/                composition root: config, database, modules, routes, jobs, event wiring, shutdown
  internal/modules/<name>/     domain modules
  internal/engines/<engine>/   database engine drivers
  internal/agent/              the verification agent's code
  internal/lib/<name>/         shared code without domain logic
  migrations/                  goose SQL migrations, embedded in the binary
  e2e/upgrade/                 the upgrade test
```

- Dependencies point one way: `cmd → app → modules → engines → lib`. `internal/app` is imported only by `cmd`.
- `lib` knows nothing of engines, modules or `app`. `engines` know nothing of modules, tables or HTTP.
- The agent imports only `lib`, `engines` and `lib/agentclient`, the client generated from `agent.yaml`. Modules and `app` never import the agent.
- The SQLite reader imports only its own package `engines/sqlite/reader`, `engines/sqlite/readerprotocol` and `lib`. Only that package imports the SQLite driver in production code, so the server binary never contains it; tests and the test-support package `engines/sqlite/sqlitetest` may import it to write and open test databases. The server talks to the reader through `readerprotocol` alone.
- `e2e/upgrade` holds only test files and imports only `lib`, `api` and `upgradecheck`. Nothing imports it, so none of it reaches the production binary.
- No package-level variable holds a dependency. Each module and `lib` service takes `Deps` in `New(deps Deps)`. `internal/app` builds the whole graph in one place.
- There are no `init()` functions and no work at import time.

## Modules

A module owns one domain area and its tables. The rest of the backend sees only its public contract, which keeps a domain change inside one directory.

```
internal/modules/<name>/
  module.go     the public contract
  internal/     handlers, services, repositories, models, split into subpackages by meaning
```

`module.go` is the only non-test file of the module's root package. Go's `internal/` rule makes everything else unreachable from outside. `module.go` declares what other modules may use:

- the `Module` interface and any other interfaces offered to other modules;
- the types those interfaces take and return;
- the events the module publishes;
- `Deps` and `New`.

Exported aliases and constants belong in `module.go` only in two cases:

- code outside the owning module uses them;
- an externally used contract declaration requires them through its signature, type definition or initializer.

Code outside the module includes other modules, application composition, commands, test support and tests outside the module. The module's implementation and its own tests do not establish that need, even when a test uses a separate test package.

The [architecture linter](../backend/tools/archlint) checks these contract boundaries. Its analysis covers the host's default build, including external test consumers. It does not establish usage in excluded build configurations.

| Module         | Owns                                                                                                                                                                             |
| -------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `users`        | accounts, sign-in (password, GitHub and Google OAuth, emailed codes, authenticator apps and recovery codes), password reset, instance settings, global roles, the request's `Actor`, the instance admin area, the root admin designation and its purpose-bound identity proofs |
| `workspaces`   | workspaces, members, workspace roles, invitations, ownership transfer, `Authorize`, every audit log view: the global one, a user's and a workspace's                             |
| `notifiers`    | notifiers and sending a notification                                                                                                                                             |
| `storages`     | storages, the file lifecycle (write receipts, pending deletions and the deletion worker)                                                                                         |
| `databases`    | connections to user databases, the notifiers attached to a database, connection tests, file scans, read-only and replication users, the last backup time and health status shown in the list |
| `backups`      | backup configs, logical backups, physical backups and WAL, restores, downloads and restore streams, retention                                                                    |
| `instancebackups` | Databasus backups of the internal database: destinations, runs, copies, retention, Databasus backup health and incident mail, master-key export, Databasus recovery and root admin onboarding steps |
| `verification` | verification agents, verification configs and verifications                                                                                                                      |
| `healthcheck`  | scheduled availability checks of user databases                                                                                                                                  |
| `telemetry`    | anonymous usage statistics                                                                                                                                                       |

The dependency graph between modules has no cycles. A module imports only modules lower in this order, listed from lowest to highest:

1. `users`
2. `workspaces`
3. `notifiers` and `storages`
4. `databases`
5. `backups` and `instancebackups`
6. `verification` and `healthcheck`
7. `telemetry`

### How modules talk

- Modules talk only through the interfaces in `module.go`.
- To read a set of records, the consumer calls a batch method with their IDs and joins the results in Go. It never calls a method per record in a loop.
- The request's user is an `Actor` from `users`: the user ID and the global role. A module never receives a `users` model.
- Only the workspaces module checks access to a workspace and to anything inside it. A request for an object passes two checks:
  1. The module looks the object up in its own table and answers 404 when it is missing.
  2. Workspace authorization then answers 404 for a non-member and 403 when the role does not allow the action.
- A lower module that needs something done by higher ones publishes an event declared in its public contract.
  - Handlers run synchronously, in the publisher's transaction. They run in the order that the single wiring file in `internal/app` registers them.
  - An effect outside the database, such as dropping a replication slot, is an after-commit handler.
  - An effect that stays correct after a rollback may run inside the handler. An example is deleting files that already have a pending deletion.
- If two areas keep needing a SQL JOIN of each other's tables, they belong in one module.

### Roles inside a module

- **Handler** decodes the request through the generated strict server, calls one service method and encodes the response.
- **Service** holds the rules: validation, authorization, transactions, audit events, notifications. It writes no SQL.
- **Repository** owns queries of the module's tables and joins the transaction from the caller's context.

[The backend rules](../backend/AGENTS.md#handlers-services-repositories) hold the details of each role, including what a repository returns when it finds no row.

## Data

Each module owns its part of the internal database. Integrity rules live in the schema where possible, so a bug in application code cannot break them.

- **Ownership.** Each module reads and writes only its own tables, through its repositories. Data of another module comes through its interface, never through a SQL JOIN.
- **Table names.** The module's main table carries the module name (`storages`), and every other table starts with it (`storages_s3`, `backups_logical`). A `lib` package may own a table named `lib_<name>_*`, such as `lib_audit_events`. Modules use that table only through the package.
- **References between modules.** A foreign key to another module's table is `ON DELETE RESTRICT`. `CASCADE` is allowed only inside one module.
  - A copy row describes a file in a storage, for a logical backup and for a physical backup artifact alike. A cascade would delete the row without asking for the file's deletion. With `RESTRICT`, a missing cleanup fails loudly and leaves no orphan files. Copies reference their backup or artifact with `RESTRICT` for the same reason, although both tables belong to one module.
  - The database also refuses to delete a storage, notifier or database that is still referenced. The service answers that refusal with 409 `in_use`.
  - A historical record that must outlive another module's row stores that row's ID without a foreign key. `RESTRICT` would block the deletion, and `CASCADE` or `SET NULL` would erase the history. Code never relies on the row still existing. The chosen backup of a manual physical verification is such a reference.
- **Invariants live in the schema** when the schema can express them:
  - `NOT NULL` and `DEFAULT`;
  - `UNIQUE` and partial unique indexes for "at most one" rules;
  - a composite foreign key `(id, type)`, so a provider row cannot attach to a parent of another type;
  - for a row that references one of two kinds of entities, two nullable foreign keys and `CHECK (num_nonnulls(a_id, b_id) = 1)`, never an untyped `(kind, id)` pair.
- **Enum values** follow [the backend migration rules](../backend/AGENTS.md#migrations).
- **Types.**
  - Lists of names and enum values are `text[]`.
  - A list of numbers is a typed numeric array, such as `double precision[]`, so a `CHECK` can bound its length and its elements.
  - `JSONB` holds only data we treat as opaque and store in clear, such as webhook headers.
  - Time is `TIMESTAMPTZ`, and all time is UTC, including times read back from the database, whatever time zone the server runs in.
  - Identifiers are UUIDs with `DEFAULT gen_random_uuid()`. A row that continues another row of the same module takes that row's ID as its primary key.
- **Transactions travel in the context** and are never passed as parameters.
  - Services open transactions through an injected transactor and never hold the connection pool.
  - Repositories in any module join the caller's transaction. They still honor the query's own deadline and cancellation.
  - Work that outlives its caller detaches from the transaction.
  - External effects register after-commit hooks. The outermost commit runs them in order without the transaction, and rollback discards them.
  - The [database package](../backend/internal/lib/database) supplies the transaction primitives. [Backend rules](../backend/AGENTS.md#handlers-services-repositories) define their use.
- **Secrets** of providers and databases are encrypted per field with the master key. They are decrypted only where they are used.
  - The cipher is AES-GCM, and an encrypted value starts with `enc:`.
  - Account passwords and agent tokens are hashed.
  - The master key itself leaves the server only through the root-only export. The `api-design` skill defines that export as the single exception to write-only secrets, the secrets no API response carries. [Databasus backups and recovery](#databasus-backups-and-recovery) explains why.

### Migrations

The schema changes only through goose SQL migrations in `backend/migrations`. They are embedded in the binary and applied at startup. `AutoMigrate` is never used.

- **Order.** Migrations may apply out of order, so a migration merged after a later-numbered one still runs. A migration therefore never depends on the order of migrations within a release.
- **Transaction.** Every migration runs whole in one transaction. A failed one leaves no partial changes, and the next start applies it again.
  - `-- +goose NO TRANSACTION` is not allowed.
  - Migrations run before the server accepts requests. They can therefore lock tables and need no `CREATE INDEX CONCURRENTLY`.
- **Older data.** Every migration runs on a fresh install, on an install upgraded through every release and on an internal database restored from an older dump.
  - A migration that adds or tightens a constraint first repairs the rows that would violate it. Otherwise the upgraded instance does not start.
  - A migration that moves encrypted values copies them as they are, because SQL cannot decrypt them.
- **One-way upgrades.** A binary refuses to start when the database's newest migration is newer than its own. Otherwise, on a renamed table, it would fail only at its first request. An unknown migration older than the binary's newest does not stop it, because releases have deleted or renamed migrations.
  - The refusal advises restarting the newer image.
  - Databasus never deletes data to downgrade. The container cannot see how the host stores the data, and deleting it discards the installation.
  - A Databasus recovery never runs migrations, so a snapshot is never upgraded or fitted to another release. [Databasus backups and recovery](#databasus-backups-and-recovery) holds its schema comparison.
- **Testing.** The upgrade test from [testing.md](testing.md) runs every migration against data written by the previous release.

## Engines and providers

Databasus has three families of interchangeable implementations: database engines, storage providers and notifier providers. Each family has a registry keyed by type. Code outside the family never switches on the type.

### Engines

Engines live in `internal/engines/<engine>`: `postgresql`, `mysql`, `mariadb`, `mongodb`, `sqlite` and `files`. An engine connects, inspects privileges, provisions limited users, dumps, restores and finds its client tool. PostgreSQL also streams base backups, rebuilds their manifests and receives WAL.

`sqlite` differs from the others. It opens an SSH connection to the server that holds the file, rather than an SSH tunnel to a database server, and runs the SQLite reader there in one SSH session. The reader copies the pages of the database in one read transaction and streams them back as one zstd frame. `sqlite` neither restores nor provisions users.

`files` reads the listed paths of a Files database over SFTP, through `lib/sftpsession`. It only stats, lists, reads links and reads files, and it writes a PAX tar archive compressed with gzip while it reads. The same walk feeds a file scan, which counts instead of archiving, so a scan and a backup agree on what is included. `files` neither restores nor provisions users.

- `postgresql` is split into `logical`, `physical` and `shared`. `mysqlfamily` holds what MySQL and MariaDB share. `clienttools` holds what the client tool sets of every engine share.
- An engine's sources offer small sets of methods, because a physical PostgreSQL source and a logical one support different sets.
- A consumer serving several engines through one shape declares the interface it needs, as `ConnectedDatabase` in `databases` does.
- That consumer maps each database type to its implementation in one registry of its own, as the logical backup pipeline of `backups` does. The provider registry of `databases` cannot hold those entries for two reasons:
  - they open work `databases` knows nothing about;
  - a restore target has settings but no database row.
- Restore command construction and outcome handling are shared with the agent. Execution policy stays with each caller: verification differs in ownership, privileges and ignorable errors. The shared code must not pull the server's frameworks into the agent.

### Providers

**Storage providers** (`storages/internal/providers/<name>`) save, read and delete files and test a connection. **Notifier providers** (`notifiers/internal/providers/<name>`) send a notification and test a channel. [The backend rules](../backend/AGENTS.md#engines-and-providers) list the steps for adding one.

- Each provider owns its behavior, its repository and one table with its settings as explicit columns.
- The common fields and the type sit in a parent row, in `storages`, `notifiers` or `databases`. Every other table references the parent.
- The parent repository saves the parent row and, in the same transaction, the provider's settings. A list loads the parents first, then the provider rows in one batch per type.
- Settings stay in columns for two reasons:
  - the database keeps enforcing `NOT NULL`, `CHECK` and types;
  - existing rows get a new field's value from `DEFAULT`.
- Backup configs have the same shape, with the backup method as the type: `backups_configs`, `backups_configs_logical` and `backups_configs_physical`.

## Shared code

`internal/lib` holds code without domain logic, one concept per package, so the directory listing tells what is available. Test support may live there too. Neither production binary may depend on it or on test libraries. This restriction also applies to third-party dependencies.

### Audit events

- Audit events are written through `lib/audit` in the transaction of the operation they describe. An event about an effect outside the database, such as a sent email, is written right after that effect.
- Each event stores a snapshot of its audit author, so it reads the same after the user changes or is deleted. Reading it needs no join with `users`.
- `workspaces` serves every audit log view, because only it can read workspace names and apply each view's access rule.

## HTTP API

Two contracts describe the API. The servers, test clients and frontend types are generated from them.

- `backend/api/openapi.yaml` describes what the SPA calls, with paths relative to `/api/v1`. The SPA is the browser frontend, and it is the user API's only client.
- `backend/api/agent.yaml` describes what the verification agent calls.

The `api-design` skill holds the rules for designing an operation.

- **The contract comes first.** A change starts there, and `mise run generate-api` regenerates the code. Generated files (`*.gen.go`, `*.gen.ts`) are never edited by hand.
- **Request context.** Application handlers receive the HTTP request's context. Gin contexts stay inside transport adapters and strict middleware, because Gin reuses them after a request finishes. The [generator override](../backend/api/templates/README.md) preserves this boundary for both contracts.
- **Implementation.** A module implements its generated strict server in `internal/modules/<name>/internal/httpapi`, or in `internal/agentapi` for `agent.yaml`. Operations are assigned to modules by tag.
  - The `system` tag is the exception. It describes the running instance, and `internal/app/systemhttpapi` serves it.
- **Mounting mistakes.** A route registered without an operation in the contract answers 500. A mistake therefore cannot expose an operation without its access checks.
- **Errors** use the `Problem` format (RFC 9457) with a machine-readable `code`. Every operation declares a `default` response with it.
  - An internal error's text never reaches the client. The frontend chooses its translation by `code`.
  - A request whose client left before the answer is closed with 499 and no body. An abandoned read is therefore logged as served rather than as a server failure.
- **Access to the user API.** The `users` middleware authenticates a request by its session cookie and puts the `Actor` into its context. It also enforces the instance admin mark from `openapi.yaml`. The browser keeps the cookie, so the SPA never handles the session itself. Before the middleware, an origin check refuses a state-changing request that a browser sent from another site, because a cookie travels with such a request too. `Authorize` checks workspace access, as [Modules](#modules) describes.
- **Access to the agent API.** Its operations run on a separate route group behind their own contract guard. The verification module authenticates each with the agent token.
- **Lists** are paged with a cursor through `limit` and `after`.
- **Long operations**, such as a backup, a restore, a verification or a file scan, answer 202 with the resource in its in-progress state.
- **Starting a physical backup** is the exception and answers 202 with no body.
  - All triggers record requests for one background dispatch path. Starts can therefore wait for an earlier process to drain without creating competing lifecycle owners.
  - The client observes the resulting backup through the list. [Physical backup operations](../openspec/specs/physical-backups/operations/spec.md) define the behavior.
- **Unknown paths.** A path under `/api` that matches no route answers 404. Every other path serves the SPA.
- **Compatibility.** A release may break the user API if the same change updates the frontend.
  - `/api/v1/system/version` and `/api/v1/system/verification-agent` never change, because installed agents update themselves through them.
  - A running agent calls the agent API of its own release until its next update check. Agent operations therefore ordinarily stay compatible with the previous release.
  - An explicitly approved proposal may break an agent request shape while preserving discovery and downloads. An old agent may then become stale until it updates.

## Long-running work

Backups, restores and periodic jobs outlive any single request. They follow one set of rules about starting, stopping and observing work.

- **Background jobs** share a runner, and each run of a job is a pass.
  - The runner puts `job_name` and `job_id` into the pass's context. It never overlaps two passes of one job.
  - A job can receive a wake signal to run before its next interval. A buffered signal received during a pass schedules another pass after it finishes.
  - A failed or panicked pass is logged, and the next pass still runs on schedule.
  - A runner has one lifecycle owner and cannot be started twice.
  - Health reads use copied [job snapshots](glossary.md#code) and remain available while a pass blocks.
- **Instance health** is the public `/api/v1/system/health` operation (spec `instance-health`). Raw errors stay in logs. `/system/version` and agent downloads do not depend on it. Helm probes target `/system/version`.
- **Permitted pass duration** is a monitoring budget that cancels nothing and changes no schedule, as the [glossary](glossary.md#code) defines.
- **Supervision** ties the HTTP server and module work to one shutdown lifecycle. It drains them before their dependencies close.
- **External tools** (`pg_dump`, `pg_basebackup`, `pg_receivewal`, `mysqldump` and others) run through `lib/process`. Each invocation owns its workers from startup through output delivery.
  - The one exception is the verification agent's detached daemon start, because the daemon must outlive the command that starts it.
  - Linux gives each tool a process group. Cancellation stops the group immediately for logical operations. Physical backups and WAL receivers get an interrupt and up to ten seconds to exit. Before returning, the launcher sends a final forced stop to the group and reaps the main tool. Workers can still be exiting. If the backend dies abruptly, Linux kills the directly launched tool.
  - A WAL receiver also waits for its group to disappear before a replacement can start. If Linux cannot confirm this, restart and shutdown can wait indefinitely. The receiver logs probe errors and keeps checking.
  - On Windows the launcher assigns the suspended tool to a private Job Object before it can create workers. Cancellation terminates the job. The launcher waits for the job to empty before returning. If the backend dies, closing its last job handle stops the entire tree.
  - After a tool exits, the idle limits for captured stdout and stderr start together. Only waiting for more bytes counts against a stream's limit. A slow destination can finish accepting all output. A silent worker holding a pipe open past the limit causes the launcher to stop the remaining workers.
- **Remote commands** run in an SSH session through `lib/sshexec`, and SFTP reads in an SFTP session through `lib/sftpsession`. Either session closes when the operation's context ends, and keepalive closes it when the network goes silent. The SQLite reader on the other side exits as soon as its stdin ends, so a cancelled or cut backup releases the user's database at once.
- **File scans** run in a goroutine group of the `databases` module and live only in memory. A scan ends when it is cancelled, after 30 minutes, when its user starts another or at shutdown, and a finished scan is dropped 10 minutes later on the next access, so no periodic job cleans them up.
- **Goroutines** start only through `lib` helpers. The helpers tie them to a context and recover a panic into an error. A bare `go` statement exists only inside `lib` and in tests.
- **Cancellation.** A running backup, restore or verification is registered under its ID, and a cancel request ends its context.
- **TimescaleDB restore cleanup** finishes before the result is recorded and the target tunnel closes.
  - It has its own limit within the shared shutdown budget (spec `restores`).
  - An archive failure remains the restore's cause of failure even if cancellation, timeout or shutdown follows.
- **Shutdown.** SIGTERM or SIGINT cancels the root context, and then:
  - the HTTP server stops accepting connections and waits for started requests;
  - the runner starts no new passes;
  - interrupted backups and restores end with the status `FAILED` and the reason that Databasus was stopping, and the deletion worker gets their files;
  - WAL streamers stop and keep their replication slots, so the next start resumes them;
  - the process flushes the logs and exits before the embedded PostgreSQL stops (spec `container-shutdown`).

  A second signal during the shutdown has no effect (spec `application-shutdown`). Work still marked in progress at the next start is failed the same way.

- **Time** that drives behavior comes from a clock in `Deps`. SQL receives the current time as a parameter and never calls `now()`.

## Backup data flow

Backup and restore data streams in bounded chunks with backpressure. The producer cannot run ahead of the consumer by more than a small window. A producer is, for example, a dump tool, `pg_basebackup` or a storage download. Memory per operation therefore does not depend on the database size, and a slow storage only slows the backup.

Local storage streams directly into the final file in the selected folder. A mounted backup volume needs space for one copy, and a destination on the host still uses host space. A growing or closed file can be visible before publication. Databasus uses only committed copies for downloads, restores and secondary copies.

Three operations also need local working space:

- A PostgreSQL restore needs a temporary archive when the request specifies more than one CPU core, excludes extensions or skips user mappings. On Windows, target clients 12 and 13 also require a file because they misread binary archives on stdin. Databasus checks free space before starting the restore. A four-core TimescaleDB request still needs the file even though `pg_restore` runs a single job.
- `pg_receivewal` writes WAL segments into a local queue before they are uploaded.
- A Databasus backup is staged once as an encrypted file and then delivered to each destination, as [Databasus backups and recovery](#databasus-backups-and-recovery) explains.

Backups are encrypted per file. The key for each file is derived from the master key and the file's ID with PBKDF2-SHA256. Data is encrypted with AES-GCM in chunks.

## Stored files

Every byte written to storage belongs to a pending deletion or a published copy. Backup code therefore never calls a storage provider directly. Every write and delete goes through the file store of `storages`, and every read goes through its storage reader.

- A write records a pending deletion before the first byte leaves, and returns a write receipt. A pending deletion is a record that the file must be deleted unless something keeps it. The transaction that publishes the backup spends the receipt and so keeps the file.
- Local storage creates the final file exclusively, then registers it before reading the stream. A collision never authorizes deletion. If registration fails, the writer closes and tries to remove its empty file. A crash or failed removal in that interval can leave an empty file. Cleanup cannot distinguish it from a pre-existing file, so it leaves it alone.
- Physical primary writes and secondary copies validate their selection during local registration. Physical primary writes also check the history generation. The locks end before streaming. Publication repeats the checks.
- Any other outcome after registration leaves the pending deletion in place, and the deletion worker removes the file. That covers a provider error, a crash, a rolled-back publication and a cancellation.
- A terminal failure asks for the deletion in the same transaction that records the failure.
- A committed deletion request wakes the deletion worker immediately.
  - Full batches schedule another pass.
  - A finished write wakes cleanup again, so files protected during the write can be removed.
  - The periodic pass remains available for retries and recovery after a restart.
- Startup clears the instance temporary folder, including staged archives from older installations. It logs failures, continues with other entries and retries leftovers on the next startup. During normal operation restores may use that folder. The worker only removes local targets in the selected destination.
- Every write attempt gets its own object name. A retry that reused a name would address an object a pending deletion already owns.
- A provider's delete removes every object it derives from the name, such as chunk objects, part manifests and incomplete multipart uploads. Only a confirmed absence counts as success.

An S3 write records its original destination with the pending deletion before sending data. Explicit protection requires a verified deadline for each object. The store advances the file deadline after each verification, including during writes that later fail. Publication checks the receipt against that file and generation in the catalog transaction. For unpublished S3 files, cleanup takes existing write registrations only. A planned name can belong to a write that never started. Cleanup waits for the recorded deadline, checks provider protection again and keeps the binding until confirmed removal or explicit abandonment. Changing credentials at the same destination permits cleanup to continue. A different destination cannot establish absence.

After an upgrade, inspect pending S3 deletions and their last errors in `storages_pending_file_deletions`. Join its `id` to `storages_file_cleanup_checkpoints.deletion_id`. An interrupted key deletion or a recorded requirement to check versions can survive the upgrade. Restore listing access at the original destination and let the worker retry. A confirmed never-versioned bucket can resume after a definitive refusal without version history.

If the service cannot list versions, independently check the original bucket for the exact key, its `.parts` manifest, numbered chunks, hidden versions, delete markers and unfinished uploads using the provider's administrative tools. An empty current listing alone proves too little. Keep unresolved work pending and never clear checkpoint flags manually. Explicit abandonment during storage removal gives up automatic cleanup and can leave data behind.

### Backup copies

A backup config of either method holds an ordered list of storages. New data is written into the first one, the primary storage. For a logical backup that is the dump. For a physical backup it is every [physical backup artifact](glossary.md#product): a FULL or INCR with its manifest, a WAL segment or a timeline history file. The transaction that publishes the data there also plans a copy in every other storage of the list, and adding a storage plans a copy of every stored backup and artifact in it. Specs `backup-copies` and `physical-backup-copies` hold the product rules.

- **Copy after the write, not during it.** Writing the dump into every storage at once would let the slowest storage hold the source's snapshot open, and one bad storage would decide the backup's outcome. Staging the dump on disk first is ruled out by [Backup data flow](#backup-data-flow). The cost is a second read of each file from a storage that already holds it.
- **WAL is copied after its commit too.** Uploading each segment from the local WAL queue into every storage would keep it in the queue until the slowest storage took it. An unavailable secondary storage would then fill the queue and pause WAL reception. The source would retain WAL in its replication slot until the slot had to be rebuilt with a forced FULL, and a failed copy would break the primary chain. A segment therefore leaves the queue once the primary storage holds it. The cost is that copies lag behind, which the Monitoring tab shows as the latest moment each storage alone can restore.
- **The copy jobs stream.** `backups_logical_copy_delivery` and `backups_physical_copy_delivery` read from the first stored copy in list order through the storage reader. A source that does not open passes the attempt to the next stored copy. They write the same bytes through the file store, so the encryption header and the key stay the backup's own.
  - A target storage receives at most one logical copy at a time. Beside it, it receives at most one physical FULL or INCR copy and three WAL or history copies, across all databases. Separate slots keep an hours-long FULL copy from holding back WAL.
  - A failed attempt is retried with growing backoff, without a limit, while the storage stays in the list. A physical target whose last write failed gets one attempt at a time, and its first success makes its waiting copies due at once.
- **A copy publishes like a backup.** The attempt's write receipt is spent in a transaction that checks the attempt is current and that the copy's selection still exists. A selection is the row of the config's list; removing a storage deletes it, and adding the storage back creates a new one. A copy whose storage left the list therefore never becomes stored there, and its file stays with the deletion queue.
- **Physical writes into the primary storage are fenced by selection and history generation.** A physical backup, the WAL streamer and a history upload capture the selection they write under and the config's [history generation](glossary.md#product) when they start. They publish only while that selection still exists and the generation is unchanged.
  - Reordering the list keeps every selection, so it cancels nothing. A FULL writing into the former primary storage finishes and publishes there, and its copy in the new primary storage is planned like any other.
  - Removing the storage, clearing the list or resetting the physical history makes such work stale.
  - A WAL commit the fence refuses keeps its local segment and releases its claim. The streamer of the current primary storage then uploads the segment, so a change of the primary storage loses no WAL.
- **A storage that stops accepting writes raises an incident.** Every storage of the list must work, and if one does not, the user must know. A [storage write incident](glossary.md#product) covers one database and one storage of its list. Spec `storage-write-incidents` holds the product rules.
  - A failed write is a failed backup copy, or for a physical config a failed WAL segment or history upload into its storage.
  - An attempt that was cancelled or fenced out does not count, and neither does a copy whose source failed to open or broke off mid-transfer. An unavailable source raises its own incident from its own writes.
  - A failed dump, FULL or INCR does not count either, because its failed-backup notification already names the storage. One event never sends two notifications.
  - `backups_storage_write_incidents` notifies once 15 minutes have passed since the first failure without a successful write since, even if no attempt followed. It repeats the notification once a day. A short outage is common in networks and clouds, and within 15 minutes the copy job retries several times while the local WAL queue absorbs the delay.
  - Notifications go out under the existing `BACKUP_FAILED` trigger, which configs enable by default. The first successful write closes the incident and sends a recovery notification if the incident was notified.
  - The incident state lives in the internal database rather than in memory, so a restart neither repeats a notification nor forgets when the failure began. Its row belongs to the selection, so removing the storage from the list or clearing the list closes the incident without a notification.
- **No automatic failover.** When the primary storage is unavailable, writes do not move to another storage. WAL reception and backups behave as they would with that storage alone, and the incident tells the user. The user recovers by putting another storage first or removing the unavailable one. Automatic switching would leave the storages with different sets of WAL and backups and need a second source of truth about which storage is primary.
- **One process.** Databasus runs as one instance, so attempts are fenced by their attempt number instead of a time lease, and every running copy of either method returns to pending at startup.

### Storage switches

A storage switch changes the list of a backup config. The new list takes effect immediately, and the files of removed storages are cleaned up afterwards. Specs `backup-storage-assignment`, `physical-backup-copies` and `storage-file-cleanup` hold the product rules and limits. The glossary defines the [cleanup queue and scope](glossary.md#code). The following rules keep concurrent writes and cleanup consistent.

- **Protect running writes.** A write holds a session advisory lock for its storage and file name. An advisory lock is a PostgreSQL lock whose meaning the application defines. The write holds it from before pending registration through provider completion and receipt preparation.
  - Uploads share one reserved connection per active file store.
  - Deletion attempts try the matching transaction lock and skip protected files.
  - Cancellation keeps protection until the write returns.
  - Session failure cancels writers and rejects receipts.
  - Process death releases locks but leaves durable deletion obligations.
- **A switch commits in one transaction:**
  - the target config;
  - the workspace transfer and notifier changes;
  - the removal of the copies in the storages that left the list, and of every completed backup or physical backup artifact left without another stored copy;
  - for a physical config, the removal of every INCR built on a removed backup;
  - the copies planned in added storages;
  - scoped file-deletion requests.
- **Authorize the current state.** Config saves re-read and authorize the database under database and config locks. The workspace read there decides storage ownership and acceptance scope. Concurrent transfers therefore cannot leave a stale decision.
- **Keep one queue.** `storages` owns durable deletion obligations until confirmed absence or explicit storage removal.
  - Attribution survives removal of the database or workspace.
  - Duplicate requests retain their original scope.
  - A valid lease protects each attempt.
  - Counts measure started deletions, not row reservations. Consumers read current counts in batches instead of copying cleanup state.
- **Delete storage explicitly.**
  - Ordinary removal refuses outstanding queue entries, including registered uploads. Live references take priority. If storage or workspace removal wins before registration, the local writer cannot start streaming.
  - Explicit abandonment deletes the storage and its queue entries atomically and records a bounded audit snapshot.
  - Neither path contacts the provider.
  - Workspace removal applies the ordinary guard to every storage. On a refusal, it rolls back the whole deletion.
- **WAL stays consistent after cleanup.** Removing a storage deletes only the physical backup artifacts left without a stored copy, together with the INCRs built on a removed backup. A WAL segment that loses its last copy leaves a WAL gap, which the removal impact names before the save. WAL and timeline history that keep a stored copy stay, even when only a removed chain needed them. Retention removes WAL and history that no retained backup needs, under its own rules, so a removal does not repeat WAL ownership. A history file that loses its last copy is published again, as [Physical backups](#physical-backups) describes.
- **Protect running restore streams.** A removal that deletes physical copies is refused with 409 `in_use` while a restore set of the database downloads. The stream selects its restore set from the catalog when it starts, so it would otherwise read files the removal deletes. A running backup or WAL streamer does not block the removal: it stops once the save commits. The WAL streamer writes into the primary storage constantly, so refusing the removal while a write runs would make the primary storage of a streaming database impossible to remove.
- **Reject publication into replaced storage.** Physical work validates the selection and history generation it captured in the publishing transaction, as [Backup copies](#backup-copies) describes. This check includes receipt consumption and reuse of existing files. Cleanup must still identify unfinished writes after a config is cleared.
  - After-commit cancellation drains old work while retaining its busy reservation.
  - Separate WAL claim identities prevent an old exit or heartbeat from affecting a new owner.
- **Lock order.** Scheduling and physical config changes acquire the physical-history lock before database and config locks. Publication takes database and config locks without waiting for the physical-history lock.

## Physical backups

Physical backups copy a PostgreSQL cluster's files, using the native PostgreSQL 17 stack:

- `pg_basebackup` for full backups;
- `pg_basebackup --incremental` against the parent's manifest for incremental ones;
- `pg_receivewal` for the WAL stream;
- `pg_combinebackup` on restore.

PostgreSQL owns the backup format and the block-level incrementals. Product rules follow from this choice:

- PostgreSQL 17 and later only;
- WAL summarization required for incrementals;
- no custom tablespaces;
- only completed WAL segments uploaded.

The specs under `openspec/specs/physical-backups` state them.

- **Stream one archive.** The base backup streams a tar archive, including its WAL, straight into storage. A per-backup replication slot retains the WAL until the backup ends.
- **Compress on the source.** Server-side compression reduces traffic over the source link. Client-side compression and local staging cannot do that.
- **Codec fallback.** Without zstd on the source, the codec falls back to gzip and then to none. Every backup tries zstd first.
- **Manifest.** With server compression, `pg_basebackup` cannot embed `backup_manifest`. Databasus therefore rebuilds it from the tar stream. It stores the manifest as an encrypted sidecar file, a separate file next to the backup, for `--incremental`.
  - Speaking the replication protocol directly would avoid the rebuild, but we would then maintain our own `pg_basebackup`.
- **Coordinate status and files.**
  - One lifecycle owner commits each transition with its file obligations.
  - Completion records database success before updating the backup. This preserves the database-before-backup lock order.
  - Cancellation and deletion commit before the process stops. The database remains busy until its old run ends.
- **An artifact is available while one copy is stored.** The catalog keeps two rules after every commit. Every committed artifact has at least one stored copy. While the list is not empty, every committed artifact has a copy row, in any status, in every storage of the list. Publication creates the primary copy and plans the others together, adding a storage plans its copies in the same save, and removing a storage deletes the artifacts left without a stored copy in the same transaction. The timeline line, restore sets, WAL gaps, PITR coverage, retention and the Monitoring verdict therefore read committed rows without a storage filter. A filter repeated in every query would let one missed query build a restore set with an unavailable artifact.
  - Restore and the INCR's parent-manifest read take each artifact from its first stored copy in list order, then from stored copies outside the list. They move to the next copy when a storage does not open, as long as no byte of the artifact has been sent.
  - Per-storage restorability applies the same reachability to the copies stored in one storage, where a segment without a copy there ends the range like a gap.
- **Reset the history only when no chain remains.** Adding, removing or reordering storages keeps the history while a chain stays available. The history generation grows only on a physical history reset: when a list change leaves no chain to continue, or when a list is assigned after clearing while artifacts are stored. While the list is empty no WAL is archived, so the stored history cannot continue across that gap.
  - A reset stops running backups and the WAL streamer after commit and deletes the local WAL queue, whose segments belong to the old history.
  - An INCR continues only a chain whose FULL started under the current generation. A promotion leaves the generation unchanged.
  - When backups are enabled, the reset records a pending backup request for a FULL.
- **Reserve each database once.** Full and incremental backups share one table, with restrictive references to their parent and root full backup. A unique constraint permits only one in-progress backup per database. That row reserves the database.
- **Scheduling and cleanup agree on chain state.** Idle scheduling avoids transactions and unnecessary chain reads. Dispatch rechecks the decision under the history lock shared with orphan WAL cleanup. A backup therefore cannot start against history being removed.
- **Separate periodic scheduling from requests** (spec `physical-backups/background-load`).
  - The full scheduler evaluates enabled configs with a fixed query count.
  - The request job reads only pending requests, so manual starts stay fast.
  - Polling committed configs avoids depending on every request writer to send a wake-up signal.
- **Separate reported health from live control.** API health comes from stored WAL samples and persisted source identity refusals. The streamer's live tracking sends notifications and controls receiver pauses, slot rebuilding and WAL rotation.
- **Verify the session that supplies WAL.** The physical engine checks the saved cluster identity on each connection that receives WAL or mutates a WAL slot.
  - A separate preflight check leaves a routing race between connections.
  - Session handoff preserves upstream TLS. It leaves WAL writing and timeline handling to PostgreSQL's client.
  - The backups module owns retries and persisted identity refusals. A refusal remains unresolved until verified streaming resumes or Databasus adopts the cluster behind the address as a new source cluster.
- **Source clusters follow a new major.** Every backup, WAL segment and history file belongs to a [source cluster](glossary.md#product). When a WAL session, a backup preflight or the recheck after a failed stream reaches a cluster whose system identifier and major both differ from the current source cluster's, and physical backups support that major, Databasus adopts it.
  - Adoption closes the current source cluster, opens the new one, saves the new identity through the trusted write of the `databases` module with an audit event, and requests a FULL in one transaction. It notifies after the commit.
  - A cluster of the same major, or of an unsupported one, stays a refusal. An equal major does not show an upgrade, and an unsupported major cannot be backed up.
  - WAL numbering restarts after `pg_upgrade`, so WAL ranges, restore sets, retention and the INCREMENTAL decision read inside one source cluster. A restore runs on the major of the set's source cluster.
  - The local WAL queue names its source cluster, and a new session archives the previous cluster's completed segments into that cluster before its receiver starts. `pg_receivewal` then never resumes from the previous cluster's position.
- **Timeline history.** A timeline history file records where a timeline created by a promotion forked from its parent. One publisher acquires history with identity verification on the same replication session.
  - It needs replication privileges and a temporary WAL sender, not server-file access.
  - Acquisition and cleanup are bounded.
  - Publication validates history while preserving the source bytes. It retains local work until it succeeds.
  - It follows the same write-receipt rules and the same selection and history-generation fence as other archived files.
  - A history file that lost its last stored copy, for example through a storage removal, is published again. On each reconcile pass the WAL stream manager publishes the history of every timeline above 1 that has WAL or backups but no history row, reading it from the source into the current primary storage. If the source no longer knows the timeline, the WAL above it stays protected as awaiting history and the line stops at that fork point.
  - The catalog records each history's parent timeline and fork point. Restore, retention and the INCREMENTAL decision follow the same timeline line. They compute it from catalog rows instead of downloading and parsing history files on every request.
  - A later history for the same timeline with a different fork point marks the row conflicting. The line never crosses that fork point, because the archived WAL could then belong to either branch.
- **Restore.** The user restores from a downloaded restore set with the recovery script Databasus serves.
  - A chain replays along its timeline line. First comes its FULL's timeline up to the fork point. Then comes each promoted timeline whose history is published, in whichever storage of the list holds it.
  - The fork point is crossed only through published history. A missing, conflicting or foreign history therefore stops the line, and targets beyond it are unreachable.
  - Restore tokens, downloads, coverage and WAL retention share that line.
  - A valid FULL remains completed. Explicit backup recovery needs no separate history, because the backup includes its own WAL.
  - PITR (point-in-time recovery) time bounds use complete source transaction timestamps from the archived WAL on the line. WAL receipt time measures archiving, because delayed ingestion cannot establish which source transactions can be recovered.
  - WAL without transaction evidence does not extend that time bound. Neither does WAL the former primary wrote past a fork point, because the promoted timeline never contained it. [Patroni guidance](postgresql-patroni.md) explains recovery around a promotion.

## Databasus backups and recovery

A Databasus backup protects the instance itself: accounts, settings, encrypted credentials and the backup catalog. A Databasus recovery puts that state on a new or replaced server.

- The `instancebackups` module owns both.
- `users` keeps the root admin designation and identity proofs.
- `storages` keeps provider settings and file access.
- `internal/app` composes startup recovery and in-process publication around them.

The specs `databasus-backups`, `databasus-recovery`, `databasus-backup-alerts` and `master-key-export` define the product rules and limits.

### Producing and delivering a Databasus backup

- **Produce once, deliver independently.** One dump is encrypted into a single file on the data volume. Each destination then receives that file with its own retries and outcome.
  - A broken storage therefore cannot fail the dump or the other copies, and a retry does not rerun the dump.
  - This is the one exception to disk-free backup streaming. The staged file holds encrypted bytes only.
  - S3 receives the known encrypted size so it can store archives up to 5 GiB as one directly downloadable object. Larger archives use numbered objects and a manifest.
- **Destinations reference storages.** A destination is an existing workspace storage, not a copy of its settings, so workspace editors keep their ordinary rights over it.
  - Every-storage mode, the default, makes every storage of every workspace a destination except the excluded ones. Manual mode uses the selection instead. Destinations are computed, so a storage anyone creates is backed up without a step by root admin.
  - Each destination keeps a delivery state, created when Databasus first sees it as a destination. The state carries the deadline and the generation that rejects a late upload after the storage left the destinations and came back.
  - A storage deletion that would remove the last destination is refused. Any other destination is deleted like an ordinary storage, and its archives stay in the storage. The deletion, the settings, the publication of a copy and the reconciliation of destinations lock storages first, then the settings, then delivery states and copies, so they never deadlock.
- **Alert threshold.** An incident opens only when at most a third of the healthy and overdue destinations hold a fresh copy. A failed attempt waits for its deadline, since a retry or the next run may still fix it. The public instance status reports the same incident.
- **Self-contained file.** The encrypted file authenticates its source release, its schema identity and its own end. A cut or extended file is therefore refused, and no sidecar is needed. The file never contains the master key.
- **Alerts outside workspace notifiers.** An incident goes to root admin through the instance mail server, independently of any workspace. An overdue deadline is fixed at the first missed occurrence, so a frequent schedule cannot postpone the report.
- **Master-key export.** The master key decrypts every stored secret and backup file. It therefore leaves the server only through a root-only export and a short-lived single-use download token.
  - When the instance requires a second factor, the export also needs a code. If root admin has an authenticator app, the code comes from that app or is a recovery code. Otherwise it is an emailed code.
  - Without the requirement, root admin's session is enough.
  - The key counts as saved only after root admin confirms it in a separate step. The server cannot see whether a copy or a download was kept.
  - Neither the key nor the code is logged.
  - The `api-design` skill holds the contract exception.

### Recovery

- **Exact release.** A recovery never runs migrations. It therefore accepts only an archive made by the running release with a matching schema identity. A file name or label outside the encrypted file proves nothing.
- **Startup recovery** runs from a mounted archive and key before any module touches the database. It runs only on a target that holds nothing beyond what automatic initialization creates. A refusal changes nothing and stops the server, so the owner cannot mistake the unchanged installation for a recovered one.
- **UI import** replaces an installation that holds user state. Instead of the content check, it therefore requires:
  - root admin's current session;
  - an explicit replacement confirmation;
  - the same code as the master-key export, while a second factor is required.

  The server drains the application, publishes the recovered state and builds a new application in the same process. It does not rely on a container restart policy.
- **Console commands.** Run commands that open the internal database outside Databasus recovery. PostgreSQL switches the internal database names in one transaction. If it refuses the switch, the original internal database and master key stay in place.
- **Recovery files.** Keep recovery state (`instance-recovery`) and the live master key (`secret.key`) on one local volume that enforces private access and supports atomic rename between those paths. A separate mount can block key installation after the internal database switches. If installation fails, the server refuses requests and keeps the staged key for the next start. Save the original master key separately if you need it after recovery.
- **State outside the snapshot.** The recovery journal survives internal database replacement on the data volume. The server uses one mutex for journal reads and updates so each reader closes the file before replacement. After a crash, the server can resume publication from the journal. It also remembers consumed startup archives, so an archive left configured is not imported again.
- **Recovered instance.** A recovered instance runs its schedules, notifications and storage writes from its first start, with no confirmation step.
  - The old installation must therefore be stopped before the recovery. Two installations running at once write to the same storages and databases.
  - Publication marks the internal database with the recovery that produced it, so a resumed publication recognizes its own staged database.
  - The lost server's unfinished work ends as interrupted. Its sessions and tokens are revoked, and its pending file deletions are dropped. The Databasus backups section names the dropped deletions.
  - Recovered storages are used as they were, local ones included. The Databasus backup does not restore a local storage's folder, so the owner restores or remounts it on the new host. Until then, a local storage without a sub-path fails its writes with the data folder's own error. A local storage with a sub-path recreates its folder on the next write, so its backups land on the Databasus disk until the owner mounts or restores the volume at that folder.

## Verification agent

The verification agent is a CLI worker on a machine the user provides. It proves that backups restore. It sends capacity heartbeats, claims verifications, restores each backup into a disposable PostgreSQL container through the Docker or Podman API and reports the result. It has no HTTP server and no database schema.

- **Distribution.** The agent ships inside the Databasus image and is downloaded from `/api/v1/system/verification-agent`. Both binaries are built from one commit, so after self-update the agent shares the backend's contract and engine code. Before that update, its requests may be rejected.
- **New work** goes only to an agent with [assignment eligibility](glossary.md#product) (spec `backup-verification`).
  - The verification service checks it after authentication and request validation, before locking any pending row.
  - An ineligible agent gets the empty `204` of `claimVerification`, and the verification stays pending for another agent.
- **Logical verification** skips ownership and grants. When the archive listing shows a row-level security (RLS) policy or an instruction to enable RLS, the agent skips both and all object comments in the disposable database. A successful check then says nothing about those policies, their roles or the comments. The backup retains them for ordinary restores. Missing roles required by data can still cause verification to fail.
- **Physical verification** restores a physical database the way a user restores it: with the same restore set and the same recovery script. The set is the latest restorable moment, a chosen backup with its chain, or the end of a chosen WAL range. The server fixes the set when the agent starts reading it and records the WAL position the restore must reach. The agent starts the cluster under its own rules and reports the position it reached, and the server compares the two. Only an agent that reports it can verify physical backups claims such work.
- **Restore containers have no network.** A restore runs code from the backup as the database superuser, so the container gets only its loopback and publishes no port. It cannot reach the agent host, its local network or a cloud metadata endpoint. The agent reaches the restored database only through commands it runs inside the container, such as `pg_restore` and `psql`, over the Docker Engine API.
- **Heartbeats and claims run independently.** A first claim may therefore find no accepted heartbeat yet, and it retries on its next poll.
- **An agent whose eligibility has expired** stays listed, so an administrator can find and repair it. Work already running continues until the scheduler's stale-run pass requeues or fails it.
- **Failure diagnostics.**
  - Agent and server both redact diagnostics before storage or delivery.
  - SQL bodies and row values are excluded, because they can imitate diagnostic prefixes.
  - The final diagnostic belongs atomically to the failed attempt and its verified owner. Other outcomes clear it.
  - Detail reads require authorization, while lists and notifications expose only a short summary.
  - [Backup verification](../openspec/specs/backup-verification/spec.md) defines the payload bounds and outcome rules. [Shared redaction](#logs) applies as well.
- **Updates.** The agent periodically checks the server version and atomically replaces its executable. Its account therefore needs write access to the executable's directory. The upgrade test exercises the [manual recovery procedure](testing.md#manual-agent-recovery) for a failed replacement.

## Configuration

The backend chooses the installation mode from the process environment before reading any file. Docker sets `DATABASUS_INSTALLATION=docker`. In Docker, only nonempty process values take priority over the optional `.env` file. If `DATABASE_DSN` is empty or absent in both sources, the backend uses the connection string published by the startup script.

The backend derives the installation type from the running mode, binary architecture and the process variable `DATABASUS_INSTALLATION_METHOD`. Files read by the backend cannot set this marker. The frontend displays the type returned by the API. Telemetry uses the same value independently of browser sessions.

An empty or absent selector opens Desktop in production mode. The launcher owns the local PostgreSQL cluster and writes two ports and a password to `desktop.json`. The backend and console commands share the same private profile. It defaults to `%LOCALAPPDATA%\Databasus` on Windows and `$XDG_DATA_HOME/databasus` on Linux (falling back to `$HOME/.local/share/databasus`). Use `--desktop-profile <directory>` to select another installation. Application resources live beside the resolved executable, so an update preserves the profile.

On Linux, the launcher prepares the profile, `browser/` and `logs/` with mode `0700`. It rejects redirected or shared storage and requires private settings files (`0600`, one link). It preserves the [optional telemetry file](../backend/README.md#installation-mode) without reading it. The launcher uses `/usr/bin/flock` on the directory descriptor to hold the [Desktop profile lock](glossary.md) while removing stale `desktop.json.tmp` files and preparing settings.

A fresh profile gets a random PostgreSQL password and two free ports on `127.0.0.1` in the range 47300–47499. The launcher accepts exactly three UTF-8 JSON fields, each once. `backendPort` and `postgresPort` are distinct integers from 1 through 65535. `postgresPassword` is a nonempty string without NUL. Invalid settings stop preparation and remain untouched.

The launcher tests ports by binding locally. It keeps free saved ports and the password. Only after the caller confirms that switching is safe may it publish new settings by renaming the temporary file over `desktop.json`. A probe releases the port, so service startup must still handle a bind conflict.

Besides the installation marker, Desktop accepts only `APP_VERSION` and the anonymous telemetry opt-out from the application environment. It also honors `IS_DISABLE_ANONYMOUS_TELEMETRY=true` in the profile’s optional `.env`. An unreadable or malformed file or an invalid opt-out value in either source disables reporting and produces a warning without the input values. This exception lets the backend start without sending unwanted reports. Docker still rejects invalid settings.

- `app` loads the selected settings once at startup through `lib/config`.
- When a required setting is missing or fails validation, `app` refuses to start with a message that names it.
- Each module receives only the values it needs through `Deps`.
- Paths inside the data volume, such as backups, temp files and the master key, are derived from one data directory.

## Logs

The backend logs through `log/slog` from `lib/logging`. Every record can be traced to its request or job.

- **Sinks.** Every record goes to stdout and to a rotating JSON file in the data volume. The file is the forensic copy that survives a lost database, so audit events go to it too.
- **OTLP.** An optional OpenTelemetry collector gets the records too, because OTLP is the one protocol every log backend speaks. When the collector is down, its records are dropped and requests keep running.
- **Request IDs.** The first middleware gives every request a fresh `request_id`, returned as `X-Request-Id`. An incoming `X-Request-Id` is ignored, so a client cannot stitch its actions into another trace.
- **Context.** `request_id`, `job_name`, `job_id` and entity IDs added with `logging.With` travel in the context. The log handler adds them to every record.
- **Format.** Messages and keys follow [the backend logging rules](../backend/AGENTS.md#logging).
- **Masking.** Before any sink sees a record, the log handler masks three things:
  - email addresses;
  - attributes whose names mark a secret (password, token, secret, key, authorization, cookie);
  - known secret patterns inside messages.

  Audit records identify the author by user ID, so the file keeps its forensic value.

## Frontend

The frontend is a single-page application (SPA) that the backend serves as static files. It is organized in the layers `app -> pages -> widgets -> features -> entities -> shared`.

Dependencies point only downward. A slice is a folder on a layer that owns one business area, such as one page or one entity. Slices on one layer do not import one another. `app` and `shared` contain segments that may depend on each other.

As a result, the owner of a screen or a reusable interaction is visible from its directory. Domain changes do not spread through hidden cross-imports.

The [FSD skill](../.agents/skills/feature-sliced-design/SKILL.md) gives the placement methodology and its pinned upstream source. The boundaries below take precedence over the upstream alternatives.

### Where code lives

- **Start in the page.** A screen owns its local UI, requests, state and validation.
  - Extract a feature for an independently reusable interaction.
  - Extract an entity for a domain model with real consumers.
  - Similar-looking code alone is no reason for a new boundary.
- **Compose in app.** App owns providers, navigation and the choice of screen. A reusable shell in widgets receives children or slots and does not import pages. Tabs and URLs stay stable when responsibilities move between layers.
- **Use each slice's public API.** External consumers import its `index.ts`, including for types and dynamic imports.
  - A barrel cannot authorize an otherwise forbidden dependency.
  - Inside a slice, code imports its own modules directly.
  - Shared libraries and test infrastructure may expose focused entry points without a single shared-layer barrel.
- **Keep domain operations with their owner.** A domain API facade keeps its URLs, filters, request bodies and product policy in an entity, feature or page.
  - Shared API holds transport, generated types, response normalization and the query client defaults.
  - Domain-independent cursor traversal may be shared.
- **An alias of a generated schema names a domain concept.** Keep aliases with their owner, and keep tiny shape aliases with the unit they describe.
- **File layout.** Every script module sits in a layer, apart from the [source-root exceptions](../frontend/AGENTS.md#architecture-and-skills).
  - The [import-path convention](../frontend/AGENTS.md#import-paths) uses the `@/` source-root alias, so references have one spelling regardless of the importing file's location.
  - TypeScript, Vite, Vitest, the browser-test loader and architecture checks resolve that alias consistently, including when tooling consumes source modules.
  - The spelling does not change dependency boundaries. Architecture checks also recognize relative references in their fixtures.

### Database page layout

The database page is one slice.

- Local areas group each responsibility's UI, state, requests and supporting logic.
- Technical subdirectories exist only where they hold code.
- Root UI composes the page, list and tabs. Root libraries hold logic shared across areas.
- Tests stay beside their units, with page-composition tests beside the root UI.

Local grouping creates no additional dependency boundary. Areas import each other directly, while external consumers use the page's public API. The [page directory](../frontend/src/pages/databases) shows the areas without duplicating their inventory here.

### State and effects

- **Keep state near its lifecycle.** Screens and interactions own drafts, selection and asynchronous work. App owns application lifecycle, and domain hooks stay with the domain. Shared code may own generic transport and pagination mechanics.
- **Separate server state from interaction state.**
  - TanStack Query owns ordinary reads. App composes its client, and shared API owns its defaults.
  - Reads belong to a session and visit. They honor cancellation and cannot expose a previous visit's data.
  - Explicit operations have no offline queue or automatic retry.
  - Screens retain polling, permissions, errors and reconciliation. Generic query helpers do not acquire product policy.
- **Guard completion as well as dispatch.** A request accepted by the transport can become obsolete before it finishes. Session changes, newer reads and closed editing interactions revoke its right to change UI state. Draft acknowledgement must preserve newer input.
- **Cleanup** cancels unused reads, stops polling and removes subscriptions.
  - Cancellation reaches every cursor page.
  - Parallel work either cancels unfinished siblings after a required failure, or waits for them when refusal handling needs all outcomes.
  - One observer leaving cannot cancel work still needed by another.
  - Setup after cleanup must work again.

The [API request specification](../openspec/specs/frontend-api-requests/spec.md) defines freshness, polling and cancellation behavior. [Frontend effect rules](../frontend/AGENTS.md#effects-and-rendering) describe dependencies, current-value callbacks and lint exemptions.

### Session and startup

- **Shared session state owns account transitions.** The session itself lives in a cookie the page cannot read, so the SPA keeps only the signed-in user's ID, in one snapshot with a generation. At startup, the first protected request tells whether the session is still alive: a `401` shows the sign-in screen. Only the active authentication interaction can accept sign-in. An old response or 401 cannot replace or invalidate a newer session.
- **Account transitions reset account-owned state.** Navigation, selections, confirmations and cached requests belong to the account.
  - On a session change, app cancels reads and clears query and mutation stores synchronously.
  - Other providers stay mounted, so transition feedback survives.
  - Language, theme and version-reload cooldown belong to the browser instead.
- **Startup and shell have separate owners.** App accepts essential startup data together and derives capabilities. It also owns workspace selection and version polling. The shell widget receives slots and owns viewport and drawer presentation.
- **Authentication intent stays in its tab.** Sign-in attempts are single-use. Each binds the provider callback to a validated local destination.
  - New intent, unmount or session replacement invalidates an older completion.
  - External, malformed and callback destinations are rejected.
- **Theme infrastructure stays in shared.** Semantic roles feed both library configuration and Tailwind utilities. [Frontend design](frontend-design.md) explains presentation.

[Frontend session](../openspec/specs/frontend-session/spec.md) and [navigation](../openspec/specs/frontend-navigation/spec.md) define account transitions and sign-in destinations.

### Addressed navigation

- **App owns URL navigation.** The authenticated shell stays mounted while the address chooses the workspace, section and database. Screens expose controlled selections and callbacks. Shared navigation owns path construction without resource fallback policy.
- **Addresses take precedence over preferences.** Domain pages validate resource membership against accepted, complete data, independently of search.
  - Missing or forbidden resources reconcile within the addressed workspace.
  - Transient failures retain the requested destination.
  - Stale reads cannot redirect a newer navigation.
- **History distinguishes intent from reconciliation.** Deliberate navigation pushes history, while normalization and access fallback replace it. Back and Forward revalidate addresses rather than revive stale selections.
- **Mutation selection has a lifetime.** Leaving a selected resource revokes a pending action's right to select another, even after returning. A tab change within the continuously selected database retains that right. Unmounted views show no late feedback.

[Frontend navigation](../openspec/specs/frontend-navigation/spec.md) owns path syntax, fallback destinations, tab defaults and exact history behavior.

### Editors and resource pages

- **Editors own acceptance.** They hold drafts, acknowledged baselines, persisted identity and response-acceptance rules.
  - A response may acknowledge submitted values without replacing newer input.
  - Completion selects and closes only a fully acknowledged submission.
- **Test approval belongs to the tested settings.** Any settings change invalidates approval, including a change away and back. Reusable connection forms own approval, and their containers own saving.
- **Resource pages own collection policy.**
  - Domain reads, access handling, refresh timing and mutations stay with the page.
  - Shared hooks may handle request lifetimes and local reconciliation.
  - Shared lists, selections and transfers receive content and callbacks, without resource APIs, permissions or domain editors.
  - Workspace changes recreate workspace-owned screens.
- **Database pages compose editing features.**
  - One controlled connection form serves creation, settings and restore targets.
  - Containers own their drafts, saving and navigation.
  - Entity-owned draft types distinguish these scenarios, so a restore target cannot request a stored secret.
  - Only pages compose storage and notifier editors.
  - Backup-config editors own storage-switch confirmation.
- **Background observations cannot overwrite drafts.** Cleanup counts and other live observations update independently of submitted settings. Their failures and retry actions stay with the relevant field, preserving the latest accepted state.
- **Screen tests reuse real providers** without importing app and replace only HTTP, as [testing](testing.md#frontend-tests) describes.

[Database screens](../openspec/specs/frontend-database-screens/spec.md), [database connection](../openspec/specs/frontend-database-connection/spec.md) and [storage assignment](../openspec/specs/backup-storage-assignment/spec.md) define the detailed editing and cleanup behavior.

## End-to-end suites

The root `e2e/` directory holds suites that use the application image only from outside.

- `e2e/browser` drives the image through its screens and imports nothing from `backend/` or `frontend/`. An internal rename therefore cannot break it, and a defect that exists only in the image can fail it.
- It tests a candidate built from the commit and the same `Dockerfile`. Publishing rebuilds the image with the version chosen after the checks. The published image is therefore not byte-identical to the candidate.
- `e2e/docker-storage` checks the image on the host filesystems users run.

## Automatic checks

Lint rejects dependency-boundary violations, code-convention violations and stale API generation. Frontend architecture checks have no list of tolerated findings.

Test files are checked too. Production boundary rules still allow test-only application composition and goroutines.

The [backend](../backend/AGENTS.md) and [frontend](../frontend/AGENTS.md) rules hold coding conventions and suppression requirements. See [mise tasks](../mise.toml) for commands. Check implementations and configuration live with the code they check.
