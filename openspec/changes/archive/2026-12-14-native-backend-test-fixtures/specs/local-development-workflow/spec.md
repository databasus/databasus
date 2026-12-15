# Spec Delta

## ADDED Requirements

### Requirement: Backend tests run on the current platform

In a prepared Linux x64, Linux arm64 or Windows x64 environment, `go test`, `mise run test`, `mise run test-change` and `mise run test-group` SHALL run backend tests, the backend and local clients on the host OS and architecture. Each run covers only that platform. The developer chooses the machine before invoking the command.

#### Scenario: Direct Go filter

- **WHEN** a developer invokes Go directly with an unmatched filter
- **THEN** standard Go behavior applies and only managed mise or CI runs must verify selector matches and report exclusions

#### Scenario: Repeat one test on Windows

- **WHEN** a developer invokes one shared test directly with Go on Windows
- **THEN** the test and local programs under test run on Windows without starting another machine, building the application image or running the full suite
- **AND** the test can access local database and storage containers

#### Scenario: Linux arm64 run

- **WHEN** tests run on Linux arm64
- **THEN** the mise report identifies Linux arm64 and gives the results
- **AND** a cross-build does not count as native coverage of the target architecture

### Requirement: Consistent mise execution on Linux and Windows

On Linux x64, Linux arm64 and Windows x64, `mise run test`, `mise run test-change <change>` and `mise run test-group <group>` SHALL work from the root and module directories with the same setup, ordering, reporting, failure handling and cleanup rules. Applicability and available resources determine selection and concurrency. Windows requires no Bash.

#### Scenario: Invocation from a module directory

- **WHEN** a developer runs one command from a module directory and from the root on the same platform
- **THEN** both runs find the same checkout, select the same checks and use the same limits

#### Scenario: Interruption during concurrent work

- **WHEN** a developer interrupts any command with active child processes while another command waits for the machine lock
- **THEN** the interrupted command stops its processes, completes cleanup before releasing the lock and returns nonzero
- **AND** the report preserves the interruption reason and cleanup failures and the waiting run proceeds

### Requirement: Developers can repeat a CI test group

Each CI test matrix job SHALL run its groups through `mise run test-group <group>`. The command is callable by name locally and in CI. On the same platform with identical sources, weights and application image settings the local command SHALL select the same group or shard tests. Each environment retains its resource settings, required external services and images.

#### Scenario: Repeat one group

- **WHEN** a developer invokes `mise run test-group logical` from the backend directory
- **THEN** only applicable logical end-to-end tests run and the report names the group, exclusions and outcome
- **AND** the local command waits for the lock shared with full and plan runs and holds it through cleanup

#### Scenario: Repeat one shard

- **WHEN** a developer repeats `mise run test-group physical-1-of-3` or `mise run test-group browser-ui-1-of-3` on the same platform
- **THEN** only that shard runs with the same assignment as in CI
- **AND** omitting the shard suffix selects the entire applicable group

#### Scenario: Empty local shard of an applicable group

- **WHEN** a developer passes a valid shard name to `mise run test-group` and the group supports the platform but no tests were assigned to the shard
- **THEN** the command names the empty shard and exits nonzero before service setup or test execution
- **AND** it neither runs an unfiltered package nor treats the shard as an unsupported group

#### Scenario: Repeat isolation checks with the same image settings

- **WHEN** a developer runs `mise run test-group lifecycle-isolation` with the same `DATABASUS_IMAGE` as CI
- **THEN** local and CI runs select the same checks, skip the five tests requiring their own builds and preserve the supplied image
- **AND** without a supplied image the local run also executes all five checks

#### Scenario: Filesystem group cleanup

- **WHEN** a local command runs a filesystem group without a supplied image
- **THEN** it uses a run-specific image and removes it, its containers, networks, volumes, auxiliary images and temporary files on success, failure or interruption
- **AND** user-supplied images and resources belonging to other runs remain intact
- **AND** failure to remove resources or confirm cleanup produces a diagnostic and nonzero exit even when tests also fail

#### Scenario: Unsupported group

- **WHEN** Windows receives a request for `upgrade`
- **THEN** a local run explains the exclusion and returns zero without building an image or executing any tests
- **AND** a missing required CI group fails the job before resource preparation

#### Scenario: Separate CI job

- **WHEN** CI runs a named group
- **THEN** the group retains its dedicated runner, resource limits, secrets scoped to the required step, mandatory checks, reports and artifacts
- **AND** failure blocks release without cancelling independent jobs

### Requirement: Shared platform test group rules

