# Spec Delta

## REMOVED Requirements

### Requirement: What the full proposal review checks
**Reason**: Reviewer counts and repeated selection examples obscure independent decisions.
**Migration**: Apply the planning checks below and the existing concurrency and test design requirements.

### Requirement: The agent resolves findings itself, except cutting the feature
**Reason**: Requiring a test for every scenario excludes justified one-time checks.
**Migration**: Use proposal verdicts below and judge coverage by outcome.

### Requirement: The interface reviewer judges proposals that change the interface
**Reason**: A dedicated reviewer is unnecessary for a conditional decision.
**Migration**: Apply the proposed interface checks below.

## ADDED Requirements

### Requirement: Independent planning decisions
Full proposal review SHALL cover all deltas and the proposal in parallel, read-only. Related checks may share a reviewer. Each receives common rules and only its assignments, including repeat guidance for completed roles on partial retry. Coverage and test design SHALL remain independent of savings. Test simplification seeks cheaper fixtures, combinations and deletions preserving evidence. Volume alone never blocks.

#### Scenario: An expensive plan still misses a risk
- **WHEN** a duplicate restore fixture adds substantial cost but access isolation has no check
- **THEN** review reports the equivalent saving as `simplify` and missing coverage as `tasks` independently

### Requirement: Necessity of the whole solution
Review SHALL compare the entire proposal or series with the original user outcome. Check existing behavior, dependencies, small refactorings and narrower alternatives. Require a verified, materially cheaper equivalent for `simplify`. Adding or removing an agreed guarantee, feature, screen, scenario or setting requires `scope`.

#### Scenario: The product already offers retry
- **WHEN** a working retry button meets the entire request
- **THEN** recommend dropping the whole redundant retry series as `simplify`
- **AND** if unattended retry is required, substituting the button is `scope`

### Requirement: Consistency across deltas
Review SHALL check completeness, testability and factual claims against the code. Compare all deltas with one another, the main specs, proposal and design. Check design decisions for internal consistency and agreement with the proposal. Report contradictions as `mismatch` identifying the conflicting requirements.

#### Scenario: Only the deltas conflict
- **WHEN** one delta requires retry after a timeout and another forbids it under identical conditions
- **THEN** identify both requirements even if the proposal and design are silent

### Requirement: Architecture and vocabulary
Review SHALL report `mismatch` for unresolved conflicts with repository or module architecture, API design violations in proposed HTTP operations and violations of project, module, table or glossary naming rules. Check all new code, data and contract names across artifacts. Cite the rule and suggest a replacement for a bad name. Report `gap` if the glossary lacks a new domain term and the change does not add a glossary entry for it.

#### Scenario: A proposal bypasses ownership
- **WHEN** the design reads another module's table directly without amending the architecture rules
- **THEN** cite the violated boundary as `mismatch` even if all deltas agree

### Requirement: Feasible tasks and verification
The task reviewer SHALL check task order, verification per task and coverage of each distinct outcome. Credit existing tests, shared journeys and justified one-time checks under the testing guide. Apply `change-test-plans` to the proposal, design and tasks. Check the impact map, exclusions, changed test selections, engine versions and required suites. Reject verification running the full project or whole backend Go suite. Editing the command itself is allowed.

#### Scenario: A valid selector misses planned tests
- **WHEN** a task adds backend package tests but selects only a browser suite
- **THEN** report `tasks` naming the missing package

### Requirement: Proposed interface decisions
Review SHALL assess sketches, scenarios and visible copy against the product design skill when the plan selects frontend tests or the browser UI suite. Skip backend-only plans. Report missing sketches and unclear copy as `gap`, a materially simpler equivalent as `simplify` and cuts to agreed scope as `scope`.

#### Scenario: Browser coverage alone
- **WHEN** the plan selects only the browser UI suite and a proposed dialog lacks a sketch
- **THEN** report the missing sketch even without a frontend test selector

### Requirement: Proposal verdicts
Each finding SHALL give a category, path and description. Block on `gap` (incomplete requirements or missing cases), `mismatch`, `tasks` (coverage, verification or feasibility), `test_design` and `simplify`. The agent SHALL resolve each blocker without asking the user while preserving agreed scenarios. Neither `minor` nor `scope` blocks. Only the user can authorize scope changes.

#### Scenario: A weak test and an optional feature cut
- **WHEN** review finds an ineffective check and suggests removing the feature
- **THEN** fix the check or explain why the finding is false and leave the feature decision to the user
