# Design

## Context

See proposal.md for the motivation and the reproduction behind it.

FerretDB 2 runs on PostgreSQL with the `documentdb` extension. The extension keeps each collection's documents in a table of the schema `documentdb_data` (`documents_<id>`, `retry_<id>`). The collection names and index definitions live in `documentdb_api_catalog.collections` and `documentdb_api_catalog.collection_indexes`. The catalog tables belong to the extension and are not registered as extension configuration, so `pg_dump` leaves their rows out. The collection tables are ordinary tables, so it dumps them. The local reproduction on `ghcr.io/ferretdb/postgres-documentdb:17-0.107.0-ferretdb-2.7.0` showed exactly that: after `pg_restore`, the documents were back while the catalog and `listCollections` were empty. A `mongodump` taken through FerretDB 2.7.0 with Databasus's own arguments, restored with Databasus's own `mongorestore` arguments, gave byte-identical documents, the same indexes and enforced uniqueness. FerretDB reports `buildInfo` version `7.0.77`, which `mapVersion` accepts as MongoDB 7 (`backend/internal/engines/mongodb/version.go:64`).

Where the current code runs the relevant checks:

- `Source.TestConnection` (`backend/internal/engines/postgresql/logical/source.go:40`) connects, detects the version and checks read privileges, row-level security and user mappings for the scope described by `DumpCheck` (`source.go:32-36`).
- The logical provider's `connectedDatabase.TestConnection` (`backend/internal/modules/databases/internal/providers/postgresqllogical/connected_database.go:35`) calls it for the test button. The same call runs for create and update through `connectAndDetect` (`backend/internal/modules/databases/internal/userdatabase/service.go:455-478`), which turns any failure into `400 database_connection_failed` (`service.go:662`).
- `ProbeLiveness` of the same provider only calls `TestConnection` (`connected_database.go:72-74`). The health check calls `ProbeLiveness` (`backend/internal/modules/healthcheck/internal/attempts/probe_job_service.go:61`).
- A backup run opens its dump source before it opens the storage stream (`backend/internal/modules/backups/internal/pipeline/backup.go:83`). An error there fails the backup with the error's text as its fail message, discards its files and notifies (`backend/internal/modules/backups/internal/logical/backup_run_service.go:212-235`).
- The dump scope query (`backend/internal/engines/postgresql/logical/dump_scope.go:18-36`) already decides which tables a backup contains, by the schema filter and the extension-membership rules `pg_dump` follows. `isRelationExcluded` (`dump_scope.go:81`) applies the whole-table exclusions.
- Classified connection failures travel as `pgshared.ConnectionTestError` with a `ConnectionErrorCode` (`backend/internal/engines/postgresql/shared/errors.go:9-40`). The test result keeps the code as `reason` (`backend/internal/modules/databases/internal/connection/test_result.go:22-26`). The contract lists the codes in `DatabaseConnectionFailure` (`backend/api/openapi.yaml:6105-6119`).
- The form renders any classified reason as a card from `physicalConnectionErrorContent` and shows no allowed-IP hint for it (`frontend/src/features/database-connection/ui/ConnectionTestFeedback.tsx:47-81`). The code list and the content map live under the physical PostgreSQL model (`frontend/src/entities/databases/model/postgresql/physical/`).

The approach answers to `backend/AGENTS.md`, chiefly: engine code knows the database but no tables of Databasus, modules reach engines only through their packages, errors live in `errors.go`, and a `switch` covers every enum value. It answers to `frontend/AGENTS.md` for layer placement and to the root `AGENTS.md` for naming and the language rules, including the rule that user-facing copy lives only in the interface dictionaries.

## Goals / Non-Goals

**Goals:**

- One engine function decides whether a logical PostgreSQL database stores DocumentDB collections in its backup scope, and the connection test and the backup run both use it.
- The health check keeps its current result for every saved database.
- The refusal reaches the user as a translated card in the form and as a readable fail message on a backup, neither naming internal tools.

**Non-Goals:**

- Detecting DocumentDB by anything other than the installed extension and its collection tables, such as the FerretDB gateway or `buildInfo`.
- Changing what the health check of a logical PostgreSQL database checks apart from leaving this check out.
- Renaming the existing physical dictionary keys.

## Decisions

### One term: DocumentDB collection

The artifacts, the code, the API code and the glossary call the thing found a DocumentDB collection: a collection that the `documentdb` extension keeps in PostgreSQL, as a table of the schema `documentdb_data`. DocumentDB runs behind FerretDB or behind its own gateway, so the interface copy and the server's reason never name FerretDB. They point to the MongoDB-compatible gateway in front of the database, whichever it is. `docs/glossary.md` gains the entry.

### The check is "extension installed and at least one collection table in the backup scope"

The engine refuses the database when `pg_extension` has `documentdb` and the dump scope contains at least one table of the schema `documentdb_data` that no whole-table exclusion matches. It reuses `dumpedRelationScope` and `isRelationExcluded`, so the answer follows the same rules as the dump. A data-only exclusion still leaves the table in the backup, so it does not lift the refusal, as the spec says.

Alternatives rejected:

- Refuse whenever the extension is installed. A database whose schema filter names only the application's schemas backs up correctly, and it would be refused for nothing. A freshly installed extension without collections has nothing to lose either.
- Look for rows in `documentdb_api_catalog.collections`. That is the table the backup loses, not what it contains, and reading it needs privileges on an extension schema that the backup role may lack. The collection tables are already covered by the privilege check the test runs.
- Detect FerretDB through the server's application name or settings. These are not reliable: DocumentDB runs without FerretDB too, through its own gateway.

### The connection test runs the check before the privilege checks

