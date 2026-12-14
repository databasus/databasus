# Linux and Windows verification plan

## Impact

| Area | Checks | Risk |
|---|---|---|
| Moving `scripts/` modules and tests | `suite scripts`, `suite review-hooks`, `suite e2e-unit`, portable Windows tests | Discovery may lose nested tests. Isolated Python, hook fixtures and CI actions may lose dependencies |
| Backend plans and deduplication | `internal/lib/testplatform`, command and CI tests in `suite scripts` | Moving selection can lose a filter alternative, an overlapping selector or a required result check |
| Mise tasks, installation and documentation | `suite scripts`, command and Windows preparation tests | Internal tasks appear in menus, module invocations fail or require Bash, or the table diverges from actual selection |
| Windows Vitest | `src/features/edit-notifier`, `src/shared/lib/test`, command tests | Drive letters, separators or name filters can hide skips or failures |
| Removing selection commands | `suite scripts` including `test_group_test.py`, `development_commands_test.py`, `backend_ci_execution_test.py` and `shard_weights_test.py`, plus `internal/lib/testplatform` | CI or instructions may reference deleted tasks, shard membership may change or generated headers may go stale |
| `test-group` and the CI matrix | `suite scripts` including `development_commands_test.py`, `backend_ci_execution_test.py`, `frontend_ci_test.py`, `artifact_transfer_test.py`, `native_release_test.py`, `race_detector_test.py`, `neon_secret_test.py`, `release_gate_test.py` | Missing groups, wrong shards, unfiltered execution, leaked secrets or lost results |
| Shared process library | `suite scripts`, `native_runner_processes_test.py`, `suite e2e-unit`, `suite e2e-browser`, `suite lifecycle`, `suite lifecycle-interruption-checks` | Ownership changes can leave descendants, stop a neighboring run or prevent cleanup after controller death |
| Filesystem group cleanup | Isolated `test-group` checks in `suite scripts` | A missing fixture label can hide removal failures or affect another run's image |
| Wait limits | `internal/lib/testwait` including `TestDefaultLimit`, `TestUntil`, `TestWithin` | A package timeout can mask a stalled condition wait |
| Streaming user database backups | `TestStreamDumpToStorage`, `TestStreamBeyondDiskCapacity` | Staging on the host blocks backups larger than free disk space |
| Shared Python runner | `suite scripts`, portable command tests, mise integration and `-race` checks | Replacing Bash can change lock waits, signal handling, arguments, output and cleanup order |
| Parser and tooling unit tests | `suite scripts`, selectors under Tooling test selection | The parser may reject a valid path, select a neighbor, start a browser or duplicate a test |
| Browser UI | `suite browser-ui` | Wrong temporary copy path, missing artifacts or a surviving process after interruption |
| End-to-end recovery | `suite e2e-browser`, `suite e2e-unit` | Excluding Go server tests may disrupt image setup, isolated Docker startup or restored row checks |
| Lifecycle | `suite lifecycle`, `suite lifecycle-interruption-checks`, `suite e2e-unit` | Lost shards, deletion of a live neighbor, stalled processes or secret leaks after interruption |
| Shared platform group rules | `internal/lib/testplatform`, mise command, CI distribution and table generation tests in `suite scripts` | Commands may disagree on groups, exclude whole packages for one scenario or leave documentation stale |
| Linux CI preflight | `backend_ci_execution_test.py`, `backend_test_preparation_test.py`, `test_group_test.py`, `native_release_test.py` and workflow checks in `suite scripts` | Empty shards can run everything, request unnecessary services or hide a selection error |
| Selection and reporting | Runner, CI group, plan parser and Go output tests in `suite scripts` | A shared test disappears, runs twice or leaves with a server test. A skip masks a filter error |
| Shutdown and concurrency | Runner tests, `process`, `privatefiles` | Lock bypass, leftover processes, files or accounts, or removal of another run's resources |
| Test databases, network and images | `testdb`, `testcontainers`, `apptest`, Patroni and Linux upgrade | Clients cannot reach services, worktrees build one image concurrently or splitting tests loses server coverage |
| Linux agent and physical tests | `internal/agent/e2e`, CloudNativePG, Patroni, `pg17`, `pg19`, physical upgrade 17 → 18 and all of `apptest` | Build constraints can remove Linux child startup and termination checks, WAL, physical scheduler or agent tests |
| Server instance recovery | `internal/modules/instancebackups/e2e` including `TestRecoveryCycle` | Build constraints may drop Linux recovery or trigger Windows server image builds |
| Portable test tools | `TestHealthClientTools` and `TestInternalDatabase` | POSIX scripts caused Windows to skip client health and internal database operations |
| Telemetry | `TestTelemetry`, `TestServerLifecycle`, `TestTelemetryShutdown`, `TestDesktopTelemetry` | An inotify dependency blocks Windows compilation. Replacing observation may lose coverage of disabled delivery |
| Physical catalog migrations | `TestPhysicalBackupCopiesMigration`, `TestPhysicalSourceClusterMigration` | Both create a physical database record before assigning its cluster |
| Closing local storage files | `TestLocalWriteFailures`, `TestRunPass` | The registration race must release the handle and the deletion queue must process every batch |
| Instance recovery | Upload, confirmation and apply APIs, key publication, journal reads and health checks | Windows needs private ACLs on the journal directory and archive and Desktop client requirements |
| FTP completion acknowledgement | `TestSilentTransferReply`, `internal/lib/iox` and `TestRestore` | A negative final reply must block pg_restore even for unknown size or final declared bytes without EOF. Errors must survive decryption of the last chunk, including a declared size overrun. A silent server must hit the read deadline |
| Encrypted instance backups | `TestStartInstanceBackup`, `TestEncryptedSpoolWriteFailure`, `TestDeliverInstanceBackup` | Temporary archive changes must preserve redelivery and disk exhaustion handling |
| Profile, startup and clients | `cmd/databasus`, `app.TestCheckClientTools`, `config`, `clienttools` | Dependence on an existing EXE, system path, real profile or Docker mode |
| Scheduling and internal database protection | `schedule`, PostgreSQL `shared`, database API | System data masks a missing time zone or a local socket path looks remote |
| Logical clients and helper programs | Engine, pipeline and API cancellation tests | Lost arguments, input, errors or children, or incorrect stream versus file choice |
| PostgreSQL and TimescaleDB | `TestStartRestore`, both TimescaleDB restore shutdown tests and `TestTimescaleArchiveFailure` | Late space checks or lost post-restart database assertions when replacing FIFOs or signals |
| Windows setup | TestLintConfiguration, logging checks | Pinned golangci-lint availability and refusal to create a log directory |
| Startup cleanup and writes | `TestServe`, `TestProbeStorage` | The server must diagnose read, removal and creation failures on both systems |
| Key files | TestOpenOrCreateMasterKey, TestMoveLegacyMasterKeyToFile | Denied reads and file creation on NTFS and Linux |
| Seed data | `TestSeed` and administrator grant scenarios | Test account creation depends on API client tool verification |
| SQLite over SSH | `TestSqliteReader`, `TestServeCheck`, `TestSqliteSource`, `TestSqliteDatabase`, `TestDownloadSqliteBackup`, `TestHealthcheckProbeSqlite` and SQLite end-to-end tests | The reader may use Windows executable format or the wrong server architecture |
| MySQL and MariaDB versions | `TestSource` for both engines, MySQL `TestParseServerVersion` and end-to-end scenarios | Early container startup may hide a nested test or an image-independent rejection check |
| Data recovery and networking | End-to-end scenarios for four engines, SQLite, files, SSH and storage | A client starts but restores incorrect data or a container is unreachable from the test |
| User and workspace package time limits | `TestListSessions`, `TestListWorkspaces` | Both packages need slow limits and Windows and Linux coverage |
| Storage write notifications | `TestStorageWriteIncidents` | Check recovery and repeat failure notification counts after background copying finishes |
| Other modules | Notification API, storage and local file access | POSIX dependencies, unreachable addresses or permission changes can break shared scenarios |