Each platform test group SHALL define its supported platforms in one place. Local commands and CI SHALL select platform test groups before assigning packages to CI test groups and shards. The documentation table uses the same data. Missing platform rules or ambiguous group membership cause an explicit selection error.

#### Scenario: Change the platforms for a group

- **WHEN** a developer changes group applicability in one place
- **THEN** local and CI selection agree for that group on each platform
- **AND** the table updates from those rules without separate lists in documentation or commands

#### Scenario: Group unavailable on the current platform

- **WHEN** the group does not support the current OS and architecture
- **THEN** none of its scenarios run or require service setup
- **AND** the report identifies the group exclusion and individual test rules cannot re-enable it

#### Scenario: Unknown platform

- **WHEN** the rules lack the current OS and architecture combination
- **THEN** the command names the platform and fails before running tests

### Requirement: Required CI checks survive selection

Each CI job SHALL declare mandatory checks independently of the change plan and platform filtering. Before setup CI SHALL detect missing suites, groups, shards, packages, top-level tests and explicit exclusions of required subtests. Each check must pass in its assigned job on that platform. A skip, failure or missing result blocks release. CI must expressly authorize successful empty selections.

#### Scenario: New required check in a job

- **WHEN** a job declares a new required subtest absent from the local change plan
- **THEN** CI requires a passing result by package and full subtest name on each declared platform
- **AND** a passing parent, a namesake in another package or a result from another job does not count
- **AND** the local change selection stays unchanged

#### Scenario: Missing mandatory storage check

- **WHEN** on either Linux architecture `storage-providers` is empty, the parent `TestNeonObjectStorage` is missing or a rule explicitly excludes its mandatory subtest
- **THEN** CI identifies the missing check and blocks release before preparing services or passing secrets even if other tests apply

#### Scenario: Required child renamed while its parent remains

- **WHEN** CI selects `TestNeonObjectStorage` without explicit exclusions but the required subtest has a new name
- **THEN** preflight permits execution
- **AND** after execution CI reports the missing result under the declared full name and blocks release even if both the parent and renamed child passed

#### Scenario: Required subtest fails to confirm external service behavior

- **WHEN** on any mandatory architecture CI selects Neon Object Storage or PostgreSQL restore on Neon but the actual service subtest skips, fails or produces no result
- **THEN** the job names the subtest missing a pass and blocks release even if the parent and all other checks passed
- **AND** a local substitute or a different architecture cannot supply that result

#### Scenario: Empty shard and permitted exclusion

- **WHEN** selection empties a mandatory shard
- **THEN** CI fails it without running the unfiltered package
- **AND** an explicitly unavailable engine version may be excluded if all required shards and checks remain

### Requirement: Individual exclusions within a selected group

All requested tests in a selected group SHALL run except for specific checks with confirmed platform restrictions. Each exclusion SHALL state a reason and apply consistently in direct Go, mise and CI runs. It cannot exclude siblings, a whole engine or an entire package.

#### Scenario: One version unavailable on arm64

- **WHEN** the logical backup group on Linux arm64 includes checks using MySQL 5.7 and other available versions
- **THEN** only scenarios needing the missing MySQL 5.7 image are excluded with a reason
- **AND** other versions and rejection checks independent of that image stay selected
- **AND** the same MySQL 5.7 scenario remains in the Linux x64 group

#### Scenario: Lazy server startup for nested checks

- **WHEN** a Go filter matches several subtests of one engine version
- **THEN** each selected subtest checks dependency availability before startup and applicable subtests share the version server until the group finishes
- **AND** excluded subtests give specific reasons and filtered-out or server-independent scenarios start no server

#### Scenario: New test next to an excluded scenario

- **WHEN** a group gains an applicable test beside an excluded scenario
- **THEN** it joins full runs on all group platforms without an explicit allowlist entry
- **AND** distribution across CI jobs preserves membership

### Requirement: Full coverage depends on available distributions

On Linux x64 and arm64 `mise run test` SHALL retain the full Ubuntu run including Docker, upgrade and Desktop scenarios. On Windows x64 the command SHALL run all applicable Desktop backend tests. All three platforms include frontend, browser and lifecycle tests. The full Ubuntu suite and upgrade image build requirements apply to Linux. Mixed packages default to shared coverage. Every exclusion needs an explicit reason.

#### Scenario: Linux distributions

- **WHEN** a developer starts a full Linux run
- **THEN** both distributions receive coverage, including physical backups, WAL and the restore verification agent
- **AND** arm64 keeps version-specific image exclusions and Podman and filesystem suites remain separate

