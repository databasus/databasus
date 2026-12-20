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

Quick checks SHALL leave completed proposals to full proposal review, including when a turn also touches unrelated files or unfinished work. Apply the relevant quick checks to the remaining edits. A decision assigned to full review MUST NOT be requested again by a quick check.

#### Scenario: A turn with only artifacts
- **WHEN** only a completed proposal changed
- **THEN** only full proposal review runs

#### Scenario: An unfinished proposal
- **WHEN** the agent wrote only the proposal and finishes the turn with a question to the user
- **THEN** the full proposal review does not start and the quick necessity check reviews the proposal

#### Scenario: A mixed turn
- **WHEN** a completed proposal, an unfinished proposal and an unrelated guide change together
- **THEN** full review covers the completed proposal once, quick necessity covers the unfinished one and the guide receives applicable quick checks
- **AND** the quick checks leave the completed proposal outside their scope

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

### Requirement: Independent review of proposal clarity

A separate parallel reviewer SHALL assess the proposal for a junior developer without project knowledge before reading the other planning artifacts for wording. Withhold the conversation and other reviewers' findings. Use only the change's documents as evidence. Keep this assignment separate on repeats and limit rechecks to its prior findings and subsequent edits.

#### Scenario: The design supplies the missing explanation
- **WHEN** only the design explains how a test can pass despite a failed deletion
- **THEN** the reviewer reports a blocking `gap` in the proposal identifying the missing connection and why it matters

#### Scenario: The wording allows two interpretations
- **WHEN** a task leaves it unclear whether deleting a backup also deletes its stored files
- **THEN** report a `gap` with the passage and the consequence of misreading it
- **AND** suggest wording only when the documents establish the intended meaning

#### Scenario: The text is clear but could read more smoothly
- **WHEN** a wording change would improve style without clarifying meaning
- **THEN** at most report a nonblocking `minor` finding

#### Scenario: The author edits the proposal after a blocked review
- **WHEN** clarity and requirements both reported blockers
- **THEN** the clarity reviewer receives its own findings and the changed paths while the joint reviewer rechecks the other findings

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

#### Scenario: A draft adds safeguards for disposable output
- **WHEN** a draft alone requires duplicate validation, rollback and substitution tests for reproducible output from controlled inputs
- **AND** the producer already validates the result, failure is visible, a manual rebuild is safe and the existing journey checks the requested outcome
- **THEN** the reviewer reports the redundant safeguards and their dedicated tests together as `simplify` when the savings are material
- **AND** the reviewer does not require more cases for hypothetical substitutions outside the supported workflow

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

### Requirement: Planning decisions have one owner

Planning review SHALL assign decisions once per change across deltas. Keep scope and simplification independent of test adequacy. Combine checks for requirements, consistency, naming and task coverage. Give each reviewer its assigned material and reject out-of-role verdicts without expanding scope. Keep identical findings once per change in the report and unresolved set. Preserve distinct consequences on the same path.

#### Scenario: Related deltas
- **WHEN** a single proposal includes several related deltas and a test plan
- **THEN** the requirements assessment considers their combined effect, the test assessment checks the evidence and simplification looks for cheaper equivalent coverage

#### Scenario: Repeated planning findings
- **WHEN** a proposal receives the same blocker twice and another blocker with a different consequence on the same path
- **THEN** the report and unresolved set each contain both distinct blockers once, and the repeat requests each repair once

#### Scenario: Invalid verdict
- **WHEN** a reviewer assigned only to architecture returns a test design verdict
- **THEN** the proposal remains unaccepted with an explanation of the invalid response and no direction to change the tests on that basis
