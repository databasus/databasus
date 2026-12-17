# implementation-review Specification

## Purpose

Reviews the finished implementation of an OpenSpec change as a whole, so that bugs, mismatches with the spec and scenarios without tests are found by the hook rather than by the user in a separate review session.

## Requirements

### Requirement: The full implementation review starts after a change is implemented

The hook that runs when the agent finishes a turn SHALL start the full implementation review when all of these hold: every task of an active change is checked, the working tree changed during this turn, and its state differs from the last state the same review client and review profile accepted for this change. The accepted state SHALL be stored per review client, review profile and change, and SHALL remain reusable across sessions of the same review client and review profile. The full implementation review MUST NOT start while a task is unchecked, in a turn that left the working tree unchanged, or in a turn whose request carries an OpenSpec planning command. Archived changes are not reviewed.

#### Scenario: The agent checks the last task

- **WHEN** the agent checks the last task of a change and finishes the turn
- **THEN** the hook starts the full implementation review of that change

#### Scenario: Tasks remain

- **WHEN** a task of the change is unchecked and the agent finishes the turn
- **THEN** the full implementation review does not start and only the quick checks run

#### Scenario: A turn without changes

- **WHEN** every task of the change is checked but the working tree did not change during the turn
- **THEN** the full implementation review does not start

#### Scenario: New session after acceptance

- **WHEN** the full implementation review accepted a change in one session, and another session of the same review client and review profile finishes with a working tree matching that accepted state but differing from its own request snapshot
- **THEN** the full implementation review does not start again because the stored acceptance matches the current state

#### Scenario: Edit after acceptance

- **WHEN** after an accepted review the agent changes files and finishes the turn
- **THEN** the full implementation review starts again

#### Scenario: Another client's acceptance does not suppress review

- **WHEN** one client's eligible implementation review sees a working tree changed since its request snapshot that another client accepted
- **THEN** it starts its own full review because the stored acceptance belongs to a different review client

### Requirement: Verification precedes AI review

The implementing agent SHALL run the relevant formatters, linters and tests before finishing the implementation turn that starts review. The implementation review hook SHALL run only read-only AI reviewers and SHALL NOT run linters, formatters, builds, hook tests or the tests the change's test plan selects. It SHALL validate the format of the change's test plan without running anything it selects. Reviewer prompts MUST NOT claim that review ran checks or that those checks passed; reviewers SHALL assess verification claims against the available evidence.

#### Scenario: A change names package tests

- **WHEN** implementation review starts for a change whose test plan selects backend packages
- **THEN** the hook starts AI reviewers without running those tests or any module linter

#### Scenario: The hooks changed

- **WHEN** implementation review starts for a change that modifies the review hooks
- **THEN** the hook does not run its own tests; the implementing agent runs them before review

#### Scenario: A verification claim

- **WHEN** a reviewer receives an implementation review prompt
- **THEN** the prompt requires checking the agent's verification evidence and does not assert that review ran or passed checks

### Requirement: What the full implementation review checks

The full implementation review SHALL run several read-only reviewers in parallel: one per delta spec of the change, one for documentation and the task list, one for tests, one for test simplification, one for architecture and one for production code simplification, plus one for comments when the change added or edited any whole-line comment in code, and one for the interface when the change edits a frontend source file that renders the interface, a frontend style sheet or an interface dictionary. The delta spec reviewer SHALL find the code and the test for every requirement and scenario, check that the test actually proves the scenario, check the design decisions against the code, and look for bugs. The documentation reviewer SHALL check that everything each task states was done, including its verification, and that documentation agrees with itself and with the code. The documentation reviewer SHALL also check edits to agent instructions made by the change against the requirement "What belongs in agent instructions" of the `agent-instructions` capability.