### Verification procedure

On Ubuntu run `mise run test-change native-backend-test-fixtures`. As code changes, compare Selection against the actual diff. Run each changed test on a suitable machine. Repeat with `go -C backend test -count=1` and the package and filter from Selection.

Record OS, architecture, revision, local changes, selection, exclusions and outcome for each host. Explicitly record missing native Linux arm64 coverage when unavailable. Compilation and selection simulation cannot prove execution. The one-time Windows verification before reorganization appears below.

Before migration at `87aad7dd` the tree contained 1,013 `*_test.go` files and 1,492 test declarations excluding `TestMain` and including OS variants of the same test. Full execution prepared PostgreSQL, Docker, pnpm and uv dependencies and ran clients from `assets/tools`. Computational packages need none of those services. All 21 old and new shard assignments matched for identical Linux amd64 inputs. Old discovery also found two examples in `tools/archlint/lint_config_test.go` strings that Go never runs.

### Native verification results

Baseline `87aad7dd` with local edits. Ubuntu x64 passed build constraints, partitioning, interruption, cleanup, physical PostgreSQL 17 and 19 scenarios, CloudNativePG, Patroni, agent and instance recovery checks. All 337 browser UI tests passed on Ubuntu x64. No native Linux arm64 machine was available. Selection rules were checked for arm64.

After updating to `a51cecee` with local changes on Ubuntu x64, `mise run test-change native-backend-test-fixtures` exited 0 in 1,721 seconds. Log `temp/test-aa957d73174944e89d0605f03610ff10.log`. Go executed 3,565 checks. Build constraints excluded seven Windows tests. Two expected skips covered the MySQL 5.7 refusal specific to arm64 and `TestOpenAsChildProcess` invoked inside `TestOpenInNewProcess`. The run passed 384 script checks, 170 Vitest tests, 337 UI tests, 81 E2E unit tests, upgrade, browser scenario, crash and interruption checks and seven lifecycle shards. No test or cleanup failures occurred. `mise run lint` exited 0.

Two previous runs revealed physical recovery setup and restart errors, Docker overload, concurrent MariaDB permission changes and a process shutdown race. The fixture writes each file once and keeps incomplete writes unpublished. Up to three slow packages run together and upgrade cleanup has five minutes. Scenarios sharing a MariaDB server run sequentially. The process test waits for the parent to exit before stopping its descendant. Separately `TestStoppedWorker` passed 50 repetitions.

Windows x64 used pinned tools installed through mise. Controllers, Go, Desktop and clients ran on Windows. Docker Engine ran Linux containers through WSL. Desktop settings, second-account NTFS access, child termination, cancellation, file storage, internal database, Vitest and command locking passed. Both `mise run e2e:unit` and `mise run test-group e2e-unit` ran 81 tests.

Windows PostgreSQL clients 12 and 13 returned `unrecognized data block type (116)` reading an archive from stdin. PostgreSQL 14 restored the data. After switching versions 12 and 13 to a protected temporary file, all three restored rows and insufficient disk space prevented operation creation. Three TimescaleDB restore termination scenarios passed too.

The first two full `mise run test` runs on Windows x64 at `a51cecee` with local changes exited 1. Durations and errors come from controller summaries. Failures include groups and parent tests. Go counts reflect leaf scenarios.

| SHA-256 of changed files | Log in `temp/` | Seconds | Go checks | Errors | Go skips including runtime exclusions |
| --- | --- | ---: | ---: | ---: | ---: |
| `c878266575971e65e61515136ad705efd686749edab9e9eea691e512d0dddd5e` | `test-6eb6d97e5d3c43d4850826db8b7d0ade.log` | 7972.75 | 5323 | 125 | 9 |
| `f887d897a9ed07a84c55655cd775c3fdf280dfbcce334fe06308dcfabaa730d5` | `test-2163a5f990ae475e89d0d384b7e15518.log` | 8056.48 | 5319 | 20 | 10 |

