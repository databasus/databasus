# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Verification image recipe and `vectorchord.sha256` | `backend ./internal/agent/e2e/...` | Every scenario that builds the image from the recipe installs VectorChord through the changed step, and the new VectorChord scenarios restore into it. A wrong checksum or source fails every recipe build. |
| Agent image selection in `backend/internal/agent/container` | `backend ./internal/agent/container/...`, `backend ./internal/agent/e2e/...` | The unit tests of logical and physical image selection pin the refresh, the fallback and the removed second pull. Every end-to-end verification obtains its image through the changed path, and each one now attempts a refresh of its unique repository before using the local copy. |
| Wiring of the container manager in `backend/internal/agent/start` | `backend ./internal/agent/start/...` | The manager may gain a dependency or state that `start` constructs, so the package must still build and its tests pass. |
| Test-image catalog record of the registry image | `backend ./internal/lib/testimages/...` | The catalog's own tests read every record, so a malformed record or digest fails them. |
| Registry test-container helper in `backend/internal/lib/testcontainers` | `backend ./internal/agent/e2e/...` | The helper runs only from the new reproduction scenario. |
| First source cluster creation in `backend/internal/modules/backups/internal/physical/catalog` | `backend ./internal/modules/backups/physicalapitests/...`, `backend ./internal/modules/backups/e2e/postgresqlphysical/pg19/...` | Every physical backup and WAL session gets its source cluster through the changed `GetCurrent`. The catalog tests reproduce the deadlock, and the PostgreSQL 19 end-to-end suite runs backups and WAL streaming against a real server. |
| `GetDatabasesModule` accessor in `backend/internal/app` and `apptest` | `backend ./internal/modules/backups/physicalapitests/...` | Only the catalog test uses it. |
| `scripts/verification_extension_pins.py`, `scripts/verification_extension_test.py` | `suite scripts` | The pin check and its tests change, and `scripts/dependency_verification_test.py` copies the pin check into its fixture repository. |

## Not selected

- The spec scenario "An upgrade starts a new run": the refresh record lives in the `Manager` of one process, and a self-upgrade replaces the process through `syscall.Exec`, which the self-upgrade scenario in `backend ./internal/agent/e2e/...` already runs. A test of its own would need a second published release with another pinned minor; `design.md` gives the reasoning.
- `backend ./internal/lib/testcontainers/...`: its existing tests do not reach the new registry helper. The helper is compiled and run by the agent end-to-end package.
- PostgreSQL 12 and 13 outside the agent end-to-end package: their images get no VectorChord and their recipe branch does not change. The end-to-end package still builds or restores into every major.
- The rootful Podman subset (`mise run agent:e2e-podman`): it needs host setup that `mise run test-change` does not provide. Its scenarios run on Docker inside `backend ./internal/agent/e2e/...`.
- `suite upgrade` and `suite e2e-browser`: the root `Dockerfile` and the application image do not change.
- Other backend modules, engines and the API contract: the server neither builds the verification image nor obtains it, and the source cluster repair stays inside the backups module.
- The physical end-to-end suites of PostgreSQL 17 and 18, CloudNativePG and Patroni: they reach the changed `GetCurrent` the same way the PostgreSQL 19 suite does, so one major covers it.
- `frontend`: no screen or copy changes.
- The release workflow's image builds: they run in CI only. Task 1.1 builds the recipe locally for 14, 18 and 19 on amd64.

## Selection

```tests
backend ./internal/agent/container/...
backend ./internal/agent/start/...
backend ./internal/agent/e2e/...
backend ./internal/lib/testimages/...
backend ./internal/modules/backups/physicalapitests/...
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19/...
suite scripts
```
