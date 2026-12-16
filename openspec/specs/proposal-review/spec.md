# proposal-review Specification

## Purpose
Reviews a finished OpenSpec proposal as a whole before implementation, so that gaps in requirements, contradictions between artifacts and needless complexity are found before code is written against them.

## Requirements

### Requirement: The full proposal review starts once the proposal is written

The hook that runs when the agent finishes a turn SHALL start the full proposal review of an active change when all of these hold: the change has every artifact its schema requires, its task list has tasks and none is checked, the change's files changed during this turn, and their state differs from the last state the same review client and review profile accepted for this change. The turn SHALL be recognized by the change's files, not by the request text: whether the agent started through a command, a skill or a plain request MUST NOT matter. The accepted state SHALL be stored per review client, review profile and change, and SHALL remain reusable across sessions of the same review client and review profile. Archived changes are not reviewed.

#### Scenario: The agent writes every artifact after a plain request

- **WHEN** the user writes "write a spec for this", and the agent creates the proposal, design, delta specs and tasks and finishes the turn
- **THEN** the hook starts the full proposal review of that change

#### Scenario: Artifacts are not finished

- **WHEN** a change has a proposal but no tasks, and the agent finishes the turn
- **THEN** the full proposal review does not start and the quick checks run

#### Scenario: Implementation has started

- **WHEN** at least one task of the change is checked, and the agent edits a delta spec
- **THEN** the full proposal review does not start

#### Scenario: New session without edits

- **WHEN** the full proposal review accepted a proposal in one session, and in a new session the agent finishes a turn without touching the change's files
- **THEN** the full proposal review does not start

#### Scenario: Edit after acceptance

- **WHEN** after an accepted review the agent edits the design of a change whose tasks are not started
- **THEN** the full proposal review starts again

#### Scenario: Another client's acceptance does not suppress review

- **WHEN** one client's eligible proposal review sees files changed since its request snapshot that another client accepted
- **THEN** it starts its own full review because the stored acceptance belongs to a different review client

### Requirement: OpenSpec validation runs first
Before starting reviewers the hook SHALL check the format of the change's test plan by the rules the full implementation review applies to it, without running anything it selects, and then run strict OpenSpec validation of the change. When the plan is missing, its format is wrong or validation fails, the hook SHALL block the turn and pass the agent the reason or the end of the validation output. Reviewers MUST NOT start in that case.

#### Scenario: A requirement without a scenario
- **WHEN** a delta spec has a requirement without a scenario and validation fails
- **THEN** the turn is blocked, the agent gets the validation output, and no reviewer starts

#### Scenario: A forbidden command in the verification section
- **WHEN** the selection of the change's test plan contains `mise run backend:test-package ./internal/lib/...`
- **THEN** the turn is blocked with the reason and the list of allowed selector forms, nothing runs, and no reviewer starts

#### Scenario: A forbidden selector in the test plan
- **WHEN** the selection of the change's test plan contains `backend ./...`
- **THEN** the turn is blocked with the reason and the list of allowed selector forms, nothing runs, and no reviewer starts

#### Scenario: A change on the old schema without a test plan
- **WHEN** a change created with `spec-driven` has every artifact of that schema but no `tests.md`, and the agent finishes a turn
- **THEN** the turn is blocked with the reason the test plan check gives, nothing runs, and no reviewer starts

#### Scenario: A change without a test plan
- **WHEN** a change created with the project's schema has a proposal, design, delta specs and tasks but no `tests.md`
- **THEN** OpenSpec reports the planning as incomplete, and the full proposal review does not start

### Requirement: What the full proposal review checks
The full proposal review SHALL run several read-only reviewers in parallel, on the same models as the full implementation review: one per delta spec of the change, and one each for necessity, architecture, names, consistency of the proposal and design, the task list, test design and test simplification, plus one for the interface when the change touches it. Each reviewer SHALL check only its own role, so that one reviewer's findings do not crowd out another's.

The delta spec reviewer SHALL check that requirements are complete and testable, do not contradict the main specs, the proposal or the design, and that claims about existing code are true.

The necessity reviewer SHALL look for a noticeably simpler way to reach the same result, following the repository rule that the best code is unwritten: something that already exists in the repository or its dependencies, a small refactoring instead of new code, or a narrower option. It SHALL return a `simplify` finding only when the option preserves the same user-visible behavior and a `scope` finding for an option that adds or removes a guarantee, feature, screen, scenario or setting.