Both runs skipped two unconfigured external Neon checks, the arm64 MySQL 5.7 check and a helper child process. Platform restrictions excluded the server image, two physical Desktop scenarios and the Linux disk limit check. The second run also excluded Linux SQLite self-removal. Both UAC prompts timed out without confirmation and the controller returned an error.

The first run led to corrections in NTFS, SQLite, migration, application startup and process checks. The second passed 3,358 Vitest tests across 220 files, 337 browser UI tests, the end-to-end scenario, seven lifecycle shards and three interruption tests. Separate checks then passed for Desktop with Unicode paths without short names, PostgreSQL recovery, denied access, users and workspaces. The image build and cleanup scenario affected by a Docker allocation failure passed separately in 337 seconds. Windows concurrency was reduced to lower load. The default test database address uses IPv4 because the VM waited 21 seconds on ::1 before switching to 127.0.0.1. Reviewing mixed packages moved physical API scenarios to Linux. Shared migration checks remain on both systems.

Further full `mise run test` runs at the same revision on Windows x64 with 16 vCPUs and 18 GiB RAM.

| SHA-256 of changed files | Log in `temp/` | Exit | Seconds | Go checks | Errors | Go skips |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `c9580ccb5dd267b4ba3db046a2074a6af81f1dacb7fc0950ea7e59ee85d94855` | `test-3364ac5d6a5c4b819b83bc6df63dba71.log` | 1 | 7169.41 | 5376 | 10 | 32 |
| `021d8f9282e376f3e2c65d7056f29065a8a08e0a0878dd1d92d55445086ee8c3` | `test-1ad06d23de9d4dab8d3c3695e3ce9235.log` | 1 | 6173.77 | 5375 | 7 | 32 |
| `f97c08a7891a5f54454e1ef7153df00648bd891574816cfa9d0ce128baa6a399` | `test-87735452076e404b9fd2115f688105e6.log` | 0 | 6479.40 | 5373 | 0 | 32 |

The second run's ten skips grew by 22 physical API scenarios. During the third run a notification test read results before background copying finished. It now waits for copying and then delivery. Desktop startup, browser probes and PostgreSQL image loading into a separate daemon account for execution under load. In the fourth run Vitest processes and a PostgreSQL client missed startup deadlines. Windows now limits Vitest to one process and Go to two parallel tests per package. Clients in one test installation share a hard-linked executable with separate settings. The client startup limit stayed unchanged.

In the final run NTFS passed with console UAC confirmation. The run passed 3,358 Vitest tests, 337 browser UI tests, 82 E2E unit tests, the browser scenario, 27 lifecycle checks including crashes and three interruption checks. Both E2E unit commands separately ran the same 82 tests. Cleanup succeeded. Logs remain on Ubuntu. Temporary files, WSL distribution and extra disk were removed, the initial UAC setting restored and the machine shut down. Developer Mode remains enabled at the user's request.

After Windows verification, the Ubuntu x64 run in `temp/test-d00c80a76eaf435f9be691d67a7fe24d.log` found two Docker cleanup failures. On a removal conflict the agent fixture now waits for completion and confirms container absence. k3s gets 30 seconds for graceful shutdown before forced termination. Both packages passed in `temp/test-1beb9a966ced4980b16a127a4280d9ca.log`. During that run `TestSetSlotWalLimit/postgres:17#01/resets_the_written_limit_when_the_reload_does_not_apply_it` found a remaining entry in `postgresql.auto.conf`. Three isolated repetitions on the same code passed. The one-off cause remains unknown. The user stopped the next selection run and its resources were removed. The successful Ubuntu run above used an earlier working tree. Final lint passed.

No full suite was repeated after runner changes. Targeted Ubuntu x64 checks passed for selection and package queues, mandatory Neon scenarios, independent group execution, locking and interruption cleanup. Go passed `TestStartRestore`, `TestDesktopTelemetry`, `TestDeliverInstanceBackup`, `TestStreamDumpToStorage` and `TestRestoreFromStorage`. Changed packages compiled for Windows x64.

`TestPrivateFileAccess` passed separately in the Windows VM. Two further runs stopped the test process after account creation. The Windows account was absent in both cases. The elevated process wrote `done` on confirmed removal and `failed` on simulated confirmation failure. These checks ran the Go binary directly. A separate Ubuntu simulation verified waiting for confirmation under the runner lock. Temporary files were removed and the VM shut down.

The final Ubuntu x64 selection with `mise run test-change native-backend-test-fixtures` took 3,623 seconds and exited with code 1 (log `temp/test-2f2fc3fd161c4ae3b3907915dfa2688c.log`). Only the Patroni parent interruption scenario failed. The runner counted the child, its parent and the command separately. The child inherited the runner's `GOTMPDIR`, so its temporary directory survived fixture cleanup. Both Patroni and CloudNativePG children now set `GOTMPDIR` and `TMPDIR` to their own directory. With both variables set in the parent, `TestPatroniFixtureLifecycle` and `TestCNPGFixtureKilledCleanup` passed separately and the parent directory was empty. The other selections finished without errors. We did not repeat the entire plan after this fix.

### Reorganization results

Stage 6 at `a51cecee` with local changes. All 398 Python test names by module, class and method matched before and immediately after the move on Ubuntu. The portable selection matched 34 names. Windows x64 VM discovery separately found the same count of 34. After consolidation and regression additions Ubuntu discovered 397 distinct tests including 44 portable checks.

