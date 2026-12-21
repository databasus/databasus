# Spec Delta

## MODIFIED Requirements

### Requirement: The full command runs the Docker test suites

`mise run test` SHALL run in the Ubuntu development VM and SHALL start the bundled database clients with the shared libraries that the VM provides under their own names, without creating aliases for missing ones. It SHALL start the shared test PostgreSQL server and no other development service, pull the database engine and object storage images the backend tests reference, and install the frontend dependencies from the lockfile, as `mise run run` does. It SHALL run every test package of the backend module except the upgrade test with its comparison helper, which run in the upgrade suite. It SHALL also run the native Desktop suite, frontend unit and screen tests, script tests, review hook tests, browser e2e unit tests, frontend browser UI, the upgrade test, browser end-to-end scenarios, lifecycle checks and lifecycle interruption checks. Each test that asks for a migrated internal database SHALL get one as that capability describes. A migration test that asks for an empty internal database SHALL get one with no migration applied and SHALL apply the migrations it needs itself, and packages that need no database SHALL open none. A package in a new directory of the module SHALL join this run without any change to the selection. Each suite SHALL start as soon as what it needs is ready and SHALL NOT wait for an unrelated suite to finish. Suites that run the application image SHALL start once the run has that image. The crashed-run probes and then the lifecycle interruption checks SHALL run while no other browser end-to-end run of the same command is active. Neither SHALL start while another browser end-to-end run of the command is active, and the command SHALL start no other browser end-to-end run until both have ended. A failed suite SHALL NOT stop or prevent any other suite. Every suite that can start SHALL run to its end, and the lifecycle interruption checks SHALL run even when the crashed-run probes fail. A failed server image build SHALL block only suites that use that image. A failed Desktop build SHALL block only the Desktop suite. A failed dependency installation SHALL block only the checks requiring those dependencies. The command SHALL then exit with a non-zero status and name each failed suite and test and each suite that could not start. When the developer interrupts the command, every suite's process SHALL exit, and no compose project, container, network or volume that the run's suites started SHALL remain, nor the image the run built. The shared test PostgreSQL server SHALL keep running. `mise run test` SHALL take the same machine-wide lock as `mise run test-change`, and SHALL NOT update browser visual references. CI SHALL run its individual suites rather than `mise run test`. Podman and filesystem tests SHALL remain separate because they require additional host configuration.

#### Scenario: All ordinary Docker checks pass

- **WHEN** every suite passes during `mise run test`
- **THEN** every included suite runs once and the command succeeds
- **AND** neither the Podman subset nor the filesystem suite runs

#### Scenario: Developer runs the suite in the VM

- **WHEN** a developer runs `mise run test` in the Ubuntu development VM with a `.env` file
- **THEN** every selected backend test package runs, and each test that asks for a migrated internal database gets one with every migration of the checkout applied
- **AND** a migration test that asks for an empty internal database gets one with no migration applied, and packages that need no database open none
- **AND** tests that start a bundled database client do not fail on a missing shared library

#### Scenario: Only the test PostgreSQL server starts

- **WHEN** a developer runs `mise run test`
- **THEN** the shared test PostgreSQL server is started
- **AND** the command starts no other service of the development compose file

#### Scenario: A fresh worktree

- **WHEN** a developer runs `mise run test` in a worktree without `frontend/node_modules`
- **THEN** the dependencies are installed from the lockfile and the frontend tests run

#### Scenario: A package in a new directory

- **WHEN** a developer adds a test package in a new top-level directory of the backend module
- **THEN** `mise run test` runs its tests without any change to the selection

#### Scenario: Suites start without waiting for the backend packages

- **WHEN** `mise run test` starts
- **THEN** the image build, the browser UI suite, the script tests, the review hook tests, the browser e2e unit tests and the crashed-run probes start while the backend packages are still running

#### Scenario: An additional suite fails

- **WHEN** one suite fails during `mise run test`
- **THEN** every other suite still runs to its end
- **AND** the command exits with a non-zero status and its summary names the failed suite

#### Scenario: A frontend test fails while backend packages run

- **WHEN** a frontend test fails during `mise run test` while backend packages still run
- **THEN** the backend packages finish, the output names the failed frontend test, and the command exits with a non-zero status

#### Scenario: The image cannot be built

- **WHEN** the application image fails to build during `mise run test`
- **THEN** the suites that run that image do not start, and the other suites run to their end
- **AND** the command exits with a non-zero status and names the failed build and each suite that did not start

#### Scenario: Crashed-run probes and interruption checks run alone

- **WHEN** `mise run test` runs the crashed-run probes and then the lifecycle interruption checks
- **THEN** no other browser end-to-end run of that command is active when the first of them starts
- **AND** the command starts no browser end-to-end run until both have ended

