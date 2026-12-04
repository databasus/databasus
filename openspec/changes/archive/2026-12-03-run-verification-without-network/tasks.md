# Tasks

## 1. Exec and SQL inside the container

- [x] 1.1 Add the `backend/internal/agent/containerexec` package with the `Result` type and the `Runner` interface; remove `restore.ExecResult` and `restore.ExecRunner`, and move `restore`, `container`, `runner` and their fakes to the new package (design, decision 2). Check: `go -C backend build ./cmd/verification-agent` builds, and `go test -count=1 ./internal/agent/restore/... ./internal/agent/container/... ./internal/agent/runner/...` from `backend/` passes.
- [x] 1.2 Add the `backend/internal/agent/psql` package on top of `containerexec.Runner` (decisions 3, 4 and 5): a scalar query in `-A -t` mode, a set of statements in one call with `ON_ERROR_STOP`, the `SELECT 1` readiness query over TCP loopback, `statement_timeout` through `PGOPTIONS`, the password through `PGPASSWORD`, and the `psql` error output in the returned error. Check: unit tests on a fake exec pin the arguments, the environment, value parsing and the error on a non-zero exit code; `go test -count=1 ./internal/agent/psql/...` from `backend/` passes.
- [x] 1.3 Move owner role creation and the TimescaleDB steps in `restore` to `psql`, and remove pgx from there. Check: `go test -count=1 ./internal/agent/restore/...` from `backend/` passes.
- [x] 1.4 Move `verifier` to `psql`: the same statistics tiers, the table list through `json_agg` and `encoding/json`, the `ANALYZE` budget as `statement_timeout`. Replace `ProbeConnAlive` with the `IsRestoredDatabaseAlive` predicate, which takes the exec runner and runs the readiness query once (decision 6). Check: `go test -count=1 ./internal/agent/verifier/...` from `backend/` passes; the tests cover the optional tiers, a failed `ANALYZE`, table names with commas, quotes and newlines, and the three probe outcomes: an exec error gives `false`, a non-zero `psql` exit code gives `false`, and an answer from the database gives `true`.

## 2. Container without a network

- [x] 2.1 Create the container with the `none` network mode and without `PortBindings` and `ExposedPorts`; remove `CreateNetwork`, `RemoveNetwork`, `ListManagedNetworks`, `HostPort`, `prepareAttemptNetwork`, the `NetworkID` field and the second connection `GetVerifierConn` (decisions 1 and 7). A unit test of translating `SpawnSpec` into the engine request pins the `none` mode and the absence of ports. Check: `go test -count=1 ./internal/agent/container/...` from `backend/` passes.
- [x] 2.2 Wait for readiness through the `psql` readiness query, with the last attempt's error in the message and without the password (decision 4). Check: a unit test on a fake exec pins the timeout message with the last attempt's output and without the password; `go test -count=1 ./internal/agent/container/...` passes.
- [x] 2.3 Cleanup before an attempt and at startup removes only containers with the agent and verification labels and leaves networks alone. Check: `go test -count=1 ./internal/agent/container/...` passes, and the cleanup tests pin that networks are neither listed nor removed.
- [x] 2.4 Move the runner to one connection from inside the container, rename the `connAlive` field to `isRestoredDatabaseAlive` and update the fakes. Check: `go test -count=1 ./internal/agent/runner/...` from `backend/` passes; a runner test pins that a failed step with a dead database is reported as an environment failure, and with a live database and a query error as a broken backup.

## 3. End-to-end and documentation

- [x] 3.1 Update `backend/internal/agent/e2e` (decision 8):
  - replace the scenario with a leftover network of an earlier attempt with a scenario with a leftover container;
  - the wait for cleanup checks only containers;
  - a new scenario: while a permitted forwarding gateway holds the backup stream, the test runs commands in the restore container and checks that the container has only the loopback interface, and that TCP connections to the Docker bridge gateway address, to a non-loopback host address and to `169.254.169.254:80` are not established; there, the list of networks with the agent label is empty;
  - the startup scenario checks that a network labeled with this agent and an unrelated network stay in place;
  - remove the `tparallel` suppression in `verify_backup_test.go`, and the `TestVerifyBackup` scenarios call `t.Parallel()`.

  Check: `mise run agent:e2e` passes.
- [x] 3.2 Update the upgrade test helpers if the new agent version changes their expectations: the cleanup check after the current version looks at containers, and cleanup after the earlier version still removes its networks. Check: `mise run backend:test-upgrade` passes.
- [x] 3.3 Update the documentation (decision 9): the item on the container's network isolation in the "Verification agent" section of `docs/architecture.md`; lines 88, 296, 297 and 471 of `docs/testing.md`; fix the Purpose section of the main `verification-container-cleanup` spec so it does not speak of networks. Check: `rg -n -i "network" docs/testing.md docs/architecture.md` finds no claims about the current agent's networks, and `mise run lint` passes.
- [x] 3.4 Run the backend formatters and linters. Check: `mise run backend:format` and `mise run backend:lint` pass without findings.