The tests reviewer SHALL check every test the change added or changed against the repository's testing skill and the testing rules of the module docs: the test fails without the behavior it pins, a bug fix has a test that reproduces the bug, the cases the module doc asks for are covered, the test waits for a condition instead of a fixed pause, and it cleans up its data. The tests reviewer SHALL also check the test plan against the diff: every area the diff touches appears in the impact map, every backend package, frontend test file and suite the change added or changed tests in is selected, every exclusion still holds for the code as written, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test`.

The architecture reviewer SHALL check all code that belongs to the change, including parts committed or written in earlier requests, against the architecture document and the architecture rules of the module docs: layer direction, module boundaries, roles of files inside a module, data ownership and migrations. It SHALL report a violation that appears only when several edits of the change are read together, such as an import added in one request and used across a module boundary in another. When the change edits the agent API contract, the architecture reviewer SHALL also check the edit against the repository's API design skill and report each broken rule as an `architecture` finding. No reviewer SHALL receive or read generated files or the user API contract; the path lists SHALL leave them out and the prompts SHALL tell reviewers to exclude them from the diff. All backend code belonging to the change SHALL be checked against the architecture rules, without an exemption for code predating the documented layout. For frontend changes, the architecture reviewer SHALL read the frontend architecture section of the architecture document and the applicable module conventions, including the rules for placement, composition, import direction and public APIs. Existing migration findings SHALL be accepted only when individually recorded in the finite baseline; a new or multiplied violation SHALL still be reported.

The comments reviewer SHALL receive, instead of the whole diff, every whole-line comment the change added or edited in code, each with its path, line and the line of code below it. It SHALL check each comment against the comment rules of the root agent instructions and the module docs and return a `comment` finding for every comment that restates the code or a name, mixes such a restatement with its reason, names an issue number outside a test pinning that issue or describes earlier behavior. A comment that carries only a reason the code cannot carry, and a marker a linter or tool requires, SHALL NOT be a finding.

Each reviewer SHALL receive common instructions and only its assigned role. A partial retry SHALL include repeat guidance for a previously completed role. The test simplification reviewer SHALL look for deletions, combinations and cheaper fixtures that preserve the agreed checks. It SHALL leave coverage gaps to other reviewers. Test volume alone MUST NOT block acceptance.

#### Scenario: Focused review of test cost

- **WHEN** the hook starts the tests and test simplification reviewers
- **THEN** only test simplification receives the instructions to reduce test maintenance
- **AND** only tests receives the instructions to check test design

#### Scenario: A scenario without a test

- **WHEN** a delta spec scenario has no test, or its test passes without the described behavior
- **THEN** the reviewer returns a `missing_test` finding with the path to the test or code

#### Scenario: Documentation lags behind

- **WHEN** the change adds an environment variable and the configuration documentation does not mention it
- **THEN** the documentation reviewer returns a `docs` finding

#### Scenario: The change retells a document in AGENTS.md

- **WHEN** the change adds a list of a module doc's sections to the root agent instructions
- **THEN** the documentation reviewer returns a `docs` finding that suggests naming the doc's topic instead

#### Scenario: The change adds a rule to AGENTS.md

- **WHEN** the change adds a rule to the root agent instructions that changes agent behavior and is written nowhere else
- **THEN** the documentation reviewer returns no finding under the instruction content criterion

#### Scenario: A change with two delta specs

- **WHEN** the full implementation review starts for a change with two delta specs that edits no file that renders the interface, no frontend style sheet, no interface dictionary and no whole-line code comments
- **THEN** the hook starts seven reviewers in parallel: one per delta spec, one for documentation and tasks, one for tests, one for test simplification, one for architecture and one for production code simplification

#### Scenario: A change that adds comments

- **WHEN** the change adds a doc comment that paraphrases the name of the function below it
- **THEN** the hook also starts the comments reviewer, its prompt lists that comment with the function line, and the reviewer returns a `comment` finding that asks to delete it

#### Scenario: A change without comments

- **WHEN** the change adds no whole-line comment in code
- **THEN** the hook does not start the comments reviewer

#### Scenario: A boundary violation spread over two requests

