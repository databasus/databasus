# Testing

A backup is worth something only if it restores. Proving that takes real database servers. Databasus tests therefore run the real application against servers in containers and check what a caller observes. Most tests create their data through the HTTP API, the same way a user does.

An agent checks a change with the tests its [test plan](#test-plans) selects, as [the project rules](../AGENTS.md#skills-and-review-workflow) require. [Checking work](#checking-work) describes the selection. To repeat one failing test while fixing it, call its runner directly with a command from [Commands](#commands).

This document describes the kinds of tests, what they share and how runs are organized, in that order. The [testing skill](../.agents/skills/testing/SKILL.md) explains how to write one test, and [architecture.md](architecture.md) describes the code the tests rely on.

## Principles

- A test checks what a caller observes: the backend's HTTP API, an engine's behavior against a real database server or a frontend screen.
- Our own database, modules and services are never mocked. Fakes replace only systems we cannot run locally and failures that are unsafe to cause for real.
- Independent tests run in parallel within and across packages. They also run alongside runs from other worktrees on the same machine.
- Tests that change process environment settings or share a bounded engine-version fixture stay sequential.
- Independent suites of one run start together. Runs aim to saturate the machine, as [Resource usage and parallelism](#resource-usage-and-parallelism) describes.
- A test that passes alone but fails beside other suites has a defect in the test. Such a test waits for the condition it depends on or gets a time limit that matches the operation. It is not moved out of the concurrent run or retried.
- A test never takes a shared resource under a fixed name.
- Every check runs locally. [Checking work](#checking-work) lists which suites CI repeats.

## Which tests to keep

**What observable regression would escape if we deleted this test?** Reuse existing checks. Look for duplicates to remove and setup to simplify. Add missing assertions to the nearest integration or E2E scenario. Justify a new fixture by the risk that scenario cannot reasonably cover. Name the surviving check for each distinct risk. State which outcomes become manual checks and which lose coverage.

Plan user journeys in `tests.md` first. Use E2E for workflows across components and integration tests for individual contracts and failure paths. Map each outcome to a scenario. For a unit test, explain which pure decision or boundary the real application cannot exercise reliably, safely or at reasonable cost.

Weigh likelihood, harm and maintenance cost during planning. For a speculative failure with little harm and a safe retry, give an actionable error. Skip elaborate recovery, cleanup and dedicated fixtures. Consider a one-time experiment if permanent automation adds little. **When in doubt, ask the user during planning** what to keep. Explain the cost, impact, retry safety and lost coverage.

Preserve agreed guarantees, required API and platform checks, known regressions, access boundaries, data integrity, required cleanup and protection against duplicate effects. Keep counts and ordering when the contract requires them.

| Candidate | Decision |
|---|---|
| A restore E2E checks the recovered rows. A unit test checks that restore was called. | Delete the unit test. |
| Fifteen invalid ports reach the same rejection path. | Keep representatives of distinct failures and meaningful boundaries. |
| A test expects three calls to a private helper. | Check the visible result. Keep an explicit retry limit if required. |
| A rare list read failure needs a separate network simulator. | Use the shared error scenario and show how to retry. |
| Checking month boundaries through a live scheduler would take weeks. | Keep a focused unit test of the calculation. |
| Recovery could reset the wrong cluster. | Keep the refusal check. A successful restart cannot establish it. |
| A backup test checks only HTTP success. | Restore a known row and verify it. |
| A test assumes a temporary password filename. | Check access and cleanup using the file supplied to the tool. |
| A query rewrite breaks a test with no observable change. | Verify the response or persisted data through the public operation. |

Use roughly **1:1** handwritten test to implementation lines to spot costly fixtures across a feature. Count new files, drivers, helpers and scripts with tests, and shipping and build code with implementation. Exclude generated files, dependencies, lockfiles, binaries and documentation. Skip the ratio for test-only repairs. Never enforce a quota, compress code or delete unique coverage to reach it.

See the [manual reviewer check](../.opencode/plugins/review-gate/prompts/test-review-cases.md) for examples to run when changing review prompts.

## Layers

Paths under `internal/` are inside `backend/`. The table distinguishes the test surfaces and the real systems each needs.

| Layer                     | What it checks                                                                                                      | Where it lives                                             | What is real                                                                                             |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| Module API tests          | the behavior of each module through its HTTP operations, and that every response matches the contract               | `internal/modules/<name>/*_test.go`, package `<name>_test` | the application, the internal database, HTTP; external systems are fakes                                 |
| Engine tests              | connecting, privileges, dumping and restoring against every supported server version                                | `internal/engines/<engine>/*_test.go`                      | the database servers in containers                                                                       |
| Backup and restore tests  | a full backup → restore cycle per engine and version, logical and physical, including SSH tunnels, TLS and failover | `internal/modules/backups/e2e/`                            | the application, source and target servers, storages in containers, the recovery script; a Neon project for the [Neon tests](#neon-tests) |
| Databasus recovery-cycle tests | a Databasus backup recovered on a fresh server, then user-database restores from it | `internal/modules/instancebackups/e2e/` | the candidate image with its internal database, remote storage, source and target servers in containers |
| Agent tests               | the verification agent's verification pipeline, and the agent against a real backend                                | `internal/agent/**`, `internal/agent/e2e/`                 | the backend from the test harness, Docker or Podman                                                      |
| Migration tests           | a migration keeps and converts existing rows, on upgrade and on rollback                                            | `backend/migrations/*_test.go`                             | the internal database, empty or fully migrated as the test asks                                          |
| Architecture linter tests | each rule of the linter fails on a violation and passes on clean code                                               | `backend/tools/archlint/*_test.go`                         | the linter on fixture modules; no database                                                               |
| Upgrade tests             | an instance of the previous release keeps its data after an upgrade to the current code, and its backups restore    | `backend/e2e/upgrade/`                                     | both images, real data written through the API                                                           |
| Filesystem tests          | the image on the host filesystems and permission setups that users run                                              | `e2e/docker-storage/`                                      | Docker on the host                                                                                       |
| Browser end-to-end suite  | the critical path, sign-in with two-factor sign-in and workspace resources through the screens of the application image | `e2e/browser/` | the image, its internal database, PostgreSQL 18, Chromium, a Mailpit mail server, an isolated recovery runner and Docker daemon |
| Frontend tests            | screens for every answer the contract allows                                                                        | `frontend/src/**/*.test.tsx`                               | the components; the network is mocked through `mockApi`, typed by the contract                           |

- Module API tests cover most behavior. A module whose API tests outgrow one package may split them into test-only packages under its directory, such as `internal/modules/backups/physicalapitests/`.
- A unit test without the application is only for pure logic that has no HTTP entry point or is too slow to enumerate through HTTP. Examples are the scheduler's decision function, retention arithmetic, WAL position math, manifest reconstruction and parsers.

## The test application

Backend tests build the same application composition as the server. They therefore exercise real routing, middleware, modules and wiring. Each instance owns an isolated internal database, directories, encryption key, service state and lifecycle. External systems use the substitutes that the [testing skill](../.agents/skills/testing/SKILL.md#unit-tests-and-fakes) permits.

A movable clock makes schedules deterministic. Background jobs stay stopped by default. Tests advance time and run individual passes explicitly; a pass is one round of a job's work.

Tests of live scheduling can start selected jobs. They do so without replacing the production mechanism and without shortening an interval whose latency is under test. The [test application](../backend/internal/app/apptest) owns these setup and lifecycle options.

### Talking to the application

Tests create data and observe outcomes through real HTTP. Contract-checking clients validate status, content type, bodies and field formats for both the user and agent APIs. Binary responses remain streams rather than being read eagerly. The testing skill defines the few cases where direct SQL is allowed.

### Live jobs and real time

Live physical backup jobs and tests serving a real agent use system time for execution, heartbeats and rate limits. Physical duration, progress and stall detection follow real time even when the schedule clock is fixed.

A scheduler pass dispatches work, and tests wait for its completion through the API.

- Physical cleanup still requires explicit passes.
- Streamer management needs live-job mode.
- Seed timestamps with enough margin for live processing.
- Use explicit passes for negative checks, and wait for positive outcomes from live jobs.

### Restarting and cleanup

A restart drains jobs and module work before startup recovery and resumption.

Cleanup stops all instance-owned work before it closes the instance's dependencies. Work that outlives cleanup fails the test.

Several test applications can coexist, and stopping one must leave the others usable.

## Isolation

Tests from every worktree on a machine share one Docker daemon. Nothing a test creates may therefore collide with another test's resources.

- **Internal database.** All worktrees share one test PostgreSQL server. A test run never stops it.
  - Each test gets a uniquely named database from a template matching its migrations. Template creation is coordinated across concurrent runs.
  - Passing tests drop their databases. Failing tests retain them and print their addresses. Stale, unused databases are collected automatically.
- **Database servers for engines.** Tests reuse a source server inside its engine-version scope, the group of tests that share one server version. Each scope stops its container before starting the next version.
  - Booting a server for every scenario is too slow, and keeping every version at once uses too much memory. Independent top-level scopes can overlap.
  - The servers keep data in memory with durability off.
  - Tests sharing a server give a unique name to every database, role, schema and replication slot.
- **Storages.** Each test uses its own bucket, container or directory.
- **Docker networks.** Every network a test creates itself takes a random `/24` subnet from the test network range `10.160.0.0/11`. That range lies outside Docker's default address pools, which stay free for networks that cannot choose a range, such as those of the earlier agent release in the upgrade test. On an overlap, the test retries.
  - This holds for backend tests, the upgrade test and browser end-to-end runs.
  - The backend [container fixtures](../backend/internal/lib/testcontainers) and the browser suite's [supervisor](../e2e/browser) each follow the convention separately, because the browser suite imports no backend code.
  - Stale networks are collected automatically. A killed run or a Docker restart can leave networks behind. Each backend test process removes them once: the networks in the test range that are older than an hour and have no running container.
  - With Docker on firewalld, every network is an interface in the firewall zone, and each one slows network creation further.
- **Images.** An image a run builds has a tag no concurrent run uses, and the run removes it when it ends.
  - A managed run tags its own application image as `databasus-test-run:<run ID>`. Cleanup removes the tag only when its image ID matches the recorded build. Later runs use different tags. After a forced termination, check the run ID and image ID before removing a leftover tag.
  - The direct upgrade command builds `databasus-upgrade-test:<run ID>`.
  - An image named through `DATABASUS_IMAGE` is used as given and never removed.
- **Everything else.** Ports come from `127.0.0.1:0` or `httptest`, and files from `t.TempDir()`. Containers and processes get unique names and labels, and `t.Cleanup` removes them.
- **Shared sources.** Local and CI preparation never reset shared source servers. Seed tests own their logical and physical source containers. Development compose sources stay available to `mise run run`, and test cleanup never removes their databases, roles or replication slots.

## Resource usage and parallelism

Tests should keep the machine busy. A run that waits while CPU, memory and disk sit idle has a defect to fix.

### Reference machine

Local runs assume a [development VM](how-to-setup-vm.md) with:

- about 32 GB of memory for the entire run, whether it runs selected packages, `mise run test-change` or `mise run test`;
- 16 logical CPUs (vCPUs), which set Go's default parallel test limit;
- free disk space that grows with concurrency, both on Docker's storage and in the temporary directory.

More memory and CPUs are welcome and shorten the runs. Fewer CPUs, down to the [minimum of the VM setup guide](how-to-setup-vm.md#cpu), only make them slower.

Disk space needs a wide margin rather than an exact figure. Durable fixtures write data and WAL, and tests keep backups in temporary directories.

When Docker keeps its data in an image file on the root filesystem, that file grows into the root filesystem's free space. If that space runs out, the run fails and the host can stall or restart.

### What bounds a run

- **CPU** does not. Load above the core count is acceptable. Most tests wait on containers and the network, so the cores stay busy only when many tests run at once.
- **Free memory and disk space** do.
- **No test or package caps its own concurrency with a constant.** The runner's limits decide. When a resource requires a limit, the runner sets it from a measurement and states the reason beside it.

### Time targets

| On the reference machine | Time |
|---|---|
| Target for one package, or a few packages run together | about 5 minutes |
| Limit | 10 minutes |
| Runner timeout per package | 15 minutes, so an overrun fails instead of hiding; 60 minutes for the slow packages and 30 for the upgrade test, which share the Docker daemon with every other suite of the run |
| `mise run test`, with test images present and a warm build cache | about 10 minutes; limit 20 minutes |

A test that exists to observe real time may take longer. It runs beside the others, so it does not stretch the critical path.

### Parallelism in local runs

Go runs tests marked with `t.Parallel()` concurrently inside one test binary, up to `-parallel` at once. By default that is the number of logical CPUs.

Every test owns its internal database, containers, ports and files, as [Isolation](#isolation) describes. Tests therefore need no coordination beyond the shared engine-version scopes.

Each command adds its own layer on top:

- **`mise run test`** runs the default suites. Run the [Linux package checks](#linux-desktop-packages) separately. Backend packages run in two groups at once: the slow packages and all the others.
  - Slow packages mostly wait on containers and get a lower package limit. The group already lasts as long as its longest package, so a higher limit only adds memory.
  - Slow packages also get a parallel test limit. Their tests start containers, and the Docker daemon they share is the bottleneck. With one test per logical processor, dozens of Patroni clusters start at once. Container stops and network removals then outlast their deadlines, and the group fails and leaks containers.
  - Other packages mostly compute and get a higher limit.
  - The [test runner](../scripts/run_tests.py) owns the numbers.

  Every other suite starts beside the backend groups, each as soon as what it needs is ready:
  - The frontend tests, the [crashed-run probes](#browser-end-to-end-suite), script tests, review hook tests, the browser suite's unit tests and browser UI start at once.
  - The application image builds once at the start, and then the upgrade test runs against it.
  - The crashed-run probes and then the lifecycle interruption checks run while no other browser run of the command is active. They run one probe after another, and no other browser run may overlap them. They therefore go first, beside the backend packages and the suites that start no browser run.
  - After them, the browser end-to-end scenarios and the other lifecycle probes run together. The probes are split into parts that several processes run, because one process runs its probes one after another.

  A failed suite stops no other suite. Only a failed image build keeps the suites that run the image from starting.

  The run ends with a summary of each suite's outcome and duration, the build's duration and the total. All three managed commands write separate logs to `temp/test-<run ID>.log` in the checkout.
- **`mise run test-change <change>`** runs a [test plan](#test-plans)'s selection on the same schedule, with the same limits and timeouts, starting only what the plan selects.
- **Browser UI** takes its worker count from its runner. Locally that is half the host's logical processors rounded up, and at least two. In CI it is two per shard.
- **A direct package run** uses Go's defaults and gets the whole machine.

### Parallelism in CI

CI combines parallel jobs with parallel tests:

- Each group or shard runs on its own runner. The longest check decides the wait, not the sum of all checks, and a slow runner holds back only its own shard.
- Runners are available with up to 16 vCPUs and 32 GB RAM. Substantial aggregate concurrency is available, so use a 16-vCPU runner when a suite benefits from it.
- Small jobs use small runners, so they consume less of the paid runners' shared vCPU concurrency quota.
- Larger runners and higher test parallelism are chosen from measured runtime and peak memory, within the runner's 32 GB budget. Two concurrent tests is not a general limit.
- A long package is split into several top-level tests. Their [recorded weights](../backend/test-shard-weights.txt) let the shards balance it. The weights are arm64 durations from one CI run: every backend check keeps its test durations as an artifact, and `mise run backend:refresh-shard-weights <run id>` rewrites the file from them.

[CI](#ci) describes groups and shards.

### Storage speed

Container creation and small synchronous writes also limit speed. [Where the VM disk lives](how-to-setup-vm.md#step-3-choose-where-the-vm-disk-lives) describes the storage considerations.

## Waiting

The [testing skill](../.agents/skills/testing/SKILL.md#waiting) defines condition-wait limits and their exceptions. Lint rejects fixed sleeps and `Eventually`. Move the injected clock when time drives behavior.

Go's timeout covers the whole package. A call that hangs outside a bounded wait can therefore still consume that timeout.

## Physical schema recovery tests

Physical recovery tests start the recovered server and verify data, schema and generated-ID writes. They cover full and incremental chains, and point-in-time recovery across transaction boundaries.

PostgreSQL permits sequence gaps. Recovery checks therefore prevent ID reuse without assuming consecutive allocations.

The [physical suites](../backend/internal/modules/backups/e2e/postgresqlphysical) and their [shared fixtures](../backend/internal/app/apptest/physicaltest) own the detailed scenario matrix.

Run the schema and sequence scenarios from the repository root with the pinned tools:

```sh
TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^TestRestorePhysicalSchemaAndSequences' \
  ./internal/modules/backups/e2e/postgresqlphysical/pg17 \
  ./internal/modules/backups/e2e/postgresqlphysical/pg18 \
  ./internal/modules/backups/e2e/postgresqlphysical/pg19
```

## Patroni physical backup tests

The Patroni suite exercises physical backup and recovery through a real highly available PostgreSQL source. Unlike the reusable engine servers, these sources use disk-backed data and durable settings.

- Every scenario owns its resources and tests cleanup on failure and interruption.
- Scenarios are grouped into top-level tests by family and PostgreSQL major version, so CI can spread them across shards.
- The runner's parallel limit alone decides how many clusters run at once.

Prepare Docker, the shared test PostgreSQL server, pinned tools and client bundles as described in [Commands](#commands). The initial fixture build needs network access; later runs can reuse its build cache.

Missing tools and build failures fail the suite rather than skip scenarios. The [fixture README](../backend/internal/lib/testcontainers/testdata/patroni/README.md) owns dependency and build details.

Run the complete matrix from the repository root:

```sh
TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -timeout 15m \
  ./internal/modules/backups/e2e/postgresqlphysical/patroni
```

Use Go's `-run` filter to repeat an individual scenario. [PostgreSQL with Patroni](postgresql-patroni.md) explains endpoint routing, external slot ownership and recovery gaps.

## CloudNativePG physical backup tests

The CloudNativePG (CNPG) suite checks physical backup and recovery on PostgreSQL 17 and 18 while Kubernetes manages the source's primary. Sources use disk-backed data and durable settings, as in the Patroni suite.

Each package run owns disposable Kubernetes clusters running k3s, a lightweight Kubernetes distribution.

- Scenarios share k3s but own separate namespaces and PostgreSQL clusters.
- The suite never uses or changes the developer's Kubernetes configuration.
- Independent scenarios run in parallel up to the runner's limit. When a shared k3s reaches capacity, the suite starts another one instead of limiting scenario concurrency.
- CI shards split scenarios by family and PostgreSQL major version.
- A k3s start that exceeds its startup limit marks the host as overloaded for the rest of the package run, child processes included. Every later k3s start then fails at once and names the first failure, and cluster cleanup gets a two-minute limit, so a starved runner fails the shard in about one startup limit.

The suite needs:

- rootful Docker on Linux, with k3s container addresses reachable from the host;
- a Docker daemon that allows privileged containers, which k3s requires;
- raised [inotify limits](how-to-setup-vm.md#inotify-limits-for-cloudnativepg-tests);
- the [`br_netfilter` kernel module](how-to-setup-vm.md#bridge-netfilter-for-cloudnativepg-tests) loaded in the kernel that runs Docker;
- Docker, the shared test PostgreSQL server, pinned tools and client bundles as described in [Commands](#commands).

Missing prerequisites fail the suite rather than skip scenarios. The [fixture README](../backend/internal/lib/testcontainers/testdata/cnpg/README.md) owns dependency records and image preparation details.

Run the complete matrix from the repository root:

```sh
TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -timeout 15m \
  ./internal/modules/backups/e2e/postgresqlphysical/cnpg
```

Use Go's `-run` filter to repeat an individual scenario. [PostgreSQL with CloudNativePG](postgresql-cloudnativepg.md) explains the source configuration, slot synchronization and recovery limits.

## Cloud S3 tests

Use dedicated private test buckets shared with CI. Copy the commented settings from [`.env.example`](../.env.example) to `.env` and uncomment only the services you use. Keep the example commented so mise preserves injected values. Run `mise exec -- go -C backend test -count=1 -v ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage'`. Garage and MinIO run locally. With `TEST_IS_CLOUD_S3_REQUIRED` unset, empty or `false`, only completely unconfigured services skip. Set it to `true` to require all eight configurations across seven clouds, including restricted B2. Partial settings and other flag values fail.

Prefix each endpoint below with `https://` and use port 443. Grant bucket location, versioning and inventory reads, object read, write and deletion, and multipart operations including listing parts and aborting uploads. On versioned buckets include version and marker listing and deletion, Object Lock configuration, retention and legal hold reads and explicit retention writes. Keep administration separate. Rotate both keys together in local settings and repository secrets, verify the new credentials, then revoke the old pair.

| Service | Endpoint and bucket setup |
|---|---|
| AWS | `s3.<region>.amazonaws.com`. Use the same keys and region for two different buckets. Enable versioning and Object Lock without default retention on `TEST_AWS_S3_BUCKET`. Never enable versioning on `TEST_AWS_S3_PLAIN_BUCKET`. |
| B2 | `s3.<region>.backblazeb2.com`. Enable Object Lock without default retention. |
| B2 restricted | Use a separate private bucket with Object Lock disabled. Set `TEST_B2_RESTRICTED_S3_*` with a Read and Write key scoped to this bucket in the B2 console. Omit the Object Lock permissions above. Use separate keys for local runs and CI. |
| R2 | `<32-hex-account-id>.r2.cloudflarestorage.com`. Use an unversioned bucket and an Object Read and Write token scoped to that bucket. Set a [one-day native lock](https://developers.cloudflare.com/r2/buckets/bucket-locks/) only on `databasus_locked/`. |
| GCS | `storage.googleapis.com` with signing region `auto`. Use a private bucket that has never had versioning enabled. Disable soft delete and retention. Use HMAC keys for a dedicated service account with Storage Object User and Storage Bucket Viewer on this bucket only. |
| UpCloud | `<service>.upcloudobjects.com`. Use the S3 port and an unversioned bucket. Like R2, this service uses region discovery. |
| Neon | `<branch>.storage.c-<number>.<region>.aws.neon.tech`. Use a dedicated Neon project with no production data, versioning or locks. |
| Supabase | `<project-ref>.storage.supabase.co/storage/v1/s3`. Keys cover the project. Use a dedicated project and confirm versioning and locks are off before testing. |

Keep `databasus_e2e_` unlocked. Protected test files can remain in the bucket after retention ends. Tests leave cloud lifecycle settings unchanged.

Each run owns only its random prefix. Never delete objects of uncertain ownership or protected versions.

## Neon tests

Use a dedicated Neon project with no production data. The logical backup test creates databases and roles, backs up and restores the test database and sweeps abandoned test databases across the project. Set `TEST_NEON_DATABASE_URL` locally. CI requires it with `TEST_IS_NEON_REQUIRED=true` in the logical group. [Neon Object Storage](#cloud-s3-tests) uses separate settings.

## Databasus recovery-cycle tests

These tests prove that a Databasus backup brings back a working instance on a server that never saw the original one:

1. The target receives only the archive and the master key.
2. It recovers at startup or through UI import.
3. It then restores user databases from the recovered catalog.

The tests run the candidate application image, the image under test, in containers. When no image is supplied, they build it from the checkout. They remove only their own containers and volumes.

[Commands](#commands) lists the run.

## SQLite and file host tests

SQLite has no server, so its tests run against SSH servers that hold the database file instead of against server versions. File backups read the same servers over SFTP, so their tests use these hosts too. The images live in `internal/lib/testcontainers/testdata/sqlite_host`, and their README lists the accounts.

- **Hosts instead of versions.** Debian brings glibc with GNU coreutils and findutils. Alpine brings musl with the busybox tools. Neither has `sqlite3`, because a backup must work without it. The SQLite engine tests and the SQLite backup tests run each scenario that depends on the host on both.
- **Variants.** A Debian variant adds `sqlite3` for an application that writes during a backup. Another reports a different platform through `uname`. A run option mounts the owner's home without the right to run files.
- **Permissions.** Three accounts stand for the owner of the database files, a member of their group and an outsider, so a test sets the file modes and checks what each one may copy.
- **Database files.** A test creates the database on the test machine and copies it into the container, or writes it with the variant's `sqlite3`.
- **File trees.** A file backup test builds its tree in the Debian host as root, with the modes and owners it checks, and extracts the downloaded archive there with GNU `tar` and with `bsdtar`. The host serves the `sftp` subsystem, and a run option starts it without the subsystem. The SFTP storage test container covers an SFTP-only account locked into its home directory.

## Verification agent end-to-end tests

These tests run the real agent binary against a real backend. They prove that the two agree on the contract and can restore a backup.

The separate agent unit-test command needs neither a container engine nor the test database. [Commands](#commands) lists both runs and the rootful Podman subset. Source servers still use Docker in that subset.

- **Allowed stand-in.** A forwarding gateway may delay traffic or reduce a claimed resource budget. It never creates verifications or accepts reports in the backend's place.
- **Concurrency.** Tests and separate runs may overlap through unique resources, and the scenarios of `TestVerifyBackup` run in parallel. Restore containers have no network, so the agents take nothing from Docker's address pools.
- **Cleanup.** Each scenario waits for its containers to disappear and explicitly cleans up detached daemon PIDs. Failed scenarios print agent output and logs.

## Frontend tests

Screen tests render real components and mock only the network, typed by the contract. They therefore cover every answer the contract allows. The [testing skill](../.agents/skills/testing/SKILL.md#frontend-screen-tests) gives the authoring rules.

- **Environment.** Screen tests select happy-dom with `// @vitest-environment happy-dom` on the first line. Pure logic, API and architecture fixtures keep the default node environment.
- **Rendering.** The [shared test infrastructure](../frontend/src/shared/lib/test) supplies real providers, isolated query state, routing, locale, theme and Strict Mode. Whole-application tests use the app-level renderer, because the application supplies its own providers and browser router.
- **HTTP.** Contract-typed mocks declare finite methods and paths.
  - They fail teardown on unexpected requests, even if the component catches the error.
  - Controlled responses expose overlapping work without timers.
  - A cancelled request is a settled transport outcome.
  - Strict Mode setup counts do not imply an equal number of HTTP requests.
- **Cleanup.** Unmount before settling pending responses, then restore browser state, globals and clocks.
  - Session changes and unmount clear owned query state.
  - Components own timers, listeners and late-response guards.
  - Wait for observable dispatch before changing a pending action's session.
  - Polling tests assert reads and cleanup rather than library internals.
- **Limits.** Test and condition-wait limits are shared across the suite.
- **Tooling.** Expected-failure fixtures run in isolated child processes. Browser scenarios stay outside unit-test discovery.

## Browser UI tests

These tests exercise the production build in a real browser. They cover what happy-dom cannot establish: geometry, focus, fonts and images. Screen tests stay the faster layer for overlapping responses and editing-session policy.

The [browser UI command](#commands) needs Docker and no backend services, because HTTP responses are finite synthetic fixtures.

- **Isolation.** Each run uses a pinned browser environment and an unprivileged container with its own temporary checkout and private preview server. It publishes no host port and cleans up only its own resources.
- **Architectures.** Native amd64 and arm64 use the same committed references and exact pixel comparisons. Other architectures fail before scenarios. Reference updates require the explicit command below.
- **HTTP.** Finite contract fixtures fail teardown on undeclared requests or page errors, even if the application catches the failure. Only same-origin GET navigation and static resources pass through.
- **References and artifacts.** [Browser fixtures](../frontend/browser) own scenarios, visual references and runner probes.
  - Missing or changed images fail an ordinary run.
  - Inspect changes after the explicit reference-update command.
  - Failed runs save artifacts under `frontend/browser-results/` for local inspection and CI upload.

## Browser end-to-end suite

These tests exercise the application image through its screens. Scenarios and fixtures import no backend or frontend code and use no paths into those trees.

The suite needs Docker with `image save --platform` support and the pinned tools. It needs no `.env`, running application or shared test database.

The standalone command tests `DATABASUS_IMAGE` when it is set, or builds an image from the checkout. CI requires an explicit image.

- **Isolation.** Each run has its own application, source database, browser, recovery runner and private Docker daemon.
  - Runs may overlap without taking a lock or conflicting with development ports.
  - The private engine requires privileged containers. Its Unix socket and writable data volumes belong only to that run.
  - The host engine socket is never mounted, and only the browser publishes a host port.
- **Evidence.** Success requires actual restored data in running databases, not screen status alone. Scenarios execute the recovery commands the interface presents, and they validate the selection together with the canonical URL. The [suite](../e2e/browser) owns scenario coverage and recovery-runner setup.
- **Prerequisites.** Recovery setup needs network access for its packages and any missing pinned images. Nested recovery uses a locally supplied image. The setup supports Host tools and Docker recovery without rewriting the displayed commands.
- **Cleanup.** Success, failure, interruption and crashed-run recovery remove only the run's resources, including nested containers and any image it built.
  - Removal failures fail the run.
  - Failed runs print bounded diagnostics with credentials and tokens masked.
  - A diagnostic failure cannot prevent cleanup.
- **Checks of the suite.** Separate commands exercise unit logic and lifecycle failures, interruptions and overlapping runs. [Checking work](#checking-work) selects these checks, including the standalone lifecycle-command interruption check.
- **Crashed-run probes.** Every browser run first removes what crashed runs left behind, anywhere on the machine. A crashed-run probe kills a run or prevents its cleanup. It then expects its own later run to remove the remains. The probe therefore gives a reliable result only while its caller starts no other run.
  - Such a probe registers its teardown through the lifecycle suite's shared fixture, which marks it automatically.
  - `mise run e2e:lifecycle` takes `--only-crashed-run-probes` or `--without-crashed-run-probes`, alone or with a group. A caller can thus run the other probes concurrently and these alone.
  - `--shard INDEX/COUNT` splits a selection into parts for several processes.
  - A browser run started meanwhile from another worktree can still remove a crashed run first. The suite takes no machine-wide lock against that race.

## Checking work

An agent checks a finished change with `mise run test-change <change>`, which runs the selection of the change's [test plan](#test-plans). Only a person may start `mise run test`, which runs the default suites. CI runs the applicable release suites. The review hooks and lifecycle interruption checks run locally. CI requires the [native Desktop tests](#native-desktop-tests) on Linux x64, Linux arm64 and Windows x64, all 21 native [Linux package checks](#linux-desktop-packages), and [Windows installation and recovery](#windows-desktop-installation).

- For work outside an OpenSpec change, run the affected package or screen tests directly.
- For a presentation change, run the frontend checks and verify the affected layout in a browser.
- Documentation-only changes need no test run.

`mise run test` includes the following checks, subject to [platform availability](#platform-test-groups). Full runs require the [Desktop prerequisites](#native-desktop-tests).

- every backend package except the upgrade test, which runs as its own suite;
- the frontend unit and screen tests and frontend browser UI;
- both native Desktop steps;
- the upgrade test;
- the browser end-to-end suite and its unit, lifecycle and interruption checks;
- the script and review hook tests.

Podman and filesystem tests remain separate, because they require additional host setup. `mise run test`, `mise run test-change` and `mise run test-group` hold the same machine-wide lock through cleanup, so runs from several worktrees take turns. A direct package test takes no such lock.

[Slow-package selection](../backend/test-slow-packages.txt) bounds container load. Register a package there when it starts containers or networks, or when it runs for over a minute. Unlisted packages run in the other group. The [test runner](../scripts/run_tests.py) owns process limits, package timeouts and the order of the suites.

A break in the backup pipeline can pass every module test. When a change touches that pipeline, its plan selects the affected packages in `backend/internal/modules/backups/e2e`.

### Platform test groups

For an OpenSpec change, select only the tests the diff can break. On Ubuntu, `mise run test-change <change>` runs the part of that selection applicable to the host. CI selects its own groups independently of the plan. The review hook suite and the separate lifecycle interruption checks run only locally.

[Platform rules](../backend/internal/lib/testplatform/groups.json) assign each test to a group. A new package defaults to the common group. A new test inherits its package's group. The closest package path wins, and an explicit test name takes precedence. For example, `apptest.TestNew` runs everywhere while `apptest.TestPhysicalStartupWork` needs the physical backup group. When adding a shared test to a server package, make the package common and assign its server tests explicitly.

<!-- platform groups -->
| Platform test group | Linux x64 | Linux arm64 | Windows x64 |
|---|---|---|---|
| Common logic, API, migrations and schedules | Yes | Yes | Yes |
| Logical PostgreSQL, MySQL, MariaDB and MongoDB backups and restores | Yes | Yes | Yes |
| SQLite over SSH, files and SFTP | Yes | Yes | Yes |
| SQLite reader self-removal on the Linux SSH server | Yes | Yes | No |
| Storage and notifications | Yes | Yes | Yes |
| File privacy, processes and cancellation through the API | Yes | Yes | Yes |
| Desktop startup and client checks | Yes | Yes | Yes |
| Native Desktop application | Yes | Yes | Yes |
| Debian 12 Desktop package (opt-in) | Yes | Yes | No |
| Debian 13 Desktop package (opt-in) | Yes | Yes | No |
| Ubuntu 22.04 Desktop package (opt-in) | Yes | Yes | No |
| Ubuntu 24.04 Desktop package (opt-in) | Yes | Yes | No |
| Ubuntu 26.04 Desktop package (opt-in) | Yes | Yes | No |
| Fedora 45 Desktop package (opt-in) | Yes | Yes | No |
| Rocky 10 Desktop package (opt-in) | Yes | Yes | No |
| AlmaLinux 10 Desktop package (opt-in) | Yes | Yes | No |
| CentOS Stream 10 Desktop package (opt-in) | Yes | Yes | No |
| openSUSE Tumbleweed Desktop package (opt-in) | Yes | Yes | No |
| Arch Linux Desktop package (opt-in, x64 only) | Yes | No | No |
| Ubuntu 24.04 GNOME Desktop session (opt-in, x64 only) | Yes | No | No |
| Server image and upgrades | Yes | Yes | No |
| Physical PostgreSQL backups, WAL, Patroni and CloudNativePG | Yes | Yes | No |
| Docker restore verification and verification agent | Yes | Yes | No |
| Frontend | Yes | Yes | Yes |
| Browser UI, end-to-end and lifecycle checks | Yes | Yes | Yes |
| Scripts and review hooks | Yes | Yes | No |
<!-- end platform groups -->

Regenerate the table with `go -C backend run ./tools/testplatform -table write`. Within an available group, [image restrictions](../backend/internal/lib/testcontainers/unavailable_images.json) exclude only scenarios that need an unavailable image. On arm64 this affects MySQL 5.7 and MariaDB 5.5. Version parsing still runs.

A direct `go test -run` can succeed without matching a test. Managed runs check each selector. A typo fails the run. A confirmed platform exclusion counts as zero executed tests. A runtime skip means the test was applicable but skipped during execution. Use `none` only when the change cannot break any test.

### Native Windows tools

Use a Windows x64 checkout on NTFS. Install Git and the Windows build of [mise](https://mise.jdx.dev/), then open PowerShell in the checkout root. Review `mise.toml` before trusting the project. The following commands install just the test tools with the versions and checksums from `mise.lock`.

```powershell
mise trust
mise install --locked go python uv node pnpm golangci-lint
mise exec python -- python -m unittest discover -s scripts -p native_runner_tools_test.py
```

The check runs each tool from the root, `backend` and `frontend`. Use `mise exec <tool> --` before direct commands if mise is not active in your shell. Neither Bash nor WSL is required to run the tools. The development environment check (`mise run doctor`) targets Ubuntu.

| Selection | Additional setup |
|---|---|
| Pure Go computation | None. Run with `mise exec go -- go -C backend test ./internal/lib/testwait`. |
| Backend integration | Provide a local Docker daemon running Linux containers. Module tests need the shared PostgreSQL server. Engine tests need the client programs for the engines they exercise. |
| Frontend | Run `mise exec node pnpm -- pnpm --dir frontend install --frozen-lockfile`. Browser UI tests also need Docker. |
| Browser controller | Run `mise exec python uv -- uv sync --locked --project e2e/browser`. Its unit tests use the Docker CLI and Compose plugin to validate configuration offline. They work without a running Docker daemon. End-to-end and lifecycle checks also use Docker Compose. |

Run the following commands from the checkout root before direct backend integration tests on Windows. Set Docker Desktop to Linux containers and use the local Docker context. The shared database stays running between tests.

```powershell
mise exec python go -- python scripts/windows_services.py
mise exec python go -- python scripts/windows_clients.py
mise exec go -- go -C backend test -count=1 ./internal/lib/testdb ./internal/engines/clienttools
```

The first command starts the shared database, checks SQL through the published port, reads a file from a read-only bind mount and makes a signed MinIO request. If the mount fails, check Docker file sharing for the checkout. For an unreachable address check loopback port forwarding. For a rejected signature check the host and Docker clocks and any proxy that rewrites the request.

The client installer copies required commands, DLLs and private resources from the [Windows files](../assets/desktop/windows-x64/) to `assets/tools/windows-x64` without vendor downloads. It leaves an existing installation untouched. Move the installation aside and rerun the installer after refreshing inputs or if a file is missing or damaged. Follow the [upgrade procedure](how-to-upgrade-deps.md#desktop-tool-bundles) to refresh the checkout.

Run the tests as an ordinary user. For tests that create symbolic links, enable Developer Mode or use an account with the Create symbolic links right. Release CI runs the applicable Windows x64 backend groups (`other` shards, `logical` and `storage-providers`) natively on `windows-2025` against a disposable WSL2 Linux Docker Engine (`test-backend-windows`).

Browser tests exercise the Linux application image. The Python controller runs on Windows and uses Docker Compose, a local engine that supports `docker image save --platform` and an isolated privileged Docker daemon for recovery checks. For a native Desktop backend check, run `mise exec go -- go -C backend test -count=1 -timeout 60m ./cmd/databasus -run '^TestDesktopProfile$'`. For Electron, follow [Native Desktop tests](#native-desktop-tests).

#### MySQL row restoration on Windows

After the Windows setup above, run these commands from the checkout root in PowerShell with Go on PATH. The test application uses a Desktop profile and looks for `assets/tools/windows-x64` beside its executable. A regular `go test` run puts the executable in a temporary directory. Build it in the checkout root so the test uses the installed clients.

```powershell
go -C backend test -c -o ..\mysql.test.exe ./internal/modules/backups/e2e/mysql
if ($LASTEXITCODE) { throw "MySQL test build failed" }
.\mysql.test.exe '-test.count=1' '-test.v' '-test.timeout=10m' '-test.run' '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|8[.]0|8[.]4|9|26)$/^restores_the_rows$'
if ($LASTEXITCODE) { throw "MySQL restore test failed" }
Remove-Item -LiteralPath .\mysql.test.exe
```

Confirm that `restores_the_rows` passes for each refreshed line. A skipped or unmatched test leaves that line unverified.

### Test plans

Every OpenSpec change carries a test plan, `tests.md`, written after its task list. Apply [Which tests to keep](#which-tests-to-keep) when choosing the checks for each task and recording them in the plan. The plan has three parts:

- **Impact**: what the change touches and which tests that can break, with the reason. Follow callers across module boundaries. The import graph alone is too coarse, because module tests build the whole application, and it does not see migrations, the API contract, client tool bundles or the frontend.
- **Not selected**: every affected area or engine version the selection leaves out, with the reason it cannot break.
- **Selection**: one block fenced as `tests` under the `## Selection` heading, one selector per line.

| Selector | Runs |
|---|---|
| `backend <package pattern> [-run <regex>]` | Go packages of the backend module, as `go test` patterns relative to `backend/`, optionally filtered |
| `frontend <path> [-t <test name>]` | frontend test files under a path relative to `frontend/`, starting with `src/` or `tooling/` |
| `suite <name>` | `browser-ui`, `desktop`, a registered `desktop-e2e-<distribution>`, `desktop-session-gnome`, `e2e-browser`, `e2e-unit`, `lifecycle` (the crashed-run probes and the parts of the other lifecycle probes), `lifecycle-interruption-checks`, `upgrade`, `scripts` or `review-hooks` |
| `none` | nothing, as the only line, for a change that can break no test |

Selectors name tests, never commands, flags, limits or timeouts. The runner applies the limits of [Parallelism in local runs](#parallelism-in-local-runs) and the browser ordering of `mise run test`. A plan never selects the whole test set: the review hooks refuse `./...`, `./internal/...`, `./internal/modules/...`, `./internal/engines/...` and `./internal/lib/...`, any pattern that reaches the upgrade test, such as `./e2e/...`, and `tooling`, `src` or a whole frontend layer: `src/pages`, `src/widgets`, `src/features`, `src/entities` or `src/shared`.

An unmatched selector fails the run. A confirmed platform exclusion is the exception. If every selected test is excluded, the command succeeds and reports the reasons and zero executed tests. An invalid or unverified filter still fails. A backend selector fails when its pattern matches or loads no package, or when no test at the depth of its `-run` filter passed, failed or skipped: one level without a filter, two for `TestA/sub`. A selector whose tests all skipped, such as the Neon tests without their settings, passes, and the run prints the skips and names the selector. A frontend selector fails when its path does not exist or no test under it passed or failed; a directory matches only the files inside it, not a sibling that shares its name as a prefix. A mistyped filter therefore cannot pass by running nothing. When two selectors overlap, the tests they share run once for each.

**Engine versions.** Engine tests run each supported version as a subtest, so `-run` selects versions. SQLite has no versions; its tests run per [host](#sqlite-and-file-host-tests) instead. Select the versions where the behavior under test differs. When nothing in the changed path depends on the version, select the oldest and the newest supported version of each affected engine. Read the subtest names in the package before writing the filter: they differ between packages, such as `postgres:17` in the engine tests and `PostgreSQL 17` in the backup tests, and Go replaces spaces in subtest names with underscores.

**End-to-end code.** A change selects the suites that repeat its end-to-end code:

- browser end-to-end scenarios: `suite e2e-browser`;
- the browser suite's other code: `suite e2e-unit`, plus `suite lifecycle` when a run's start or cleanup changes and `suite lifecycle-interruption-checks` when the lifecycle command changes;
- the verification agent's code or its end-to-end tests: `backend ./internal/agent/e2e/...`;
- tests under `backend/internal/modules/backups/e2e` or `backend/internal/modules/instancebackups/e2e`: the changed packages there;
- the upgrade test: `suite upgrade`; the `Dockerfile`: `suite upgrade` and `suite e2e-browser`;
- the review hooks: `suite review-hooks`; repository Python scripts: `suite scripts`.

The plan follows the implementation. An agent that finds an affected area the plan missed, or a selected area the change no longer affects, updates the plan before the final run. The proposal review checks the plan against the design and the tasks, and the implementation review checks it against the diff. [`scripts/test_plan.py`](../scripts/test_plan.py) owns the grammar that both the runner and the review hooks read.

### Native Desktop tests

Run `mise run test-group desktop` as an ordinary user to check startup, backup and restore. Docker and the shared PostgreSQL server are optional.

- On Linux x64 and arm64, install the [VM prerequisites](how-to-setup-vm.md#client-libraries) and [sandbox profile](how-to-setup-vm.md#browser-for-coding-agents). The runner builds for the host unless you supply a build.
- On Windows x64, use an interactive PowerShell session on NTFS. Run `mise run desktop:build win32-x64` on Ubuntu, copy the entire `temp/desktop/win32-x64` directory to Windows and set `$env:DATABASUS_DESKTOP_APP` to its absolute path.

Windows and CI require a supplied build. Match the host and Git revision and rebuild after local edits. Release CI publishes the unpacked `linux-x64`, `linux-arm64` and `win32-x64` builds from `build-desktop` and runs `mise run test-group desktop` on all three native platforms (`test-desktop-app-linux` and `test-desktop-app-windows`).

To repeat one step, install frontend dependencies and run `pnpm --dir desktop test` or `pnpm --dir desktop test:offline`. On Windows first run `pnpm --dir desktop install --frozen-lockfile --ignore-scripts`. On Linux prefix the command with `aa-exec -p playwright-chromium -- xvfb-run -a`. Omit `aa-exec` where user namespaces are unrestricted. Stop competing tests first. Direct runs skip build validation and locking.

### Linux Desktop packages

On Ubuntu compute the candidate version from the latest published GitHub Release (`CANDIDATE_VERSION=$(PYTHONPATH=scripts python scripts/desktop/release_baseline.py prepare temp/desktop)`), run `VITE_APP_VERSION="$CANDIDATE_VERSION" mise run desktop:build`, then `mise run desktop:deb`, `mise exec -- python scripts/desktop_package.py rpm` or `mise exec -- python scripts/desktop_package.py pacman`. DEB and RPM accept `linux-arm64` after the command. All default to x64. Find the installers in `temp/desktop`. On Arch Linux x64, run `sudo pacman -U ./databasus-desktop_<version>_amd64.pkg.tar.zst` from the directory containing the package. Package upgrades and removal stop running processes from `/opt/databasus/` before replacing or removing files. Keep repository signature verification enabled. Ubuntu loads a user namespace profile for the installed binary when AppArmor supports it. Leave system restrictions enabled.

To reproduce CI, use its revision and architecture. Run `mise run test-group desktop-e2e-debian-12` or another [opt-in suite](../backend/internal/lib/testplatform/groups.json) with rootful Docker, Chromium user namespaces, Xvfb, xauth, patchelf and locked nFPM. Allow access to signed repositories, images, GitHub Releases (for the latest published baseline installers) and the Moby seccomp profile. Local checks pair the latest published GitHub Release installer with the strictly higher-versioned candidate from the checkout (or matching `DATABASUS_DESKTOP_APP`), drive all candidate restore, archive, master-key re-export and recovery workflows through the Desktop window, and verify the installed `/opt/databasus/resources/databasus` CLI (`--list-admins` and `--new-password` with UI sign-in verification) on the default profile. Each suite releases its Docker resources before the next starts. CI prepares all package pairs and `versions.json` once in `build-desktop` and checks Windows independently.

To verify host AppArmor enforcement, `.desktop` launch, sign-out/sign-in autostart and live GNOME tray interactions on Linux x64, run `mise run test-group desktop-session-gnome` with `/dev/kvm` and rootful Docker. The runner launches QEMU/KVM inside a labeled Ubuntu 24.04 container, caches a SHA-256-verified Ubuntu 24.04 cloud image and prepared GNOME base disk under `~/.cache/databasus-desktop-session` (override with `DATABASUS_VM_CACHE`), and boots each run from a disposable overlay. Supply a prebuilt `deb-amd64` directory through `DATABASUS_DESKTOP_PACKAGES` to skip building the candidate `.deb` locally. Release CI runs this check in `test-desktop-session-gnome` from `build-desktop`'s `deb-amd64` artifact.

### Windows Desktop installation

On Ubuntu, install `nsis`, resolve the candidate version from the latest published GitHub Release (`CANDIDATE_VERSION="$(PYTHONPATH=scripts python scripts/desktop/release_baseline.py prepare temp/desktop)"`), run `VITE_APP_VERSION="$CANDIDATE_VERSION" mise run desktop:build win32-x64`, and then `mise run desktop:nsis`. The unsigned offline installer is `temp/desktop/Databasus-<candidate>-x64.exe`. Run it as administrator to install, upgrade or replace Desktop; setup stops running processes from the installation directory before replacing or removing files. Pass `/S` to the installer for silent setup or `/S /REMOVE` for silent removal with an exit status. Use Windows Settings for interactive removal. Removal keeps each user's profile and backups.

CI uses the Namespace profile `namespace-profile-4vcpu-8ram-windows-2022-x64` with Windows Server 2022, an interactive Explorer session and no cache volume. CI checks silent installation, upgrade and removal. Windows 11 prompts require a separate interactive check.

Run `python scripts/desktop_e2e_windows.py` after packaging to stage both the latest published GitHub Release installer and the candidate installer alongside `versions.json`, `desktop/tests/installed.mjs`, `desktop/tests/local-s3.mjs` and `desktop/tests/orders.sql`. Transfer the contents of `temp/desktop/windows-e2e` to a disposable Windows x64 host with no existing installation. Sign in to the interactive Explorer session as an administrator so the scheduled task can install Desktop and create the two ordinary accounts that run it. From that directory run `powershell.exe -NoProfile -File .\desktop_e2e_windows.ps1 -Revision <commit>` as administrator with the full build commit. The script starts a local PostgreSQL 17 fixture and `local-s3.mjs`, installs the published release, seeds an encrypted S3 backup of `orders.sql` as the first ordinary user, upgrades to the candidate while running (leaving an unrelated `postgres.exe` untouched), drives restore, local archive creation, uninstall retention and reinstall master-key verification through the UI, recovers the archive and S3 backup under a second clean ordinary Windows user, and verifies the installed `databasus.exe` CLI (`--list-admins` and `--new-password` with UI sign-in verification) on the default profile while Desktop is running. Discard the runner if interrupted.

### What runs separately

- In a Linux x64 graphical session after `mise run desktop:build linux-x64`, launch with `IS_DISABLE_ANONYMOUS_TELEMETRY=true aa-exec -p playwright-chromium -- pnpm --dir desktop exec electron .`. Quit from the tray.
- The rootful Podman subset (`mise run agent:e2e-podman`) needs its socket configured.
- The filesystem suite (`mise run test-filesystem`) needs host support for NFS/CIFS and their mount clients.
- Every suite can also run directly when checking a change that touches it. The [commands](#commands) below include hidden CI tasks, which remain callable by name.

### CI

CI repeats local verification on clean runners. The [release workflow](../.github/workflows/ci-release.yml) owns triggers, matrix groups, shard counts, resource limits and artifact transfer. All required results gate release version selection. Manual development runs do not publish releases.

- Native amd64 and arm64 jobs exercise supported test surfaces. An architecture matrix or a local amd64 pass does not establish a successful native ARM run.
- Sharding cannot exclude unweighted or newly added tests. Failures do not cancel other matrix legs, and each selected package runs once.
- Unsupported server images follow the [shared exclusion policy](../backend/internal/lib/testcontainers/unavailable_images.json). Those versions still run where images exist, and container-free refusal checks remain on ARM. Other image failures are fatal.
- Image-based suites consume candidates built for the tested commit and architecture. Host, engine and candidate architecture are checked before scenarios. Publishing rebuilds the image from the same Dockerfile with the release version chosen after checks, so the published image differs from the tested candidate.
- Podman and network-filesystem tests need suitable hosts. Local fixture checks do not prove mounted-filesystem behavior.
- The `logical` group requires the [Neon database](#neon-tests). Supply the [cloud S3 settings](#cloud-s3-tests) as repository secrets for the `storage-providers` test step. Before rollout, add all five `TEST_GCS_S3_*` secrets from the example by name, using dedicated test values. The step sets `TEST_IS_CLOUD_S3_REQUIRED=true`. Each architecture must pass the [required storage checks](../scripts/ci/tests/neon_secret_test.py) before version selection. A skipped or missing check or a failing process blocks publication.
- Backend CI uses race detection. Add `-race` to a direct local command when reproducing a reported race. Routine local runs omit it for speed.
- Python quality and dependency checks gate both release and development publication. Offline dependency checks do not establish release age or replace locked installation.

### Python quality checks

`mise run lint` includes every repository-owned Python file. `mise run format` applies Python formatting and safe lint fixes. The hidden `python:lint` and `python:format` tasks run those checks alone, from any repository directory.

Tool versions are pinned in `mise.toml`. The root `pyproject.toml` defines lint, annotation, formatting and type rules.

Lint, formatting checks and type checks cover repository-owned Python, including new and hidden directories. Generated environments and deleted files are excluded.

- A failed stage does not hide later diagnostics.
- Checks never modify source, the index or the stash.
- Explicit formatting makes safe fixes without rewriting types.

The [quality runner](../scripts/python_quality.py) owns file discovery and tool invocation.

Type checking uses the browser project's locked dependencies and pinned Python. It needs neither Docker nor a running application. Initial dependency preparation may need network access, and setup failures fail lint. The [annotation convention](../.agents/skills/code-shape/SKILL.md#functions-methods-and-types) applies at function and external-data boundaries.

The pre-commit hook checks the full Python selection when Python or its quality configuration changes. It makes no automatic fixes and does no stashing. Unrelated prose does not select it.

Automatic path selection omits deleted and old paths. For deletion-only changes or a rename out of Python, run the full hook step below explicitly. CI checks the full selection.

Run the checks directly with:

```sh
mise run python:lint
mise run python:format
hk check --check --all --step python-lint
```

The runner and hook integration tests use the real pinned tools in temporary Git repositories. Prepare their shared dependency environment before running the script tests:

```sh
mise exec python uv -- uv sync --locked --project e2e/browser
mise exec -- python3 -m unittest discover -s scripts -p '*_test.py'
```

### Upgrade test

The upgrade test checks the newest release against the checkout or `DATABASUS_IMAGE`. Agent update checks require a local Unix Docker socket and Linux host networking.

## Commands

To repeat one failing test, call its Go or frontend runner directly. This takes no lock and builds no image.

| What                                                   | Command                                                                          |
| ------------------------------------------------------ | -------------------------------------------------------------------------------- |
| The tests a change's test plan selects                 | `mise run test-change <change>`                                                  |
| Full run, started only by a person. See [Docker and native Desktop prerequisites](#checking-work) | `mise run test` |
| One backend test, in `backend/`, see below             | `go test -count=1 -run 'TestName/scenario text' ./internal/modules/<module>/...` |
| Verification agent unit tests                          | `mise run agent:test`                                                            |
| Verification agent end-to-end tests on Docker          | `mise run agent:e2e`                                                             |
| Verification agent subset on rootful Podman            | `mise run agent:e2e-podman`                                                      |
| Frontend                                               | `pnpm test` in `frontend/`, or `pnpm test -t 'scenario text'`                    |
| Frontend production browser UI                         | `pnpm --dir frontend test:browser --project=ui`                                  |
| One frontend browser UI shard                         | `pnpm --dir frontend test:browser --project=ui --shard=1/3`                       |
| Update browser visual references                       | `pnpm --dir frontend test:browser --project=ui --update-references`              |
| Upgrade test                                           | `mise run backend:test-upgrade`                                                  |
| Databasus recovery-cycle tests                         | `go -C backend test -count=1 -timeout 20m ./internal/modules/instancebackups/e2e/...` |
| Filesystem tests                                       | `mise run test-filesystem`                                                       |
| Browser end-to-end suite alone                         | `mise run e2e:browser`                                                           |
| Its parts that need no Docker daemon                   | `mise run e2e:unit`                                                              |
| Its complete lifecycle probes                          | `mise run e2e:lifecycle`                                                         |
| One lifecycle group                                    | `mise run e2e:lifecycle failures` (or `interruption`, `isolation`; add `--shard 1/2` for a shard) |
| One backend remainder shard                            | Repeat a shard locally as shown below. For a reported race, add `-race` to a direct Go run |
| Review hook tests                                      | `pnpm --dir .opencode/plugins/review-gate test`                                  |

Parallel test binaries collide on the name of the Ryuk reaper, the container Testcontainers starts to remove a test process's leftovers. The full command that repeats a backend test is therefore:

```sh
cd backend
TESTCONTAINERS_RYUK_DISABLED=true go test -count=1 -run 'TestName/scenario text' ./internal/modules/<module>/...
```

To repeat a CI selection locally, use the hidden command `mise run test-group other-1-of-3`. Use `other-2-of-3`, `other-3-of-3` or another matrix entry such as `patroni-2-of-6` or `lifecycle-failures-1-of-2` for a different shard. Omit the suffix to run a whole group. Local groups use the same package limits and 15 or 60 minute timeouts as other local runs. CI also enables race detection and requires its declared external service checks. Use the same `DATABASUS_IMAGE` setting to reproduce the lifecycle selection.

The provider root runs separately, without overlapping test work:

```sh
TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -race -p=1 -parallel=1 -count=1 -timeout 40m ./internal/modules/storages/internal/providers
```
