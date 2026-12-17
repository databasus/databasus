# Spec Delta

## MODIFIED Requirements

### Requirement: What the full implementation review checks

The full implementation review SHALL cover all deltas through parallel, read-only review. Reviewer names describe responsibilities. One reviewer may cover related decisions, including several deltas. A relevant quick check may supply the same decision when its scope and evidence meet the full obligation. The delta spec reviewer SHALL trace requirements and scenarios to behavior and check design decisions and reachable defects. The tests reviewer owns coverage findings. Credit existing assertions, shared journeys and justified one-time evidence for distinct outcomes. The documentation reviewer SHALL check that everything each task states was done, including its verification, and that documentation agrees with itself and with the code. The documentation reviewer SHALL also check edits to agent instructions made by the change against the requirement "What belongs in agent instructions" of the `agent-instructions` capability.

The tests reviewer SHALL verify the observable evidence for every scenario and check every test the change added or changed against the repository's testing skill and the testing rules of the module docs: the test fails without the behavior it pins, a bug fix has a test that reproduces the bug, the cases the module doc asks for are covered, the test waits for a condition instead of a fixed pause, and it cleans up its data. The tests reviewer SHALL also check the test plan against the diff: every area the diff touches appears in the impact map, every backend package, frontend test file and suite the change added or changed tests in is selected, every exclusion still holds for the code as written, engine versions follow the version rule of the `change-test-plans` capability, and a change to end-to-end code selects the suites that capability names. It SHALL also check that no task verification runs `mise run test`.

The architecture reviewer SHALL check all code that belongs to the change, including parts committed or written in earlier requests, against the architecture document and the architecture rules of the module docs: layer direction, module boundaries, roles of files inside a module, data ownership and migrations. It SHALL report a violation that appears only when several edits of the change are read together, such as an import added in one request and used across a module boundary in another. When the change edits the agent API contract, the architecture reviewer SHALL also check the edit against the repository's API design skill and report each broken rule as an `architecture` finding. No reviewer SHALL receive or read generated files or the user API contract; the path lists SHALL leave them out and the prompts SHALL tell reviewers to exclude them from the diff. All backend code belonging to the change SHALL be checked against the architecture rules, without an exemption for code predating the documented layout. For frontend changes, the architecture reviewer SHALL read the frontend architecture section of the architecture document and the applicable module conventions, including the rules for placement, composition, import direction and public APIs. Existing migration findings SHALL be accepted only when individually recorded in the finite baseline; a new or multiplied violation SHALL still be reported.

Architecture findings SHALL distinguish violations introduced or worsened by the change from unrelated existing defects. Report the latter as advisory `baseline`. When an explicit rule requires a local repair now, cite the rule and the edit that triggers it.

Full review SHALL assess added and edited whole-line comments with the code they annotate against the root and module rules. Report redundant explanations, issue numbers outside regression tests and descriptions of prior behavior as advisory `comment` findings unless the mandatory shape check covers them. Where that check applies, its violations block. Preserve genuine reasons and required tool markers.

Each reviewer SHALL receive common instructions and only its assigned responsibilities. A partial retry SHALL include repeat guidance for a previously completed role. The test simplification reviewer SHALL look for deletions, combinations and cheaper fixtures that preserve the agreed checks. It SHALL leave coverage gaps to other reviewers. Reviewers MUST NOT block solely on test volume or ratio. The separate total change budget still counts all handwritten test lines.

#### Scenario: Focused review of test cost

- **WHEN** a large fixture duplicates existing checks but a separate access boundary has no coverage
- **THEN** the review identifies the unnecessary work independently of the missing access check

#### Scenario: A scenario without a test

- **WHEN** a promised outcome has no adequate evidence from existing or new tests or a justified one-time check, or the only evidence would pass without the promised behavior
- **THEN** the reviewer returns a `missing_test` finding with the path to the test or code

#### Scenario: A justified one-time check

- **WHEN** a documented one-time experiment adequately verifies a rare, safely retryable case with no mandatory regression test
- **THEN** the absence of a permanent fixture alone does not warrant a finding
- **AND** bug fixes still require a test that reproduces the defect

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

- **WHEN** a change implements only the first of two promised outcomes in different deltas
- **THEN** review identifies the missing outcome even when one reviewer handles both deltas

#### Scenario: A change that adds comments

- **WHEN** a changed comment only repeats the function name
- **THEN** review identifies the violation and correction, with mandatory blocking wherever code shape applies and an advisory comment finding otherwise

#### Scenario: A change without comments

- **WHEN** no comment changed
- **THEN** no dedicated comment check runs

#### Scenario: A boundary violation spread over two requests

- **WHEN** one request of the change adds a dependency on another module's internal package and a later request calls it from a service
- **THEN** the architecture reviewer returns an `architecture` finding that names both paths and the rule in the architecture document

#### Scenario: Old code that keeps its structure

- **WHEN** a backend edit leaves an unrelated layout defect unchanged and no applicable rule requires repairing it as part of this edit
- **THEN** the reviewer reports it separately as `baseline` without requiring a file-wide rewrite

#### Scenario: An edit violates the layout rules

- **WHEN** the edit introduces or worsens a violation, or an applicable rule requires a local repair on this edit, including in a formerly exempt directory
- **THEN** the reviewer returns `architecture` naming the affected code, the rule, the consequence and the required local repair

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

- **WHEN** a change fixes a bug and no existing, extended or new test reproduces the defect before the fix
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

### Requirement: The full review ends within the hook timeout

The full implementation review SHALL work within a time budget that ends before the hook timeout of the client configuration, with a margin for the hook's own Git, OpenSpec and file work. A reviewer SHALL start only when the budget still holds its whole time limit. A reviewer that cannot start for that reason SHALL count as a reviewer that could not run: the review is not accepted, and the agent gets the reason. The hook MUST NOT be killed by the client timeout without a message. All eligible reviewers SHALL start concurrently without a fixed concurrency cap.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

#### Scenario: Two waves of reviewers

- **WHEN** a change has eight delta specs, no comment or interface changes and enough time for review
- **THEN** all eligible reviewers run concurrently without splitting the work into two waves

### Requirement: The interface reviewer judges implementations that change the interface
The full review SHALL include the interface reviewer’s decision when a change edits a frontend file that renders the interface, a frontend style sheet or an interface dictionary. It SHALL return a blocking `interface` finding for each product design rule violation that can be fixed within the agreed behavior. Preferences without a supporting rule SHALL be `minor`. Proposals to change agreed behavior, including decisions in the approved design, SHALL be advisory `scope` findings for the user to decide.

#### Scenario: A change that edits a screen
- **WHEN** the full implementation review starts for a change that edits a frontend component file
- **THEN** the interface reviewer checks the changed screen against the product design rules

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

### Requirement: Independent simplification review

Review of simplification SHALL cover production code, tests and their infrastructure independently of the test coverage assessment. Production and test simplification may share a reviewer. A `simplify` blocker SHALL locate the code, identify a concrete alternative verified against the repository, explain the material reduction in maintenance and show why the alternative preserves behavior, agreed constraints and regression coverage. Preferences and small savings SHALL NOT block. Changes to agreed guarantees SHALL be `scope` findings.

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
