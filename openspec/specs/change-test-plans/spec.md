# change-test-plans Specification

## Purpose
Lets each OpenSpec change be checked by the tests it can affect, chosen and justified while the change is planned, so that a finished change runs only those tests and leaves the whole test set to CI and to a person who asks for it.

## Requirements

### Requirement: Every OpenSpec change carries a test plan

Every OpenSpec change SHALL have a test plan, `tests.md`, written during planning after the task list and before implementation starts. The plan SHALL hold an impact map that says what the change touches and which tests that can break, a list of deliberate exclusions with a reason for each, and a selection of tests. OpenSpec SHALL report the plan as an artifact of the change.

#### Scenario: A new change is planned

- **WHEN** an agent writes the artifacts of a new change
- **THEN** the change gets `tests.md` with an impact map, exclusions and a selection
- **AND** the change's status lists the test plan among its artifacts

#### Scenario: An exclusion has a reason

- **WHEN** the plan leaves out PostgreSQL 12 to 16 for a change whose code path runs only from PostgreSQL 17
- **THEN** the exclusions name those versions and give that reason

### Requirement: The selection names what to run

The selection SHALL consist of one selector per line in the first `tests` block under Selection. Valid forms are `backend` with a package pattern and optional `-run`, `frontend` with a relative file or subdirectory under `src/` or `tooling/` and optional name filter `-t`, and `suite` with a known suite name. Other flags, limits and timeouts are forbidden. Only checks remaining after confirmed platform exclusions run.

#### Scenario: A package with a version filter

- **WHEN** both versions selected by `backend ./internal/engines/postgresql/logical -run '^TestSource$/^postgres:1[78]$'` are available on the platform
- **THEN** only PostgreSQL 17 and 18 subtests run

#### Scenario: A frontend path

- **WHEN** `frontend src/features/edit-notifier` remains after filtering
- **THEN** only frontend tests at that path run

#### Scenario: Explicit selection of frontend tooling tests

- **WHEN** a Linux or Windows plan contains only `frontend tooling/runChild.test.ts` with an optional `-t` filter
- **THEN** only matching tests in that file run without starting the browser suite or preparing Docker
- **AND** nested directories follow the same path boundaries and match validation as `src/`
- **AND** a missing file, empty directory, unmatched name or only skipped tests cause an error identifying the selector

#### Scenario: Invalid test path

- **WHEN** a plan selects all of `tooling` or `src`, a path outside the allowed roots, an absolute path, backslashes or traversal through `..`
- **THEN** validation rejects the selector before dependency setup on either OS

#### Scenario: A named suite

- **WHEN** `suite e2e-browser` remains after filtering
- **THEN** browser end-to-end scenarios run against the application image

### Requirement: Selectable suites and their reported results

A `suite` selector SHALL name one of `browser-ui`, `desktop`, a registered `desktop-e2e-<distribution>`, `e2e-browser`, `e2e-unit`, `lifecycle`, `lifecycle-interruption-checks`, `upgrade`, `scripts` or `review-hooks`. Reports use those names for applicable suites with two exceptions. `lifecycle` lists crashed-run checks and each remaining shard separately. `desktop` reports `desktop` and `desktop-offline` separately. An excluded suite keeps its original name and includes the reason.

#### Scenario: Browser suite and tooling tests run separately

- **WHEN** a plan selects only `suite browser-ui`
- **THEN** browser checks run without implicitly adding tooling unit tests
- **AND** if the plan also selects `frontend tooling/runBrowser.test.ts`, that file runs once and either failure appears separately and causes a nonzero exit

#### Scenario: The lifecycle suite in the summary

- **WHEN** a run finishes with `suite lifecycle` remaining after selection
- **THEN** the report includes results for `lifecycle-crashed-runs` and each `lifecycle-<n>-of-<count>` shard

#### Scenario: Entire suite excluded

- **WHEN** Windows excludes `suite scripts`
- **THEN** the report names `scripts` and the reason without an execution result

#### Scenario: A plan selects Desktop alone

- **WHEN** a change plan selects only `suite desktop` on a supported host
- **THEN** the command runs the general Desktop checks and scheduled recovery once each and reports the duration and outcome of each
- **AND** it runs no frontend tests, browser suites, standalone backend tests or server image build

#### Scenario: A result name is used as a selector

- **WHEN** a plan selects `suite desktop-offline`
- **THEN** validation rejects the unknown suite before preparing resources

#### Scenario: An unrelated plan