- **WHEN** one request of the change adds a dependency on another module's internal package and a later request calls it from a service
- **THEN** the architecture reviewer returns an `architecture` finding that names both paths and the rule in the architecture document

#### Scenario: Old code that keeps its structure

- **WHEN** a changed backend production file violates the documented layout, including in a directory that previously had a migration exemption
- **THEN** the architecture reviewer returns an `architecture` finding naming the file and the rule

#### Scenario: A frontend violation is still reported

- **WHEN** the change makes a frontend slice import another slice of the same layer
- **THEN** the architecture reviewer returns an `architecture` finding

#### Scenario: A contract edit that breaks an API rule

- **WHEN** the change adds an operation to the agent API contract whose error responses do not use the error format the API design skill requires
- **THEN** the architecture reviewer returns an `architecture` finding that names the rule of the API design skill

#### Scenario: Generated files and the user API contract stay out of review

- **WHEN** the change edits a generated file and the user API contract
- **THEN** neither path appears in a reviewer's path list and every reviewer prompt tells the reviewer to exclude them from `git diff`

#### Scenario: A test that waits with a fixed pause

- **WHEN** a test the change added sleeps for a fixed time before checking that a backup finished
- **THEN** the tests reviewer returns a finding that asks to wait for the condition instead

#### Scenario: A bug fix without a reproducing test

- **WHEN** a change fixes a bug and no test it added or changed fails on the code before the fix
- **THEN** the tests reviewer returns a `missing_test` finding

#### Scenario: Changed tests outside the verification commands

- **WHEN** the change adds tests to a backend package that the test plan does not select
- **THEN** the tests reviewer returns a `missing_test` finding that names the package

#### Scenario: Changed code outside the impact map

- **WHEN** the diff changes the storages module and the impact map does not mention it
- **THEN** the tests reviewer returns a `missing_test` finding that names the area

#### Scenario: An exclusion the code contradicts

- **WHEN** the plan excludes MySQL 5.7 as unaffected and the diff adds a branch for MySQL 5.7
- **THEN** the tests reviewer returns a `missing_test` finding that names the exclusion

#### Scenario: Changed browser scenarios outside the verification commands

- **WHEN** the change adds or changes a browser end-to-end scenario and its test plan does not select `suite e2e-browser`
- **THEN** the tests reviewer returns a `missing_test` finding that names the scenario

#### Scenario: Changed end-to-end tests without their command

- **WHEN** the change edits tests of the verification agent's end-to-end package and the test plan selects nothing that runs them
- **THEN** the tests reviewer returns a `missing_test` finding that names the package

#### Scenario: A verification that runs the whole test set

- **WHEN** a task's verification runs `mise run test`
- **THEN** the tests reviewer returns a `missing_test` finding that asks for the specific tests instead

#### Scenario: A change with only hook tests

- **WHEN** the change adds tests only to the hook tests and its test plan selects `suite review-hooks`
- **THEN** the tests reviewer returns no finding about the selection

#### Scenario: A task that builds the command

- **WHEN** a task names `mise run test` as something it adds or edits, and its verification runs another command
- **THEN** the tests reviewer returns no finding for naming it

#### Scenario: Frontend architecture has an authoritative document

- **WHEN** a frontend plan or implementation changes a slice boundary or screen composition
- **THEN** the architecture reviewer reads the frontend section of the architecture document and the applicable module conventions
- **AND** it reports any contradiction, including a violation authorized only by an overly broad migration exception

### Requirement: Full review models

The review-hook-launch capability SHALL select the client. Claude Code SHALL use Opus and Codex SHALL use `gpt-6.3-astra`. Both SHALL use `medium` effort for full implementation and proposal reviews and `low` for supported quick checks (plan, necessity, diff, architecture, code-shape, documentation and interface). Repeats SHALL keep the initial client and profile. Reviews MUST NOT require installation or authentication of the other client.

#### Scenario: Full review in Claude Code

- **WHEN** the full implementation review starts from Claude Code
- **THEN** its reviewers run in Claude Code on Opus with `medium` effort