| Earlier checks | Retained assertions |
| --- | --- |
| Single package execution, slow order, new and removed packages, package and test limits, Patroni and CNPG, ordinary timeout, no local `-failfast`, E2E without upgrade | `test_full_selection_preserves_package_order_limits_and_coverage` checks both queues' arguments in one run |
| Each suite once, frontend directory and output prefixes | `test_the_summary_lists_each_suite_with_its_duration_and_the_total` checks calls and reporting in one run |
| Inspecting upgrade task text for timeouts and race flags | `test_upgrade_uses_local_and_ci_limits` substitutes external commands and checks actual Go arguments |
| Comparing package decisions with a separate Go test mode | `TestPlatformSelection` reads the production `-inventory` inventory |

An additional Ubuntu check uses real Go for name selection and skips in the shared temporary project. `test_only_the_requested_child_of_the_same_selector_counts` combines missing-child checks with detection of a result from another selector. Skip coverage moved to `native_runner_selection_test.py`. `TestBackendPlan` checks a different name at the same depth.

After renaming 546 files, compare `GoFiles`, `TestGoFiles` and `XTestGoFiles` per package accounting for new names. Membership matched across 237 packages on each Linux architecture and 217 on Windows x64. Two `errors.go` files retain directives because archlint requires those names.

Windows passed 17 checks covering commands, processes, services, clients and interrupted profiles. After the plan format changed, six selection checks passed, covering both hidden commands from three directories, filter alternatives, overlaps and a mandatory CI child. The sets overlap. Corrupt saved plan coverage came later on Ubuntu. The VM temporary directory was removed and the VM shut down.

Ubuntu passed affected script tests, three hook launch tests and 82 browser fixture unit tests. A local two-queue group exposed the CI shard test's dependence on inherited `CI`. It now sets the mode explicitly. Nested checks separately covered matching and different names at equal depth.

Removed constraints from 46 implementation files in ten `internal/agent` packages. Builds passed on Linux amd64, Linux arm64 and Windows amd64. Seven packages passed direct Linux amd64 tests. An isolated plan on the same host passed those seven and `internal/lib/testplatform` in 16 seconds. Log `temp/test-dbcdabb541394c22bea506d39bc2926d.log`. `containerexec`, `dbconn` and `logging` have no tests. All ten build on Windows without running agent tests. Constraints remain on the tests for direct Go. Removing the constraint in `config` breaks compilation with `syscall.Stat_t`. Its dependents include `heartbeat`, `runner` and `start`. Server commands, physical fixtures, upgrade environments and the `flock` builder remain Linux-only.

Additional Ubuntu checks passed for 84 browser fixture units, commands, cleanup, interrupted FTP downloads, insufficient restore space with excluded extensions and both constrained disk cases. With Go overlay rules and Docker unavailable, nested MySQL, MariaDB, copy database and SSH checks passed. Application, startup command, logical PostgreSQL, database, backup and streaming tests compiled again for Windows amd64. Those latest edits did not run on Windows.

A separate Ubuntu plan passed seven checks covering `TestOpen` and `TestStreamBeyondDiskCapacity`. With Docker unavailable, `TestNewPostgresqlSizeEstimate` passed in the same package as the constrained disk check. Ubuntu also covered FTP failure with known and unknown sizes, encrypted archive failure after the last block, FTP control connection timeout, interruption after setsid detachment and TestSource selection for both engines. With simulated Docker Compose failure due to missing Node or Playwright script, the controller failed, preserved the reason and cleaned up without running scenarios.

Comparing tree contents before and after stage 6 counts moved files once. The `scripts/` root has 18 files instead of 85. Python in `scripts/` including tests totals 13,768 lines versus 13,450. Go including tests in both `testplatform` directories grew from 807 to 1,281 lines. Removing 46 redundant build constraints saved 92 lines and Linux suffixes on 546 files saved another 1,092. These areas shrank by 392 lines overall. The main simplification is a single package deciding selection and CI reusing its plan.

### Test selection

In a small isolated project compare direct Go, full runner mode, plan, group, CI model and documentation table for three platforms.

- Add shared and mixed packages, a server test and an architecture-limited test. Exclude an entire group, then one child of an available group on one platform. Compare names, execution counts, reasons and absence of setup for excluded services. A new neighboring test remains. Individual rules cannot restore an excluded group.
- Change one assignment in a copy of the rules. Every consumer must see it and the stale table must fail verification before regeneration. Unknown platforms and assignment conflicts fail. Compare real packages and top-level tests with sources.
- In `test-change` select one shared test alongside other applicable tests. Only that test runs on Ubuntu. The CI model retains all applicable CI suites independently of the plan. Verify `review-hooks` and the separate `lifecycle-interruption-checks` remain available locally on supported platforms and absent from the workflow. Cover overlapping filters, `none`, naming and compilation errors and unverifiable nested filters in excluded packages. Direct Go retains its usual results for unmatched names and missing buildable files.

**Nested MySQL and MariaDB scenarios.** Check one server setup and cleanup for two matching children of one version in E2E and `TestSource`. Add a dynamic child without registration. A typo in the final segment fails managed selection without starting a server.

- For `^TestBackupAndRestoreMysql$/^MySQL_5[.]7$/^restores_the_rows$` on arm64 require a reason and third-level `skip` without a server. Without a matching package and full name reason, `skip` remains an ordinary skip. For reasons followed by `pass` or `fail` record the actual outcome. Require failure if the final event is missing. Repeat with reasons from another package and a sibling. The test runs on x64. Repeat with a real MariaDB 5.5 scenario. Retain neighboring versions and the container-free `TestParseServerVersion` rejection on arm64.
- For `^TestBackupAndRestoreMysql$/^MySQL_5[.]7$` on arm64 verify filter matching through the version's level-two `pass` and each child's exclusion through its reason and level-three `skip`. Require exit zero, zero executed and zero passed checks. Add one executing child and require one result. A failed parent returns nonzero.

### Commands and isolation

