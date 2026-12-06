## ADDED Requirements

### Requirement: The interface reviewer judges proposals that change the interface
When the test plan of a change selects frontend tests or the browser UI suite, the full proposal review SHALL also start an interface reviewer. It SHALL judge the screen sketches, the scenarios and the visible copy against the repository's product design skill, and return `simplify` for a simpler interface that costs the user nothing, `scope` for cutting a setting, screen or scenario, and `gap` for a missing screen sketch or unclear copy.

#### Scenario: A proposal with frontend tests
- **WHEN** the full proposal review starts for a change whose test plan selects a frontend test file
- **THEN** the hook starts the interface reviewer, and its prompt names the role and the product design skill

#### Scenario: A proposal with the browser UI suite only
- **WHEN** the test plan of a change selects the browser UI suite and no frontend test file
- **THEN** the hook starts the interface reviewer

#### Scenario: A backend-only proposal
- **WHEN** the test plan of a change selects only backend packages
- **THEN** the hook does not start the interface reviewer

#### Scenario: Two buttons for one action
- **WHEN** the screen sketch offers two header buttons that open two ways to add a member, and one dialog with two modes covers both without losing anything
- **THEN** the interface reviewer returns a `simplify` finding that names the screen and suggests the single entry point

#### Scenario: A setting few users need
- **WHEN** the design adds a setting that only changes the wording of a notification
- **THEN** the interface reviewer returns a `scope` finding that names what the user loses and what is saved

#### Scenario: A screen change without a screen sketch
- **WHEN** the change adds a dialog and the design holds no screen sketch of it
- **THEN** the interface reviewer returns a `gap` finding that asks for the screen sketch

#### Scenario: Copy that names the mechanism
- **WHEN** a scenario names the mode labels after the transport, such as "By email" and "By link", where the user chooses between an existing user and an invitation
- **THEN** the interface reviewer returns a `gap` finding that suggests labels in the words of the user's task

## MODIFIED Requirements

### Requirement: What the full proposal review checks
The full proposal review SHALL run several read-only reviewers in parallel, on the same models as the full implementation review: one per delta spec of the change, and one each for necessity, architecture, names, consistency of the proposal and design, and the task list, plus one for the interface when the change touches it. Each reviewer SHALL check only its own role, so that one reviewer's findings do not crowd out another's.

The delta spec reviewer SHALL check that requirements are complete and testable, do not contradict the main specs, the proposal or the design, and that claims about existing code are true.

The necessity reviewer SHALL look for a noticeably simpler way to reach the same result, following the repository rule that the best code is unwritten: something that already exists in the repository or its dependencies, a small refactoring instead of new code, or a narrower option. It SHALL return a `simplify` finding when the user loses nothing and a `scope` finding when the user loses a feature, screen, scenario or setting.

The architecture reviewer SHALL check the decisions in the design and the structure the proposal implies against `docs/architecture.md` and the architecture rules of the module docs, and SHALL return a `mismatch` finding for each contradiction that the change does not resolve by editing `docs/architecture.md` itself. When the change adds or changes an HTTP operation, the architecture reviewer SHALL also check it against the repository's API design skill and return a `mismatch` finding for each rule it breaks.

The names reviewer SHALL check every name the proposal, design and delta specs introduce for code, data or the contract, such as modules, packages, types, tables, columns, HTTP operations, fields, commands and environment variables, against the naming rules of the root `AGENTS.md`, the module docs, the table naming rules in the "Data" section of `docs/architecture.md` and `docs/glossary.md`. It SHALL return a `mismatch` finding that names the rule and suggests a name, and a `gap` finding when the change introduces a domain term that the glossary does not define and the change does not add.

The consistency reviewer SHALL check that the decisions agree with each other and with the proposal, and that the facts the proposal and design state about the code are true.