#### Scenario: Quick check in Claude Code

- **WHEN** a supported quick check starts from Claude Code
- **THEN** its reviewer runs in Claude Code on Opus with `low` effort

#### Scenario: Quick interface check in Claude Code

- **WHEN** the quick interface check starts from Claude Code
- **THEN** its reviewer runs in Claude Code on Opus with `low` effort

#### Scenario: Full review in Codex

- **WHEN** the full implementation review starts from Codex
- **THEN** its reviewers run in Codex on `gpt-6.3-astra` with `medium` reasoning effort

#### Scenario: Quick check in Codex

- **WHEN** a supported quick check starts from Codex
- **THEN** its reviewer runs in Codex on `gpt-6.3-astra` with `low` reasoning effort

#### Scenario: A Codex implementation needs fixes

- **WHEN** a full implementation review in Codex returns a blocking finding and the agent fixes it
- **THEN** the repeat review runs in Codex on `gpt-6.3-astra` with `medium` reasoning effort and the existing repeat limit and summary behavior apply

### Requirement: Which findings block the turn

A reviewer SHALL return each finding with a category, path and description. A blocker SHALL identify the approved requirement or applicable rule, a concrete scenario and a material consequence attributable to the change. The categories `minor` and `comment` are optional. A pre-existing issue outside the change's impact (`baseline`) and a change to the agreed scope (`scope`) SHALL be advisory and reported separately. The user decides scope findings.

The hook SHALL block on verified in-scope findings, including `test_design` for unjustified test coupling and `simplify` for a materially simpler equivalent implementation, and request a short reply covering fixes and rejected findings. Reviewer failures SHALL prevent acceptance and be reported separately from findings. Upon acceptance the hook SHALL request a full summary once. The summary opens with the accepted review, describes the work, decisions, checks, advisory findings and next step, and ends with the fixes the review prompted.

#### Scenario: Accepted at the first review

- **WHEN** every finding is advisory or there are none, and no earlier review in this request blocked the turn
- **THEN** the state is stored as accepted, and the hook blocks the turn once and asks the agent for a summary that opens with the accepted review and lists the advisory findings

#### Scenario: Only minor findings

- **WHEN** every finding is `minor`
- **THEN** the summary request passes them marked optional, and the next turn without edits is not blocked

#### Scenario: Accepted after fixes

- **WHEN** a repeat review accepts a change the previous review blocked
- **THEN** the hook blocks the turn once and asks the agent for the full summary of the change that ends with a short list of the review's fixes, and the next turn without edits is not blocked

#### Scenario: A bug is found

- **WHEN** a reviewer returns a `bug` finding
- **THEN** the turn is blocked, and the agent gets every finding with the instruction to resolve them itself and to finish the turn with one short line about the fixes and the rejected findings

#### Scenario: An architecture finding

- **WHEN** a reviewer returns an `architecture` finding
- **THEN** the turn is blocked, and the block text tells the agent to move the code or to change `docs/architecture.md` in the same change

#### Scenario: An interface finding

- **WHEN** a reviewer returns an `interface` finding
- **THEN** the turn is blocked, and the block text tells the agent to simplify the interface and to update the delta spec and the screen sketch that describe the old interface

#### Scenario: The reviewer cannot run

- **WHEN** the reviewer process crashes or times out
- **THEN** the review is not accepted and the agent gets the failure reason

#### Scenario: An agent receives a test design or simplification blocker

- **WHEN** a full review returns `test_design` or `simplify`
- **THEN** the hook directs the agent to fix the issue within the agreed behavior and retain regression coverage or explain why the finding is false
- **AND** manual full review reports the same blockers and exits with code 1

### Requirement: Repeat review after fixes

After a blocked full review the next run SHALL check the previous findings and the files changed after that review, not the whole change again. The repeat SHALL run on the same models. The hook SHALL stop and display the remaining blockers or reviewer failures after two consecutive repeats without progress or 15 repeats in total per request. Moving past a validation stage counts as progress. During AI review, progress means fewer blockers or affected changes with unavailable reviewers in total.