From root, backend and frontend compare `mise run` with the eight specified commands. In `mise tasks --hidden --json` verify `test-change` and `test-group` have `hide = true`. Invoke `test-group` from all three directories on both systems and `test-change` on Linux in 1.8. Invoke `test-change` on Windows from those same directories after switching to Python in 4.5. On Windows run `python -m unittest discover -s scripts -p 'native_runner_*_test.py'` without Bash and require nonzero discovery. Linux includes those tests in `suite scripts`.

- **Group.** Compare `mise run test-group logical` with an equivalent plan and CI model. Check all design section 3 names including `physical-1-of-3` and `browser-ui-1-of-3`. Reject absent or unknown names, paths, filters, extra arguments, zero or excessive indices and incorrect counts before setup.
- **Empty shard.** Leave one test in `physical`. On Linux `mise run test-group physical-3-of-3` identifies the empty shard and fails without services or Go tests. On Windows this group and `upgrade` return zero with a reason without setup.
- **Fixed commands.** Hold the Linux runner lock. Invoke `mise run agent:e2e` with a Go substitute. Within a deadline verify the `go test` invocation for `./internal/agent/e2e/...` from backend. Confirm the lock remains held and release it during cleanup.
- **Reports.** For all three commands check OS, architecture, revision, local changes, duration and outcome per group, failed test names, exclusion reasons and a log free of secrets. Distinguish preparation failures, test failures, exclusions and ordinary skips.
- **Bash migration.** Before removing the script, compare both Linux runners in full and selective modes on an isolated project. Compare selection, queues, arguments, environment, run IDs, stdout, stderr, logs, exit codes and continuation of independent suites. Compare SIGINT, SIGTERM, lock paths and waits for cleanup from another worktree. Check for stale script references after migration.
- **Limits.** In `internal/lib/testwait` check the two-minute default (`TestDefaultLimit`), condition and state (`TestUntil`) and explicit deadline (`TestWithin`). Check 15 minutes per ordinary package and 60 per slow package in both local modes. Allow upgrades 30 minutes locally and 45 in CI.
- **Processes.** Without a global `PYTHONPATH` check all three commands, standalone E2E, child Python processes and pytest. Start two trees in `native_runner_processes_test.py`. Check ownership and PID reuse, graceful shutdown, a hung descendant, forced tree termination and owner death separately. The other tree must keep running.
- **Interruption.** For each command pair in different worktrees wait for the second run to report contention. Start an independent package. Interrupt the first command during client execution and separately during the privileged check. Use Ctrl+C on Windows. The second run must start after cleanup. Preserve unrelated resources and shared PostgreSQL. Repeat with preparation and test failures.
- **Windows permissions.** Terminate the child test after account creation. A separate process must confirm account deletion before the command exits. Refused elevation fails preparation. Missing confirmation and failed deletion both fail cleanup.
- **Dependencies.** As an ordinary user without Docker, databases, storage services, Node, pnpm or a browser, run a computation-only package directly and through a plan. Check for zero service starts, elevation requests and Docker calls, including during shutdown. After requesting Docker, simulate cleanup failure after both a passing and a failing test. Require nonzero exit and both failure causes.
- **Filesystems.** With a Docker substitute check `filesystem-network` with supplied and locally built images. After success, failure and interruption check tags, IDs, the `com.databasus.storage-test` label, NFS and the directory. Preserve the supplied image and unrelated resources. Check exit handler death, listing and removal errors, leftover resources and simultaneous failures. Release the lock last.

### Required CI checks

In `suite scripts` simulate jobs for both Linux architectures without contacting external services.

1. Check every step against the matrix and `test-group` arguments. Reject a saved result after changing its job, revision, group or platform. Verify the 35-minute backend package timeout, `-failfast`, `-count=1`, limits for physical tests, CloudNativePG and storage, diagnostics, durations and artifacts. Only designated tests receive secrets. Logs must contain none. In task 1.10 use `race_detector_test.py` to check that the Go process receives `-race` in simulated CI. In 4.5 check its absence locally after removing Bash.
2. Remove a required suite, group, shard, the entire `storage-providers` group and only `TestNeonObjectStorage` in turn. Repeat for scripts, frontend, browser, agent, Podman, filesystems and upgrades. Expect a diagnostic and failure before installing suite dependencies, starting services, passing secrets or downloading images, including retries. Other jobs continue, but release stays blocked. Success in `e2e-unit` cannot substitute for `e2e-browser`.
3. An empty shard must have no durations or Go invocation. Only an explicitly optional job may succeed with an empty selection. The MySQL 5.7 image exclusion on arm64 is valid if all required results remain. The slow package list accepts a Linux package excluded on Windows and rejects a deleted package or the separate upgrade suite.

**Shared mechanism.** Add an arbitrary required subtest outside the local plan to the job model without changing the runner. Repeat with each real pair below.

| Group and package | Required subtest |
|---|---|
| `storage-providers`, `internal/modules/storages/internal/providers` | `TestNeonObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_Neon` |
| `logical`, `internal/modules/backups/e2e/postgresql/neon` | `TestBackupAndRestoreOnNeon/restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source` |

Reject missing parents and explicit exclusions of required subtests before preparation. Keep the parent without exclusions and rename or delete its child. Selection must allow execution, but the missing original result must block release even when both parent and renamed child pass. Then supply `go test -json` events with a passing parent. For `skip`, `fail` or a missing child result require nonzero exit, the full name and a blocked release. Accept only the child's own `pass` in the correct package, job and architecture with a successful command. Reject a local substitute's result.

**Local Neon skip.** In runner tests use `backend ./internal/modules/backups/e2e/postgresql/neon -run '^TestBackupAndRestoreOnNeon$/^restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source$'` without `TEST_NEON_DATABASE_URL`. When `TEST_IS_NEON_REQUIRED` is unset or false, check a skip at depth two and exit code zero. When true, require a missing connection string diagnostic and nonzero exit. Do not contact the external service.

