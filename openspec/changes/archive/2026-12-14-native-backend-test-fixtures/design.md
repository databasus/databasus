# Native checks on Linux and Windows

## Context

Local commands depend on Bash and Linux signals (`mise.toml:10–17`, `scripts/test.sh:46–55,120–158`). CI prepares services and invokes Go separately (`.github/workflows/ci-release.yml:237–313`). Porting just one command would leave the others following different rules.

## Goals / Non-Goals

The developer or CI chooses the machine. One run checks its OS and architecture. The project does not manage VMs. This change moves existing Linux jobs to shared commands. Windows CI belongs to Desktop stage 14.

## Decisions

### 1. Test selection

```text
     test-change              test                test-group
    change plan            full suite           CI group or shard
          └─────────────────────┼──────────────────────┘
                                ▼
                    OS and architecture groups
                                ▼
                   Individual test exclusions
                                ▼
                   Assign selected checks
                                ▼
                    Setup → run → cleanup
                                ▼
                         Log and report
```

In `tests.md` the agent selects only checks the change could break. On Ubuntu `test-change` intersects that plan with available Ubuntu checks. The same plan works on Windows. CI runs all applicable CI suites independently of the plan. Two suites remain local only (`review-hooks` and the separate `lifecycle-interruption-checks`, see `docs/testing.md:18` and `openspec/specs/ci-pipeline/spec.md:682`).

The Go package `backend/internal/lib/testplatform` embeds `groups.json` through `go:embed`. Only that package resolves membership and exclusions. Each entry defines membership rules and supported pairs from `linux/amd64`, `linux/arm64` and `windows/amd64`. We generate the English table in a dedicated block in `docs/testing.md`. A read-only check compares the block against those rules. Separate OS lists would drift.

| Platform test group | Linux x64 | Linux arm64 | Windows x64 |
|---|---|---|---|
| Shared logic, API, migrations and schedules | Yes | Yes | Yes |
| Logical PostgreSQL, MySQL, MariaDB and MongoDB backups and restores | Yes | Yes¹ | Yes |
| SQLite over SSH, files and SFTP | Yes | Yes | Yes |
| Storage and notifications | Yes | Yes | Yes |
| Files, privacy, processes and API cancellation | Yes | Yes | Yes² |
| Backend startup with a Desktop profile and client checks | Yes | Yes | Yes |
| Docker server distribution and image upgrade | Yes | Yes | No |
| Backend checks for physical PostgreSQL backups, WAL, Patroni and CloudNativePG | Yes | Yes | No |
| Docker restore verification and its agent | Yes | Yes | No |
| Frontend | Yes | Yes | Yes |
| Browser and lifecycle checks | Yes | Yes | Yes |
| Scripts and review hooks | Yes | Yes | No |

1. MySQL 5.7 and MariaDB 5.5 images are unavailable on arm64. Versions stay in `backend/internal/lib/testcontainers/unavailable_images.json:1–6`. Checks independent of these images still run.
2. Windows access checks with another user require NTFS and a separate elevated process.

**Membership.** Each test belongs to one group. An exact test or subtest name overrides the package path. A narrower path overrides its parent. Other suites use their names. Unknown platforms, duplicate keys and same-level conflicts produce errors.

New packages default to shared coverage. New tests inherit the package group. The first shared check turns a server package into a mixed package. Its default group becomes shared, server tests receive explicit assignments and scenarios prepare their own resources. See `backend/internal/app/apptest/apptest_test.go:79–104` for an example.

**Exclusions.** Everything selected in an available group runs. A specific restriction with a reason can only remove a scenario. Reuse an existing source for a restriction where possible. Otherwise record it alongside the group. Setup and build errors remain failures.

### 2. Selection validation

Python parses `tests.md` with the review hooks' parser. It sends `backend/tools/testplatform` the run mode, numbered selectors or CI group names and required checks. Full runs use the repository inventory. CI never reads a change plan.

**Go builds the plan.** `backend/internal/lib/testplatform` separates source discovery from scheduling by discovered names. Go parses only selected packages. In one pass it determines available suites, validates names and `-run` expressions, and assigns packages to CI shards and queues. It returns each selector's packages, filter, resource limits, exclusions and errors. Overlapping selectors retain independent runs. All slow packages follow measured duration order even if selectors list them in reverse.

