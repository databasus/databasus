# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Restore arguments in `backend/internal/engines/mysqlfamily/restore.go` | `TestRestore` in `./internal/engines/mysql` and `./internal/engines/mariadb` | Both engines restore through `mysqlfamily.Restore`, and their stubbed scenarios pin the full argument list. |
| The same arguments with real clients | The three new "restore fails without ..." scenarios of `TestSource` in `./internal/engines/mysql` and `./internal/engines/mariadb` | They prove on a real server that each client honors the flags. Each version ships its own client, and the clients differ in what they allow today, so every version is selected. |
| Restores of real MySQL dumps | `TestBackupAndRestoreMysql` in `./internal/modules/backups/e2e/mysql` | Binary mode changes how the client reads a dump: `\r\n`, raw `\0` and every client command except `\C` and `DELIMITER`. The new scenario adds escaped text, a procedure and a trigger. Dump and client differ per version, so every version is selected. |
| The notes fixture in `backend/internal/app/apptest/enginetest/mysql_family_notes.go` | `TestBackupAndRestoreMysql` and `TestBackupAndRestoreMariadb` | Only the new round-trip scenarios of both suites call it. |
| Restores of real MariaDB dumps | `TestBackupAndRestoreMariadb` in `./internal/modules/backups/e2e/mariadb` | As for MySQL. The bundled `mariadb-dump` also writes a sandbox line that the client no longer parses. |

## Not selected

- `TestBackupAndRestoreMysqlOverTls`, `TestBackupAndRestoreMysqlOverSshTunnel` and their MariaDB counterparts: TLS and the tunnel change how the client connects, not how it reads the file. The added flags are the same for every connection, and the round-trip tests above cover how the file is read.
- `TestRestoreFromStorage` in `./internal/modules/backups/internal/pipeline` and `restore_outcome_test.go` in `./internal/modules/backups`: they run stub tools, which ignore the arguments, and the failure path they cover is not changed.
- `TestStartMysqlRestoreVersionCheck`, `TestStartMariadbRestoreVersionCheck` and `restore_start_test.go` in `./internal/modules/backups`: they decide whether a restore starts and finish before the client runs.
- The other `TestSource` scenarios of both engines: they test connections, inspection and sizes, which do not run a restore.
- PostgreSQL and MongoDB restores: their code is not changed.
- The verification agent: it restores neither MySQL nor MariaDB.

## Selection

```tests
backend ./internal/engines/mysql -run '^TestRestore$'
backend ./internal/engines/mariadb -run '^TestRestore$'
backend ./internal/engines/mysql -run '^TestSource$/.*/restore_fails_without'
backend ./internal/engines/mariadb -run '^TestSource$/.*/restore_fails_without'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$'
```
