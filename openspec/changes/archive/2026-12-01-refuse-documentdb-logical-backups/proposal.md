# Proposal

## Why

FerretDB 2 keeps MongoDB-style collections in PostgreSQL through Microsoft's DocumentDB extension. Users add such a database to Databasus as PostgreSQL. Its logical backup completes, but the restored database has the documents without the catalog that names the collections and their indexes, so FerretDB sees an empty database. Issue #930 reached us as a verification failure, and a local reproduction showed the same loss on an ordinary restore. Upstream tracks the cause as documentdb/documentdb#737. The same database added to Databasus as MongoDB, through its MongoDB-compatible gateway, backs up and restores completely: documents, BSON types, indexes and unique constraints. Databasus should stop users from taking backups that cannot be restored and point them to the type that works.

## What Changes

- A connection test of a logical PostgreSQL database fails when the selected database has the DocumentDB extension and the backup would contain at least one DocumentDB collection: a collection that the DocumentDB extension keeps in a PostgreSQL table. The failure carries a new reason code. Creating or changing such a database is refused, because both run the same test.
- The connection form explains the failure: the database stores DocumentDB collections and must be added to Databasus as MongoDB through the address of its MongoDB-compatible gateway. DocumentDB runs with or without FerretDB, so the copy does not name FerretDB, and it names no internal tool. It is translated into every interface language.
- Each logical backup of such a database fails before it reads any data, with the same explanation. This covers databases saved before this change, which keep their settings until the next edit.
- The scheduled health check is unchanged. A saved database with DocumentDB collections stays available while its server answers.
- Physical PostgreSQL backups are unchanged. They copy the whole cluster, collection catalog included.
- Another database on the same server, and a backup whose schema filter or whole-table exclusions leave out every collection, pass as before.

Out of scope:

- Fixing the duplicate `cron.job` rows that make verification and restore of existing backups of such databases fail.
- Restoring the DocumentDB catalog from a PostgreSQL backup, or backing up the catalog separately.
- Allowing the backup again for a future DocumentDB version that fixes upstream issue #737.
- A refusal in restores into a PostgreSQL target that has the extension.
- Notifying users about backups taken before this change.
- Any change to MongoDB backups or to the website.

The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

## Capabilities

### New Capabilities

- `postgresql-documentdb-databases`: how Databasus treats a PostgreSQL database that stores DocumentDB collections: which checks refuse it, which ones stay unaffected, and what the user is told to do instead.

### Modified Capabilities

- `frontend-database-connection`: the connection failure explanation gains the classified DocumentDB refusal of a logical PostgreSQL database.

## Impact

- Backend: the logical PostgreSQL engine gains the DocumentDB check in its connection test and before its dump. The logical PostgreSQL database provider keeps the health check free of it.
- API: `DatabaseConnectionFailure` in `backend/api/openapi.yaml` gains the value `DOCUMENTDB_COLLECTIONS`. Generated servers, clients and frontend types are regenerated. Adding an enum value is not a breaking change for the frontend, which ships with the backend.
- Documentation: `docs/glossary.md` gains the term "DocumentDB collection".
- Frontend: the classified failure content moves from the physical PostgreSQL model to a PostgreSQL connection model shared by both variants, and gains the new card. All seven interface dictionaries get its title and summary.
- Existing databases with DocumentDB collections saved as PostgreSQL: their next scheduled backup fails with the explanation and is notified when their backup config notifies on failed backups. Editing them is refused while their backup scope still contains DocumentDB collections. They can be added again as MongoDB, or narrowed to their relational schemas.