#### Scenario: The crashed-run probes fail

- **WHEN** a crashed-run probe fails during `mise run test`
- **THEN** the lifecycle interruption checks still run, and the command exits with a non-zero status

#### Scenario: Interrupting the concurrent schedule

- **WHEN** a developer presses Ctrl+C while the backend packages, the image build or the upgrade test, the browser UI suite, the browser end-to-end scenarios and the lifecycle checks run at the same time
- **THEN** no process of any suite remains, and no compose project, container, network or volume of the run's suites remains, nor the image the run built
- **AND** the shared test PostgreSQL server is still running

#### Scenario: Desktop and frontend share preparation

- **WHEN** a full run or change plan includes Desktop and frontend checks
- **THEN** the runner installs the frontend dependencies once and lets each check proceed as soon as its prerequisites are ready
- **AND** a Desktop build failure leaves the frontend checks running

## ADDED Requirements

### Requirement: One native Desktop group

On Linux x64, Linux arm64 and Windows x64, the full local run SHALL include the `desktop` group once. A change plan selecting Desktop and `mise run test-group desktop` locally or after CI selection SHALL run the same applicable tests on the same host and revision. Desktop alone SHALL require no container service, shared database or server image.

#### Scenario: Repeat the selection

- **WHEN** a developer repeats a CI selection with the same application on the same platform
- **THEN** both runs execute the same general checks of profile protection, local services, window behavior, relaunch and workspace recovery
- **AND** both run the scheduled recovery scenario separately exactly once
- **AND** platform exclusions identify the affected cases and reasons

#### Scenario: Scheduled recovery

- **WHEN** the window is hidden and the scheduled backup completes
- **THEN** the test confirms encryption, reopens the existing window, restores into a separate database and compares the source and restored rows
- **AND** the check requires no external database or storage service

### Requirement: Prepare the native application

A local Linux run without a supplied application SHALL build only the host target from the current checkout. Windows and CI SHALL require an explicitly supplied unpacked application. Before launch the runner SHALL verify the supplied build's native target, checkout revision, desktop executable, application entry point and backend executable. Failure SHALL stop Desktop preparation without rebuilding or substituting another application.

#### Scenario: Fresh Linux checkout

- **WHEN** a developer selects Desktop locally on Linux arm64 without supplying an application
- **THEN** both steps use one fresh Linux arm64 build including local changes

#### Scenario: Replay a supplied build

- **WHEN** the caller supplies a matching unpacked application
- **THEN** both steps use that application and its bundled programs without rebuilding or modifying it

#### Scenario: Missing or mismatched application

- **WHEN** a required application is absent, a launch file is missing, or the build identity is absent, unreadable or names another platform or commit
- **THEN** preparation fails with a diagnostic and nonzero exit, both steps are reported as not started and independent suites continue

#### Scenario: A bundled client is lost after assembly

- **WHEN** the supplied application passes the launch checks but a required database client is missing
- **THEN** the application detects the failure during startup and the affected test step fails
- **AND** the runner reports the execution failure without substituting a different build

### Requirement: Report both Desktop results

The runner SHALL record preparation, general checks, scheduled recovery and cleanup with durations and outcomes in the run log. Each test step SHALL execute applicable cases to pass. Either failure, an empty step, interruption or a preparation or cleanup error SHALL fail the command. Failures SHALL remain visible together.

#### Scenario: General checks fail

- **WHEN** a general check fails after successful setup
- **THEN** scheduled recovery still runs and the log retains the failing test name and both results

#### Scenario: No scheduled test executes

- **WHEN** scheduled recovery selects no test or all its tests skip
- **THEN** the runner identifies the empty step and fails even if the general checks passed

#### Scenario: Cleanup also fails

- **WHEN** recovery fails and a temporary directory cannot be removed
- **THEN** the report preserves both errors and the general result

### Requirement: Protect Desktop test resources

Desktop checks MUST run as an ordinary user with the application sandbox and profile access checks enabled. Each scenario MUST use private profiles, data and available loopback ports. On success, failure and interruption the runner MUST stop its descendants and remove its temporary data before releasing the run lock. It MUST preserve supplied builds and unrelated resources and keep credentials out of logs.

#### Scenario: Windows cluster initialization

- **WHEN** the scheduled scenario runs on Windows in an interactive session on NTFS
- **THEN** the application creates a private cluster directory beneath the temporary parent
- **AND** unsafe existing directories still fail access checks

#### Scenario: Interrupt the window check

- **WHEN** the command is interrupted with the window and both local services running
- **THEN** the run leaves no owned processes, listeners, test profiles or temporary application
- **AND** the real user profile, a neighboring test and its data, and the shared test database remain intact
- **AND** the log records the interruption and any cleanup failure
