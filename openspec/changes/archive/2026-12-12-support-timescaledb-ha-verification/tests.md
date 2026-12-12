# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Agent HA inventory and image selection | `internal/agent/container` | Check every inventory record, both dimensions of a match, cached and unavailable images, exemptions for both configured upstream names and aliases, and unchanged standard, custom and physical choices. Runner tests cover unsupported majors before spawn. |
| HA startup, isolation and disk measurement | `internal/agent/container`, `internal/agent/runner`, `internal/agent/e2e` | A wrong cluster root can defeat cancellation. A setup error must remove the container and avoid a restore exit code. Container and runner unit tests exercise paths and failures offline. Only the end-to-end suite measures actual growth in both directories and proves cancellation during restore after the initial cluster and staged file fit together. It checks isolation in the running image. |
| HA restore environment | `internal/agent/restore`, `internal/agent/runner`, `internal/engines/postgresql/logical/pgrestore` | Check the TimescaleDB hooks, one job, role preparation and the distinction between an unused extension and a failed dependent object. |
| PostgreSQL 16 HA source and agent regression | `internal/agent/e2e` | Check the real after-backup GPS case and a scheduled standard source without either extension. Assert both triggers, selected HA images, backup IDs and row counts. Manually verify the same PostgreSQL 16 image selection and GPS rows after the database moves to PostgreSQL 17. Exercise GPS values, the spatial index, Toolkit query and cleanup. The same suite verifies ordinary TimescaleDB on PostgreSQL 17, plain PostgreSQL 12 through 19 and physical restores. |
| TimescaleDB source container request in `internal/lib/testcontainers` | `internal/engines/postgresql/logical` and `internal/modules/backups/e2e/postgresql` TimescaleDB cases, plus agent end-to-end tests | The existing PostgreSQL 17 source callers depend on the standard data directory and initialization. The HA fixture needs a different directory. |
| Test image inventory | `internal/lib/testimages`, `suite scripts` | Platform resolution, offline dependency validation and native image preparation consume the shared catalog. A bad record can break either architecture. |
| `mise-tasks/backend/pull-testcontainers` and `scripts/native_release_test.py` | `suite scripts`, `internal/agent/container` | Test the exact native source and HA restore references on both simulated architectures and failed pulls. A matching repository and tag alone can conceal a missing index digest. Cross-check all HA targets used by the suite against the release inventory. |
| Glossary, image maintenance and offline preloading guide | Container inventory tests and `mise run verify-deps` in the tasks | The glossary must match repository selection and cleanup. The documented procedure must yield valid, consistent image records. Publication age still needs an upstream check. |

## Not selected

- No other TimescaleDB source versions run in the shared fixture's existing callers. The new PostgreSQL 16 HA case exercises the distinct image layout. The PostgreSQL 17 standard case keeps the other layout covered. Offline selection tests cover all listed pairs without pulling every historical image.
- The plain PostgreSQL and physical verification paths run in the agent suite. Other database engine suites, physical backup production and ordinary restore scenarios do not use the TimescaleDB source request or the agent's HA selection.
- The new fixture uses the existing test container launcher. Its unrelated storage, network and host tests do not create TimescaleDB sources.
- No changes to the agent protocol, stored data, scheduling, frontend, packaging or server upgrade flow. Module API, browser, lifecycle and upgrade tests would not exercise the new agent decision.
- The rootful Podman subset needs a separately configured socket. The selected end-to-end suite runs on Docker. Report the native test architecture and do not infer a native ARM64 pass from manifest checks.

## Selection

```tests
backend ./internal/agent/container
backend ./internal/agent/runner
backend ./internal/agent/restore
backend ./internal/agent/e2e/...
backend ./internal/lib/testimages
backend ./internal/engines/postgresql/logical/pgrestore
backend ./internal/engines/postgresql/logical -run ^TestTimescaleRestore$
backend ./internal/modules/backups/e2e/postgresql -run ^Test(BackupAndRestoreTimescaledb|TimescaleArchiveFailure|TimescaleRestoreShutdown|TimescaleRestoreForcedShutdown)$
suite scripts
```
