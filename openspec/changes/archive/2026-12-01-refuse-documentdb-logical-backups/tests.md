# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `StartDocumentDB` container helper | its own test in `internal/lib/testcontainers` | New helper. Every DocumentDB scenario depends on its readiness wait. |
| Test image catalog `backend/internal/lib/testimages/images.json` and the pull filter in `mise-tasks/backend/pull-testcontainers` | `internal/lib/testimages`, the catalog checks of `scripts/image_pins.py`, `scripts/dependency_verification_test.py` and `scripts/native_release_test.py` | The catalog gains an entry with two platform digests. A malformed entry fails the embedded catalog and the pin checks. |
| Logical PostgreSQL engine: the DocumentDB check and its place in `Source.TestConnection` | `TestSource` in `internal/engines/postgresql/logical`, the new DocumentDB engine tests | The check runs on every connection test, before the privilege checks, so a wrong query or order breaks ordinary servers too. The dump scope query it reuses also feeds the size estimate and the privilege check. |
| `DumpCheck` flag, provider `TestConnection` and `ProbeLiveness` | `TestTestDatabase`, `TestTestDatabaseSettings`, `TestPostgresqlRLSConnectionValidation` in `internal/modules/databases`; `TestHealthcheckProbe` in `internal/modules/healthcheck`; the new DocumentDB module tests | Create, update, both test operations and the health check all go through the provider. A flag set the wrong way refuses saves or marks databases unavailable. |
| `openPostgresqlDumpSource` | `TestBackupAndRestorePostgresql` in `internal/modules/backups/e2e/postgresql`, the new DocumentDB backup test, `TestRunBackupWithFailingStorage` in `internal/modules/backups/internal/pipeline`, which opens the dump source directly | Every logical PostgreSQL backup now runs the check before the dump. A failure there fails every backup. |
| API enum `DatabaseConnectionFailure` and generated code | the frontend type check, the database module tests above | The generated test client and the frontend types gain the value. |
| Frontend PostgreSQL connection error content, moved from `physical/` | `src/entities/databases/model/postgresql`, `src/features/database-connection` | The move changes imports of the content map, its test and the feedback component. The new card renders in the connection form. |
| Seven interface dictionaries | `src/shared/i18n/dictionaries.test.ts`, the form tests above | Each dictionary gains two keys, and the dictionary test compares every locale's keys, placeholders and tags with English. |

## Not selected

- PostgreSQL versions 13 to 18 in `TestSource` and `TestBackupAndRestorePostgresql`: nothing in the check depends on the server version. The query uses only `pg_extension`, `pg_class` and `pg_namespace`, which are the same on every supported version, so the oldest and the newest version, 12 and 19, cover it.
- The DocumentDB scenarios on versions other than 17: the published FerretDB image used in tests exists for one PostgreSQL version per tag, and the DocumentDB layout does not depend on the server version.
- MySQL, MariaDB and MongoDB engines and providers: their code is not touched, and the new enum value is used only by PostgreSQL.
- The verification agent and its end-to-end tests: the agent restores existing archives and does not run connection tests or the dump source.
- Restores into PostgreSQL and the restore target: the change adds no check there.
- Browser end-to-end suites: the change adds no screen or navigation. The form card is covered by the form test, and the critical path does not reach a DocumentDB server.
- The upgrade test: there is no migration, and the change does not alter stored data.
- Physical PostgreSQL: its code does not change and cannot produce the new code. Task 3.3 confirms that by a search, and a test against the DocumentDB image would fail its readiness for unrelated reasons, such as WAL summarization being off.
- `docs/glossary.md`: documentation only.
- `unavailable_images.json` and `TestGetUnavailableImageReason`: the image has both platforms, so the policy file does not change.

## Selection

```tests
backend ./internal/lib/testcontainers -run TestStartDocumentDB
backend ./internal/lib/testimages
suite scripts
backend ./internal/engines/postgresql/logical -run DocumentDB
backend ./internal/engines/postgresql/logical -run TestSource/^postgres:(12|19)$
backend ./internal/modules/databases -run DocumentDB|TestTestDatabase$|TestTestDatabaseSettings|TestPostgresqlRLSConnectionValidation
backend ./internal/modules/healthcheck -run DocumentDB|TestHealthcheckProbe
backend ./internal/modules/backups/e2e/postgresql -run DocumentDB
backend ./internal/modules/backups/e2e/postgresql -run TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$
backend ./internal/modules/backups/internal/pipeline -run TestRunBackupWithFailingStorage
frontend src/entities/databases/model/postgresql
frontend src/features/database-connection
frontend src/shared/i18n/dictionaries.test.ts
```