#### Scenario: Full Windows run

- **WHEN** a developer starts a full Windows x64 run
- **THEN** shared logic, API, engine, logical backup, restore, storage, notification, file, process and Desktop startup checks run
- **AND** the full Vitest suite, `browser-ui`, `e2e-browser`, `e2e-unit`, `lifecycle` and `lifecycle-interruption-checks` run
- **AND** server backend tests including physical backups, WAL, the agent and Docker upgrades, plus script and review hook suites, are excluded
- **AND** these exclusions do not reduce browser recovery coverage in Linux containers
- **AND** each applicable test appears once and the report explains exclusions

#### Scenario: Shared and server tests coexist

- **WHEN** a mixed package with a server test gains a shared test and a new package also gains a shared test
- **THEN** both shared tests automatically join full runs on all three platforms
- **AND** a direct Windows run of the mixed package requires no services for the server scenario

#### Scenario: A server package becomes mixed

- **WHEN** a developer adds the first shared scenario to a package assigned entirely to a server group
- **THEN** the package defaults to shared coverage, server tests receive explicit assignments and the new scenario runs on all three platforms

### Requirement: Frontend and browser suites run from every platform

Full and plan runs on Linux x64, Linux arm64 and Windows x64 SHALL run selected Vitest tests and browser controllers on the host OS. Browser checks use pinned Linux containers. Commands preserve run isolation, lifecycle ordering, result collection and cleanup after failure.

#### Scenario: Frontend checks without a backend

- **WHEN** Windows selects only `browser-ui`
- **THEN** tests run a frontend build with a simulated API in an unprivileged container without an application image, shared database or exposed host port
- **AND** they compare screenshots against shared references without updating them, retain artifacts on mismatch and exit nonzero

#### Scenario: End-to-end recovery

- **WHEN** Windows selects `e2e-browser`
- **THEN** the application image runs the full scenario and verifies restored rows after logical and both physical recovery paths on Linux
- **AND** the Windows controller connects to the Linux browser through a checksum-verified server of the same pinned version
- **AND** each run gets a dedicated Docker daemon without mounting the host socket
- **AND** failure to start this environment produces a setup diagnostic and nonzero exit

#### Scenario: Lifecycle orchestration

- **WHEN** Windows selects all browser suites
- **THEN** crashed-run cleanup and lifecycle command interruption checks run in sequence without overlapping other browser end-to-end runs in this plan
- **AND** the remaining lifecycle shards and end-to-end scenarios follow and the report gives each shard's result
- **AND** running `e2e-unit` alone requires no Docker daemon

#### Scenario: Interruption and crash on Windows

- **WHEN** a lifecycle check interrupts an active command
- **THEN** the command exits nonzero after stopping its children and removing owned resources
- **AND** after forced controller termination the next run removes abandoned resources and preserves a live neighbor's resources even when a PID is reused
- **AND** cleanup failure returns nonzero without disclosing secrets

### Requirement: Reproducible Windows setup

Developers SHALL be able to prepare a clean Windows x64 checkout using documented pinned mise tools, clients and local test services. Missing mandatory dependencies of selected tests SHALL produce explanatory errors. Command results distinguish setup failure, test failure and scenario inapplicability.

#### Scenario: Missing client

- **WHEN** Desktop startup requires an absent client
- **THEN** the run fails and identifies the missing program
- **AND** a namesake on the system search path does not change the result

#### Scenario: Service unreachable from a test

- **WHEN** a test needs a container but Windows cannot query its service
- **THEN** the report identifies the unreachable service and the command exits nonzero

#### Scenario: Independent package

- **WHEN** a developer runs a computation test without external dependencies
- **THEN** neither direct nor plan execution contacts Docker, databases or storage even during cleanup or requests elevated privileges

#### Scenario: SQLite reads over SSH

- **WHEN** a Windows or Linux test backs up SQLite over SSH from a Linux test server
- **THEN** the test and backend run natively while the reader runs on the Linux server's architecture and returns source database data

### Requirement: Native test data isolation

Desktop startup checks SHALL use a separate profile and local cluster per independent scenario. Each run SHALL preserve user and neighboring run data, protect temporary secrets and omit them from reports. Host elevation is permitted only for a separate access check involving another account.

#### Scenario: Both profile selection methods

- **WHEN** tests start Desktop with no arguments and with an explicit profile while the parent environment sets Docker mode
- **THEN** both processes use their prepared settings, data and keys
- **AND** the user's real profile stays intact

#### Scenario: Interrupted client operation