**Python executes the plan.** It validates the response, discovers package dependencies, enforces limits, invokes commands and collects results. The plan contains no executable commands. Python neither reorders packages nor interprets Go regular expressions. After execution it sends actual full names and selector numbers to the same Go matcher in one batch. No source rescan is necessary. A result must match every component of one `-run` alternative at that alternative's depth.

Direct `go test` uses the same fixture and source constraints. Go handles `-run` and packages with no buildable files. An unmatched filter never enters a test, so the test cannot report an error.

In mixed packages the runner passes excluded top-level names to `go test -skip`. Packages with different exclusions run separately so a namesake in another package keeps its own rule. The developer's `-run` filter stays intact.

**Nested checks.** A separate name catalog would duplicate `t.Run` and miss dynamic scenarios. Go receives the filter. MySQL and MariaDB request their servers inside matching subtests after checking image availability (`backend/internal/modules/backups/e2e/mysql/engine_mysql_test.go:40–65`, `backend/internal/engines/mysql/source_test.go:203–211`). The first request starts one server and the version group removes it after all children finish.

The Go report processor matches `go test -json` events by package and full path from the leaves up. A reason and final `skip` for the same scenario confirm exclusion. A passing parent with all children excluded counts as zero executions. Parent failures remain failures. Each plan filter needs a match at the requested depth. Unverifiable nested filters fail even in excluded packages. See [plan rules](specs/change-test-plans/spec.md) for other outcomes.

### 3. One runner for mise and CI

Three mise commands enter through `scripts/run_tests.py` and share the runner in `scripts/testing/`. Independent suites start as soon as ready and continue after other suites fail. Keep ordinary and slow queues separate, preserve measured ordering and apply the [execution limits](specs/local-development-workflow/spec.md).

In `mise.toml:3–49` keep `test` in the developer menu. Move `test-change` to internal tasks beside the new `test-group`. Both use `hide = true`. Pass arguments separately from any module without Bash interpolation.

`test-group` takes one name from the table. Platform test groups determine applicability. CI test groups distribute work across jobs. A mixed package can contain tests from several platform groups and still belong entirely to one CI group.

| Argument | Runner action |
|---|---|
| `physical`, `patroni`, `cnpg`, `logical`, `physical-api`, `agent-e2e`, `storage-providers`, `other` | Run a whole backend group or its shard under existing CI rules |
| `frontend`, `browser-ui`, `scripts`, `review-hooks` | Run the corresponding suite from the full run |
| `e2e-unit`, `e2e-browser`, `lifecycle`, `lifecycle-interruption-checks`, `upgrade` | Use existing commands and image preparation order |
| `lifecycle-failures`, `lifecycle-interruption`, `lifecycle-isolation` | Run the lifecycle probe group from the corresponding job |
| `agent-test`, `agent-e2e-podman` | Run the standalone agent check or its Podman scenarios |
| `filesystem-network`, `filesystem-permissions`, `filesystem-lifecycle`, `filesystem-upgrades` | Run `test-filesystem` with the appropriate `CASE_GROUP` without narrowing through `CASE` |

Shard suffixes such as `other-1-of-3` or `browser-ui-1-of-3` must match the matrix partition. Without a suffix select the whole group. Custom filters remain available in plans and direct commands. Local exclusions succeed with an explanation. An empty shard of an applicable group fails before setup. An empty filter never means an unfiltered package run.

### 4. Required CI suites

**Preflight.** The workflow owns the matrix, runners, base tools, permissions, secrets, artifacts and release. The runner preselects each job's suites. The saved result in the runner directory contains data only, free of commands and secrets. `test-group` checks job, group, revision and platform. Separate `e2e-unit` and `e2e-browser` steps reuse their portions of the shared result. Local execution takes one invocation.

Playwright `--list` checks browser shard membership before Docker access. Collection needs the pinned Playwright package. Only selected tests receive execution dependencies. The workflow handles privileged host operations and candidate image downloads including retries. Only active CloudNativePG checks require k3s. Selection also covers scripts, frontend, browser, agent, upgrade, Podman and filesystems (`.github/workflows/ci-release.yml:443–478,531–898,980–1119`). Keep job independence, diagnostics, artifacts, `-race`, `-failfast`, `-count=1` and group limits. Only the test processes that need secrets receive them in their own step.