- **WHEN** a change plan omits all Desktop suites
- **THEN** the runner performs no Desktop application preparation or native window tests

#### Scenario: A plan selects installed Desktop checks

- **WHEN** a Linux arm64 plan selects `suite desktop-e2e-debian-12` and `suite desktop-e2e-arch`
- **THEN** the Debian 12 check runs once and the report identifies Arch Linux as x64 only
- **AND** an unregistered distribution name fails validation before resource preparation

### Requirement: The runner decides how selected tests run

For backend packages remaining after filtering, the command SHALL apply the same concurrency limits, timeouts and race detection policy as `mise run test`, including separate slow package limits. Applicable suites retain the full run's relative order.

#### Scenario: A slow package is selected

- **WHEN** the Patroni physical backup package remains after filtering
- **THEN** it uses the full run's slow package and parallel test limits

#### Scenario: Lifecycle probes beside the browser scenarios

- **WHEN** `suite lifecycle` and `suite e2e-browser` remain after filtering
- **THEN** no other browser end-to-end run in this plan overlaps crashed-run cleanup probes
- **AND** the same restriction applies to selected `lifecycle-interruption-checks`, which runs separately from crashed-run cleanup probes
- **AND** the independent `browser-ui` suite can overlap either check

#### Scenario: Patroni is unavailable on Windows

- **WHEN** a Windows plan selects an existing Patroni package
- **THEN** the report explains the exclusion and neither the package nor its services start

### Requirement: A selector that runs no test fails

After removing confirmed platform exclusions, a backend selection SHALL fail if the pattern matches or loads no package or there is no pass, failure or skip at the required `-run` depth. A frontend selection SHALL fail if the path is missing or contains no passing or failing test. Errors identify the selection. Unknown packages, nonexistent tests and unverified matches never qualify as exclusions.

#### Scenario: A version filter with the wrong subtest name

- **WHEN** the plan selects `backend ./internal/modules/backups/e2e/postgresql -run '/^postgres:17$'` but the subtest is named `PostgreSQL 17`
- **THEN** the command reports that the selection ran no test and exits nonzero even if top-level tests ran

#### Scenario: A pattern that matches no package

- **WHEN** a plan contains `backend ./internal/modules/notifierz/...`
- **THEN** the command identifies the selection that matched no package

#### Scenario: A frontend path without tests

- **WHEN** the selected frontend directory contains no test files
- **THEN** the command reports no tests for that selection

#### Scenario: A selector whose tests skip

- **WHEN** the plan selects `backend ./internal/modules/backups/e2e/postgresql/neon -run '^TestBackupAndRestoreOnNeon$/^restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source$'`, `TEST_NEON_DATABASE_URL` is absent and `TEST_IS_NEON_REQUIRED` is absent or `false`
- **THEN** the command reports why the test skipped and that every selected test skipped without failing for that reason

#### Scenario: Neon check is mandatory

- **WHEN** the same external Neon subtest is selected with `TEST_IS_NEON_REQUIRED=true` and no `TEST_NEON_DATABASE_URL`
- **THEN** the subtest fails and the command exits nonzero

#### Scenario: A confirmed server test on Windows

- **WHEN** the Windows plan selects only the existing server test `TestPatroniRecoveryPostgres17`
- **THEN** the command confirms the restriction, explains why no checks apply and returns zero

### Requirement: A plan never selects the whole test set

A test plan SHALL NOT select `mise run test`; the backend patterns `./...`, `./internal/...`, `./internal/modules/...`, `./internal/engines/...` or `./internal/lib/...`; a backend pattern that reaches the upgrade test, such as `./e2e/...`; or the frontend path `src` or its layer `src/pages`, `src/widgets`, `src/features`, `src/entities` or `src/shared`. A change that can break no test SHALL select only `none` and state the reason in its exclusions.

#### Scenario: The whole backend module

- **WHEN** the selection holds `backend ./...` or `backend ./internal/...`
- **THEN** the review hook refuses the plan and names the selector

#### Scenario: A pattern that reaches the upgrade test

- **WHEN** the selection holds `backend ./e2e/...`
- **THEN** the review hook refuses the plan and says that the upgrade test runs as `suite upgrade`

#### Scenario: A narrow recursive pattern

- **WHEN** the selection holds `backend ./cmd/...` or `backend ./internal/modules/notifiers/...`
- **THEN** the review hook accepts the selector

#### Scenario: A whole frontend layer

- **WHEN** the selection holds `frontend src/features`
- **THEN** the review hook refuses the plan and names the selector