- **WHEN** a developer interrupts a Windows run after a client and its descendant start
- **THEN** the entire process tree stops and the run removes its temporary profiles and containers
- **AND** a concurrent direct test and shared test PostgreSQL server keep running

#### Scenario: Interrupted access check

- **WHEN** a run stops after the separate Windows access check creates its temporary account
- **THEN** the account and its test data are removed and existing accounts remain intact
- **AND** the command waits for confirmation and reports cleanup failure with a nonzero exit if it cannot confirm removal

#### Scenario: Elevation refused

- **WHEN** a selected Windows access check cannot obtain elevation
- **THEN** the command reports preparation failure and exits nonzero without counting a pass or skip

### Requirement: Windows bundle provenance and completeness

Windows client setup SHALL verify checksums before extraction and confirm each client's dependencies in the test bundle. System copies cannot compensate for missing files.

#### Scenario: Corrupt archive

- **WHEN** a downloaded archive's checksum differs from the pin
- **THEN** setup names the rejected archive and exits nonzero before extracting it

#### Scenario: Missing mandatory DLL

- **WHEN** a required library is missing from the bundle but available on the system search path
- **THEN** setup identifies the client and missing library and exits nonzero

### Requirement: Native run reporting

On Linux x64, Linux arm64 and Windows x64, `mise run test`, `mise run test-change` and `mise run test-group` SHALL retain a separate log per run. Reports include OS, architecture, revision, local change status, duration and outcome of each started group, failed test names, exclusions and reasons. Any setup, execution or cleanup failure returns nonzero.

#### Scenario: Results with exclusions

- **WHEN** one group fails, another passes and some checks do not apply
- **THEN** the report and log show the platform, revision, working tree state, durations and outcomes of both groups, failed tests and exclusion reasons
- **AND** the command exits nonzero

#### Scenario: Cleanup fails after successful tests

- **WHEN** selected tests pass but a temporary resource cannot be removed
- **THEN** the log retains both test success and cleanup failure and the command exits nonzero

#### Scenario: Two failures in one run

- **WHEN** cleanup fails after a test failure
- **THEN** the log preserves both causes and the command exits nonzero

## MODIFIED Requirements

### Requirement: Everyday commands are separate from internal tasks

The `mise run` menu SHALL show only `run`, `test`, `lint`, `format`, `doctor`, `review`, `generate-api` and `verify-deps`. Internal agent, CI/CD and hook tasks SHALL remain hidden and callable by name from the root, backend and frontend. Aliases `dev`, `full` and `test-full` and the root `pull-testcontainers` wrapper SHALL NOT exist.

#### Scenario: Configuration sections

- **WHEN** a developer opens the mise configuration
- **THEN** everyday commands come first, followed by CI/CD with a note on hook usage, then tools and environment settings
- **AND** internal commands live in the CI/CD section or mise task directory

#### Scenario: Listing commands from a module

- **WHEN** a developer opens the default task list from the root, backend or frontend
- **THEN** only eight everyday commands appear
- **AND** the complete list including hidden tasks contains `test-change` and `test-group`
- **AND** `mise run test-change <change>` and `mise run test-group logical` start the corresponding checks from each directory

#### Scenario: The removed full command

- **WHEN** a developer invokes `mise run test-full`
- **THEN** mise reports the missing task

### Requirement: Fixed suites keep their own commands

`mise run agent:test`, `mise run agent:e2e`, `mise run agent:e2e-podman`, `mise run backend:test-upgrade`, `mise run test-filesystem` and hidden `e2e:browser`, `e2e:unit` and `e2e:lifecycle` SHALL remain independently callable without the shared lock. Tasks `e2e`, `backend:test-group-packages` and `backend:test-group-tests` SHALL NOT exist. Use `mise run test-group` for a group or shard.

#### Scenario: The removed browser command

- **WHEN** a developer invokes `mise run e2e`
- **THEN** mise reports the missing task

#### Scenario: A fixed suite runs on its own

- **WHEN** a developer invokes `mise run agent:e2e` while another local run holds the shared lock
- **THEN** Docker agent end-to-end scenarios start immediately without waiting for or releasing the lock

#### Scenario: Run a shard directly without extracting a list and filter

- **WHEN** a developer invokes `mise run test-group other-1-of-3`
- **THEN** the command selects and runs the shard without manual package or Go filter arguments
- **AND** invoking `mise run backend:test-group-packages other-1-of-3` or `mise run backend:test-group-tests other-1-of-3` reports a missing task and starts no tests