**Distribution.** Move the algorithm from `mise-tasks/backend/test-group-packages:13–33` and `mise-tasks/backend/test-group-tests:25–48` to the Go tool. Keep groups, shard counts and weights. Sort applicable names by decreasing weight (default 1), then by name in `LC_ALL=C` order. Choose the lightest shard, breaking ties by first position. Filtering other platforms' files can change shard numbers. Each package and test pair occurs exactly once within `test-backend` on each architecture. Separate agent and Podman jobs retain repeated coverage.

**Required checks.** Each job declares required suites, shards and tests per the [CI requirements](../../../specs/ci-pipeline/spec.md). Deriving obligations from the filtered list would let a faulty platform rule remove both a test and the requirement to run it.

1. Before setup check suites, groups, shards, packages and top-level tests. For mandatory subtests verify the parent exists and no explicit exclusion applies to the full name. Stop on mismatch before passing secrets. Mark an empty shard with an empty durations file. Empty success requires explicit CI authorization.
2. Nested names appear during `t.Run`. Execution reveals removal or renaming of a child whose parent still exists. Check command success and each required result within that job and platform. Go requires a `pass` for the package and full name. Skips, failures and missing results block release.

The first two required subtests check external Neon services. Their names appear in the [test plan](tests.md#required-ci-checks). Declare new checks in the job. The runner needs no Neon-specific knowledge.

### 5. Setup and isolation

**Services.** Install native Windows tools with mise. `doctor` remains an Ubuntu check. For direct Go, developers prepare necessary services per the guide. When selected packages depend on `testdb`, the runner waits until a test requests a database. It prepares PostgreSQL once and signals readiness or failure to waiting tests. Computation tests in that package can finish without Docker. Unconditional database startup and exit-time Docker queries (`scripts/test.sh:148–178,324–329`) would require services for those tests.

Create a marker in the run directory before the first Docker request, even from a child fixture. Only then search for and remove resources by run ID. Preserve shared module test PostgreSQL and failed test databases (`docs/testing.md:72–97`). Desktop uses a separate PostgreSQL 17 on loopback (`backend/internal/lib/testcontainers/postgres.go:158–173`). Check published ports, SQL, MinIO signatures and bind mount visibility. Copy files into containers where necessary.

**Processes.** The runner, E2E and lifecycle probes share `scripts/processes/`. The library loads the host implementation at startup. Imports resolve against the checkout even in child Python and pytest. The library checks ownership, requests stop, waits with a deadline and kills stalled trees. It can also kill only the owner. Suites retain service state to avoid removing neighboring resources.

- Linux retains process groups, SIGINT, SIGTERM and `flock` on `databasus-test-run.lock` under `TMPDIR` or `/tmp`.
- Windows uses a Job Object for descendants and a handle plus creation time to prevent PID reuse errors. On Ctrl+C the outer process first allows the inner process to clean up.
- Termination in `backend/internal/lib/privatefiles/access_windows_test.go:187–206` can prevent account deletion. For direct and managed runs a separate elevated process creates the account and starts only the access check. It survives tree termination and monitors the worker and controller connection. On cancellation or disconnect it stops the check, closes handles, removes worker files and the account and confirms account absence over a private channel. Refused elevation fails setup and missing confirmation fails cleanup.

**Filesystems.** Replace the persistent tag (`mise-tasks/test-filesystem:6–10`). `test-group` passes a supplied `DATABASUS_IMAGE` or its own unique tag with a saved image ID. Pass the run ID and directory to `e2e/docker-storage/run.sh:4–73`. Direct calls create both. Wait for the exit handler and repeat cleanup by `com.databasus.storage-test=<id>` if it dies. Remove clients, network volumes, servers, networks, remaining volumes, the generated NFS image and directory in order. Continue after errors and verify leftovers. Remove only the owned tag after checking the ID.

**Completion.** All three local mise commands hold one machine lock through confirmed cleanup. Direct Go and standalone suites take no lock. Keep a secret-free log with run IDs under `temp/` and distinguish stdout from stderr in the console. Preserve both causes on simultaneous failures and return nonzero. The [specification](specs/local-development-workflow/spec.md) defines report fields.

### 6. Backend changes

Retain boundaries from `docs/architecture.md:70–77,91–105` and `backend/AGENTS.md:24–43,75–96`. Test modules through the API. The engine selects the client. Test programs simulate processes and real tools restore data.

**Clients.** `TestShippedBundles` and `TestCheckClientTools` need different bundles (`backend/internal/engines/clienttools/shipped_bundles_test.go:33`, `backend/internal/app/client_tools_test.go:28–45`). Windows uses Desktop requirements from `bundles.GetRequirements(root, true)` and Linux checks both distributions. Application mode, startup checks and the test's list of removed files must agree.

Compare recipe `ea1db6f0:desktop/windows/client-tool-archives.txt` with backend requirements (`assets/tools/README.md:9`). Pin sources, versions, checksums and DLLs in the repository. Check archives before extraction and verify the resulting bundle in isolation so system PATH cannot hide missing dependencies.

**Fixtures.** Reuse child roles and tracking from `backend/internal/lib/process/tool_test.go` and platform tests in `toolstub`. Keep Linux inotify for Desktop access and telemetry. Use permissions and file state on Windows. Replace FIFOs on Windows with controlled stream delays and observe operations and database sessions (`backend/internal/modules/backups/restore_cancel_test.go:143`). Stalled TimescaleDB cleanup leaves restoring mode active. Restart records failure of the unfinished operation without claiming cleanup succeeded (`backend/internal/modules/backups/e2e/postgresql/timescaledb_shutdown_test.go:60–87,141–172`).

The `fixture_image.go` builder using `flock` and its callers need only Linux (`backend/internal/lib/testcontainers/patroni_linux.go`, `postgres_upgrade_linux.go`). The SQLite reader runs on an SSH server while the build inherits the developer's OS (`backend/internal/engines/sqlite/sqlitetest/reader_builds.go:17–27`). Only this reader uses `GOOS=linux`, `CGO_ENABLED=0` and the actual server image's `GOARCH`. Include that architecture in the filename. Unknown architectures fail setup. A forged SSH reply cannot influence the build.

**PostgreSQL restores.** A single rule determines archive file requirements at request and execution time (`backend/internal/modules/backups/internal/pipeline/postgresql_engine.go:125–136,270`). Requested cores matter even when TimescaleDB runs one job. Clarify `docs/architecture.md:319` regardless of Windows findings.

The Windows VM confirmed stream failures in clients 12 and 13 while client 14 restored data. Use a private temporary archive for Windows 12 and 13 based on the actual target client. Requiring files for all clients would limit restore size. Never retry a started restore after failure. [Backup streaming](specs/backup-streaming/spec.md) and [restores](specs/restores/spec.md) cover space checks and archive removal. TimescaleDB preparation may install the extension before download (`backend/internal/engines/postgresql/logical/timescaledb_restore.go:14–53`).

### 7. Frontend and browser

**Vitest.** Both roots in `frontend/vitest.config.ts:14–16` share one selector. The parser checks relative paths and directory boundaries. The runner passes path and `-t` as separate arguments. Append `/` to directories and constrain discovery to the selected path because substring matching also finds neighbors (`scripts/test.sh:312–321`). Vitest checks full names with JavaScript semantics. Read a separate JSON report per invocation even on nonzero exit and compare normalized paths including Windows drive letters. At least one test must execute. Failures and unconfirmed matches fail the command. Combining `tooling/` with `browser-ui` would force unit tests to use a browser.

**Browser.** The host runs pinned Node, pnpm and the Python controller via `uv run --locked`. Install only selected suites' dependencies from lockfiles. Native control exposes path and interruption errors. The browser stays in a pinned Linux image for its architecture to preserve shared references (`docs/testing.md:327–340`). Respect import boundaries in `frontend/AGENTS.md:123–132` and `docs/architecture.md:591–593`.

In `e2e/browser/compose.yaml:136–142`, `pwuser` runs `node /playwright-driver/package/cli.js run-server`. Node comes from the image and JavaScript from the controller package mounted read-only (`compose_project.py:9,46`). No second package is needed. `scripts/dependencies/runtime_pins.py` checks version alignment. Container scripts need LF. Node retains separate descendant management. Windows Docker substitutes use native executables.

**Images and ordering.** `browser-ui` uses a simulated API without a shared database or application image. `e2e-browser` also checks physical recovery in Linux through UI and HTTP. This requires Compose, `image save --platform` and an isolated privileged Docker daemon without the host socket. Stage 13 checks installed Desktop.

Run selected `lifecycle-crashed-runs` first, then `lifecycle-interruption-checks` separately from other browser E2E in the same plan. Remaining shards can overlap `e2e-browser`. `browser-ui` runs independently (`scripts/test.sh:471–540`).

Only `upgrade` and `e2e-browser` share a build or reuse a supplied image. Pass `lifecycle` the original `DATABASUS_IMAGE`. A supplied image remains intact and five build-dependent tests skip. Otherwise each local invocation builds and removes its own image while CI fails before building (`openspec/specs/browser-e2e/spec.md:205`).

### 8. Organization of `scripts/`

Only directly consumed entry points stay at the root. Mise and CI call `run_tests.py`, hooks read `test_plan.py` and run `doctor.sh`, and a GitHub Action uses `read_mise_bootstrap.py` before tool installation. Account for scenarios copying a single file into a fresh checkout (`.agent-hooks/review_gate_test.py:287`). Organize internal modules and tests by purpose.

| Directory | Responsibility |
| --- | --- |
| `testing/` | Plan execution, queues, test database, Go and Vitest calls and results |
| `processes/` | Process ownership and tree termination on Linux and Windows for runner and E2E |
| `environment/` | Environment setup and diagnostics, Windows clients and services |
| `dependencies/` | Version and hash checks and bundle updates |
| `ci/` | Workflow parsing, mandatory checks and passing selections between steps |
| `release/` | Artifacts, images and publication |

Each directory keeps tests under `tests/`. Importable packages with unique qualified names support recursive `unittest` discovery. Retain `*_test.py` on Linux and `native_runner_*_test.py` for portable Windows checks. All imports resolve from the checkout even when invoked from modules without global `PYTHONPATH`. Move files with their consumers without copies or forwarding from old paths.

### 9. Consolidated checks

- Runner tests share a temporary Git repository fixture with a minimal Go module. Each invocation gets its own directory. Lock tests start two projects sharing a lock and interrupt the first during Go execution. Check subtests and skips through real Go output. Preserve process boundaries, locking, interruption and cleanup in command tests. Linux separately checks Bash, signals and Linux services. Declare fixture packages explicitly without extracting names from a `go list` substitute. Retain `go list -deps` failure coverage.
- Compare `GetDecision` against the production Go interface for a package, test and suite. Remove the stdin test-list mode used only by `TestPlatformSelection` (`backend/tools/testplatform/main.go:38–55`).
- CI tests check actual arguments, results and failure handling. Workflow tests still check the matrix, job dependencies, permissions, secret boundaries, artifacts and release conditions. Indentation changes or extracting a shell function must not break behavior checks.
- Use `_linux.go` or `_linux_test.go` suffixes for Linux constraints. Keep directives where `errors.go` is a required filename. `go test` compiles the entire package before applying `-run`. Guard Linux system calls, server fixture dependencies and side effects preceding platform checks. Remove constraints only when compilation, applicability and isolation hold for direct Go and mise. Avoid a second exclusion list.

## Risks / Trade-offs

- Coverage can shrink during migration. Compare selections and results on identical inputs and report inapplicable checks separately.
- Ubuntu success cannot confirm Windows or arm64. The [test plan](tests.md) separates earlier full Windows results from targeted checks of later edits. Record the absence of native arm64 verification explicitly.

## Migration Plan

Extend the parser together with `tooling/` selection. Compare assignments for identical names and weights before deleting old tasks. Move CI to `test-group` with the manual recipe replacement and deletion of both selector tasks. Switch `test` and `test-change` and delete Bash after Linux comparisons covering failures, interruptions and competing worktrees. Roll back commands, runner, workflow and plan format together. User data stays unchanged.

Before reorganization record test inventories and small-project results. Move directories, compare discovery before deduplication and move selection to Go. Map each removed scenario to surviving coverage of the same risk. Account for renames when measuring code reduction. Deleted line count is not an acceptance criterion.
