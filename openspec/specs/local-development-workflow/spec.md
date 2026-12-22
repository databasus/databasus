# local-development-workflow Specification

## Purpose
Defines the commands a developer or an agent uses in the Ubuntu development VM to run Databasus, run the backend suite and check a commit, and what each command stops or leaves running when it is interrupted.

## Requirements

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

### Requirement: Frontend lint is one complete check

`pnpm lint` in the frontend SHALL check formatting, source rules, architecture, styles, TypeScript and generated API types without changing tracked files. The frontend mise task SHALL call that command. The frontend SHALL expose only `dev`, `build`, `lint`, `format`, `typecheck`, `test`, `test:browser` and `generate:api` scripts. Watch, preview and visual-reference updates SHALL use the existing tools and arguments rather than separate scripts. The commit hook SHALL run each affected module's lint once, including its formatting check.

#### Scenario: A frontend check fails

- **WHEN** any frontend lint check fails
- **THEN** `pnpm lint`, `mise run frontend:lint` and `mise run lint` fail

### Requirement: One command starts the local app

The repository SHALL provide `mise run run`. It SHALL start the development database, the shared backend test fixtures, the live WAL backup source with its load generator, the backend, the frontend development server and the website development server, and SHALL show the database, the load generator, the backend, the frontend, the website and the seed in one terminal window that lists every process separately, with each process's output available on its own. It SHALL work in a fresh worktree that has no `.env` file, has never generated the backend's API documentation and has never installed frontend or website dependencies, whichever tool created the worktree. Before it starts any service, it SHALL install every pinned tool the checkout names that is missing on the host, at the version recorded in the repository's lock file, and SHALL stop with a non-zero status when that installation fails. When a backend from an earlier run still holds the backend port, the command SHALL stop that process before starting the new backend, so that requests reach the code just started. It SHALL also stop a backend file watcher left over from an earlier run in the same worktree, so that no old watcher rebuilds and restarts a backend after the new run starts. A saved change to a frontend source file SHALL reach the open page without restarting any process.

#### Scenario: Developer starts the app

- **WHEN** a developer runs `mise run run` in the Ubuntu development VM
- **THEN** the development database, the shared test fixtures, the WAL backup source, its load generator, the backend, the frontend and the website start
- **AND** the window lists the database, the load generator, the backend, the frontend, the website and the seed as separate processes with their own output

#### Scenario: Fresh worktree

- **WHEN** a developer runs `mise run run` in a worktree that has no `.env` file and nothing else prepared
- **THEN** the backend compiles and starts without a separate generation command
- **AND** the frontend development server and the website start without a separate dependency installation command
- **AND** the seed creates the dev account and its databases using the settings of the example file

#### Scenario: Worktree pins a tool version the host lacks

- **WHEN** a developer runs `mise run run` in a worktree whose commit pins a tool version that is not installed on the host
- **THEN** that version is installed from the lock file before any service starts
- **AND** the processes of the run use that version

#### Scenario: Tool installation fails

- **WHEN** a missing pinned tool cannot be installed during `mise run run`
- **THEN** no service starts and the command exits with a non-zero status

#### Scenario: Stale backend holds the port

- **WHEN** a backend from an earlier run still listens on the backend port
- **THEN** `mise run run` stops that process and the new backend serves requests on that port

#### Scenario: Watcher from a killed run survives

- **WHEN** an earlier `mise run run` in the same worktree was killed without cleanup and its backend file watcher is still running
- **THEN** `mise run run` stops that watcher before starting its own
- **AND** a later saved Go file restarts only the backend of the new run

#### Scenario: Frontend file is saved

- **WHEN** a developer saves a change to a frontend source file while `mise run run` is running
- **THEN** the open page shows the change without any process being restarted

### Requirement: Interrupting the local app stops what it started

When a developer interrupts `mise run run` with Ctrl+C, the backend and the frontend development server SHALL exit, and the development database, the WAL backup source and its load generator SHALL stop. These containers SHALL be stopped rather than removed, so the database's data survives into the next run. The shared test fixtures SHALL keep running, because development sessions in other worktrees use them.

#### Scenario: Developer presses Ctrl+C

- **WHEN** a developer presses Ctrl+C in the `mise run run` window
- **THEN** no backend or frontend process from that run remains
- **AND** the development database, the WAL backup source and its load generator are stopped

#### Scenario: Data survives a restart

- **WHEN** a developer interrupts `mise run run` and runs it again
- **THEN** the development database still holds the data written during the first run

#### Scenario: Test fixtures are running

- **WHEN** a developer interrupts `mise run run`
- **THEN** the shared test fixtures it started are still running afterwards

### Requirement: The full run includes the upgrade test

`mise run test` SHALL run the upgrade test as soon as the run has the application image, while other suites may still be running. When the developer names a Databasus image through `DATABASUS_IMAGE`, the upgrade test and the browser end-to-end scenarios SHALL use it and the run SHALL build no application image for them. Otherwise `mise run test` SHALL build the image from the checkout once, at its start, under a tag that only `mise run test` and `mise run test-change` use, and both suites SHALL use that image. Because these runs take turns, that tag cannot collide with another run, and a later run replaces an image that a killed run left under it. The run SHALL remove the image it built when it ends after success, a failure or an interruption. A failed upgrade test SHALL make `mise run test` exit with a non-zero status. A failed backend package or frontend test SHALL NOT prevent the image build or the upgrade test. A single test package started directly with the Go test command SHALL NOT build an image or run the upgrade test. When the developer interrupts `mise run test` during the upgrade test, the containers, the network and the volume of the upgrade test SHALL be removed, and the shared test PostgreSQL server SHALL keep running.

#### Scenario: Developer runs the full suite without an image

- **WHEN** a developer runs `mise run test` without `DATABASUS_IMAGE`
- **THEN** the image is built once from the checkout, and the upgrade test and the browser end-to-end scenarios run against it
- **AND** the image the run built does not remain after the run ends

#### Scenario: Developer names an image

- **WHEN** a developer runs `mise run test` with `DATABASUS_IMAGE` set to an image they built
- **THEN** the upgrade test and the browser end-to-end scenarios run against the named image, the run builds no application image for them, and the named image remains after the run