#### Scenario: A documentation change

- **WHEN** a change edits only documentation
- **THEN** its selection holds `none` and its exclusions say that no code or test changes

### Requirement: Engine versions are selected by behavior

When a change touches code that behaves differently across engine versions, the plan SHALL select the versions where the behavior under test differs. When no such difference exists, it SHALL select the oldest and the newest supported version of each affected engine.

#### Scenario: A version-independent change to the PostgreSQL dump

- **WHEN** a change alters how the PostgreSQL dump names its output and nothing in that path depends on the server version
- **THEN** the plan selects PostgreSQL 12 and 18 and excludes the versions in between with that reason

### Requirement: Changes to the browser end-to-end suite select its suites

A change that adds or changes browser end-to-end scenarios SHALL select `suite e2e-browser`. A change to that suite's other code SHALL select `suite e2e-unit`. When it changes how a run starts or cleans up, it SHALL also select `suite lifecycle`, and when it changes the command that drives the lifecycle probes, `suite lifecycle-interruption-checks` as well.

#### Scenario: A changed browser scenario

- **WHEN** a change edits a scenario of the browser end-to-end suite
- **THEN** its selection holds `suite e2e-browser`

#### Scenario: A changed lifecycle command

- **WHEN** a change edits the command that drives the lifecycle probes
- **THEN** its selection holds `suite e2e-unit`, `suite lifecycle` and `suite lifecycle-interruption-checks`

### Requirement: Changes to backend end-to-end code select their tests

A change to the verification agent's code or its end-to-end tests SHALL select `backend ./internal/agent/e2e/...`. A change to tests under `internal/modules/backups/e2e` or `internal/modules/instancebackups/e2e` SHALL select the changed packages there. A change to the upgrade test SHALL select `suite upgrade`, and a change to the `Dockerfile` SHALL select `suite upgrade` and `suite e2e-browser`.

#### Scenario: A changed verification agent

- **WHEN** a change edits the verification agent's restore code
- **THEN** its selection holds `backend ./internal/agent/e2e/...`

#### Scenario: A changed Dockerfile

- **WHEN** a change edits the `Dockerfile`
- **THEN** its selection holds `suite upgrade` and `suite e2e-browser`

### Requirement: Changes to repository tooling select its suites

A change to the review hooks SHALL select `suite review-hooks`. A change to the repository's Python scripts or their tests SHALL select `suite scripts`.

#### Scenario: A changed review hook

- **WHEN** a change edits the review hooks
- **THEN** its selection holds `suite review-hooks`

#### Scenario: A changed script

- **WHEN** a change edits the test runner's script tests
- **THEN** its selection holds `suite scripts`

### Requirement: The plan follows the implementation

While implementing a change, the agent SHALL update the test plan when it finds an affected area the plan missed or a selected area the change no longer affects. The plan at the end of implementation SHALL match the diff.

#### Scenario: A missed module

- **WHEN** during implementation the agent changes a backups service that the impact map does not mention
- **THEN** the agent adds the area to the impact map and its tests to the selection before the final run

### Requirement: One command runs a change's selection

`mise run test-change <change>` SHALL run the applicable selection on the full run's schedule. Each suite starts as soon as possible and continues independently of failures elsewhere. The command reports outcomes and durations for each executed suite, failing test names, unmatched selections and confirmed exclusions. It saves output to a new file under `temp/` and exits nonzero on any error.

#### Scenario: Two selectors, one fails

- **WHEN** both a backend package and a frontend path apply and the frontend check fails
- **THEN** the backend package runs to completion
- **AND** the report identifies the failed suite and the command exits nonzero

#### Scenario: A plan that selects nothing

- **WHEN** a plan contains only `none`
- **THEN** the command starts no tests, reports an empty plan and returns zero

#### Scenario: An unknown change

- **WHEN** the named change has no plan
- **THEN** the command starts no tests, reports the missing plan and exits nonzero

### Requirement: A plan run takes turns with other runs

`mise run test-change` SHALL take the same machine-wide lock as `mise run test`. Started while another of these runs is active, in any worktree, it SHALL print `waiting for another test run to finish` and start its tests after that run ends.

#### Scenario: Two agents finish at once

- **WHEN** an agent in one worktree starts `mise run test-change` while another worktree's `mise run test-change` runs
- **THEN** the second run prints `waiting for another test run to finish`
- **AND** its tests start after the first run ends

### Requirement: Suites that run the application image share one build