**Distribution.** Before removing the old commands compare shard numbers across locales with identical names and weights, including an unweighted test. Add a file for another OS. Compare redistribution with the previous algorithm applied to filtered names. Shard numbers may change. Use a reference selection in permanent tests.

With varying weights and shard counts compare the union of shards against applicable package and test pairs. Each pair belongs in `test-backend` exactly once. A mixed package belongs to one CI group. Check the separate required repeats of agent tests from `other` and Docker scenarios under Podman.

Remove `backend:test-group-packages` and `backend:test-group-tests` from hidden tasks, workflows and instructions. Direct invocations must report an unknown task. Check packages and the filter in the `mise run test-group other-1-of-3` example with substitute test commands. With fixed arm64 artifacts check the header, weights and reproducible generation.

### Windows setup and backend

- **Clean checkout.** Check SQL, a signed MinIO request and diagnostics for guest clock errors, unreachable addresses and bind mounts. Reject corrupt archives before extraction. A missing client or DLL must fail even with a replacement on the system PATH.
- **Desktop.** With `DATABASUS_INSTALLATION` absent from the child environment check normal startup and `--desktop-profile`, paths with spaces and Unicode, the API, restart, independent keys and EXE builds without manual delivery. Check `Europe/Moscow` without external timezone data or Go installation files, `\tmp` and `C:\tmp` sockets and the `pg_restore` name in diagnostics.
- **Bundles.** In `TestCheckClientTools` and `TestShippedBundles` check Desktop without physical utilities on Windows, both distributions on Linux and Docker failure without a required physical utility. On both systems check telemetry shutdown and verify that disabled reports never access the identifier.
- **Server checks.** On Linux check concurrent builds and unexpected lock owner termination. For CloudNativePG check cleanup, startup failure, child termination and resource labels. Check daemon and update scenarios for the agent, physical backups and WAL in `pg17` and `pg19`. Run `TestRecoveryCycle` on Linux and exclude it before image preparation on Windows.
- **SQLite over SSH.** Match the ELF architecture to the server. Check execution, backup data, download, connection and rejection of a substituted platform. Only the reader build receives cross-compilation settings.
- **API cancellation.** Check request acceptance, final status, termination of the utility and its descendants, an independent operation and another backup.

### Backups and restores

**Streaming.** On Windows pipe a valid archive to real PostgreSQL 12–14 clients with one requested core and no filters. Compare restored data. For `unsupported version (81.18)` reproduce the failure and repeat with the fix. Preserve streaming on Linux.

**Disk space.** In `TestStartRestore` use an archive larger than the available space. For each rejection check `409 insufficient_disk_space`, required and free bytes, no new operation and an unchanged target. Check client selection for a newer target and the description in `docs/architecture.md`.

| Request parameters | Result |
|---|---|
| One core, skip user mappings | Reject |
| Four cores for TimescaleDB without filters, `TestGetParallelJobs` confirms one job | Reject |
| One core without filters, each confirmed incompatible Windows version | Reject |
| One core without filters, compatible client | `202` and streaming |

With sufficient space check file removal after success, failure and cancellation. An interrupted download must never start `pg_restore`, write backup data or report a partial restore. An extension installed during TimescaleDB preparation may remain.

**Backup larger than local disk.** In `TestStreamBeyondDiskCapacity` on Linux isolate a process with a read-only root and limited temporary volume. Measure free space. A pg_dump substitute sends a deterministic stream in two parts through the production PostgreSQL code. Even compressed, the stream exceeds free space. Run the production pipeline and storage module in the container. Mount a separate host directory as the local storage destination. The host process confirms the first write before the dump finishes. Check successful delivery, size, restored stream checksum and absence of an intermediate archive during and after transfer.

**Instance backup.** Retry delivery of the encrypted file without a new dump. Check cleanup after expiry and failure on a full disk without publishing a partial copy.

### TimescaleDB shutdown

Check three outcomes on Linux and Windows.

- **Graceful shutdown.** In `TestTimescaleRestoreShutdown` verify that successful cleanup disables restoring mode. If cleanup stalls, restoring mode stays active and the log contains `target database may be left in restoring mode`. In both cases an earlier cancellation yields `CANCELED` and server interruption yields `FAILED` with reason `restore interrupted by application shutdown`.
- **TimescaleDB archive failure.** In `TestTimescaleArchiveFailure` wait for the cleanup connection after an archive error. Cancel through the API in one scenario and stop the server in the other. Both require `FAILED`, a reason containing `cleanup_rows` and `already exists` and no `restore interrupted by application shutdown`. Restoring mode must be off after cancellation and stay active after shutdown during blocked cleanup.
- **Forced termination.** In `TestTimescaleRestoreForcedShutdown` wait until restoring mode is active and `pg_restore` reads the blocked archive. After shutdown verify that restoring mode remains active, the log contains `shutdown steps did not finish within the drain limit` and `backup runs` and the operation remains `IN_PROGRESS`. After restart the same operation receives `FAILED` with reason `Restore failed due to application restart`.

### Frontend and browser

- **Vitest.** On Linux and Windows check paths, `-t` and JSON, including spaces and drive letters. Require failure for a failing test, an empty or missing directory, an incorrect name, a match outside the directory, only disabled or pending tests, a load failure or a missing report. Excluding `scripts` on Windows must not mask failures.
- **UI.** Run `suite browser-ui` alone without Vitest, an application image or the shared database. In a mixed plan run each of the four selected files once. Either side failing must cause nonzero exit. Check shared baselines without updating them, mismatch artifacts and cleanup after interruption.
- **E2E.** Verify Playwright versions in `suite scripts`. In `e2e-unit` with Docker CLI and Compose but no running daemon check the command, read-only access and failure without Node or the script. In `e2e-browser` on Windows x64, Linux x64 and Linux arm64 when available, check JavaScript execution as `pwuser` with Linux Node, controller connectivity and rows after logical restore and both physical restore methods. Check failure without an isolated Docker daemon.
- **Image.** Check a supplied image and a single local build for `e2e-browser`. Remove only the local image. If the build fails, `browser-ui` must still run and the command must fail.
- **Lifecycle.** Check the order of `lifecycle-crashed-runs`, `lifecycle-interruption-checks` and the remaining shards relative to `e2e-browser`. The first two must not overlap other E2E runs in the plan. `browser-ui` may run concurrently. Interrupt the command and separately terminate the controller. Check descendants, cleanup on the next run, isolation of a concurrent run, PID reuse, secret masking and nonzero exit on cleanup failure.