The architecture reviewer SHALL check the decisions in the design and the structure the proposal implies against `docs/architecture.md` and the architecture rules of the module docs, and SHALL return a `mismatch` finding for each contradiction that the change does not resolve by editing `docs/architecture.md` itself. When the change adds or changes an HTTP operation, the architecture reviewer SHALL also check it against the repository's API design skill and return a `mismatch` finding for each rule it breaks.

The names reviewer SHALL check every name the proposal, design and delta specs introduce for code, data or the contract, such as modules, packages, types, tables, columns, HTTP operations, fields, commands and environment variables, against the naming rules of the root `AGENTS.md`, the module docs, the table naming rules in the "Data" section of `docs/architecture.md` and `docs/glossary.md`. It SHALL return a `mismatch` finding that names the rule and suggests a name, and a `gap` finding when the change introduces a domain term that the glossary does not define and the change does not add.

The consistency reviewer SHALL check that the decisions agree with each other and with the proposal, and that the facts the proposal and design state about the code are true.

The task reviewer SHALL check that a task with a test covers every scenario, that every task has a verification, and that the task order is feasible. The task reviewer SHALL also check the test plan against the proposal, the design and the tasks: every area the change touches appears in the impact map, every test package, frontend test file and suite the tasks add or change tests in is selected, each exclusion gives a reason that holds, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test` or the Go test command over the whole backend module.

Each reviewer SHALL receive common instructions and only its assigned role. A partial retry SHALL include repeat guidance for a previously completed role. The test simplification reviewer SHALL look for deletions, combinations and cheaper fixtures that preserve the agreed checks. It SHALL leave coverage gaps to other reviewers. Test volume alone MUST NOT block acceptance.

#### Scenario: Focused review of test cost

- **WHEN** the hook starts the tests and test simplification reviewers
- **THEN** only test simplification receives the instructions to reduce test maintenance
- **AND** only tests receives the instructions to check test design

#### Scenario: A change with two delta specs
- **WHEN** the full proposal review starts for a change with two delta specs whose test plan selects no frontend test and not the browser UI suite
- **THEN** the hook starts nine reviewers concurrently: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, tasks, tests and test simplification

#### Scenario: A large change runs in one wave
- **WHEN** the full proposal review starts for a change with three delta specs whose test plan selects a frontend test file
- **THEN** the hook starts all eleven reviewers at once: one per delta spec, and one each for necessity, architecture, names, proposal and design consistency, tasks, tests, test simplification and the interface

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
- **THEN** all twelve reviewers run concurrently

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

### Requirement: Repeat and summary of the full proposal review
After a blocked review the next run SHALL check the previous findings and the change's files that changed after that review, not the whole proposal again. The block text SHALL require the agent to finish the turn again with one short line about its fixes that names every rejected finding with the reason, and to leave the summary for the user until the review accepts the proposal. The hook SHALL stop after two repeats without progress or 15 repeats per user request. Fixing test-plan errors, passing strict validation and reducing the total of blockers and affected changes with unavailable reviewers count as progress. It SHALL show the remaining blockers or reviewer failures. When the review accepts the proposal after at least one block in this request, or returns `scope` findings, the hook SHALL block the turn once and ask the agent to write the user a summary of the proposal as if there had been no review: what is proposed and which decisions were made, without review rounds, findings or the fixes made for them, and separately each scope option with what the user gains or gives up and how the work changes. The next turn without edits to the change's files MUST NOT be blocked.

#### Scenario: An unavailable reviewer recovers while another becomes unavailable

- **WHEN** one previously unavailable reviewer returns a result and a different reviewer cannot run
- **THEN** the hook retains each unavailable reviewer's last confirmed blockers and counts the recovery as progress if the combined total of blockers and affected changes with unavailable reviewers has not increased

#### Scenario: A gap blocks the turn
- **WHEN** the proposal review blocks the turn with a `gap` finding
- **THEN** the block text asks the agent to resolve the finding without asking the user and to finish the turn with one short line about the fixes that names each rejected finding with its reason, and not to write the user summary yet

#### Scenario: Accepted after fixes
- **WHEN** a repeat review accepts a proposal the previous review blocked
- **THEN** the hook once asks the agent for a summary of the proposal that leaves out review rounds and the fixes made for them, and the next turn without edits is not blocked

#### Scenario: Accepted at once without cuts
- **WHEN** the first review returns only `minor` findings
- **THEN** the turn is not blocked and the user sees the findings

#### Scenario: Accepted after fixes with an option to cut the feature
- **WHEN** a repeat review accepts a proposal the previous review blocked, and returns a `scope` finding
- **THEN** the summary request asks to list that option with what the user loses and saves, and to leave out the review rounds and the fixes made for them

#### Scenario: Repeat limit
- **WHEN** the 15th proposal review repeat within one user request blocks the turn again
- **THEN** the hook stops the agent and shows the remaining findings

### Requirement: Quick checks yield to the full proposal review
When only files of changes that have every artifact and no checked task changed during the turn, the `necessity`, `architecture`, `diff` and `code-shape` checks SHALL skip the turn. This way the quick checks duplicate neither the review turn nor the summary turn after acceptance. When other files changed too, the quick checks SHALL run as usual.

#### Scenario: A turn with only artifacts
- **WHEN** the agent finished every artifact of a change and changed nothing else
- **THEN** the quick checks skip the turn and only the full proposal review runs

#### Scenario: An unfinished proposal
- **WHEN** the agent wrote only the proposal and finishes the turn with a question to the user
- **THEN** the full proposal review does not start, and the quick necessity check reviews the proposal

### Requirement: The full proposal review ends within the hook timeout
The full proposal review SHALL work within the same kind of time budget as the full implementation review: the budget ends before the hook timeout with a margin, validation runs inside it, and a reviewer starts only when the budget still holds its whole time limit. A reviewer that cannot start for that reason SHALL count as a reviewer that could not run. The hook MUST NOT be killed by the client timeout without a message. All eligible reviewers SHALL start concurrently without a fixed concurrency cap.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

### Requirement: Proposal review stays within the selected client

Initial and repeat proposal reviews SHALL use the client selected by the review-hook-launch capability and the review profile for full reviews defined by the implementation-review capability. A complete proposal written through a command, a skill or a plain request SHALL receive the same strict OpenSpec validation, reviewer roles, finding treatment, repeat limits and summary behavior in either client. The selected client's CLI SHALL be sufficient; the other client MUST NOT be required. Proposal acceptance and findings SHALL follow the client and review profile isolation rules of the review-hook-launch capability.

#### Scenario: Codex writes a complete proposal

- **WHEN** Codex finishes a turn that makes an unstarted proposal eligible for full review
- **THEN** the test plan format check and strict OpenSpec validation precede the existing parallel reviewer roles, all running in Codex on `gpt-6.3-astra` with `medium` reasoning effort and without starting Claude Code

#### Scenario: Claude Code writes a complete proposal

- **WHEN** Claude Code finishes a turn that makes an unstarted proposal eligible for full review
- **THEN** the test plan format check and strict OpenSpec validation precede the existing parallel reviewer roles, all running in Claude Code on Opus with `medium` effort and without starting Codex

#### Scenario: A proposal fails validation

- **WHEN** either client finishes an eligible proposal whose strict OpenSpec validation fails
- **THEN** the turn is blocked with the validation reason and no AI reviewer starts

#### Scenario: Codex fixes proposal findings

- **WHEN** a full proposal review in Codex returns a blocking finding and Codex fixes the artifacts
- **THEN** the repeat runs in Codex on `gpt-6.3-astra` with `medium` reasoning effort over the previous findings and subsequent edits, and acceptance follows the existing summary behavior

#### Scenario: A proposal was reviewed by the other client

- **WHEN** an eligible proposal review starts in a different client from the one whose stored findings or acceptance exist
- **THEN** the selected client starts its own full review rather than reusing the other client's verdict or restricted repeat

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

### Requirement: Reuse existing scenarios when planning tests

For each planned unit test, the test simplification reviewer SHALL check whether an existing integration or E2E scenario already detects the same regression under the same conditions or could do so with a focused assertion. A recommendation to reuse or extend a test SHALL identify the test and the existing or proposed assertion. Substantial maintenance savings with equivalent coverage warrant `simplify`. Modest savings warrant at most `minor`.

#### Scenario: A planned test duplicates existing coverage

- **WHEN** an existing test already exercises the same conditions, action and regression at the required boundary
- **THEN** the reviewer may recommend reusing it and names the existing evidence
- **AND** a modest saving is advisory and required coverage stays in the plan

#### Scenario: An existing restore scenario can check the result

- **WHEN** a planned unit test needs a separate fixture to verify that a record survives restore and an existing E2E test already restores the same database with that record
- **THEN** the reviewer proposes checking the record in the restored database within that E2E test and explains which setup this avoids

#### Scenario: A unit test covers a range of inputs

- **WHEN** an integration test exercises one retention cutoff and checking the full range of boundary cases through the API would be too slow
- **THEN** the reviewer retains the distinct unit cases

#### Scenario: The cost of a speculative failure is uncertain

- **WHEN** a rare low-impact failure permits a safe retry and the value of an expensive permanent fixture is unclear
- **THEN** the test simplification reviewer reports `scope` with the cost and lost evidence for the user to decide during planning