#### Scenario: The upgrade test fails

- **WHEN** the upgrade test fails during `mise run test`
- **THEN** the command exits with a non-zero status

#### Scenario: The frontend tests fail

- **WHEN** a frontend test fails during `mise run test`
- **THEN** the image is still built and the upgrade test still runs to its end, and the command exits with a non-zero status

#### Scenario: A backend package fails

- **WHEN** a backend package fails during `mise run test`
- **THEN** the upgrade test still runs to its end, and the command exits with a non-zero status

#### Scenario: A single package run

- **WHEN** an agent runs one backend package directly with the Go test command
- **THEN** no Databasus image is built and no upgrade test container starts

#### Scenario: Interrupt during the upgrade test

- **WHEN** a developer presses Ctrl+C while the upgrade test runs during `mise run test`
- **THEN** none of the upgrade test's containers, its network or its volume remains, and the image the run built is removed
- **AND** the shared test PostgreSQL server is still running

### Requirement: Interrupting the backend suite leaves no test processes or containers

When a developer interrupts `mise run test` or `mise run test-change` with Ctrl+C, every test process of that run SHALL exit, and every test container and test network that run started SHALL be removed. Test containers and networks started by another run or by a single package run, in this worktree or another one, SHALL NOT be removed. The shared test PostgreSQL server SHALL keep running, so that the next run and other worktrees can use it.

#### Scenario: Developer presses Ctrl+C mid-suite

- **WHEN** a developer presses Ctrl+C while `mise run test` or `mise run test-change` runs tests
- **THEN** no test process from that run remains
- **AND** no test container that run started remains

#### Scenario: Another worktree's tests are running

- **WHEN** a developer interrupts `mise run test-change` while a test package of another worktree runs with its own test container
- **THEN** that container is still running afterwards and that package's tests continue

#### Scenario: Shared fixtures survive the interrupt

- **WHEN** a developer interrupts `mise run test-change`
- **THEN** the shared test PostgreSQL server is still running afterwards

### Requirement: Test runs take turns

Only one `mise run test` or `mise run test-change` SHALL run tests on a machine at a time. Such a command started while another one runs, in any worktree, SHALL print `waiting for another test run to finish` and SHALL start its tests after the other run ends. A single test package run SHALL NOT wait for either command, apart from the wait for the reset of the shared test PostgreSQL servers. Neither command SHALL remove containers or networks of a package run, reset or delete an internal database a package run uses, or reset the shared test PostgreSQL servers before the package run's process has ended. Tests of old code that change shared objects on those servers can still affect each other across runs, as they can today; this requirement does not cover that.

#### Scenario: Two worktrees start a full run

- **WHEN** a developer in one worktree starts `mise run test` while `mise run test` or `mise run test-change` of another worktree is running
- **THEN** the second run prints `waiting for another test run to finish`
- **AND** its tests start after the first run ends

#### Scenario: Two worktrees start the routine run

- **WHEN** an agent in one worktree starts `mise run test-change` while `mise run test` or `mise run test-change` of another worktree is running
- **THEN** the second run prints `waiting for another test run to finish`
- **AND** its tests start after the first run ends

#### Scenario: A package run during a full run

- **WHEN** an agent runs one backend test package while `mise run test` of another worktree is running its tests
- **THEN** the package run starts its tests without waiting for that run to end
- **AND** its containers, networks and internal database stay in place until the package run ends

### Requirement: Test images can be pulled ahead of a run

The repository SHALL provide `mise run backend:pull-testcontainers`. It SHALL pull the database engine images (PostgreSQL, MySQL, MariaDB and MongoDB) and the object storage image that the backend tests reference, and the images the verification agent restores into during its end-to-end scenarios. It SHALL retry each failed pull a bounded number of times, and SHALL exit with a non-zero status when an image still cannot be pulled. Other test images, such as the FTP, SFTP, SMB, mail and Azure storage emulators, are pulled by the tests on first use.

#### Scenario: Pulling succeeds

- **WHEN** a developer runs `mise run backend:pull-testcontainers` with registry access
- **THEN** every database engine and object storage image the backend tests reference is present locally afterwards
- **AND** every image the verification agent restores into during its end-to-end scenarios on Docker is present locally afterwards

#### Scenario: An image cannot be pulled

- **WHEN** an image still fails to pull after its retries
- **THEN** the command names that image and exits with a non-zero status

### Requirement: Root commands lint and format every module

The repository SHALL provide `mise run lint` and `mise run format`, covering the backend, whose module includes the verification agent, the frontend, and all repository-owned Python. `mise run lint` SHALL exit with a non-zero status when any area fails its checks, and SHALL report the failures of every failing area, not only the first. `mise run format` SHALL rewrite files in these areas to their formatter's output. Each area SHALL also have its own lint and format tasks: `mise run backend:lint`, `mise run frontend:lint`, `mise run python:lint` and the matching `format` tasks. Every task SHALL use its area's working directory whichever directory of the repository it is started from. The backend's lint and format tasks SHALL check and format the verification agent's code together with the server's, with the same rules, its end-to-end scenarios included; there SHALL be no separate lint or format task for the agent. The Python tasks SHALL remain hidden internal tasks and SHALL NOT add everyday commands to the default task listing.

#### Scenario: One module fails lint

- **WHEN** the frontend has a lint error and the other areas are clean
- **THEN** `mise run lint` exits with a non-zero status and reports the frontend error

#### Scenario: Two modules fail lint

- **WHEN** both the backend and the frontend have a lint error
- **THEN** `mise run lint` exits with a non-zero status and reports the errors of both modules

#### Scenario: The verification agent fails lint

- **WHEN** the verification agent's code breaks a rule of the backend lint and the rest of the backend is clean
- **THEN** `mise run backend:lint` and `mise run lint` exit with a non-zero status and report the agent's error

#### Scenario: Developer formats everything

- **WHEN** a developer runs `mise run format`
- **THEN** a later `mise run lint` reports no formatting difference in the backend, the frontend or repository-owned Python, the verification agent included

#### Scenario: Module task started from another directory

