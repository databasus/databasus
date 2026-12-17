# implementation-review Specification

## Purpose

Reviews the finished implementation of an OpenSpec change as a whole, so that bugs, mismatches with the spec and scenarios without tests are found by the hook rather than by the user in a separate review session.

## Requirements

### Requirement: The full implementation review starts after a change is implemented

The hook that runs when the agent finishes a turn SHALL start the full implementation review when all of these hold: every task of an active change is checked, the change itself was edited during this turn, and its scoped state differs from the last state the same review client and review profile accepted for this change. The accepted state SHALL be stored per review client, review profile and change, and SHALL remain reusable across sessions of the same review client and review profile. The full implementation review MUST NOT start while a task is unchecked, in a turn that left the working tree unchanged, or in a turn whose request carries an OpenSpec planning command. Archived changes are not reviewed.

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

- **WHEN** the full implementation review accepted a change in one session, and another session of the same review client and review profile finishes with a change matching that accepted state but differing from its own request snapshot
- **THEN** the full implementation review does not start again because the stored acceptance matches the current state

#### Scenario: Edit after acceptance

- **WHEN** after an accepted review the agent edits a file belonging to that change and finishes the turn
- **THEN** the full implementation review starts again

#### Scenario: Another client's acceptance does not suppress review

- **WHEN** one client's eligible implementation review sees a change edited since its request snapshot that another client accepted
- **THEN** it starts its own full review because the stored acceptance belongs to a different review client

#### Scenario: Another change moves forward

- **WHEN** a completed change remains active and a later request edits only an unrelated change
- **THEN** the completed change receives no new full review and its recorded findings and acceptance stay intact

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

The hook SHALL block on verified in-scope findings, including `test_design` for unjustified test coupling and `simplify` for a materially simpler equivalent implementation, and request a short reply covering fixes and rejected findings. Reviewer failures SHALL prevent acceptance and be reported separately from findings. Upon acceptance the hook SHALL request a full summary once. The summary SHALL open with acceptance and describe the result, decisions, checks, outstanding advice and next step. Omit review history as specified in agent-workflow.

#### Scenario: Accepted at the first review

- **WHEN** every finding is advisory or there are none, and no earlier review in this request blocked the turn
- **THEN** the state is stored as accepted, and the hook blocks the turn once and asks the agent for a summary that opens with the accepted review and lists the advisory findings

#### Scenario: Only minor findings

- **WHEN** every finding is `minor`
- **THEN** the summary request passes them marked optional, and the next turn without edits is not blocked

#### Scenario: Accepted after fixes

- **WHEN** a repeat review accepts a change the previous review blocked
- **THEN** the hook blocks the turn once and asks the agent for the same final-state summary as on first acceptance, without listing resolved findings or fixes, and the next turn without edits is not blocked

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

The repository SHALL have a command, `mise run review [<change>] [--client <codex|claude>]`, that runs the review a finished change gets from the hooks without a hook event, as a fallback when hooks did not run or another review is needed. The client SHALL be selected by the review-hook-launch capability. The command SHALL restrict every check to the scoped patch of the named completed change or, without a name, each completed active change. Include correctness, architecture, applicable code shape, relevant documentation and interface checks. Eligible quick and full reviewers SHALL run concurrently without a fixed limit on the number of active reviewers. The command MUST NOT run linting, tests or builds. Verification is the implementing agent's preceding step, and manual review is not a routine extra step after the automatic hooks. The full review SHALL run even when the selected client and review profile accepted this state. When an earlier review stored findings for the same client, review profile and change, the full review SHALL be the repeat over those findings, as in the hook; otherwise it SHALL start from scratch. The command SHALL read no hook payload, report the selected client, print every finding and a closing verdict, and exit with code 0 when everything accepted the change, 1 when something did not or a reviewer could not run, and 2 when there is nothing to review or client selection is invalid. It SHALL store the full review's outcome per change and selected review profile like the hook does, so the next turn of that agent repeats review over those findings. The command SHALL run through the launcher of the hooks; when the launcher cannot start it, the command SHALL print the reason and exit with a non-zero code instead of answering with a stop message for the agent.