The task reviewer SHALL check that a task with a test covers every scenario, that every task has a verification, and that the task order is feasible. The task reviewer SHALL also check the test plan against the proposal, the design and the tasks: every area the change touches appears in the impact map, every test package, frontend test file and suite the tasks add or change tests in is selected, each exclusion gives a reason that holds, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test` or the Go test command over the whole backend module.

#### Scenario: A change with two delta specs
- **WHEN** the full proposal review starts for a change with two delta specs whose test plan selects no frontend test and not the browser UI suite
- **THEN** the hook starts seven reviewers, at most ten at a time: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, and tasks

#### Scenario: A large change runs in one wave
- **WHEN** the full proposal review starts for a change with four delta specs whose test plan selects a frontend test file
- **THEN** the hook starts all ten reviewers at once: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, tasks and the interface

#### Scenario: A design that bypasses a module boundary
- **WHEN** the design lets one module read another module's table directly and leaves `docs/architecture.md` unchanged
- **THEN** the architecture reviewer returns a `mismatch` finding that names the rule in `docs/architecture.md`

#### Scenario: A proposed operation that breaks an API rule
- **WHEN** the design adds an HTTP operation whose error responses do not use the error format the API design skill requires
- **THEN** the architecture reviewer returns a `mismatch` finding that names the rule of the API design skill

#### Scenario: A table name that breaks the naming rules
- **WHEN** the design introduces a table without the owning module's prefix
- **THEN** the names reviewer returns a `mismatch` finding that names the rule and suggests a prefixed name

#### Scenario: A new term missing from the glossary
- **WHEN** the delta specs introduce a domain term that `docs/glossary.md` does not define and the change does not add it
- **THEN** the names reviewer returns a `gap` finding that asks to add the term to the glossary

#### Scenario: A simpler option that already exists
- **WHEN** an existing field in a table covers what the proposal adds a new table for, and the user loses nothing
- **THEN** the necessity reviewer returns a `simplify` finding that points to the existing field

#### Scenario: The task reviewer's role
- **WHEN** the hook starts the task reviewer
- **THEN** its prompt names the role and requires checking that a task with a test covers every scenario, every task has a verification, the task order is feasible, and the test plan covers what the change touches

#### Scenario: Tests without a verification section
- **WHEN** the tasks add tests to a backend package and the test plan selects only `none`
- **THEN** the task reviewer returns a `tasks` finding that asks to select that package

#### Scenario: A section that leaves out a package
- **WHEN** a task adds tests to a backend package and the test plan selects only `suite e2e-browser`
- **THEN** the task reviewer returns a `tasks` finding that names the package

#### Scenario: An area missing from the impact map
- **WHEN** the design changes the notifiers module and the impact map does not mention it
- **THEN** the task reviewer returns a `tasks` finding that names the area

#### Scenario: An exclusion without a valid reason
- **WHEN** the plan excludes PostgreSQL 17 with the reason that the code path is version-independent, while the design adds a branch for PostgreSQL 17
- **THEN** the task reviewer returns a `tasks` finding that names the exclusion

#### Scenario: A change to browser end-to-end scenarios
- **WHEN** a task adds or changes a scenario in `e2e/browser/scenarios` and the test plan does not select `suite e2e-browser`
- **THEN** the task reviewer returns a `tasks` finding that asks for that selector

#### Scenario: A task that runs the full run
- **WHEN** a task's verification runs `mise run test`
- **THEN** the task reviewer returns a `tasks` finding that asks for the specific tests instead

#### Scenario: A change with only hook tests
- **WHEN** the tasks add tests only to the hook tests and the test plan selects `suite review-hooks`
- **THEN** the task reviewer returns no finding about the selection

#### Scenario: A task that changes end-to-end tests without their command
- **WHEN** a task changes tests in `backend/internal/agent/e2e`, `backend/internal/modules/backups/e2e` or `backend/e2e/upgrade`, the verification agent's code or the `Dockerfile`, and the test plan selects nothing that repeats those tests
- **THEN** the task reviewer returns a `tasks` finding that asks for that selector

#### Scenario: A verification that runs the whole test set
- **WHEN** a task's verification runs the Go test command over the whole backend module
- **THEN** the task reviewer returns a `tasks` finding that asks for the specific tests instead

#### Scenario: A task that builds the command
- **WHEN** a task names `mise run test` as something it adds or edits, and its verification runs another command
- **THEN** the task reviewer returns no finding for naming it