- **WHEN** a developer runs `mise run backend:lint` from the frontend directory
- **THEN** the backend checks run against the backend module and pass or fail as they would from the backend directory

#### Scenario: Python and another area fail lint

- **WHEN** Python has a type error and the frontend has a lint error
- **THEN** `mise run lint` fails and reports both errors

#### Scenario: Python task started from a module

- **WHEN** a developer runs `mise run python:lint` or `mise run python:format` from the backend or frontend directory
- **THEN** the task covers the same repository-owned Python as when started from the repository root

### Requirement: Tool versions are pinned in the repository

The repository SHALL pin the exact versions of a defined tool set, so that two hosts set up from the same commit run the same versions of those tools. The pinned set SHALL cover the backend and frontend toolchains, the commit hook runner, the process window, the migration tool, the Go linter, the API contract linter, the backend file watcher, the browser automation server agents use, the package manager of the browser end-to-end suite, and the Python runtime, linter, formatter and type checker. The version manager that installs these tools also runs the repository's tasks, and the repository SHALL name the minimum version of it that the tasks need. An older version manager SHALL refuse to run a task and name the minimum version. Docker, the shell, the Chrome browser and system libraries such as `libedit` come from the host and are not pinned.

#### Scenario: New host setup

- **WHEN** a developer installs the pinned tools in a new Ubuntu development VM and runs `mise run lint`
- **THEN** every tool from the pinned set that the task calls resolves to its pinned version

#### Scenario: The version manager is too old

- **WHEN** a developer whose version manager is older than the minimum the repository names runs `mise run lint`
- **THEN** no check runs, and the output names the minimum version

#### Scenario: Browser server starts at its pinned version

- **WHEN** an agent client starts the browser automation server registered in the repository
- **THEN** the server runs at the version pinned in the repository, without downloading a newer one

#### Scenario: The suite's package manager

- **WHEN** a developer runs `mise run e2e:browser` after installing the pinned tools
- **THEN** the suite's dependencies install through the pinned package manager from the suite's lockfile

#### Scenario: A Python quality tool is updated

- **WHEN** a developer changes the repository pin of a Python quality tool
- **THEN** local lint, the commit hook and CI use the new version without independent version changes

### Requirement: A commit is checked before it is created

Creating a commit SHALL check that each staged file of each module the commit touches matches that module's formatter, SHALL run that module's lint checks, and for the frontend its type check as well, and SHALL refuse the commit when any of them fails. When a staged file is not formatted, the refusal SHALL name the file and the command that formats it. The check reads each staged file as it is in the working tree, because it leaves the working tree and the index as they are; content staged for the commit that differs from the working tree is not checked separately. A module the commit does not touch SHALL NOT be checked. The verification agent's code, its end-to-end scenarios included, belongs to the backend module, so a commit that touches it runs the backend checks.

#### Scenario: Unformatted file is staged

- **WHEN** a developer commits a staged frontend file that is not formatted
- **THEN** no commit is created, and the output names the file and the command that formats it

#### Scenario: Lint error in a staged module

- **WHEN** a developer commits a backend change that fails the backend lint checks
- **THEN** no commit is created and the lint output is shown

#### Scenario: Lint error in the verification agent

- **WHEN** a developer commits a change to the verification agent that fails the backend lint checks
- **THEN** no commit is created and the backend lint output is shown

#### Scenario: Untouched module

- **WHEN** a commit touches only the backend
- **THEN** no frontend check runs

#### Scenario: Staged content differs from the working tree

- **WHEN** a developer stages an unformatted Go file, then formats it in the working tree without staging the result, and commits
- **THEN** the formatting check passes, because it reads the formatted working-tree file

### Requirement: The backend restarts when its source changes

While `mise run run` is running, saving a change to a backend Go source file SHALL rebuild the backend and replace the running backend with the new build, without the developer touching the process window. A change to a test file alone SHALL NOT restart the backend. When the new code fails to compile, the backend that was already running SHALL keep serving requests, and the compile error SHALL appear in the backend's output in the process window. Interrupting `mise run run` SHALL leave no backend process from that run, including one started by a restart.

#### Scenario: Developer saves a backend change

- **WHEN** a developer changes the response of an endpoint and saves the Go file while `mise run run` is running
- **THEN** a request to that endpoint returns the new response once the rebuild finishes, without any manual restart

#### Scenario: The change does not compile

- **WHEN** a developer saves a Go file that does not compile
- **THEN** the backend output shows the compile error
- **AND** the previous backend still answers requests on the backend port

#### Scenario: Only a test file changes

- **WHEN** a developer saves a change to a Go test file and nothing else
- **THEN** the backend is not restarted

#### Scenario: Interrupt after restarts

- **WHEN** the backend has restarted several times and the developer presses Ctrl+C in the `mise run run` window
- **THEN** no backend process from that run remains

### Requirement: The local app is seeded with a dev account and databases

When the backend started by `mise run run` begins answering requests, the seed SHALL make sure the local app contains:

- the dev account `test@email.com` with password `Q1234567`, holding the administrator role and the sole bootstrap-administrator designation;
- a workspace owned by that account;
- a local storage in that workspace;
- a PostgreSQL database with logical backups of the shared logical test fixture;
- a PostgreSQL database with WAL-streaming physical backups of the live WAL backup source.

Account sign-in, registration and workspace, storage and database seeding SHALL go through the same public API and validation as the web interface. After successful dev-account authentication or registration, and before seeding its workspace, the seed SHALL ensure that account holds the administrator role and is the sole bootstrap administrator. This privilege assignment is the sole exception to preserving existing items: the seed SHALL find each item by its name, SHALL create only missing items and SHALL NOT change an existing workspace, storage, database or backup configuration. When the seed creates a database, it SHALL switch its backups on with the local storage and SHALL start the first backup. The logical database SHALL keep its 3 newest backups, and the WAL-streaming database SHALL keep its 2 newest backup chains.

