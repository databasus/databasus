# Spec Delta

## MODIFIED Requirements

### Requirement: The diff reviewer checks edits to agent instructions
Each edit SHALL be checked once against “What belongs in agent instructions”. The full documentation reviewer owns instruction edits in the completed implementation under review. The quick diff reviewer owns unfinished and unrelated edits in the request. The owner SHALL reject inventories, descriptions of current code or internal mechanisms and retellings of other documents, naming where the information belongs. A rule changing agent behavior MUST NOT be rejected on this basis.

#### Scenario: An edit adds an inventory
- **WHEN** an unfinished change lists current backend features in a module instruction file
- **THEN** the quick diff reviewer rejects the inventory and points to the code

#### Scenario: An edit adds a rule
- **WHEN** an edit to agent instructions adds a rule that changes agent behavior
- **THEN** the assigned reviewer accepts it under the instruction content criterion

#### Scenario: A completed change contains an inventory
- **WHEN** a completed implementation includes an earlier instruction edit listing current backend features
- **THEN** full documentation review reports a `docs` finding pointing to the code and the quick diff reviewer skips that edit
