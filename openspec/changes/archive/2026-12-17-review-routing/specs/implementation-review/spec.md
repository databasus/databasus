# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