The seed command, `go run ./cmd/seed_dev` in the backend directory, SHALL also run on its own against the app already answering on the backend port, with the same behavior. The repository SHALL NOT provide a separate task for it. When nothing answers on the backend port, the seed command SHALL exit with a non-zero status and say that the app has to be started with `mise run run`. When the backend answers its health check with an error status, for example because disk usage is too high, the seed SHALL exit with a non-zero status and show the reason the backend gave, including failed dependency names, failure codes and stale background job names, and SHALL create nothing. The sole exception is an `instance_unhealthy` response whose complete diagnostics report passed disk, internal database and client tool checks, only stale verification agents and no stale background jobs: the seed SHALL log a warning with the stale agent count and continue. It SHALL NOT change those agents or the health endpoint's behavior.

When the seed cannot sign in as the dev account and cannot create it, for example because the account exists with a different password or registration is closed, it SHALL exit with a non-zero status and a message that names the account and the reason the backend gave, and SHALL create nothing. When the instance requires two-factor sign-in, the seed SHALL exit with a non-zero status and a message that names the account and says that two-factor sign-in is required, and SHALL create nothing. When the backend refuses to create a seeded item after privilege assignment, for example because a storage cannot be created, the seed SHALL exit with a non-zero status, show the name of that item and the reason the backend gave, and SHALL NOT change an existing workspace, storage, database or backup configuration. The completed privilege assignment SHALL remain in effect. A seed that fails SHALL NOT stop the other processes of `mise run run`.

#### Scenario: First run on an empty app

- **WHEN** a developer runs `mise run run` against a development database that has no users
- **THEN** after the backend starts, signing in as `test@email.com` with `Q1234567` succeeds
- **AND** the account's workspace lists the local storage and both databases, each with backups switched on and a first backup started
- **AND** the logical database's backup settings keep 3 backups, and the WAL-streaming database's keep 2 chains

#### Scenario: Second run

- **WHEN** a developer runs `mise run run` again with the seeded items already present
- **THEN** no item is created a second time
- **AND** no existing item changes, including one the developer edited after the first run, except restoring the dev account's administrator role and bootstrap designation when necessary

#### Scenario: One seeded database was deleted

- **WHEN** a developer deleted the WAL-streaming database and runs the seed command on its own
- **THEN** the seed creates that database again with backups switched on
- **AND** the other items stay unchanged

#### Scenario: Dev account has another password

- **WHEN** `test@email.com` exists with a password other than `Q1234567` and the seed runs
- **THEN** the seed exits with a non-zero status and a message naming the account and the failed sign-in
- **AND** no workspace, storage or database was created
- **AND** the account's password and role are unchanged
- **AND** the backend and the frontend keep running

#### Scenario: Members may not create workspaces

- **WHEN** the dev account is a member, members may not create workspaces, and the seed runs successfully
- **THEN** the account becomes the bootstrap administrator before workspace creation
- **AND** the missing dev workspace, storage and databases are created without changing the instance setting

#### Scenario: Backend refuses to create the workspace

- **WHEN** the bootstrap assignment succeeds but the backend refuses to create the dev workspace
- **THEN** the seed exits with a non-zero status and names the workspace and the backend's reason
- **AND** the dev account retains its assigned privileges and existing workspace, storage, database and backup settings stay unchanged
- **AND** the backend and the frontend keep running

#### Scenario: Two-factor sign-in is required

- **WHEN** the instance requires two-factor sign-in and the seed runs
- **THEN** the seed exits with a non-zero status and a message naming the account and saying that two-factor sign-in is required
- **AND** no workspace, storage or database was created

#### Scenario: Backend reports itself unhealthy

- **WHEN** the backend answers its health check with an error status and the reason "disk usage is above 95%", and the seed command runs on its own
- **THEN** the seed exits with a non-zero status and shows that reason
- **AND** nothing is created

#### Scenario: Only verification agents are stale

- **WHEN** the backend reports stale verification agents while disk, internal database, client tools and background jobs pass their health checks, and the seed runs
- **THEN** the seed logs a warning with the stale agent count and creates any missing dev items
- **AND** existing agent records stay unchanged and the health endpoint still reports the stale agents

#### Scenario: Stale agents accompany another health failure

- **WHEN** the backend reports stale verification agents together with a failed disk, internal database or client tool check, or a stale background job, and the seed runs
- **THEN** the seed exits with a non-zero status, identifies the failed checks or stale jobs and creates nothing

#### Scenario: App is not running

- **WHEN** a developer runs the seed command on its own while no backend answers on the backend port
- **THEN** the command exits with a non-zero status and tells the developer to start the app with `mise run run`

### Requirement: Seed credentials exist only in local development

The dev account, its password and the seeded databases SHALL be created only by `mise run run` and by the seed command run on its own in a development checkout. The production image and the production backend SHALL neither contain the seed nor run it, whatever the environment variables, and SHALL create no account with known credentials. The seed SHALL NOT change any existing account's password, profile, active state or settings. Its sole privilege exception SHALL be assigning the dev account the administrator role and bootstrap designation and removing that designation from its previous holder, whose administrator role SHALL remain unchanged. This exception SHALL be available only to the local development seed, never through a public operation or a production console command.

#### Scenario: Production image starts

- **WHEN** the production image starts with an empty data directory
- **THEN** no account exists until someone signs up, and `test@email.com` cannot sign in

#### Scenario: Another account exists

- **WHEN** the development database holds an account other than the dev account and the seed runs
- **THEN** that account's password, role and settings are unchanged afterwards
- **AND** if it was the bootstrap administrator, only that designation is removed when the dev account receives it

### Requirement: The commit check leaves the working tree as it is

The commit check SHALL NOT rewrite any file, SHALL NOT add any file or change to the commit, and SHALL NOT stash, restore or otherwise change unstaged changes in the working tree, whether it passes or refuses the commit. Several agents may edit one working tree at once, and a change one of them has not staged belongs to it alone.

#### Scenario: Another agent has unstaged edits

- **WHEN** a developer commits a staged backend file while another backend file has unstaged edits
- **THEN** after the check, passed or refused, the other file holds exactly the unstaged edits it held before
- **AND** the commit contains only what was staged

#### Scenario: A staged file has further unstaged edits

