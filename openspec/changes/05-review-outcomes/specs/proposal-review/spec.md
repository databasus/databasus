# Spec Delta

## MODIFIED Requirements

### Requirement: What the full proposal review checks
The full proposal review SHALL examine every delta and the proposal as a whole through parallel, read-only review. Reviewer names describe responsibilities. Related responsibilities may share a reviewer. Each reviewer SHALL receive only its assignment and common rules. Keep independent judgment of coverage and savings. Preserve the selected client, review profile, deadlines and retry rules.

The delta spec reviewer SHALL check completeness, testability and claims about existing code. Compare all deltas with each other, the main specs, the proposal and the design. Report contradictions as `mismatch`.

The necessity reviewer SHALL compare the whole proposal or series with the original user outcome. Check existing behavior, dependencies, small refactorings and narrower options. Return `simplify` for a materially cheaper verified equivalent, even if it eliminates the entire series. Return `scope` for changing an agreed guarantee, feature, screen, scenario or setting.

The architecture reviewer SHALL check the decisions in the design and the structure the proposal implies against `docs/architecture.md` and the architecture rules of the module docs, and SHALL return a `mismatch` finding for each contradiction that the change does not resolve by editing `docs/architecture.md` itself. When the change adds or changes an HTTP operation, the architecture reviewer SHALL also check it against the repository's API design skill and return a `mismatch` finding for each rule it breaks.

The names reviewer SHALL check every name the proposal, design and delta specs introduce for code, data or the contract, such as modules, packages, types, tables, columns, HTTP operations, fields, commands and environment variables, against the naming rules of the root `AGENTS.md`, the module docs, the table naming rules in the "Data" section of `docs/architecture.md` and `docs/glossary.md`. It SHALL return a `mismatch` finding that names the rule and suggests a name, and a `gap` finding when the change introduces a domain term that the glossary does not define and the change does not add.

The consistency reviewer SHALL check that the decisions agree with each other and with the proposal, and that the facts the proposal and design state about the code are true.

The task reviewer SHALL verify task order and coverage of every distinct outcome. Each task needs a check. Credit existing tests, shared journeys and justified one-time checks. An equivalent input alone does not require another fixture. The task reviewer SHALL also check the test plan against the proposal, the design and the tasks: every area the change touches appears in the impact map, every test package, frontend test file and suite the tasks add or change tests in is selected, each exclusion gives a reason that holds, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test` or the Go test command over the whole backend module.

A partial retry SHALL include repeat guidance for a previously completed role. The test simplification reviewer SHALL look for deletions, combinations and cheaper fixtures that preserve the agreed checks. The reviewer responsible for test evidence owns coverage gaps. Test volume alone MUST NOT block acceptance.

#### Scenario: Focused review of test cost
- **WHEN** a costly fixture repeats existing evidence while a different outcome has no check
- **THEN** review identifies both the removable work and the missing evidence, preserving the distinct outcome

#### Scenario: A change with two delta specs
- **WHEN** only the second delta contradicts the proposal
- **THEN** the review identifies that mismatch regardless of how the deltas are grouped

#### Scenario: Only the deltas conflict
- **WHEN** one delta requires retry after a read timeout and another forbids it under identical conditions, while the main specs, proposal and design are silent
- **THEN** review reports a `mismatch` identifying both requirements and the conflicting outcomes

#### Scenario: A large change runs in one wave
- **WHEN** several deltas require interface review
- **THEN** all eligible reviews run concurrently and include the affected interface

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

#### Scenario: An unnecessary series
- **WHEN** an existing operation satisfies the original request and each proposed part only supports a redundant alternative
- **THEN** the necessity reviewer identifies the operation and recommends omitting all those parts together

#### Scenario: The task reviewer's role
- **WHEN** a task depends on a later step or lacks verification
- **THEN** the task reviewer identifies the affected task and the missing prerequisite or check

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
- **THEN** all eligible reviewers run concurrently

### Requirement: The interface reviewer judges proposals that change the interface
When the test plan of a change selects frontend tests or the browser UI suite, the full proposal review SHALL also start an interface reviewer. It SHALL judge the screen sketches, the scenarios and the visible copy against the repository's product design skill, and return `simplify` for a simpler interface that costs the user nothing, `scope` for cutting a setting, screen or scenario, and `gap` for a missing screen sketch or unclear copy.

#### Scenario: A proposal with frontend tests
- **WHEN** the full proposal review starts for a change whose test plan selects a frontend test file
- **THEN** the interface reviewer checks the sketches and copy against the product design rules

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