### Lifecycle checks with and without a supplied image

Compare `lifecycle-isolation` locally and in simulated CI with identical sources, platform and `DATABASUS_IMAGE`. The union of shards must match the entire suite. With a supplied image require zero builds, check skips by name and preserve tag and ID after success, failure and interruption. Without an image expect CI failure before building. Locally check independent builds, cleanup and success for all five tests.

| File | Test |
|---|---|
| `test_built_image.py` | `test_builds_an_image_unique_to_the_run_and_removes_it_afterwards` |
| `test_built_image.py` | `test_fails_and_names_the_image_and_keeps_its_directory_when_the_image_cannot_be_removed` |
| `test_built_image.py` | `test_a_later_run_removes_the_built_image_of_a_killed_run` |
| `test_fresh_checkout.py` | `test_runs_without_dependencies_or_an_environment_file_and_writes_only_its_dependency_directory` |
| `test_fresh_checkout.py` | `test_writes_only_its_dependency_directory_when_a_run_fails_after_signing_in` |

### Tooling test selection

Use `scripts/test_plan.py check` and `list` to verify the updated plan, names and filters. Check each file separately on Linux and Windows without Docker or a browser. For a nested directory in an isolated project check path boundaries, matching and incorrect `-t` filters, missing files, skips only and empty reports. Reject entire roots, forbidden layers, absolute paths, backslashes, traversal through `..` and the similar prefix `tooling-extra/`. Success elsewhere must never mask a failed or missing result for a path.

### Simplification checks

