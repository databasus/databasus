# Proposal

## Why

Databasus learns a database's server version only when the user saves the database, and every logical backup picks its dump client by that recorded version. After a user upgrades PostgreSQL from 18 to 19, every backup fails with `pg_dump: error: aborting because of server version mismatch`, which Databasus reports as a connection or authentication error. The fix is not obvious: the user has to open the database settings and save them unchanged. A downgrade fails more quietly. The newer `pg_dump` still dumps the older server, but its archive is written in a format the older server's `pg_restore` cannot read, so the backup cannot be restored onto the server it came from.

The restore guard and backup verification share the same weakness. Neither knows which version a backup was taken from, so both use the version currently recorded for the database. Once the record changes, old backups are judged by the new version. A restore of an old backup onto its own version is refused, a new backup may be let through onto an older server, and a TimescaleDB verification can ask for an image that does not exist.

## What Changes

- At the start of every logical backup of a PostgreSQL, MySQL, MariaDB or MongoDB database, Databasus reads the server's version through the connection the backup already opens. When the version identity differs from the recorded one, in either direction, and the product serves it, Databasus records the new identity, writes a workspace audit event without an author, and dumps with the client of the live version. The first backup after an upgrade or a downgrade succeeds.
- A server whose version the product does not serve, or a server of another engine at the same address, fails the backup with the reason the connection test already gives. The recorded version stays as it was.
- Every logical backup records the version identity it was taken from. An upgrade gives every existing backup the version currently recorded for its database.
- The restore guard compares the target's version with the backup's own version for every engine, PostgreSQL included.
- A PostgreSQL backup verification restores into the major the backup was taken from, and a TimescaleDB backup into the image of its extension version for that major.
- A `pg_dump` refusal because the server is newer than the client is reported as a version mismatch, not as a connection or authentication error.

No API, schema of the HTTP contract or interface changes. The backup list does not show the new version.

## Out of scope

- Physical PostgreSQL backups. A major version change there replaces the cluster, which needs cluster generations and is the separate change `follow-physical-cluster-changes`.
- Detecting the version in scheduled health checks. Nothing reads the version between backups, and the next backup refreshes it.
- Notifying through the database's notifiers about a version change. The audit event and the database screen show it.
- SQLite, which has no server version.
- Restoring a backup onto an older server. The guard keeps refusing it.
- Showing the backup's version in the backup list or the restore form.
- Minor version changes. PostgreSQL records the major, MySQL and MariaDB record the release line, and MongoDB records the major, so a minor update changes nothing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `database-version-support`: the recorded version follows the server at every logical backup in both directions; a backup keeps the version it was taken from; the downgrade guard compares with the backup's own version and covers PostgreSQL too; an upgrade gives existing backups the version of their database; a dump refused because the server is newer than the client is reported as a version mismatch.
- `backup-verification`: a logical PostgreSQL backup is verified on the major it was taken from, including TimescaleDB backups, after the source's version changed.
- `restores`: a version comparison that cannot be made is about the backup's own recorded version, not its database's.

## Impact

- Backend: the logical backup pipeline of the `backups` module, a new trusted write of the detected version in the `databases` module, the logical PostgreSQL dump failure classification, and the logical verification planning in the `verification` module. The change answers to `AGENTS.md` and `backend/AGENTS.md`.
- Internal database: a migration adds the backup's version to logical backups and fills it from each database's recorded version.
- No frontend, website or HTTP contract changes.
