# Spec Delta

## ADDED Requirements

### Requirement: Review follows the complete active request

When the client identifies successive submissions as the same active turn in one session, automatic quick and full reviews SHALL receive user messages in order with the checkout and local develop revisions observed at each submission and at review. Mark unavailable revisions explicitly. Preserve the original comparison point, planning restrictions and retry progress. Automatic review feedback MUST NOT become user instructions.

#### Scenario: A correction follows a pack request
- **WHEN** the user asks to pack, the agent edits files and the user corrects a typo in a compliment during that turn
- **THEN** reviewers see the pack request followed by the correction and still assess eligible edits made before and after it

#### Scenario: Planning continues through review
- **WHEN** the user clarifies a planning command and the hook later requests a repair
- **THEN** reviewers retain both user messages and the original edit scope through the retry
- **AND** implementation review stays excluded

#### Scenario: Clarification after a block
- **WHEN** the user clarifies the same turn after the first block and the finding remains unchanged
- **THEN** the second consecutive repeat without progress stops the review

### Requirement: Authorization stays within the request

Reviewers SHALL apply later restrictions to the affected actions. A new request MUST NOT inherit earlier permission. Without reliable evidence connecting submissions, start a fresh comparison and tell reviewers the context may be incomplete. Missing context alone SHALL establish neither consent nor a violation.

#### Scenario: Withdrawal before commit
- **WHEN** the user asks to pack and then explicitly cancels before the agent commits
- **THEN** review treats a subsequent commit as outside the request

#### Scenario: Withdrawal after commit
- **WHEN** the user cancels after the authorized commit but before the local merge
- **THEN** review accepts the earlier commit and treats a subsequent merge as outside the request

#### Scenario: Withdrawal after merge
- **WHEN** the user cancels after local develop already contains the authorized pack commit and the submitting checkout still points to that commit
- **THEN** review accepts both completed actions

#### Scenario: Unrelated or unidentified turn
- **WHEN** the session or turn changes or the client supplies no reliable turn identity
- **THEN** automatic review sees only the new request and its edits
- **AND** if context is incomplete the agent checks permission against the conversation before acting
