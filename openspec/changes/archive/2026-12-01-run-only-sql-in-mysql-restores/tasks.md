# Tasks

## 1. Restores run only SQL

- [x] 1.1 Add three scenarios to `TestSource` of the `mysql` and `mariadb` engine packages, each with its own input and marker or table, as design.md "Test against real servers, not stubs" describes:
  - "restore fails without running a shell command from a backslash command line" asserts that the error contains `Unknown command` and that no marker exists.
  - "restore fails without running a shell command from a system command line" asserts that the error contains the server's `SQL syntax` error and that no marker exists.
  - "restore fails without sending a host file to the server" asserts that the restore fails and that the target table holds no row.

  The engine's error reaches the restore's fail message through the existing failure path, which `TestRestoreFromStorage` in `./internal/modules/backups/internal/pipeline` and `restore_outcome_test.go` in `./internal/modules/backups` already cover, so these engine-level assertions are enough. Verify that, on the current code, the command scenarios fail on MySQL 5.7, 8.0 and 8.4 and on every MariaDB version, and that the file scenario fails on MySQL 5.7 and every MariaDB version, each because the marker exists or the table holds the file's row: `go -C backend test -count=1 -timeout 20m -run 'TestSource/.*/restore_fails_without' ./internal/engines/mysql/ ./internal/engines/mariadb/`
- [x] 1.2 Make `mysqlfamily.Restore` pass `--binary-mode` and `--local-infile=0` right after `--defaults-file`, and update the expected arguments of the stubbed `TestRestore` scenarios in both engines. Verify that the command of 1.1 now passes on every version, and that `go -C backend test -count=1 -run '^TestRestore$' ./internal/engines/mysql/ ./internal/engines/mariadb/` passes

## 2. Honest dumps still restore

- [x] 2.1 Add a round-trip scenario to `TestBackupAndRestoreMysql` and `TestBackupAndRestoreMariadb` for every supported version. The backed-up database holds text with a line break, a carriage return and a backslash, plus a stored procedure and a trigger whose bodies contain `;`. The scenario asserts that the restore completes, the text is unchanged, the procedure returns its result and the trigger fires on the target. Verify with `go -C backend test -count=1 -timeout 30m -run '^TestBackupAndRestoreMysql$|^TestBackupAndRestoreMariadb$' ./internal/modules/backups/e2e/mysql/ ./internal/modules/backups/e2e/mariadb/`

## 3. Checks

- [x] 3.1 Run `mise run backend:format` and `mise run backend:lint`, and verify that the lint run passes
