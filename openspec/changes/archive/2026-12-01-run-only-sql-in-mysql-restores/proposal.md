# Proposal

## Why

A MySQL or MariaDB restore feeds the stored backup file into the `mysql` or `mariadb` client, and some bundled clients act on the file's content on the Databasus host:

- The MySQL 5.7, 8.0 and 8.4 clients and every MariaDB client run client commands from the file, such as `\! <command>` and `system <command>`, which start a shell command. The MySQL 9.7 and 26 clients already refuse them.
- The MySQL 5.7 client and every MariaDB client answer `LOAD DATA LOCAL INFILE '<path>'` by sending that host file to the target server, although their `--help` lists `local-infile` as off. The MySQL 8.0 and newer clients refuse.

A backup file that was replaced in the user's own storage can therefore run commands inside the Databasus container as the `databasus` user, or copy that user's files into a server the attacker controls. That user owns the master key and the internal database, which hold the credentials of every workspace. On a default install anyone can register, create a workspace, connect their own SFTP or S3 storage and start such a restore (advisory GHSA-97fw-79v7-567r).

## What Changes

- Every MySQL and MariaDB restore runs its client in binary mode, so the client runs no client command from the file except `\C` and `DELIMITER`, which honest dumps need.
- Every MySQL and MariaDB restore turns off the client's local-file capability, so the client sends no host file to the server.
- A backup file with such content runs nothing and sends nothing from the Databasus host. The client or the server rejects the content, and the restore ends as `FAILED` with that error.
- Backups that Databasus wrote restore as before on every supported MySQL and MariaDB version.

The module rules this change answers to are the root `AGENTS.md` and `backend/AGENTS.md`.

Nothing breaks for callers, schemas, configs or APIs.

### Out of scope

- A checksum or another integrity check of a logical backup before its restore.
- MariaDB `--sandbox` and MySQL `--commands=OFF`. Binary mode turns off every client command in both engines and on every version.
- PostgreSQL and MongoDB restores. They run `pg_restore` and `mongorestore`, which have no client commands and do not upload local files.
- The client options of the dump, connection check and other non-restore runs.
- The default backup encryption, which differs between the frontend and the backend.
- The registration and workspace-creation defaults.
- The advisory's publication and its reply to the reporter.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `restores`: a MySQL or MariaDB restore runs only the SQL of the backup file, never a client command from it, and sends no host file to the server.

## Impact

- `backend/internal/engines/mysqlfamily/restore.go`: the arguments that every MySQL family restore passes to its client.
- The engine tests of `mysql` and `mariadb`: scenarios against a real server of every supported version, and the stubbed argument expectations.
- The backup round-trip suites of `mysql` and `mariadb`: a scenario that restores escaped text, a procedure and a trigger.
- `backend/internal/app/apptest/enginetest/mysql_family_notes.go`: the shared fixture that creates and checks that text, procedure and trigger for both suites.
- No API, migration, configuration, frontend or documentation change.
