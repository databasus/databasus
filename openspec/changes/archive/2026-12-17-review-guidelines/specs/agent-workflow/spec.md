# Spec Delta

## MODIFIED Requirements

### Requirement: The agent refactors touched code within the change

The agent SHALL prefer deletion and reuse, and make the local changes needed for the requested behavior and applicable rules. It SHALL extract an abstraction only when existing callers become simpler. Unrelated repairs stay outside the change. Wider refactoring requires the user's agreement on scope and cost. The summary MUST NOT defer necessary local cleanup as suggestions.

#### Scenario: Duplicated code in a touched function
- **WHEN** a nearby helper already implements the same rule for the same inputs
- **THEN** the agent uses it in the change without leaving that cleanup for later

#### Scenario: A rework beyond the change
- **WHEN** a broader redesign would also change unrelated callers
- **THEN** the agent leaves it out and describes its cost for the user to decide