- **WHEN** a staged file has further unstaged edits and the commit check runs
- **THEN** the file in the working tree keeps both its staged and its unstaged content, and nothing is added to the index

### Requirement: The verification agent's end-to-end suite runs against the real backend

The repository SHALL provide `mise run agent:e2e`, which runs the verification agent's end-to-end scenarios with Docker as the agent's container engine, and `mise run agent:e2e-podman`, which runs the Podman subset with a rootful Podman engine as the agent's container engine. In every scenario the agent binary built from the checkout SHALL run as a separate process against the backend built from the same checkout. A scenario that restores SHALL restore a backup that this backend took of a real source database and served to the agent; no scenario SHALL restore a dump prepared outside the test. The source databases SHALL stay on Docker in both commands.

The Docker run SHALL cover these scenarios:

- a valid backup restores on every supported PostgreSQL major version, and the completed verification reports a restore exit code of 0, a restored size above zero and the restored tables;
- a TimescaleDB backup with a hypertable restores together with its chunks;
- a backup that includes the `public` schema restores;
- a broken backup ends as a failed verification after one attempt, with a non-empty failure message;
- a restore that exceeds its disk budget ends as a failed verification after one attempt, with a failure message about the disk budget;
- a retry of a verification completes over a network an earlier attempt of the same verification left behind;
- agent startup removes the containers and networks left with the agent's label and keeps those of another agent;
- the restore container runs as a non-root user with an empty capability bounding set;
- `start` detaches the agent, `status` reports it running, a second agent in the same directory is refused, and `stop` ends it;
- the agent heartbeats with its capacity, updates itself to the server's version in the background, and heartbeats again after the update.

The Podman subset SHALL be the valid backup on the newest supported PostgreSQL version, the broken backup and the privileges of the restore container.

A scenario SHALL remove every container, network, process and file it started, whether it passes or fails. It SHALL give each of them a name or label no other run uses, so runs from different worktrees on one machine do not disturb each other. Neither command SHALL need a separate build step, docker compose or prepared dump files. `mise run agent:test` SHALL NOT run the end-to-end scenarios, so it needs neither a container engine nor the test database.

#### Scenario: Developer runs the suite on Docker

- **WHEN** a developer runs `mise run agent:e2e` on a host with Docker and the shared test PostgreSQL server
- **THEN** every scenario of the Docker run passes
- **AND** no container or network carrying a label of the suite's agents remains afterwards

#### Scenario: Developer runs the Podman subset

- **WHEN** a developer runs `mise run agent:e2e-podman` with a rootful Podman socket their user can reach
- **THEN** the agent creates its restore containers on Podman, the source databases run on Docker, and the three scenarios of the subset pass

#### Scenario: Podman socket is unreachable

- **WHEN** a developer runs `mise run agent:e2e-podman` and the Podman socket does not exist or their user cannot open it
- **THEN** the command exits with a non-zero status before any test runs and names the socket path and how to make it reachable

#### Scenario: The restored backup comes from the backend

- **WHEN** a restore scenario runs
- **THEN** the backup the agent restores was taken by the backend under test from a source database the scenario filled, and the verification the backend stores reports the tables of that database

#### Scenario: A rejected restore is not retried

- **WHEN** the backup a scenario verifies is broken, or its restore exceeds the disk budget
- **THEN** the verification the backend stores is failed after its first attempt, and its failure message is the agent's report of that failure, not the message of a failure before the restore started

#### Scenario: Two worktrees run the suite at once

- **WHEN** two worktrees run `mise run agent:e2e` at the same time
- **THEN** both runs pass, and neither removes or reuses a container, network, agent directory or port of the other

#### Scenario: A scenario fails midway

- **WHEN** a scenario fails while its agent and restore container are running
- **THEN** the agent process, its containers and its networks are removed before the next scenario starts

#### Scenario: Agent unit tests run without a container engine

- **WHEN** a developer runs `mise run agent:test` on a host where Docker is stopped and the test database is not running
- **THEN** no end-to-end scenario runs and the command's result depends only on the agent's unit tests

#### Scenario: The full run includes the Docker scenarios

- **WHEN** a developer runs `mise run test`
- **THEN** the Docker scenarios of the agent's end-to-end suite run with the other backend packages, and the Podman subset does not run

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

### Requirement: Python checks cover existing and newly added repository code

The Python lint command SHALL check formatting, lint rules, required annotations and type correctness for every repository-owned Python source file, including infrastructure scripts, agent hooks, tests, fixtures and browser scenarios. Its selection SHALL include tracked files and new eligible untracked files, including hidden directories and newly added directories, without maintaining a per-file inventory. It SHALL exclude deleted files, ignored generated artifacts and dependency environments. It SHALL report the results of all Python quality stages even when an earlier stage reports a violation, and SHALL fail if any stage fails. A missing tool or unavailable dependency environment SHALL fail the check rather than silently skip a stage.

#### Scenario: A new script is untyped

- **WHEN** a developer adds an untracked Python script containing a named function without annotations in a new repository directory
- **THEN** Python lint fails and identifies its missing annotations without any configuration update

#### Scenario: A hidden hook has a type error

- **WHEN** a repository-owned Python file in a hidden directory passes a value incompatible with an annotated parameter
- **THEN** Python lint fails and identifies that type error

#### Scenario: Multiple quality stages fail

- **WHEN** Python source has both a formatting difference and a type error
- **THEN** Python lint reports both failures and exits with a non-zero status

#### Scenario: Dependencies exist only in the suite environment

- **WHEN** a developer runs Python lint with no active Python virtual environment
- **THEN** lint prepares the browser suite's dependencies from its committed lockfile and resolves them for type checking
- **AND** it starts no Docker container, application service or browser

#### Scenario: A file is deleted or ignored

- **WHEN** a repository-owned Python file has been deleted and an ignored dependency environment contains Python files
- **THEN** Python lint checks neither the deleted file nor files inside that environment

### Requirement: Python annotations describe the values the code uses