### Requirement: No command takes packages as arguments

Mise tasks SHALL NOT accept arbitrary packages, test names or filters as test arguments. `mise run test-group` SHALL accept exactly one known group or valid shard name. Use a change plan or direct Go or frontend commands for arbitrary selections.

#### Scenario: A removed selection command

- **WHEN** a developer invokes `mise run backend:test-package ./internal/lib/...`
- **THEN** mise reports the missing task

#### Scenario: The plan command takes a change name

- **WHEN** a developer invokes `mise run test-change ./internal/lib/...`
- **THEN** the command finds no matching change, runs no tests and exits nonzero

#### Scenario: Invalid group name

- **WHEN** the name is absent, unknown, contains a package or filter, uses an invalid shard index or count, or comes with extra arguments
- **THEN** `test-group` explains the error and exits nonzero before tests or service preparation
- **AND** an error never expands selection to the full suite

### Requirement: Slow backend packages do not hold back the others

`mise run test` and `mise run test-change` SHALL run selected backend packages on the slow list separately from other packages in concurrent processes. The list sorts packages by decreasing measured duration. The slow group receives packages in that order with a lower fixed limit on concurrent packages. Measurements determine both limits. Unlisted packages join the ordinary group.

The list adds no packages to the selection. Unselected entries do not interrupt a run. List validation SHALL identify and reject entries missing or outside ordinary backend runs on every supported platform. A confirmed exclusion on the current platform alone is valid. Full local runs execute each applicable test in selected packages exactly once. In CI this guarantee applies within backend group and shard distribution per architecture. Separate mandatory agent and Podman checks count independently. Overlapping plan selectors each run and verify the test independently.

#### Scenario: The order and the limits

- **WHEN** a full run starts backend packages
- **THEN** the slow group receives selected packages in list order with the lower limit
- **AND** other selected packages start concurrently

#### Scenario: A new package

- **WHEN** a developer adds an applicable unlisted package
- **THEN** the full run includes it in the ordinary group

#### Scenario: A stale list entry

- **WHEN** the list names a missing package or a package from the separate upgrade suite
- **THEN** the full run ignores the entry and list validation names it and fails

#### Scenario: Multiple selectors request slow packages in reverse order

- **WHEN** a plan selects slow packages through several selectors in a different order from measured durations
- **THEN** the runner dispatches packages in list order across the whole plan
- **AND** each selector keeps its filter and independent verification of all package results including overlaps

#### Scenario: A plan selects one slow and one fast package

- **WHEN** two selected packages apply, one listed and one unlisted
- **THEN** the plan command runs the first with slow limits and the second with ordinary limits

#### Scenario: A package runs as local shards

- **WHEN** CI splits a package across shards and one applicable test lacks measurements
- **THEN** the test runs in exactly one shard without an additional whole-package run

#### Scenario: Membership changes after platform filtering

- **WHEN** unavailable top-level tests leave the distribution on this platform
- **THEN** the existing balancing algorithm applies the same weights to the remaining tests, each assigned to exactly one shard
- **AND** individual assignments can change with membership but identical inputs and weights yield reproducible assignments

#### Scenario: Separate agent jobs

- **WHEN** an agent unit test belongs to `other` and a separate required agent job on the same architecture
- **THEN** it runs once in the backend partition and independently in the agent job
- **AND** repeating applicable end-to-end scenarios under Podman remains mandatory alongside Docker coverage

#### Scenario: Server entries on Windows

- **WHEN** the list contains valid Linux-only Patroni, CloudNativePG or agent packages
- **THEN** Windows excludes them before balancing and list validation accepts the entries

### Requirement: A hung wait fails its test in minutes

Backend condition waits SHALL expire after two minutes unless a real-time observation sets an explicit deadline. Container startup waits retain their limits including for upgrades. On timeout the test fails with the condition and last observed state. For local runs all three mise commands SHALL allow 15 minutes per ordinary package and 60 minutes per slow package. Upgrade packages get 30 minutes locally and 45 minutes with race detection in CI.

#### Scenario: A condition never holds

- **WHEN** a test waits for a condition that never becomes true
- **THEN** it fails within two minutes and names the condition and last observed state

#### Scenario: A test that observes real time

- **WHEN** a real-time check supplies its own wait limit
- **THEN** the wait ends at that deadline

#### Scenario: Plan runs preserve package limits

- **WHEN** a full or plan run starts an ordinary package, a slow package and a local upgrade
- **THEN** their limits are 15, 60 and 30 minutes respectively and the separate CI upgrade check gets 45 minutes