#### Scenario: Everything accepts

- **WHEN** the user runs manual review with an implemented change and every reviewer accepts
- **THEN** the command reports its client, prints that review accepted the change in its current state and exits with code 0

#### Scenario: Parallel manual review

- **WHEN** manual review includes quick reviewers and full implementation reviewers
- **THEN** both kinds run concurrently without a separate quick-review phase or a fixed concurrency cap

#### Scenario: Manual review of a frontend change

- **WHEN** the selected change’s scoped patch includes a frontend component edit, even if already committed
- **THEN** the report includes the interface decision

#### Scenario: Manual review without interface files

- **WHEN** the selected change’s scoped patch contains no interface component, style sheet or dictionary change, even if another change has pending UI edits
- **THEN** no interface review runs for the selected change and the report explains that it has no relevant interface edits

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

Full review SHALL reserve time for Git, OpenSpec, file operations and reporting before the client timeout. Start all eligible reviewers concurrently without a cap. A reviewer whose full time limit no longer fits counts as unavailable. Block acceptance and report the reason before the client times out.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

#### Scenario: Two waves of reviewers

- **WHEN** the budget allows every eligible reviewer to start
- **THEN** all eligible reviewers run concurrently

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

Reviewers SHALL NOT block on test volume or ratio alone. The overall change budget SHALL count handwritten tests, drivers and fixtures on the same basis as implementation. Splitting work MUST preserve the evidence for each agreed outcome.

#### Scenario: Necessary tests exceed the change budget
- **WHEN** a feature consists of 501 lines of necessary test coverage
- **THEN** the change needs a split under the total budget, and the reviewer cannot demand deletion based on the number of test lines alone

### Requirement: Full review coverage
Parallel read-only review SHALL trace every delta requirement and scenario to behavior, check code against the design and report reachable defects. Related checks may share a reviewer. Each receives common rules and only its assignments, including repeat guidance for completed roles on partial retry. A quick check counts only for decisions whose scope and evidence it fully covers.

#### Scenario: An earlier edit remains unverified
- **WHEN** a quick check covers the latest edit but an earlier commit omits the second delta's promised behavior
- **THEN** full review reports the missing behavior

### Requirement: Task and documentation evidence
Review SHALL verify each task and its claimed checks, compare documentation with the code and other documents, and apply the agent-instructions content rules to instruction edits.

#### Scenario: A new configuration option
- **WHEN** implementation adds an environment variable that configuration documentation omits
- **THEN** report `docs` identifying the omission

### Requirement: Evidence for each outcome
The tests reviewer SHALL assess every scenario and credit existing assertions, shared journeys and justified one-time checks under the testing guide. Bug fixes require a reproducing test. For a coverage gap, `missing_test` SHALL locate the test or code, identify a regression that would escape and propose the smallest assertion to catch it.

#### Scenario: A low-impact failure permits safe retry
- **WHEN** a documented experiment adequately checks that risk and no permanent regression check is required
- **THEN** accept it without requiring a fixture

#### Scenario: A bug already has a reproduction
- **WHEN** an existing test fails for the reported reason before the fix and passes afterward
- **THEN** credit it without requiring a duplicate
- **AND** if no test reproduces the defect, report `missing_test` even with a one-time experiment

### Requirement: Verification matches the actual patch
Review SHALL check added and changed tests against the testing skill and module rules, including sensitivity to regressions, required cases, condition waits and cleanup. Apply `change-test-plans` to the actual diff. Report `missing_test` for omitted areas or changed tests, invalid exclusions, wrong engine or suite selection, or task verification running the full project or whole backend Go suite. Editing either command is allowed.

#### Scenario: An exclusion becomes invalid
- **WHEN** the patch introduces a branch for an engine version excluded as unaffected
- **THEN** name the invalid exclusion even if the original plan passed review

### Requirement: Architecture across the change
Review SHALL check all related edits across requests and commits against repository and module architecture, including layers, boundaries, file roles, data ownership and migrations. Check frontend placement, composition, imports and public APIs. Apply the API design skill to agent HTTP contract edits. No backend directory is exempt. New, worsened or multiplied violations and mandatory local repairs block as `architecture`.

