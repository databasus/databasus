# Spec Delta

## MODIFIED Requirements

### Requirement: The user summary describes the result, not the review
After a review hook blocked the turn and the agent fixed or rejected the findings, the summary the user reads SHALL describe the final state of the result: what was done, which decisions were made, which checks passed, what remains and the next step. The summary MUST NOT retell review rounds, resolved findings or fixes. After full implementation review, state acceptance and report any outstanding advice or decisions. After a quick check blocks a finished change, the agent's next reply SHALL be such a summary. After a quick check blocks a plan, the agent SHALL revise the plan and show it again. After a full review blocks the turn, whether a reviewer found problems or a check before the reviewers failed, the agent's next reply SHALL be one short line about its fixes that names every rejected finding with the reason, because the repeat review reads that reply; the summary comes once the full review accepts the result.

#### Scenario: The diff check blocks a turn
- **WHEN** the diff check blocks the turn because a test is missing, and the agent adds the test and finishes the turn again
- **THEN** the agent's reply is a summary of the finished work for the user and does not mention the diff check or its finding

#### Scenario: A quick check blocks a plan
- **WHEN** the necessity check blocks a plan the agent submits through ExitPlanMode
- **THEN** the block text asks the agent to revise the plan and show it again, not to write a summary of a result

#### Scenario: The full implementation review blocks a turn
- **WHEN** the full implementation review blocks the turn with two findings, and the agent fixes one and rejects the other
- **THEN** the agent's reply is one short line that names the fix and the rejected finding with its reason

#### Scenario: A linter fails before the full review
- **WHEN** the backend linter fails before the full implementation review starts its reviewers, and the agent fixes the lint error
- **THEN** the agent's reply is one short line about the fix

### Requirement: The quick architecture check covers the HTTP contract
Architecture review SHALL apply the API design skill alongside the architecture rules to plans adding or changing HTTP operations and to eligible HTTP contract edits. The full architecture reviewer owns this decision for each completed proposal or implementation under review. The quick architecture check owns it for unfinished or unrelated work in the request. Each violation SHALL block once and name the broken rule. Generated files and the user API contract remain excluded from reviewer input.

#### Scenario: A contract edit that breaks an API rule
- **WHEN** an unfinished change adds an agent API operation with the wrong error format
- **THEN** the quick architecture check rejects the edit and names the API design rule

#### Scenario: A plan with a new operation
- **WHEN** a plan omits required pagination for a collection
- **THEN** quick architecture rejects an unfinished plan or full architecture reports a `mismatch` on a completed proposal, naming the pagination rule

#### Scenario: A turn without contract edits
- **WHEN** the request changes only Go code outside the contracts, proposes no HTTP operation and triggers no full review
- **THEN** quick architecture checks only the architecture and module rules

#### Scenario: The completed change includes an earlier contract edit
- **WHEN** a completed change includes a committed agent API operation with the wrong error format
- **THEN** full architecture reports an `architecture` finding naming the rule, and no quick check repeats that decision

### Requirement: The quick interface check reviews frontend edits
Reviewers SHALL apply the product design skill to UI files, frontend styles and interface dictionaries. Automatic quick checks cover only current-request edits outside full review, including unfinished work. Full review covers each completed change’s scoped patch once. Both SHALL block violations fixable within agreed behavior, name the affected screen or text and rule, and suggest a fix. Changes to agreed behavior or approved design remain advice for the user.

#### Scenario: A turn adds a second button for one action
- **WHEN** a turn adds a header button that opens a second way to add a member next to the existing one, and the agreed behavior does not require both
- **THEN** the interface reviewer rejects the turn, names the screen and the rule, and suggests one entry point

#### Scenario: An approved design requires two entry points for one action
- **WHEN** the approved design requires opening the member invitation action from both the header and the empty state, and the turn implements that design
- **THEN** the interface reviewer reports any proposal to remove an entry point as advice and does not reject the turn on that basis

#### Scenario: A turn changes only copy
- **WHEN** a turn changes only an interface dictionary and the new label names the mechanism instead of the user's task
- **THEN** the interface reviewer rejects the turn and suggests a label in the words of the task

#### Scenario: A turn without interface files
- **WHEN** a turn changes only backend code, frontend test files or documentation
- **THEN** the quick interface check does not start

#### Scenario: An interface file changed before the request
- **WHEN** the only changed interface file in the working tree was changed before the request, and the turn leaves it alone
- **THEN** the quick interface check does not start

#### Scenario: A turn next to an earlier interface edit
- **WHEN** an unfinished change edits one component before the request and another during it
- **THEN** the quick interface check starts and reviews only the file the turn changed

#### Scenario: A preference without a rule
- **WHEN** the only remark about a turn is a wording preference that no rule of the skill backs
- **THEN** the interface reviewer accepts the turn

#### Scenario: Code shape stays with its own check
- **WHEN** a turn adds a component file that holds two unrelated components whose screens follow every rule of the product design skill
- **THEN** the interface reviewer does not report the split, and the quick code-shape check judges it

#### Scenario: A completed change spans requests
- **WHEN** a change commits one component in an earlier request and edits a second on completion
- **THEN** a single interface assessment covers both components, with no duplicate quick check
- **AND** an unrelated component edited in the same request receives only its own automatic quick check
