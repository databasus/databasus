# Design

## Context

See proposal.md - Why for the attack.

- `backend/internal/engines/mysqlfamily/restore.go:26` runs the client with the backup file as its standard input. At `restore.go:33` it builds the final argument list as `--defaults-file` followed by the engine's arguments. Both engines restore through it, from `backend/internal/engines/mysql/restore.go:33` and `backend/internal/engines/mariadb/restore.go:38`.
- The engines' `buildRestoreArgs`, at `mysql/restore.go:44` and `mariadb/restore.go:49`, hold only connection options and the MariaDB Galera setting. Neither turns off client commands or local files.
- The client reads its options only from the `.my.cnf` that `backend/internal/engines/mysqlfamily/client_config.go:31` writes and passes through `--defaults-file`.
- A probe with the bundled x64 clients against MySQL 5.7, MySQL 8.4 and MariaDB 11.8 servers that allow local files found this behavior today:

| Client | Runs `\!` and `system` | Sends a host file on `LOAD DATA LOCAL INFILE` |
|---|---|---|
| MySQL 5.7.44 | yes | yes |
| MySQL 8.0.46, 8.4.13 | yes | no, error 2068 |
| MySQL 9.7.4, 26.10.0 | no, `commands` is off by default | no, error 2068 |
| MariaDB 10.6.28, 12.3.3, 13.0.2 | yes | yes |

  The MySQL 5.7 and MariaDB clients send the file although their `--help` lists `local-infile` as `FALSE`. Their client library turns the capability on unless the client turns it off explicitly.
- With `--binary-mode`, every client rejects `\!` itself with `Unknown command '\!'.` and exits with status 1. It sends a `system` line to the server, which answers with a SQL syntax error. `LOAD DATA LOCAL INFILE` is unaffected by binary mode.
- With `--local-infile=0`, MySQL 5.7 answers with error 1148 and MariaDB with error 4166, and no file is sent. The MySQL 8.0 and newer clients accept the option and keep refusing.
- The verification agent restores neither MySQL nor MariaDB, so only the server runs this code.

The approach is constrained by `docs/architecture.md` "Engines" and the package doc in `backend/internal/engines/mysqlfamily/doc.go`: what MySQL and MariaDB share lives once in `mysqlfamily`, and the engine packages keep only what differs. It is also constrained by `backend/AGENTS.md` "Where code goes": client arguments stay in the engine layer.

## Goals / Non-Goals

**Goals:**

- No restore of either engine runs a client command from the backup file or sends a host file, with any bundled client.
- Dumps that Databasus writes restore with the same result as before.

**Non-Goals:**

- Detecting a replaced backup file before the restore starts.
- Changing how a failed restore reports its error. The client's error output already reaches the fail message, as `TestRestoreFromStorage` in `backend/internal/modules/backups/internal/pipeline/restore_test.go` and `restore_outcome_test.go` in `backend/internal/modules/backups` cover.

## Decisions

### `mysqlfamily.Restore` adds both flags for every restore

`mysqlfamily.Restore` puts `--binary-mode` and `--local-infile=0` right after `--defaults-file`, ahead of the engine's arguments. Both flags have the same meaning for both engines and every version, and they are a security rule, so they live in the one place that every MySQL family restore passes through. An engine cannot leave them out, and neither can a future caller.

Rejected alternative: adding the flags in each engine's `buildRestoreArgs`. It keeps two copies of one rule, which is the drift that `mysqlfamily` exists to prevent.

### Turn off client commands with `--binary-mode`

Rejected alternatives:

- **MySQL `--commands=OFF`.** The MySQL 5.7 client has no such option, so restores into MySQL 5.7 would stay open, and the MariaDB clients would need another mechanism anyway.
- **MariaDB `--sandbox`.** MySQL has no equivalent, so two engines would rely on two mechanisms with different coverage. With `--binary-mode` it adds nothing a test can observe.
- **Filtering client command lines out of the stream in Go.** It would reimplement the client's parser, including its rules for strings, comments and the current delimiter, and every mismatch would be a bypass.

### Turn off local files with `--local-infile=0`

The probe shows that the default is not enough for the MySQL 5.7 and MariaDB clients. The flag turns the client library's capability off, so the client refuses both a `LOAD DATA LOCAL INFILE` statement in the file and a server that asks for a file on its own.

Rejected alternative: MySQL `--load-data-local-dir` with an empty directory. The MySQL 5.7 and MariaDB clients have no such option, and those are the clients that send files.

### Rejected content fails the restore

With both flags, the client exits with an error on `\!` and on a refused local file, and the server rejects a `system` line, so the restore ends as `FAILED`. The other option was to skip such lines and continue. That would hide a tampered file behind a `COMPLETED` restore, and it would need the stream filter rejected above.

### Test against real servers, not stubs

The stub `TestRestore` scenarios pin only the argument list. Whether a client honors the flags is a property of the real client, so three scenarios run in each engine's `TestSource` loop, which already starts one server per version:

- "restore fails without running a shell command from a backslash command line" restores `\! touch <marker>` and `SELECT 1;`. It asserts that the error reports `Unknown command` and that the marker is absent.
- "restore fails without running a shell command from a system command line" restores `system touch <marker>` and `SELECT 1;`, each with its own marker. It asserts that the error holds the server's SQL syntax error and that the marker is absent.
- "restore fails without sending a host file to the server" turns on `local_infile` on the shared test server, then restores `LOAD DATA LOCAL INFILE '<host file>' INTO TABLE <table>`. It asserts that the restore fails and that the table holds no row.

Each scenario runs on every supported version. On the current code each fails only where the table in Context says the client is open today: the command scenarios on MySQL 5.7, 8.0 and 8.4 and on MariaDB, and the file scenario on MySQL 5.7 and MariaDB. On the other versions the scenario guards against a later regression.

The second risk is that binary mode changes how honest dumps restore. The backup round-trip suites in `backend/internal/modules/backups/e2e/mysql` and `.../mariadb` restore only plain rows, so they gain a scenario with text holding a line break, a carriage return and a backslash, and with a stored procedure and a trigger whose bodies contain `;`. That dump carries `DELIMITER` lines and escaped strings, which are the parts binary mode treats differently.

## Risks / Trade-offs

- [A dump construct that the client used to interpret now reaches the server unchanged] → The round-trip scenario covers `DELIMITER`, escaped text, procedures and triggers on every supported version. The help text of every bundled client confirms that `\C` and `DELIMITER` keep working.
- [The bundled `mariadb-dump` of every version writes `/*M!999999\- enable the sandbox mode */` as its first line, which the client no longer parses in binary mode] → The server treats that line as a comment it skips, because its version is below 99.99.99. The MariaDB round-trip scenario restores such a dump and confirms it.
- [A refreshed client bundle changes the meaning of either flag] → The real-server scenarios run with every bundled client, so a bundle that stops blocking fails them.
- [The file scenario changes `local_infile` on a test server that other scenarios of the version share] → No other scenario depends on that setting, and the server is removed with its version's test.

## Migration Plan

None. The flags apply to every restore that starts after the upgrade, and stored backups need no change.
