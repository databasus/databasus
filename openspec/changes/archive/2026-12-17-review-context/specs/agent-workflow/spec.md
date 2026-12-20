# Spec Delta

## ADDED Requirements

### Requirement: Check active consent before acting

The acting agent SHALL verify permission against the current conversation before each action that requires consent, even when review context is incomplete. Honor withdrawals immediately. If permission cannot be established, pause before the action and ask for clarification.

#### Scenario: Incomplete review context
- **WHEN** turn identity is missing and the conversation contains only a compliment with no pack request
- **THEN** the agent leaves the work uncommitted without waiting for review

#### Scenario: Cancellation between pack steps
- **WHEN** the user cancels after the commit and before the local merge
- **THEN** the agent leaves the commit intact and does not merge

### Requirement: Compare the complete series with its starting point

At completion of a numbered series and before claiming savings across it, the agent SHALL compare the combined result with the original baseline for the same scope. Report implementation and test support separately, including moved code. Identify removed mechanisms, surviving checks, intentional losses, commands run and platforms verified. Disclose limits and omit unsupported savings. Individual change budgets remain independent.

#### Scenario: The final member removes work from earlier members
- **WHEN** a series adds a fixture, moves it and replaces it with an assertion in an existing test
- **THEN** the final summary gives before and after line counts for the whole series, including pending work and excluding unrelated edits
- **AND** it names the surviving assertion and any risk that lost coverage

#### Scenario: Only the layout changes
- **WHEN** a series moves code without reducing it
- **THEN** the summary reports the reorganization and no reduction

#### Scenario: No reliable comparison
- **WHEN** the starting revision is unavailable, unrelated edits cannot be isolated or the agreed guarantees changed
- **THEN** the agent explains the limitation and reports only comparable results without claiming equivalent savings for the whole series