The one-time Windows verification in stage 5 is complete. See [native verification results](#native-verification-results) for logs and coverage limits. Repeat affected scenarios for stage 6. Check full runner mode in a small isolated project without running the entire repository.

1. Before and after moving files collect test names with `unittest.TestLoader.discover` from `scripts` using the patterns in Commands and isolation. Account for moves when comparing names. Check for nonempty results, unique names and successful imports. After consolidating fixtures identify the test retaining each removed case's essential assertions.
2. Without global `PYTHONPATH` check mise commands from three directories and imports from E2E. In isolated copies check `test_plan.py check` and `list`, run doctor with `python3 -I` to verify the environment, read versions before mise installation and check Windows commands. Substitute external operations in CI and publishing. Check arguments, exit codes and errors without sending artifacts or accessing secrets.
3. Compare Go plans and actual commands for identical inputs on three platforms. Vary selector and slow package order. Check overlaps, `-run` alternatives sharing a parent at different depths, an unavailable group and an empty shard of an available group. A missing required subtest result must block release. Reject a substituted revision, job, group or platform before execution.
4. For packages with revised constraints compare available test names and exclusion reasons, including direct Go runs. Check that Windows skips server resource preparation and Linux still runs the applicable scenarios. Before changing constraints add missing precise selectors to Selection. Record compilation separately from native execution.

## Not selected

- Select PostgreSQL 12–14 for archive reading compatibility, 17 for the internal database and 19 as the upper bound. Other versions use the same invocation. For MySQL select both boundaries and the first version available on arm64. For MariaDB also check each client family. MongoDB uses one tool pair. Startup checks cover the entire required bundle.
- MySQL 5.7 and MariaDB 5.5 server images are unavailable on arm64. Other image retrieval errors must fail. On Windows exclude Patroni, image upgrade and other server Go tests before preparation. Browser tests still use the image and physical restore. On Linux check locking through Patroni and physical PostgreSQL upgrade and run the entire CloudNativePG package. Other physical chain algorithms are unchanged.
- Check hooks and publication commands locally. Verifying paths and arguments requires no actual release or artifact upload. Network filesystems and Podman require separate environments. Check existing CI selection commands through `suite scripts`. Runner configuration, installers and Electron behavior remain unchanged.
- Select agent, physical backup, WAL and verification packages to check build constraints on Linux. CI retains the separate agent check under Podman.

## Selection

```tests
frontend src/features/edit-notifier
frontend src/shared/lib/test
frontend tooling/runChild.test.ts
frontend tooling/runBrowser.test.ts
frontend tooling/browserShards.test.ts
frontend tooling/vitestSelection.test.ts
suite browser-ui
suite e2e-unit
suite e2e-browser
suite lifecycle
suite lifecycle-interruption-checks
suite scripts
suite review-hooks
suite upgrade
backend ./internal/lib/testplatform
backend ./internal/lib/iox -run '^Test_?ResumingReader'
backend ./internal/lib/testdb
backend ./internal/lib/testwait
backend ./internal/lib/shutdown -run '^TestListenForStopSignal$'
backend ./internal/lib/testcontainers
backend ./internal/lib/process
backend ./internal/lib/privatefiles
backend ./internal/lib/config
backend ./internal/lib/schedule
backend ./cmd/databasus
backend ./cmd/seed_dev
backend ./internal/modules/users -run '^TestListSessions$'
backend ./internal/modules/workspaces -run '^TestListWorkspaces$'
backend ./internal/app -run '^(TestNew|TestCheckClientTools|TestHealthClientTools|TestTelemetryShutdown|TestDesktopTelemetry|TestServerLifecycle|TestServe|TestProbeStorage|TestRunConsoleCommand|TestWalStreamTimings)$'
backend ./internal/app/apptest
backend ./internal/agent/...
backend ./cmd/verification-agent
backend ./internal/engines/postgresql/physical/...
backend ./internal/modules/backups/internal/physical/...
backend ./internal/modules/backups/physicalapitests/...
backend ./internal/modules/verification/...
backend ./internal/modules/databases/internal/providers/postgresqlphysical
backend ./internal/engines/clienttools
backend ./internal/engines/postgresql/shared
backend ./internal/engines/postgresql/internaldb -run '^TestInternalDatabase$'
backend ./internal/engines/postgresql/logical -run '^(TestParseVersion|TestDump|TestRestore|TestTimescaleRestore|TestOpenTunnel)$'
backend ./internal/engines/postgresql/logical/pgrestore -run '^TestGetParallelJobs$'
backend ./internal/engines/mysql -run '^(TestDump|TestRestore|TestParseServerVersion)$'
backend ./internal/engines/mysql -run '^TestSource$/^MySQL_(5[.]7|8[.]0|26)$'
backend ./internal/engines/mariadb -run '^(TestDump|TestRestore)$'
backend ./internal/engines/mariadb -run '^TestSource$/^MariaDB_(5[.]5|10[.]1|10[.]6|12[.]0|13[.]0)$'
backend ./internal/engines/mysqlfamily -run '^(TestCompressionProbe|TestIsCompressionRejection|TestWriteClientConfigFile)$'
backend ./internal/engines/mongodb -run '^(TestDump|TestRestore)$'
backend ./tools/archlint -run '^TestLintConfiguration$'
backend ./internal/lib/logging -run '^(Test_NewRotatingFileWriter_WhenDirectoryIsUnwritable_ReturnsError|Test_BuildSinks_WhenLogFileCannotBeOpened_ReportsFailureAndKeepsStdout)$'
backend ./internal/lib/crypto -run '^(TestOpenOrCreateMasterKey|TestMoveLegacyMasterKeyToFile)$'
backend ./cmd/sqlite-reader
backend ./internal/engines/sqlite/reader
backend ./internal/engines/sqlite
backend ./internal/engines/files
backend ./internal/modules/healthcheck -run '^(TestHealthcheckProbeSqlite|TestHealthcheckPhysicalProbe)$'
backend ./internal/modules/databases -run '^(TestFileScan|TestSqliteDatabase|TestTestDatabaseSettings|TestTestDatabase|TestCreateDatabase|TestUpdateDatabase|TestChangeResourceAddress|TestCopyDatabase|TestCreatePhysicalDatabaseVersions|TestDatabaseSSHTunnel|TestDatabaseSecrets|TestGetPostgresqlPhysicalVerificationSettings|TestPhysicalDatabaseOnNeon|TestPhysicalDatabaseSlotWalLimit|TestPhysicalDatabaseWalSummarization|TestPhysicalLimitedUser|TestSlotWalLimitOperations|TestTestPhysicalDatabase|Test_GetPhysicalBackupTypes)$'
backend ./internal/modules/notifiers -run '^(TestTestNotifier|TestTestNotifierSettings)$'
backend ./internal/modules/storages/internal/providers -run '^(TestFileOperations|TestSaveFileStreaming)$'
backend ./internal/modules/storages/internal/providers/local
backend ./internal/modules/storages/internal/providers/ftp -run '^TestSilentTransferReply$'
backend ./internal/modules/storages -run '^(TestTestStorage|TestStorageFileCleanup|TestDeleteStorageRegistrationRace|TestTestStorageSettings)$'
backend ./internal/modules/backups -run '^(TestStorageWriteIncidents|TestStartRestore|TestDownloadSqliteBackup|TestCancelLogicalBackup|TestCancelRestore|TestBackupConfigStorageSync|TestDeleteDatabaseWithPhysicalBackups|TestMovePhysicalBackupConfigToAnotherStorage|TestPhysicalStorageRemovalImpact|TestSavePhysicalBackupConfig|TestSavePhysicalBackupConfigStorages|TestTransferDatabase)$'
backend ./internal/modules/backups/internal/pipeline -run '^(TestNewPostgresqlSizeEstimate|TestStreamDumpToStorage|TestStreamBeyondDiskCapacity|TestLogicalBackupProgress|TestRestoreFromStorage|TestBackupRoundTrip)$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|13|14|17|19)$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresqlOverSshTunnel$'
backend ./internal/modules/backups/e2e/postgresql -run '^(TestTimescaleRestoreShutdown|TestTimescaleRestoreForcedShutdown|TestTimescaleArchiveFailure)$'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|8[.]0|26)$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$/^MariaDB_(5[.]5|10[.]1|10[.]6|12[.]0|13[.]0)$'
backend ./internal/modules/backups/e2e/mongodb -run '^TestBackupAndRestoreMongodb$/^MongoDB_(4[.]2|9[.]0)$'
backend ./internal/modules/backups/e2e/sqlite
backend ./internal/modules/backups/e2e/files
backend ./migrations -run '^(TestPhysicalBackupCopiesMigration|TestPhysicalSourceClusterMigration)$'
backend ./internal/modules/storages/internal/files -run '^(TestLocalWriteFailures|TestRunPass)$'
backend ./internal/modules/instancebackups/internal/snapshot -run '^TestProduceAndImport$'
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestJournalStatus|TestStartupRecovery|TestInterruptedPublication)$'
backend ./internal/modules/instancebackups -run '^(TestStartInstanceBackup|TestEncryptedSpoolWriteFailure|TestDeliverInstanceBackup|TestGetInstanceHealthWithDatabasusBackups|TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation)$'
backend ./internal/modules/instancebackups/e2e
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19
backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg
backend ./internal/modules/backups/e2e/postgresqlphysical/pg18 -run '^TestPhysicalBackupAcrossPgUpgrade$'
backend ./internal/modules/backups/e2e/postgresqlphysical/patroni -run '^(TestPatroniFixtureLifecycle|TestPatroniRecoveryPostgres17|TestPatroniRecoveryPostgres19)$'
```