#### Scenario: Findings are fixed

- **WHEN** the agent fixed every finding of the previous review and finishes the turn
- **THEN** the repeat review checks the previous findings and the new edits and accepts the change

#### Scenario: An unavailable reviewer recovers while another becomes unavailable

- **WHEN** one previously unavailable reviewer returns a result and a different reviewer cannot run
- **THEN** the hook retains each unavailable reviewer's last confirmed blockers and counts the recovery as progress if the combined total of blockers and affected changes with unavailable reviewers has not increased

#### Scenario: Repeat limit

- **WHEN** two consecutive repeats within one user request do not reduce the remaining blockers or reviewer failures
- **THEN** the hook stops the agent and shows the remaining findings, says that the edits stay in the working tree without being accepted, and names `mise run review` for running the review again

### Requirement: The whole review runs by hand

The repository SHALL have a command, `mise run review [<change>] [--client <codex|claude>]`, that runs the review a finished change gets from the hooks without a hook event, as a fallback when hooks did not run or another review is needed. The client SHALL be selected by the review-hook-launch capability. It SHALL run only AI reviewers: the quick checks `diff`, `architecture`, `code-shape`, `documentation` and `interface` over the working tree, `code-shape` only when a code file changed, `documentation` only when a documentation file changed and `interface` only when a file that renders the interface, a frontend style sheet or an interface dictionary changed, and the full implementation review of the named change, or of every active change whose tasks are all checked. Quick and full reviewers SHALL run concurrently without a fixed limit on the number of active reviewers. The command MUST NOT run linting, tests or builds. Verification is the implementing agent's preceding step, and manual review is not a routine extra step after the automatic hooks. The full review SHALL run even when the selected client and review profile accepted this state. When an earlier review stored findings for the same client, review profile and change, the full review SHALL be the repeat over those findings, as in the hook; otherwise it SHALL start from scratch. The command SHALL read no hook payload, report the selected client, print every finding and a closing verdict, and exit with code 0 when everything accepted the change, 1 when something did not or a reviewer could not run, and 2 when there is nothing to review or client selection is invalid. It SHALL store the full review's outcome per change and selected review profile like the hook does, so the next turn of that agent repeats review over those findings. The command SHALL run through the launcher of the hooks; when the launcher cannot start it, the command SHALL print the reason and exit with a non-zero code instead of answering with a stop message for the agent.

#### Scenario: Everything accepts

- **WHEN** the user runs manual review with an implemented change and every reviewer accepts
- **THEN** the command reports its client, prints that review accepted the change in its current state and exits with code 0

#### Scenario: Parallel manual review

- **WHEN** manual review includes quick reviewers and full implementation reviewers
- **THEN** both kinds run concurrently without a separate quick-review phase or a fixed concurrency cap

#### Scenario: Manual review of a frontend change

- **WHEN** manual review runs over a working tree that changed a frontend component file
- **THEN** the quick interface check runs, and its result appears in the report next to the other quick checks

#### Scenario: Manual review without interface files

- **WHEN** manual review runs over a working tree that changed no file that renders the interface, no frontend style sheet and no interface dictionary
- **THEN** the report says that the quick interface check was skipped because no relevant file changed

#### Scenario: Verification already ran

- **WHEN** the implementing agent completed linting and tests and starts manual review because a hook did not run
- **THEN** the command starts AI reviewers without repeating linting, tests or builds

#### Scenario: A finding to fix

- **WHEN** a manual reviewer returns a `bug` finding and the agent then fixes it and finishes its turn
- **THEN** the command prints the finding and exits with code 1, and the same client's automatic review repeats over the finding

#### Scenario: A run after the fixes

- **WHEN** manual review stored findings, the agent fixed them and manual review runs again with the same client and review profile
- **THEN** the full review repeats over those findings and the files changed since

