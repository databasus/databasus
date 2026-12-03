# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| new package `internal/agent/psql` | `backend ./internal/agent/psql/...` | new unit tests of arguments, environment and output parsing |
| `internal/agent/restore`: owner roles and TimescaleDB through `psql` | `backend ./internal/agent/restore/...` | the statements now go in one `psql` call instead of pgx |
| `internal/agent/verifier`: statistics and probe through `psql` | `backend ./internal/agent/verifier/...` | the query method, the timeouts and result parsing change |
| `internal/agent/container`: `none` network mode, readiness, cleanup without networks | `backend ./internal/agent/container/...` | tests of the engine request translation, leftover cleanup and readiness |
| `internal/agent/runner`: one connection, liveness probe | `backend ./internal/agent/runner/...` | the container and probe fakes change shape; the runner integration tests restore a dump in a real container |
| the agent's behavior as a whole | `backend ./internal/agent/e2e/...` | a real agent against a real server: restore, TimescaleDB, failures, cleanup, network isolation |
| the current agent version in the upgrade test | `suite upgrade` | the upgrade test runs a verification with the current agent version and waits for its resources to be cleaned up |

## Not selected

- The new package `internal/agent/containerexec`: it holds only a result type and an interface without logic, and has no tests of its own. `restore`, `psql`, `container` and `runner` use it, and their selected tests compile and exercise it.
- The server modules `internal/modules/verification` and `internal/modules/backups`: the server, the `agent.yaml` contract and the schema do not change.
- `internal/agent/start`, `heartbeat`, `upgrade`, `config`, `api`, `logging`: the change does not affect them; `start` calls the startup cleanup, but the `container` and e2e tests check its behavior.
- The frontend and browser scenarios: the interface and the API do not change.
- The rootful Podman subset (`mise run agent:e2e-podman`): it needs a configured Podman socket on the machine, so it is not selected. `none` is a standard Podman mode, and Podman's Docker-compatible API accepts the same request.
- A separate PostgreSQL version filter: the agent's e2e scenarios already cover every verification image version from 12 to 19, and the package is selected whole.

## Selection

```tests
backend ./internal/agent/psql/...
backend ./internal/agent/restore/...
backend ./internal/agent/verifier/...
backend ./internal/agent/container/...
backend ./internal/agent/runner/...
backend ./internal/agent/e2e/...
suite upgrade
```
