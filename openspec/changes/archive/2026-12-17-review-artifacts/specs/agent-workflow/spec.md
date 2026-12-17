# Spec Delta

## ADDED Requirements

### Requirement: Concise planning artifacts

The agent SHALL use the shortest clear, complete text and MUST NOT pad it. Check for repetition above roughly 150 words for proposals, 300 for design, 150 for tasks, 250 for test plans and 500 across all deltas. Ignore templates, commands, sketches and unchanged contract text. Exceeding these word counts alone MUST NOT block a change or require justification. Schema limits still apply. Preserve safeguards, verification and required scenarios.

#### Scenario: A short proposal already covers the decision
- **WHEN** a 40-word proposal covers every required point
- **THEN** the agent leaves it short

#### Scenario: An existing requirement spans many scenarios
- **WHEN** a delta must reproduce a long requirement to change one outcome
- **THEN** preserve all applicable scenarios and assess only new prose for brevity