All repository-owned named Python functions and methods SHALL declare parameter and return types, including private functions, test methods, fixtures, generators and callbacks. Conventional instance and class receiver parameters SHALL use inferred receiver types. Collections and process handles SHALL specify their value types where inference does not establish them. Structured values exchanged within repository code SHALL have defined shapes, and external dynamic values SHALL be validated or narrowed before being treated as those shapes. New untyped functions, incompatible assignments, arguments and returns SHALL fail quality checks. The migration SHALL cover existing code without per-directory exemptions, accepted-error baselines, blanket suppressions or dynamic placeholder annotations that bypass checking. Any necessary suppression SHALL identify a specific rule and an evidenced external limitation beside the affected expression.

#### Scenario: A test fixture loses its annotations

- **WHEN** a developer removes a fixture's parameter or return annotation
- **THEN** Python lint fails and identifies the missing annotation

#### Scenario: A typed function returns the wrong value

- **WHEN** a function declares a text return value but returns an integer
- **THEN** Python lint fails and identifies the incompatible return

#### Scenario: An annotation bypasses type checking

- **WHEN** a developer annotates a function parameter with an unrestricted dynamic placeholder
- **THEN** Python lint rejects that annotation

### Requirement: Python commit checks preserve working files

The commit hook SHALL run the complete Python lint command once when selected changes include a repository-owned Python file or configuration that controls Python quality, dependencies or hook selection. Changing one file SHALL check the full Python selection so errors in its callers are visible. A failing check SHALL block the commit. Neither Python lint nor the commit hook SHALL rewrite, stage or stash source or configuration files. Explicit formatting SHALL be the operation that applies formatting and safe automatic lint fixes. Repeating formatting on clean source SHALL produce no further changes.

#### Scenario: One selected file breaks another file

- **WHEN** a selected Python change makes an unchanged caller pass an incompatible argument
- **THEN** the commit hook runs the complete Python check and fails on that caller

#### Scenario: Python configuration changes without source changes

- **WHEN** selected changes alter Python quality rules, tool versions, dependency declarations, the dependency lockfile or hook selection configuration
- **THEN** the commit hook runs the complete Python check once

#### Scenario: A Python commit check fails with unstaged edits present

- **WHEN** a selected Python file fails the commit check while another file has unstaged edits
- **THEN** the commit is blocked and file contents, index contents and the stash remain unchanged

#### Scenario: An unrelated change is selected

- **WHEN** selected changes contain only unrelated documentation and affect no Python quality configuration
- **THEN** the Python commit check is not selected

#### Scenario: Formatting is repeated

- **WHEN** the developer runs Python formatting twice on the same source
- **THEN** the second run changes no file and the source passes the formatting check

### Requirement: Development seeding transfers bootstrap privileges only after authentication

The local development seed SHALL assign bootstrap privileges only after the dev account successfully signs in or completes registration. A failed health check, failed authentication, incomplete two-factor sign-in or refusal to register SHALL leave existing privileges unchanged. An invocation outside development mode SHALL fail without changing data.

The local privilege operation SHALL verify that the authenticated account's identity and email match the active account in the selected internal database before changing privileges. A missing or mismatched account, unavailable database or failed transfer SHALL make the seed exit with a non-zero status and SHALL prevent subsequent workspace, storage and database seeding. Diagnostics SHALL identify the failed step without disclosing credentials, session tokens or the database connection string.

The transfer SHALL be atomic and SHALL preserve exactly one bootstrap administrator when replacing an existing holder. It SHALL leave the previous holder's administrator role unchanged and SHALL NOT reset passwords or change account settings. Repeating a successful assignment SHALL leave privileges unchanged and SHALL NOT add a duplicate transfer audit entry. A failed transfer SHALL leave the previous assignment intact; account registration that already succeeded is not rolled back.

Every completed privilege change SHALL be recorded in the audit log, identifying the dev account and the previous bootstrap administrator when one existed. A failure to save that audit event SHALL roll back the privilege change.

#### Scenario: An existing member receives bootstrap privileges

- **WHEN** the dev account is an active member, another account is the bootstrap administrator, and the seed authenticates the dev account successfully
- **THEN** the dev account becomes the sole bootstrap administrator with the administrator role
- **AND** the previous holder remains an administrator with its password and settings unchanged
- **AND** the audit log records the transfer

#### Scenario: An existing ordinary administrator receives bootstrap privileges

- **WHEN** the dev account is an administrator without the bootstrap designation and the seed authenticates it successfully
- **THEN** it receives the sole bootstrap designation and retains its administrator role
- **AND** the audit log records the transfer

#### Scenario: A new dev account replaces another bootstrap administrator

- **WHEN** another account already administers the instance and the seed successfully registers the dev account
- **THEN** the dev account receives the administrator role and the sole bootstrap designation before its workspace is created
- **AND** the previous holder remains an administrator

#### Scenario: The dev account already holds the required privileges

- **WHEN** the dev account is already the bootstrap administrator with the administrator role and the seed runs again
- **THEN** the privilege assignment and existing transfer audit entries remain unchanged

#### Scenario: Assignment fails after the previous designation is removed

- **WHEN** the seed cannot complete the new assignment or its audit event after starting a transfer
- **THEN** the previous bootstrap assignment and both accounts' roles remain as they were before the transfer
- **AND** the seed exits with a non-zero status before seeding other items

#### Scenario: The selected database does not match the authenticated account

- **WHEN** the selected internal database has no active account matching both the authenticated account identity and email
- **THEN** no privileges in that database change and the seed exits with a non-zero status before seeding other items

#### Scenario: The internal database cannot be reached

- **WHEN** authentication succeeds but the seed cannot connect to the selected internal database
- **THEN** the seed exits with a non-zero status before seeding other items and reports the failed step without exposing its connection string

#### Scenario: Authentication fails or needs a second factor

- **WHEN** the dev account cannot authenticate or requires completion of two-factor sign-in
- **THEN** neither the dev account's role nor the existing bootstrap assignment changes

#### Scenario: Seed is invoked outside development mode

- **WHEN** the seed is invoked with a mode other than development
- **THEN** it exits with a non-zero status without creating accounts or transferring privileges

### Requirement: The Patroni suite finishes within ten minutes on the reference machine