#### Scenario: Nothing to review

- **WHEN** no active change has every task checked, or the named change does not exist
- **THEN** the command says so, runs no reviewer and exits with code 2

#### Scenario: A Codex-only manual run

- **WHEN** Codex runs manual review without an explicit client option and Claude Code is not installed
- **THEN** all quick and full reviewers run in Codex with their corresponding review profiles

#### Scenario: A Claude-only manual run

- **WHEN** Claude Code runs manual review without an explicit client option and Codex is not installed
- **THEN** all quick and full reviewers run in Claude Code with their corresponding review profiles

#### Scenario: Selected reviewer cannot run

- **WHEN** a selected reviewer crashes, cannot authenticate or times out during manual review
- **THEN** the command reports the reason, exits with code 1 and does not start the other client

#### Scenario: Manual review has no valid client selection

- **WHEN** manual review runs without a client option or agent declaration, or with an invalid selected client value
- **THEN** it explains the accepted client options, starts no reviewer and exits with code 2

### Requirement: The necessity check does not interfere with fixes

While a change has an unaccepted full implementation review, the necessity check MUST NOT start because of edits to that change's artifacts.

#### Scenario: The agent fixes a delta spec after a finding

- **WHEN** after a `spec_mismatch` finding the agent edits the change's delta spec and finishes the turn
- **THEN** the necessity check does not start, and the full review checks the edit

### Requirement: The full review ends within the hook timeout

The full implementation review SHALL work within a time budget that ends before the hook timeout of the client configuration, with a margin for the hook's own Git, OpenSpec and file work. A reviewer SHALL start only when the budget still holds its whole time limit. A reviewer that cannot start for that reason SHALL count as a reviewer that could not run: the review is not accepted, and the agent gets the reason. The hook MUST NOT be killed by the client timeout without a message. All eligible reviewers SHALL start concurrently without a fixed concurrency cap.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

#### Scenario: Two waves of reviewers

- **WHEN** a change has eight delta specs, no comment or interface changes and enough time for review
- **THEN** all thirteen reviewers run concurrently without splitting the work into two waves

### Requirement: Test plan selections the hook accepts

The hook SHALL accept only the selector forms of the `change-test-plans` capability in a change's test plan, and parse them without running them. A missing plan, an empty selection, `none` beside another selector, an unknown form, a path outside its module or a selector that capability forbids SHALL block the turn with the reason and the allowed forms before any reviewer starts.

#### Scenario: Accepted selectors

- **WHEN** the selection holds `backend ./internal/modules/notifiers/...`, `frontend src/features/edit-notifier -t 'shows the error'` and `suite e2e-browser`
- **THEN** the hook accepts the format and runs none of them

#### Scenario: A plan that selects nothing

- **WHEN** the selection holds only `none`
- **THEN** the hook accepts the format

#### Scenario: A shell operator

- **WHEN** a selector reads `backend ./internal/lib/... && rm -rf /tmp/x`
- **THEN** the turn is blocked with the reason that the selector does not match its form, and nothing runs

#### Scenario: A path outside the module

- **WHEN** a selector reads `backend ../frontend` or `frontend ../backend`
- **THEN** the turn is blocked with the reason that the path leaves its module, and nothing runs

#### Scenario: The whole module or tree

- **WHEN** a selector reads `backend ./...`, `backend ./internal/...`, `frontend src` or `frontend src/features`
- **THEN** the turn is blocked with the reason that a plan never selects the whole test set

#### Scenario: The upgrade test as a package

- **WHEN** a selector reads `backend ./e2e/upgrade` or `backend ./e2e/...`
- **THEN** the turn is blocked with the reason that the upgrade test runs as `suite upgrade`

#### Scenario: A change without a test plan

- **WHEN** a change whose tasks are all checked has no `tests.md`
- **THEN** the turn is blocked with the reason that the test plan is missing, and no reviewer starts

#### Scenario: An empty selection