#### Scenario: Old and new violations in one backend file
- **WHEN** an earlier edit adds a dependency and a later call crosses a module boundary in a formerly exempt directory
- **THEN** cite both paths, the rule, consequence and required repair
- **AND** report an unchanged unrelated layout defect as advisory `baseline` unless an explicit rule requires local repair, in which case cite the triggering edit and rule

### Requirement: Excluded review inputs
Review SHALL exclude generated files and the user API contract from every reviewer's path list and inspection. Instruct reviewers to exclude both from diffs.

#### Scenario: Both contracts change
- **WHEN** a patch edits both APIs and generated clients
- **THEN** review only the agent contract among those files and report each API design violation as `architecture`

### Requirement: Comment decisions
Review SHALL assess added and edited whole-line code comments in context under project and module rules. Flag restatements even when mixed with reasons, prior behavior and issue numbers outside tests pinning that issue. Preserve genuine reasons and required tool markers. Skip this check without changed comments.

#### Scenario: A comment repeats the function name
- **WHEN** a changed comment paraphrases the function
- **THEN** require correction wherever mandatory code shape applies and report advisory `comment` elsewhere, including earlier edits outside its coverage

### Requirement: Implemented interface decisions
Review SHALL apply the product design skill to changes in rendering files, stylesheets or interface dictionaries, with access to changed interface files and every changed committed browser reference image. Skip frontend tests alone. Report each rule violation fixable within the approved design as blocking `interface`, unsupported preferences as `minor` and changes to agreed behavior as `scope`.

#### Scenario: Only the dictionary changes
- **WHEN** new wording violates a product design rule
- **THEN** name the rule and suggest a correction even without a component edit

#### Scenario: The approved design requires two entry points
- **WHEN** review proposes removing one
- **THEN** leave the decision to the user without blocking

### Requirement: Equivalent simplifications
Review SHALL seek deletions, combinations and cheaper alternatives in production code, tests and their infrastructure, including drivers and fixtures, independently of coverage assessment. A `simplify` blocker SHALL locate the work, verify a concrete alternative in the repository and show material maintenance savings while preserving behavior, constraints and regression evidence. Small savings and preferences warrant at most `minor`. Changes to guarantees are `scope`.

#### Scenario: A redundant restore fixture misses an access check
- **WHEN** an existing fixture covers the same failures with equal isolation at materially lower cost but neither checks access
- **THEN** identify the preserved cases in `simplify` and independently request the missing access assertion

### Requirement: Each implementation decision has one owner

Review SHALL assign each decision once per scoped patch, including committed edits. Only automatic review runs quick checks on unrelated edits. Require code shape on all eligible edits and independent checks of correctness, test evidence and simplification. Treat out-of-role verdicts as reviewer failures. Keep identical findings once per change in the report and unresolved set. Preserve distinct consequences and recheck affected edits against prior findings.

#### Scenario: Mixed work

- **WHEN** automatic review runs as one change finishes alongside unrelated edits
- **THEN** the full reviewers receive only that change's paths and the other edits retain applicable quick checks
- **AND** overlapping quick and full checks do not request the same decision twice

#### Scenario: A previously unreviewed comment
- **WHEN** the final request checks only the last task and a previous edit left a comment that repeats the function name
- **THEN** the shape violation blocks completion even if the earlier edit is committed

#### Scenario: Overlapping reports
- **WHEN** reviewers report one defect twice and a separate consequence on the same path
- **THEN** the report and unresolved set each retain both distinct findings once, so the repeat requests each repair once

#### Scenario: Unverified task
- **WHEN** a checked task lacks promised verification and no documentation file changed
- **THEN** the documentation reviewer can block completion with a `docs` finding

#### Scenario: Failure and repair

- **WHEN** a simplification reviewer returns a missing coverage verdict while another reviewer reports a real defect
- **THEN** the invalid response prevents acceptance without creating a test obligation
- **AND** the defect remains available for recheck after the reviewer recovers