`Source.TestConnection` runs the DocumentDB check right after detecting the version. A role that cannot read the collection tables would otherwise get a privilege error, and granting the privilege would only lead to this refusal. Answering with the real problem first saves the user that detour.

### `DumpCheck` gains a flag, and only the health check turns it off

`DumpCheck` gets `ShouldCheckDocumentDBCollections`. The provider's `TestConnection` sets it. `ProbeLiveness` keeps calling the engine test, but with the flag off. A saved database with DocumentDB collections therefore stays available, and liveness keeps every other check it runs today.

Alternatives rejected:

- Put the check into the provider's `TestConnection` as a second engine call. It would open a second connection and a second tunnel for every test, and the engine would no longer own the whole answer to "can this database be backed up".
- Give the engine a separate liveness method. It would duplicate the list of checks the test runs, and the two lists would drift.
- Leave liveness alone and accept the failure. Every user who saved such a database would get "database unavailable" notifications for a server that answers, which is false.

### The backup run checks when it opens the dump source

`openPostgresqlDumpSource` (`backend/internal/modules/backups/internal/pipeline/postgresql_engine.go:113`) calls a public engine method, `Source.ValidateNoDocumentDBCollections`, after opening the tunnel. The name follows `Source.ValidateNotEmbeddedTarget` (`backend/internal/engines/postgresql/logical/tunnel.go:56`), a check that returns an error only when it finds a problem. An error closes the tunnel and fails the backup before the storage stream exists, so no file is written. The method shares its query with the test.

Alternatives rejected:

- Check inside `Source.Dump`. By then the storage stream is open, and a failure would rely on the abandon path to remove a partial file.
- Check in the backups module. It would need to know about a PostgreSQL extension, which belongs to the engine.

### A new reason code, with an English message that names no tool

The engine returns `*pgshared.ConnectionTestError` with the new code `ConnErrDocumentDBCollections` = `DOCUMENTDB_COLLECTIONS` and the message "This database stores DocumentDB collections, which a PostgreSQL backup cannot restore. Add it to Databasus as MongoDB, using the address of its MongoDB-compatible gateway." The test shows the code as a translated card. The save refusal and the backup fail message show the message, because those paths carry only the server's text. The code describes what was found, not the tool that fails, so it can stay if the reason ever changes.

Alternatives rejected:

- A plain error without a code. The form could show only English server text, and the advice to add the database as MongoDB would not be translated.
- Naming `pg_dump` in the message. The user asked to keep internal tools out of what users read, and the advice does not need them.

### The frontend content map becomes PostgreSQL-wide

`ConnectionErrorCode.ts`, the content map and its test move from `entities/databases/model/postgresql/physical/` to `entities/databases/model/postgresql/`. The file becomes `postgresqlConnectionErrorContent.ts` with its test `postgresqlConnectionErrorContent.test.ts`, the map becomes `postgresqlConnectionErrorContent`, and its types `PhysicalConnectionErrorContent` and `PhysicalConnectionErrorStep` become `PostgresqlConnectionErrorContent` and `PostgresqlConnectionErrorStep`. The map is typed as a `Record` over every code, so the new code must have an entry. The existing keys under `databases.physicalConnectionErrors` stay. The new card uses `databases.logicalConnectionErrors.documentdbCollections.title` and `.summary` in all seven dictionaries.

Alternative rejected: keep the map under `physical/` and add the logical entry there. The folder would then claim a logical failure as physical, which misleads the next reader. This move is a refactoring of the code the task touches.

### Tests use FerretDB's published PostgreSQL image

Engine and module tests start `ghcr.io/ferretdb/postgres-documentdb:17-0.107.0-ferretdb-2.7.0`, pinned in the test image catalog, through a `StartDocumentDB` container helper, as `StartTimescaleDB` does for its image (`backend/internal/lib/testcontainers/timescaledb.go:11`). The image creates the extension in the database `postgres` at start, and `pg_cron` allows the extension only there. Scenarios on one server therefore share that database: they create collections in their own DocumentDB databases through `documentdb_api.insert`, and the scenario without collections uses its own server.

Alternative rejected: the Databasus verification image, which also has the extension. It is built by our release, not available as a plain test dependency, and it does not create the extension by itself.

## Risks / Trade-offs

- [A user keeps relational tables in the same database as the DocumentDB collections, with FerretDB usually `postgres`, and backs it up as a whole] → The backup is refused. The card points to MongoDB for the collections, and a schema filter that names the relational schemas lets the PostgreSQL backup through.
- [Existing databases with DocumentDB collections saved as PostgreSQL start failing their scheduled backups, with notifications, right after the upgrade] → This is intended. Their backups could not be restored, and the fail message says what to do. Retries of failed backups repeat the same failure until the user acts.
- [A save refused for DocumentDB collections carries no reason code, so the form shows the server's message inside the generic text "Could not connect to the database: ...", although the connection worked] → The form saves only after a successful test, and that test already showed the translated card, so this path is reached mainly through the API or an edit outside the connection section. Giving the save refusal a reason code would change the save problem format for every type, which is beyond this change.
- [Copying a database runs no connection test, so a copy of a refused database is saved] → Its backups fail with the same message. Copying is rare for this case, and the backup check covers it.
- [Upstream moves the collection tables out of `documentdb_data`] → The check would stop refusing. The engine test on the pinned image fails as soon as the image is bumped to such a version.
- [The test image is a third-party image] → It is pinned by digest in `backend/internal/lib/testimages/images.json`, like every other test image. The registry publishes it for both amd64 and arm64, so the catalog records both platforms and no unavailable-image entry is needed.
- [Each logical PostgreSQL backup opens one more connection for the check] → The cost is one short query before a dump that already connects several times for its size estimate.

## Migration Plan

No data migration. The new enum value ships with the frontend that understands it. Rolling back the release removes the refusal and the check.