- **WHEN** the `tests` block under "Selection" holds no selector
- **THEN** the turn is blocked with the reason and the allowed forms

#### Scenario: Nothing beside something

- **WHEN** the selection holds `none` and `suite scripts`
- **THEN** the turn is blocked with the reason that `none` must be the only line

#### Scenario: An unknown suite or a command

- **WHEN** a selector reads `suite test` or `mise run test`
- **THEN** the turn is blocked with the reason and the list of allowed forms and suite names

#### Scenario: A block with another fence

- **WHEN** the selection is fenced as `sh` instead of `tests`
- **THEN** the turn is blocked with the reason that the plan has no selection

### Requirement: The interface reviewer judges implementations that change the interface
The full review SHALL start an interface reviewer when a change edits a frontend file that renders the interface, a frontend style sheet or an interface dictionary. It SHALL return a blocking `interface` finding for each product design rule violation that can be fixed within the agreed behavior. Preferences without a supporting rule SHALL be `minor`. Proposals to change agreed behavior, including decisions in the approved design, SHALL be advisory `scope` findings for the user to decide.

#### Scenario: A change that edits a screen
- **WHEN** the full implementation review starts for a change that edits a frontend component file
- **THEN** the hook starts the interface reviewer, and its prompt names the role, the product design skill and the changed interface files

#### Scenario: A change that edits only copy
- **WHEN** the change edits only the interface dictionaries
- **THEN** the hook starts the interface reviewer

#### Scenario: A change that edits only frontend tests
- **WHEN** the change edits only frontend test files and no file that renders the interface
- **THEN** the hook does not start the interface reviewer

#### Scenario: A quiet case shown as an error
- **WHEN** the change shows "user not found" as a red field error while the user typed a valid address of someone without an account
- **THEN** the interface reviewer returns an `interface` finding that names the rule of the skill and suggests a quiet hint with the next step


#### Scenario: A finding of taste
- **WHEN** the interface reviewer prefers another wording that no rule of the skill requires
- **THEN** it returns the suggestion as a `minor` finding, and the turn is not blocked for it

#### Scenario: An approved design requires two entry points for one action
- **WHEN** the interface reviewer proposes removing one of two entry points required by the approved design
- **THEN** it returns the proposal as a `scope` finding for the user to decide, and the turn is not blocked for it

### Requirement: The interface reviewer sees the changed interface files and reference images
The prompt of the implementation interface reviewer SHALL name its role and the product design skill, and SHALL list the changed interface files and every changed committed browser reference image, so the reviewer can open them.

#### Scenario: Changed browser references
- **WHEN** the change edits a component file and adds or updates a committed browser reference image
- **THEN** the interface reviewer's prompt lists both the component file and the image

### Requirement: Tests survive equivalent implementations

The tests reviewer SHALL examine changed tests, setup, assertions and the helpers they rely on. For each `test_design` blocker it SHALL name the affected test, the relevant contract, a concrete refactor that would break the test or an unjustified bypass of that contract, the consequence and a feasible alternative preserving coverage. Missing evidence of behavior remains a `missing_test` finding.

#### Scenario: A test pins an incidental call count

- **WHEN** a retry test requires exactly seven page requests even though an equivalent scan could finish in fewer requests
- **THEN** the reviewer returns `test_design` and proposes checking recovery and the resulting inventory while retaining the interruption

#### Scenario: The order itself protects data

- **WHEN** the contract requires all data versions to disappear before a marker can be removed
- **THEN** checking this order at the storage boundary produces no test design finding

#### Scenario: A helper hides unnecessary SQL

- **WHEN** an assertion reads private columns through a helper and the same result is available through the supported interface
- **THEN** the reviewer returns `test_design` and names the test, helper, observable result and available interface

#### Scenario: A state is otherwise unreachable

- **WHEN** a test uses a database operation to reproduce an interruption that the supported interface cannot induce
- **THEN** the reviewer allows that setup and still checks whether the outcome is observable at the intended boundary

#### Scenario: A test copies the implementation