The reference developer machine has at least 10 performance cores and 32 GB of memory free for tests, out of about 64 GB in total. On that machine, the complete Patroni physical backup suite run alone as a direct package run SHALL finish within ten minutes, with about five minutes as the target. The suite SHALL NOT limit how many of its scenarios run at once below the parallel test limit the test runner is given, so the runner's limit alone decides its concurrency locally and in CI. Running more scenarios at once than the machine has processor cores is acceptable; the memory free for tests is the bound. Every scenario SHALL keep checking what it checks today, including its real-time waits.

#### Scenario: The suite runs alone on the reference machine

- **WHEN** a developer runs the complete Patroni suite as a direct package run on the reference machine
- **THEN** it finishes within ten minutes
- **AND** every backup and fixture lifecycle scenario runs and passes, with none skipped

#### Scenario: A runner limit above two is reached

- **WHEN** the test runner is given a parallel test limit N greater than two and at least N Patroni scenarios are waiting to run
- **THEN** N Patroni clusters are observed running at the same time

#### Scenario: The CI limit of two holds

- **WHEN** the test runner is given a parallel test limit of two, as CI uses
- **THEN** no more than two Patroni clusters are observed running at the same time

### Requirement: The full run finishes within twenty minutes on the reference machine

The reference developer machine has at least 10 performance cores and 32 GB of memory free for tests, out of about 64 GB in total. On that machine, `mise run test` started while no other test run is active, with the test images already present and Docker's build cache holding an earlier build of the image, SHALL finish within twenty minutes, with about ten minutes as the target. The limit leaves room above the measured runs of about fourteen minutes, so a slightly slower run still meets it. Running more work at once than the machine has processor cores is acceptable; the memory and disk space free for tests are the bounds. No suite SHALL limit how many of its tests run at once with a constant of its own below what the runner gives it; the runner SHALL set each limit for the machine by measurement and state the reason beside it. The slow backend group's package limit SHALL stay below the other backend group's, as the requirement on slow backend packages says. The browser UI suite SHALL run locally with more than the two workers each CI shard uses, with a count derived from the host's processors, while CI SHALL keep exactly two workers per shard. When the run ends, after success or failure, it SHALL print how long the image build, each suite and the whole run took; when the developer named an image, the summary SHALL mark the build as skipped.

#### Scenario: The full run on the reference machine

- **WHEN** a developer runs `mise run test` on the reference machine with no other test run active, the test images present and a warm build cache
- **THEN** it finishes within twenty minutes

#### Scenario: Durations are reported

- **WHEN** `mise run test` ends, whether it passed or failed, without a named image
- **THEN** its output lists the duration of the image build, of each suite and of the whole run

#### Scenario: Durations with a named image

- **WHEN** `mise run test` ends after the developer named an image through `DATABASUS_IMAGE`
- **THEN** its output marks the image build as skipped and lists the duration of each suite and of the whole run

#### Scenario: The browser UI suite uses the machine locally

- **WHEN** the browser UI suite runs locally on a host with more than four logical processors
- **THEN** it runs with more than two workers, a count derived from the host's processors

#### Scenario: CI keeps two browser UI workers

- **WHEN** a CI shard of the browser UI suite runs
- **THEN** it runs with exactly two workers

### Requirement: Suites of the full run do not disturb each other

Every suite of `mise run test` and `mise run test-change` SHALL pass or fail as it does when run alone. No suite SHALL stop, remove or change the containers, networks, volumes, images, databases or temporary files of another suite. Docker networks that the upgrade test and browser end-to-end runs create themselves SHALL have subnets inside the test network range that the testing documentation names, as the backend tests' networks do, so that Docker's default address pools stay free for the verification agents, which cannot choose their range. A test that fails only because other suites load the machine SHALL be fixed in that test, by waiting for the condition it depends on or by a time limit that matches the operation, and SHALL NOT be taken out of the concurrent schedule or hidden by a retry.

#### Scenario: The verification agent finds free networks

- **WHEN** browser end-to-end runs and the upgrade test hold their own networks while a verification agent of the same full run creates its networks
- **THEN** the agent gets the networks it asks for from Docker's default address pools

#### Scenario: Another worktree runs the upgrade test directly

- **WHEN** another worktree runs the upgrade command directly while `mise run test` runs its suites against the image it built
- **THEN** the full run's image is neither replaced nor removed, and its suites keep testing it

#### Scenario: A suite fails only under load

- **WHEN** a test passes alone but fails while the other suites of `mise run test` run
- **THEN** the defect is fixed in that test, and the suite stays in the concurrent schedule

### Requirement: The CloudNativePG suite finishes within ten minutes on the reference machine

The reference developer machine has 32 logical CPUs and up to 32 GB of memory available exclusively for the entire test run, out of 64 GB in total. On that machine, the complete CloudNativePG physical backup suite on PostgreSQL 17 and 18, run alone as a direct package run with Go's default parallel test limit, SHALL finish within ten minutes, with about five minutes as the target. The suite SHALL NOT limit how many of its scenarios run at once below the parallel test limit the test runner is given, so the runner's limit alone decides scenario concurrency locally and in CI. A fixture-control scenario may run more than one CloudNativePG cluster; cluster count is measured separately from test concurrency. CI runner size and parallelism SHALL follow measured duration and resource usage, with runners available up to 16 vCPUs and 32 GB RAM. Running more scenarios at once than the machine has processor cores is acceptable; the memory free for tests is the bound. In these scenarios a running CloudNativePG cluster is one CloudNativePG `Cluster` resource whose PostgreSQL nodes are running; the Kubernetes clusters that host them are counted separately.

#### Scenario: The suite runs alone on the reference machine

- **WHEN** a developer runs the complete CloudNativePG suite as a direct package run with Go's default parallel test limit on the reference machine
- **THEN** it finishes within ten minutes
- **AND** every backup and fixture lifecycle scenario on both PostgreSQL majors runs and passes, with none skipped

#### Scenario: The runner controls parallelism

- **WHEN** the test runner permits N parallel scenarios and at least N independent CloudNativePG scenarios are waiting to run
- **THEN** the suite permits all N scenarios to run without an additional suite-wide concurrency cap
- **AND** measured peak memory and duration determine the runner size and parallelism, without a fixed limit of two running CloudNativePG clusters

