# Spec Delta

## MODIFIED Requirements

### Requirement: What the full proposal review checks
The full proposal review SHALL run several read-only reviewers in parallel, on the same models as the full implementation review: one per delta spec of the change, and one each for necessity, architecture, names, consistency of the proposal and design, the task list and test design, plus one for the interface when the change touches it. Each reviewer SHALL check only its own role, so that one reviewer's findings do not crowd out another's.

The delta spec reviewer SHALL check that requirements are complete and testable, do not contradict the main specs, the proposal or the design, and that claims about existing code are true.

The necessity reviewer SHALL look for a noticeably simpler way to reach the same result, following the repository rule that the best code is unwritten: something that already exists in the repository or its dependencies, a small refactoring instead of new code, or a narrower option. It SHALL return a `simplify` finding only when the option preserves the same user-visible behavior and a `scope` finding for an option that adds or removes a guarantee, feature, screen, scenario or setting.

The architecture reviewer SHALL check the decisions in the design and the structure the proposal implies against `docs/architecture.md` and the architecture rules of the module docs, and SHALL return a `mismatch` finding for each contradiction that the change does not resolve by editing `docs/architecture.md` itself. When the change adds or changes an HTTP operation, the architecture reviewer SHALL also check it against the repository's API design skill and return a `mismatch` finding for each rule it breaks.

The names reviewer SHALL check every name the proposal, design and delta specs introduce for code, data or the contract, such as modules, packages, types, tables, columns, HTTP operations, fields, commands and environment variables, against the naming rules of the root `AGENTS.md`, the module docs, the table naming rules in the "Data" section of `docs/architecture.md` and `docs/glossary.md`. It SHALL return a `mismatch` finding that names the rule and suggests a name, and a `gap` finding when the change introduces a domain term that the glossary does not define and the change does not add.

The consistency reviewer SHALL check that the decisions agree with each other and with the proposal, and that the facts the proposal and design state about the code are true.

The task reviewer SHALL check that a task with a test covers every scenario, that every task has a verification, and that the task order is feasible. The task reviewer SHALL also check the test plan against the proposal, the design and the tasks: every area the change touches appears in the impact map, every test package, frontend test file and suite the tasks add or change tests in is selected, each exclusion gives a reason that holds, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test` or the Go test command over the whole backend module.

#### Scenario: A change with two delta specs
- **WHEN** the full proposal review starts for a change with two delta specs whose test plan selects no frontend test and not the browser UI suite
- **THEN** the hook starts eight reviewers concurrently: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, tasks and tests

#### Scenario: A large change runs in one wave
- **WHEN** the full proposal review starts for a change with three delta specs whose test plan selects a frontend test file
- **THEN** the hook starts all ten reviewers at once: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, tasks, tests and the interface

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

#### Scenario: All reviewers can start together

- **WHEN** a proposal with four delta specs needs interface review and the time budget permits review
- **THEN** all eleven reviewers run concurrently

### Requirement: The agent resolves findings itself, except cutting the feature
A reviewer SHALL return findings, each with a category, a path and a description. The categories are `gap` (a requirement is incomplete, a case is missing, or a new domain term is missing from the glossary), `mismatch` (artifacts contradict each other, the main specs, the code, the architecture rules or the naming rules), `tasks` (a scenario without a task with a test, a task without verification, an infeasible order), `test_design` (a planned test misses the promised outcome, unnecessarily depends on implementation details or bypasses an available contract), `simplify` (the same result for the user, noticeably simpler), `scope` (an option that changes the agreed scope) and `minor`. The hook SHALL block the turn when there is a `gap`, `mismatch`, `tasks`, `test_design` or `simplify` finding, and require the agent to resolve each one without asking the user. `scope` and `minor` findings MUST NOT block the turn. The agent MUST NOT apply a `scope` finding itself: changing the task's scope is the user's decision.

#### Scenario: A simplification without loss
- **WHEN** a reviewer finds that a field in an existing table replaces a new table, and the user loses nothing
- **THEN** the turn is blocked, and the agent gets the finding with the instruction to resolve it without asking the user

#### Scenario: A proposal to cut the feature
- **WHEN** a reviewer returns only a `scope` finding saying the settings screen can be dropped
- **THEN** the hook does not require a fix and once asks the agent for a summary that shows this option to the user

#### Scenario: A name that breaks the naming rules
- **WHEN** the names reviewer returns a `mismatch` finding for an HTTP operation name
- **THEN** the turn is blocked, and the agent renames the operation in the change's artifacts without asking the user

#### Scenario: A test design finding blocks the proposal

- **WHEN** a reviewer returns a `test_design` finding
- **THEN** the hook blocks the turn and asks the agent to revise the planned test while preserving the scenario or explain why the finding is false

### Requirement: The full proposal review ends within the hook timeout
The full proposal review SHALL work within the same kind of time budget as the full implementation review: the budget ends before the hook timeout with a margin, validation runs inside it, and a reviewer starts only when the budget still holds its whole time limit. A reviewer that cannot start for that reason SHALL count as a reviewer that could not run. The hook MUST NOT be killed by the client timeout without a message. All eligible reviewers SHALL start concurrently without a fixed concurrency cap.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

## ADDED Requirements

### Requirement: Independent review of planned tests

The tests reviewer SHALL examine planned setup, action and outcome against the contract, testing rules and existing facilities. It SHALL return a blocking `test_design` finding for a planned check that misses a concrete regression, pins incidental details or unjustifiably bypasses the contract. It SHALL name the artifact, scenario, defect, consequence and feasible replacement. The task reviewer checks coverage, selection and order.

#### Scenario: A successful request conceals a failed restore

- **WHEN** a planned test of restored data checks only that the restore request succeeds, which also happens if the worker restores nothing
- **THEN** the tests reviewer returns a blocking `test_design` finding requiring an observable check such as reading a known record from the restored database after completion

#### Scenario: A plan requires an internal representation

- **WHEN** a plan requires decoding a private checkpoint to prove a worker survives restart
- **THEN** the tests reviewer asks in a `test_design` finding to restart the worker and check the resulting files and outstanding work, explaining why a format change would break the proposed test

#### Scenario: A plan bypasses an available operation

- **WHEN** a plan inserts data directly into storage although a supported operation can create the same state and exercise the relevant validation
- **THEN** the reviewer returns `test_design` and identifies the operation and the validation the setup would bypass

#### Scenario: The storage state is the subject of the test

- **WHEN** a migration test needs a legacy row that current operations cannot create
- **THEN** direct setup and inspection of that row alone produce no finding

#### Scenario: A concise plan describes the observable result

- **WHEN** the artifacts establish the scenario and observable outcome without prescribing helper calls or fixture internals
- **THEN** the reviewer does not demand implementation details, a new plan section or an additional test for the same evidence

#### Scenario: A planned test duplicates existing coverage

- **WHEN** an existing test already exercises the same conditions, action and regression at the required boundary
- **THEN** the reviewer may recommend reusing it and names the existing evidence
- **AND** a modest saving is advisory and required coverage stays in the plan
