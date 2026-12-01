# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `TableSelection` and `readDumpedTables` in `internal/engines/mysqlfamily` | `./internal/engines/mysqlfamily/...` | The privilege rules and the new selection rules live there |
| MySQL engine `TestConnection`, `Inspect`, dump arguments and size query | `TestSource` and `TestDump` in `./internal/engines/mysql/`, plus `TestDumpNetworkCompression`, which builds a `DumpSpec` | The signatures change and the dump arguments gain table names after `--` |
| Restore subtests of the MySQL engine, which now run the client over TLS (task 5.3) | `TestSource` in `./internal/engines/mysql/` | Without TLS, a `caching_sha2_password` root login depends on the server's password cache, which parallel `FLUSH PRIVILEGES` empties; MySQL 26 covers that behavior of 8.4 and later, and 5.7 covers a server whose root uses the native plugin |
| MariaDB engine, same parts | `TestSource` and `TestDump` in `./internal/engines/mariadb/`, plus `TestDumpNetworkCompression` | Same as MySQL, plus the interplay with `IsExcludeEvents` |
| Migration adding `include_tables` | the new `TestMysqlMariadbIncludeTablesMigration` in `./migrations/`, and the upgrade suite | Existing rows must read an empty list, and an upgraded instance must keep backing up its MySQL database with exclusions |
| MySQL and MariaDB providers: `Validate`, repository, copy, connection settings | provider tests, and `TestCopyDatabase`, `TestDatabaseExclusionLists` and `TestMysqlFamilyConnectionValues` in `./internal/modules/databases/`, plus the new `TestDatabaseIncludedTables` | The stored row, the copy and the validation change, and these tests save MySQL and MariaDB databases through the API |
| `MysqlSettings` and `MariadbSettings` in the contract and `httpapi` conversion | the databases module tests above and both backup end-to-end packages | Their settings literals and response checks use the generated types |
| Shared table-selection fixture `internal/app/apptest/enginetest/mysql_family_table_selection.go` | `TestBackupAndRestoreMysql` in `./internal/modules/backups/e2e/mysql` and `TestBackupAndRestoreMariadb` in `./internal/modules/backups/e2e/mariadb` | Both backup end-to-end packages create and verify the selection scenario through it |
| Backups pipeline `mysql_engine.go` and `mariadb_engine.go` | `./internal/modules/backups/internal/pipeline/`, and `TestBackupAndRestoreMysql` and `TestBackupAndRestoreMariadb` | The pipeline builds the `DumpSpec` and the size estimate from the connection settings, and the end-to-end tests run real dumps and restores |
| Upgrade suite writer and checks in `backend/e2e/upgrade` (design D9) | the upgrade suite | The writer speaks the newest release, v3.74.0, and the Databasus backup settings check compares the written settings |
| Connection form, defaults and dictionaries | `EditMySqlCompatibleConnectionComponent.test.tsx`, `dictionaries.test.ts` | The form gains a field, and every locale gains keys |
| MySQL and MariaDB database page | new `ShowMySqlSpecificDataComponent.test.tsx` | The page shows the list |

## Not selected

- MySQL 8.0, 8.4 and 9, and MariaDB 10.1 to 12.0: the table-list arguments, the `information_schema.TABLES` query and the size query do not depend on the version. The probe showed the same tool behavior on MySQL 8.4 and MariaDB 11.8. The oldest and the newest of each engine cover the range.
- MySQL TLS, SSH tunnel, failing storage and restore version check tests: the selection does not touch the connection, the tunnel, the upload or the version comparison.
- PostgreSQL and MongoDB engines and backups: their settings, dumps and lists are untouched.
- The verification module, the agent and `./internal/agent/e2e/...`: they read the raw size of a finished backup as a number and build only PostgreSQL settings. No signature they use changes.
- `restore_start_test.go` and the restore target form: a restore target ignores the new optional field, and no test builds a MySQL settings literal there.
- `./internal/modules/instancebackups/e2e`: it builds only PostgreSQL settings.
- Browser end-to-end scenarios: the form behavior is covered by the component test, and no scenario fills MySQL table lists.

## Selection

```tests
backend ./internal/engines/mysqlfamily/...
backend ./internal/engines/mysql -run 'TestSource/MySQL_(5\.7|26)$'
backend ./internal/engines/mysql -run 'TestDump'
backend ./internal/engines/mariadb -run 'TestSource/MariaDB_(5\.5|13\.0)$'
backend ./internal/engines/mariadb -run 'TestDump'
backend ./migrations -run 'TestMysqlMariadbIncludeTablesMigration'
backend ./internal/modules/databases/internal/providers/mysql
backend ./internal/modules/databases/internal/providers/mariadb
backend ./internal/modules/databases -run 'TestDatabaseIncludedTables|TestDatabaseExclusionLists|TestCopyDatabase|TestMysqlFamilyConnectionValues'
backend ./internal/modules/backups/internal/pipeline
backend ./internal/modules/backups/e2e/mysql -run 'TestBackupAndRestoreMysql/MySQL_(5\.7|26)$'
backend ./internal/modules/backups/e2e/mariadb -run 'TestBackupAndRestoreMariadb/MariaDB_(5\.5|13\.0)$'
suite upgrade
frontend src/features/database-connection/ui/EditMySqlCompatibleConnectionComponent.test.tsx
frontend src/pages/databases/settings/ui/show/ShowMySqlSpecificDataComponent.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
```