### Requirement: The CloudNativePG suite owns its Kubernetes clusters

Each run of the CloudNativePG suite SHALL create its own disposable Kubernetes clusters, with names, networks, volumes, credentials and files no other run uses. Their networks SHALL take subnets from the test network range that the testing documentation names. The suite SHALL NOT read or change the developer's Kubernetes configuration or selected context, and SHALL NOT connect to a Kubernetes cluster it did not create.

After success, a failure during startup or cancellation, the run SHALL remove the containers, networks, volumes and temporary files of its Kubernetes clusters, and only those. When the test process of `mise run test` or `mise run test-change` is killed, the surviving script SHALL remove the run's labelled containers, networks and volumes when it exits. A killed direct package run carries no run label, so it leaves its resources and its temporary directories behind. The testing documentation SHALL name the fixture label that finds those resources and SHALL say that this label also matches resources of runs still active in other worktrees.

The suite needs a Docker daemon that runs privileged containers and makes container addresses reachable from the host, which is rootful Docker on Linux. A missing prerequisite, such as an unavailable Docker daemon, a refused privileged container, an unreachable container address or an image that cannot be obtained, SHALL fail the suite with a message that names it instead of skipping scenarios.

#### Scenario: Two worktrees run the suite at once

- **WHEN** two worktrees on one machine run the CloudNativePG suite at the same time
- **THEN** each run uses only its own Kubernetes clusters and both pass as they do alone
- **AND** neither run's cleanup removes a resource of the other

#### Scenario: The developer's Kubernetes configuration is left alone

- **WHEN** a developer with a configured Kubernetes context runs the suite
- **THEN** their Kubernetes configuration file and selected context are unchanged after the run
- **AND** no scenario connects to a Kubernetes cluster from that configuration

#### Scenario: Startup fails part way

- **WHEN** a Kubernetes cluster or the CloudNativePG operator fails to start after some of the run's resources were created
- **THEN** the suite fails with the cause and diagnostics
- **AND** every resource the run created is removed

#### Scenario: A scenario is cancelled

- **WHEN** a run's context is cancelled while scenarios hold their CloudNativePG clusters
- **THEN** the run's Kubernetes clusters, networks, volumes and temporary files are removed

#### Scenario: The test process of a full run is killed

- **WHEN** the test process of `mise run test` is killed while CloudNativePG scenarios run
- **THEN** after the script exits, no container, network or volume with that run's label remains

#### Scenario: A prerequisite is missing

- **WHEN** Docker is unavailable, a privileged container is refused, the container address of a Kubernetes cluster is unreachable from the host or a pinned image cannot be obtained
- **THEN** the suite fails with a message naming the missing prerequisite
- **AND** no scenario is reported as skipped or passed

### Requirement: Local settings fall back to the example file

Every repository task, and every shell with the version manager activated inside the repository, SHALL receive the settings of the committed example file. Each key set in the local `.env` file SHALL override the same key from the example. A missing `.env` SHALL NOT be an error. A change to either file SHALL reach the next task without a manual export.

#### Scenario: No local settings file

- **WHEN** a developer runs `mise run run` or `mise run test` in a worktree without `.env`
- **THEN** the development database, the backend and the tests use the connection settings of the example file

#### Scenario: Local file overrides one key

- **WHEN** `.env` sets only one key to a value that differs from the example
- **THEN** a task sees that value for that key and the example values for every other key

#### Scenario: A full copy of the example still works

- **WHEN** `.env` is a full copy of the example file with some values changed
- **THEN** a task sees the changed values and runs as before

#### Scenario: The example gains a new key

- **WHEN** a commit adds a key to the example file and a developer's existing `.env` does not set it
- **THEN** the next task sees the new key with its example value

#### Scenario: Migrations from a shell

- **WHEN** a developer with the version manager activated runs the migration tool from a shell inside the repository without exporting anything
- **THEN** the migration tool connects to the development database with the loaded settings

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

### Requirement: Run the Debian Desktop E2E

On Linux x64 and arm64, `mise run test-group desktop-e2e-debian-12` SHALL run the installed Desktop scenario. The local default and native Desktop groups MUST leave it opt-in.

#### Scenario: Finish or interrupt the run

- **WHEN** the group succeeds, fails or is interrupted
- **THEN** it releases its own resources and preserves supplied builds and unrelated data

### Requirement: Reproduce a Linux package check locally

Every registered Linux release SHALL have an opt-in `mise run test-group desktop-e2e-<distribution>` check. A local replay of a CI result MUST use the same pinned system image, native architecture, package format, baseline and candidate revisions and versions. Developers MAY build packages locally or supply the matching unpacked candidate without downloading CI artifacts. The default local run and native Desktop group MUST omit these checks.

#### Scenario: Repeat one failed installation

- **WHEN** a developer selects `desktop-e2e-fedora-45` on Linux arm64
- **THEN** the runner uses the arm64 RPM pair for Fedora 45 and reports both recovery outcomes
- **AND** the runner preserves supplied applications and packages

#### Scenario: Reject packages from another build

- **WHEN** a locally built or supplied package installs a build with the wrong target, version or revision
- **THEN** the check fails before launching that build, even if the package filename matches
- **AND** the runner checks the pinned revision for the baseline and the current checkout revision for the candidate

#### Scenario: Check two releases together

- **WHEN** a single change plan selects Debian 12 and Debian 13 on the same host
- **THEN** both runs use the same package pair and each completes both restores with independent databases, storage and profiles

#### Scenario: Release resources between distributions

- **WHEN** an installation check finishes, fails or is interrupted
- **THEN** the runner removes that check's containers, network, volumes and private files before the next distribution starts or the run exits
- **AND** shared packages remain available to later checks and unrelated resources stay intact
- **AND** a cleanup error fails the run and prevents subsequent installations
- **AND** the runner still attempts cleanup by root run ID on exit

#### Scenario: Unsupported

- **WHEN** the developer requests an unknown distribution or a required CI group cannot run on this host
- **THEN** preparation fails before installation without substituting a different system or using emulation
