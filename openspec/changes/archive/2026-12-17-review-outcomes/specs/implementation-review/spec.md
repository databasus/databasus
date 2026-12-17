# Spec Delta

## MODIFIED Requirements

### Requirement: The full review ends within the hook timeout

Full review SHALL reserve time for Git, OpenSpec, file operations and reporting before the client timeout. Start all eligible reviewers concurrently without a cap. A reviewer whose full time limit no longer fits counts as unavailable. Block acceptance and report the reason before the client times out.

#### Scenario: Too many reviewers for the budget

- **WHEN** the remaining budget cannot accommodate a reviewer's time limit
- **THEN** the reviewer does not start and the hook blocks the turn with the budget exhaustion reason

#### Scenario: Two waves of reviewers

- **WHEN** the budget allows every eligible reviewer to start
- **THEN** all eligible reviewers run concurrently

### Requirement: Test adequacy and total change size

Reviewers SHALL NOT block on test volume or ratio alone. The overall change budget SHALL count handwritten tests, drivers and fixtures on the same basis as implementation. Splitting work MUST preserve the evidence for each agreed outcome.

#### Scenario: Necessary tests exceed the change budget
- **WHEN** a feature consists of 501 lines of necessary test coverage
- **THEN** the change needs a split under the total budget, and the reviewer cannot demand deletion based on the number of test lines alone

## REMOVED Requirements

### Requirement: What the full implementation review checks
**Reason**: The inventory ties independent decisions to specific workers and repeats test plan rules.
**Migration**: Apply the outcome checks below and the existing rules for test design and size.

### Requirement: The interface reviewer judges implementations that change the interface
**Reason**: Interface selection and verdicts belong with the evidence they require.
**Migration**: Use implemented interface decisions below.

### Requirement: The interface reviewer sees the changed interface files and reference images
**Reason**: Listing files in a prompt is only one way to provide access.
**Migration**: Provide the evidence required by implemented interface decisions.

### Requirement: Independent simplification review
**Reason**: Production and test savings can share a reviewer.
**Migration**: Apply equivalent simplifications below and the existing repeat review rules.

## ADDED Requirements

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