Only for `upgrade` and `e2e-browser` remaining after platform filtering, the command SHALL build one shared application image from the checkout or reuse the supplied `DATABASUS_IMAGE`. It removes its own image at the end. Build failure blocks only dependent suites. Without either suite no shared build runs. `lifecycle` manages images independently and builds only outside CI without a supplied image.

#### Scenario: Independent lifecycle builds

- **WHEN** outside CI a plan selects only `suite lifecycle` with no `DATABASUS_IMAGE`
- **THEN** each lifecycle invocation builds one image for its probes and removes it regardless of outcome
- **AND** all five tests covering a run's own build, removal of a dead run's image and startup from a fresh checkout run

#### Scenario: Supplied lifecycle image

- **WHEN** the plan selects `suite lifecycle` with a supplied `DATABASUS_IMAGE`
- **THEN** all applicable probes use that image without building and the five tests covering independent builds, dead image cleanup and fresh checkout skip
- **AND** the supplied image retains its name and ID after success, failure or interruption

#### Scenario: Missing lifecycle image in CI

- **WHEN** with `CI` set, `suite lifecycle` starts without `DATABASUS_IMAGE`
- **THEN** the command names the missing setting and fails without building

#### Scenario: Two image suites

- **WHEN** on Linux the plan includes `suite upgrade` and `suite e2e-browser` without `DATABASUS_IMAGE`
- **THEN** both suites use one image built from the checkout
- **AND** the run removes that image at the end

#### Scenario: Only the browser suite needs an image on Windows

- **WHEN** a Windows plan selects Docker upgrade and browser end-to-end tests
- **THEN** the command explains why only `upgrade` is excluded and runs `e2e-browser` with a supplied image or one checkout build
- **AND** it removes only its own build after the run

#### Scenario: Windows build failure

- **WHEN** the plan selects `e2e-browser` and `browser-ui` and the application image build fails
- **THEN** `e2e-browser` does not start, `browser-ui` runs, the report explains the cause and the command exits nonzero

### Requirement: Interrupting a plan run removes what it started

When a developer interrupts `mise run test-change`, every process of the run SHALL exit and every container, network, volume and image the run started SHALL be removed. Resources of other runs and the shared test PostgreSQL server SHALL remain.

#### Scenario: Ctrl+C during a plan run

- **WHEN** a developer presses Ctrl+C while a plan run's backend package and browser scenarios run
- **THEN** no process, container or network of that run remains
- **AND** the shared test PostgreSQL server is still running

### Requirement: An agent checks its work with selected tests only

An agent SHALL check a finished change with `mise run test-change` and SHALL NOT run `mise run test`, even when asked to check broadly. While fixing a failing test, it MAY repeat that test directly with the Go test command or the frontend test runner; such a repeat SHALL take no lock.

#### Scenario: Finishing a change

- **WHEN** an agent finishes implementing a change
- **THEN** it runs `mise run test-change` for that change and reports the command and its result
- **AND** it does not run `mise run test`

#### Scenario: Repeating one failing test

- **WHEN** an agent fixes a test that the plan run reported
- **THEN** it can repeat that test with the Go test command while another worktree's run holds the lock

### Requirement: One plan covers all supported platforms

`mise run test-change <change>` SHALL validate the whole plan and run its intersection with the host platform's full suite. It may prepare dependencies needed to verify selectors. The report SHALL identify excluded checks, the platform and the reason. Only applicable checks receive execution resources. A nested scenario can determine its restrictions on entry before requesting resources.

#### Scenario: Plans use shared platform rules

- **WHEN** a plan selects available and unavailable groups and a scenario in an available group has its own restriction
- **THEN** the command applies the full run's rules to platform test groups first and then to individual scenarios in selected groups
- **AND** the report distinguishes the excluded group from the excluded scenario and explains each
- **AND** other matching scenarios run and explicit filters cannot reintroduce excluded tests

#### Scenario: Shared and server checks

- **WHEN** a plan selects logical restore and a server distribution upgrade
- **THEN** Windows runs logical restore and reports why it excludes the upgrade without building a server image
- **AND** Linux runs both checks

#### Scenario: Mixed frontend plan on Windows

- **WHEN** a plan selects `frontend src/features/edit-notifier`, `browser-ui`, `e2e-browser`, `e2e-unit`, `lifecycle`, `lifecycle-interruption-checks`, `scripts` and `review-hooks`
- **THEN** Windows runs Vitest at the selected path and all five browser suites and reports their results
- **AND** only `scripts` and `review-hooks` are excluded, each with a reason