- **WHEN** the test derives its expected result by calling the same implementation under test and would pass with the behavior removed
- **THEN** the reviewer returns `missing_test` and proposes independent evidence of the outcome

#### Scenario: A test replaces a project service

- **WHEN** a module test replaces a project service with a mock and only verifies calls to it despite an available integration fixture
- **THEN** the tests reviewer returns a blocking `test_design` finding identifying the unsupported mock, the behavior it bypasses and the real integration fixture that exercises that behavior
- **AND** an allowed simulation of an external failure alone does not justify a blocker

### Requirement: Independent simplification review

The simplification reviewer SHALL examine production code. The separate test simplification reviewer SHALL examine tests and their infrastructure. A `simplify` blocker SHALL locate the code, identify a concrete alternative verified against the repository, explain the material reduction in maintenance and show why the alternative preserves behavior, agreed constraints and regression coverage. Preferences and small savings SHALL NOT block. Changes to agreed guarantees SHALL be `scope` findings.

#### Scenario: Two paths duplicate a policy

- **WHEN** two changed paths independently implement the same nontrivial policy and an existing shared operation already covers both paths including failure cases
- **THEN** the reviewer returns `simplify` naming both paths, the operation, the redundant logic and evidence that reuse preserves both outcomes

#### Scenario: Test infrastructure duplicates existing facilities

- **WHEN** a change builds a large private fixture and a supported fixture already reproduces all required states and failures with the same isolation
- **THEN** the test simplification reviewer proposes reuse in a `simplify` finding and identifies the scenarios the replacement preserves

#### Scenario: A shorter implementation weakens recovery

- **WHEN** removing a retry path saves code but loses an agreed recovery guarantee
- **THEN** the reviewer reports the trade-off as `scope` for the user to decide

#### Scenario: A stylistic change saves a few lines

- **WHEN** a reviewer prefers a different function split or sees similar tests for distinct failure modes without a material saving
- **THEN** the reviewer omits the suggestion or reports it as `minor`

#### Scenario: A repeat checks the proposed correction

- **WHEN** a blocked review is repeated after the agent fixes or rejects a simplification or test design finding
- **THEN** review checks the evidence for the resolution and subsequent edits without reopening unrelated parts of the change

### Requirement: Reuse existing scenarios when reviewing unit tests

For each added or changed unit test, the test simplification reviewer SHALL check whether an integration or E2E scenario already catches the same regression under the same conditions or could do so with a focused assertion. When a unit test pins an implementation detail, the tests reviewer SHALL also look for such a scenario. Reviewers recommending reuse SHALL name the test and the existing or proposed assertion.

#### Scenario: An existing E2E test can replace a check of private state

- **WHEN** a unit test inspects a private checkpoint to verify recovery and an E2E test already restarts the worker after the same interruption
- **THEN** the tests reviewer names that E2E test in the `test_design` finding and proposes checking the recovered files there

#### Scenario: A unit test duplicates an integration scenario

- **WHEN** a unit test builds a separate fixture to check a conflict that an existing API test already triggers and verifies under the same conditions
- **THEN** the reviewer cites the API test and its conflict assertion and recommends removing the duplicate if doing so materially reduces maintenance

#### Scenario: An E2E test can cover only the successful case

- **WHEN** an E2E test exercises a successful restore and cannot reliably trigger the failure a unit test covers
- **THEN** the reviewer keeps the failure case

### Requirement: Test adequacy and total change size

The prohibition on blocking acceptance for test volume alone in “What the full implementation review checks” SHALL govern reviewer judgments about test adequacy and simplification. The overall change budget SHALL count handwritten tests, drivers and fixtures on the same basis as implementation. Splitting work MUST preserve the evidence for each agreed outcome.

#### Scenario: Necessary tests exceed the change budget
- **WHEN** a feature consists of 501 lines of necessary test coverage
- **THEN** the change needs a split under the total budget, and the reviewer cannot demand deletion based on the number of test lines alone