#### Scenario: Backend only on Windows

- **WHEN** the plan selects only a shared Go computation test
- **THEN** execution and cleanup require no Node, pnpm, frontend dependencies, Playwright or Docker

#### Scenario: Mixed package

- **WHEN** a Windows plan selects a package where only some scenarios depend on physical backups
- **THEN** all selected shared scenarios run and only server scenarios receive exclusions

#### Scenario: All selected checks target another platform

- **WHEN** every selector in a nonempty plan has a confirmed match and all matches are inapplicable on this host
- **THEN** the command exits successfully and explicitly reports no applicable checks on this platform
- **AND** the report counts zero executed and zero passed tests and distinguishes this result from an intentionally empty plan

### Requirement: Platform exclusions require confirmation

The command SHALL verify filter matches at the requested depth. Each nested scenario needs separate exclusion evidence at its actual depth even if the filter selected a parent. The platform restriction reason and final `skip` must identify the same package and full subtest name. Loading failures, invalid filters and allowed skips retain their usual handling.

#### Scenario: A subtest for an unavailable version exists

- **WHEN** a Linux arm64 plan selects a nested MySQL 5.7 row restore scenario
- **THEN** Go enters the selected subtest, which reports the unavailable image before starting a server
- **AND** the command matches the reason and final `skip` by package and full subtest name, confirms the exclusion and returns zero unless another error occurred

#### Scenario: Reason without a final skip

- **WHEN** a subtest reports a platform restriction but finishes with `pass` or `fail`
- **THEN** the command counts the actual outcome and reports no exclusion for that subtest
- **AND** if the final event is missing, the command reports the missing result and returns a nonzero status

#### Scenario: Skip without a confirmed reason

- **WHEN** a subtest emits `skip` but the reason is missing or belongs to a different package or full name
- **THEN** the command applies the test's ordinary skip rules and reports no platform exclusion

#### Scenario: All checks for a selected version are excluded

- **WHEN** a Linux arm64 plan selects only `^TestBackupAndRestoreMysql$/^MySQL_5[.]7$`, every child is excluded because the image is unavailable and the version parent reports `pass`
- **THEN** the version result at depth two confirms the filter match
- **AND** at depth three the command pairs each reason with its final `skip` by package and full name without requiring a `skip` for the version
- **AND** the report lists confirmed exclusions and their reason and counts zero executed and zero passed checks
- **AND** the command returns zero without starting a server or counting the passing parent as a separate check
- **AND** if one child runs without the image, it counts separately and the selection is no longer entirely excluded

#### Scenario: Misspelled nested scenario

- **WHEN** a typo in a subtest of that version leaves no event at the filter depth
- **THEN** the command reports a selection error and exits nonzero regardless of parent status or image availability
- **AND** the command also rejects an unverifiable nested filter when the entire package is excluded before compilation

#### Scenario: Go filter alternatives share a parent at different depths

- **WHEN** multiple `-run` alternatives select the same parent
- **THEN** one result matching every component of one alternative at its depth suffices
- **AND** matching only the parent of a deeper alternative cannot confirm another alternative with a different subtest name

#### Scenario: Invalid filter alongside an excluded suite

- **WHEN** a Windows plan selects Docker upgrade and a nonexistent logical restore subtest
- **THEN** the report identifies the invalid filter and the command fails even if the parent passed

#### Scenario: Build failure

- **WHEN** a shared package fails to build on Windows
- **THEN** the command reports the error and exits nonzero

#### Scenario: Existing external service check

- **WHEN** a selected test permits and reports a skip when external service settings are missing
- **THEN** the report lists the skip and its reason separately from platform exclusions

#### Scenario: Frontend directory without tests

- **WHEN** a Windows plan selects an existing frontend directory without tests
- **THEN** the command reports a selection error and exits nonzero

#### Scenario: Only disabled frontend tests match

- **WHEN** Vitest succeeds on Windows but the path and filter match only skipped, pending or parent-disabled tests
- **THEN** the command reports no runnable test and exits nonzero

#### Scenario: Frontend test name verification

- **WHEN** a Windows file contains tests but no full name matches `-t` or Vitest fails to load the tests
- **THEN** the command names the unconfirmed selection and fails
- **AND** a match in another directory does not count

#### Scenario: Selected frontend test fails

- **WHEN** Vitest on Windows runs a test matching the selected path and full name filter `-t` and an assertion fails
- **THEN** the report identifies the failing test, the command returns nonzero and independent checks continue
