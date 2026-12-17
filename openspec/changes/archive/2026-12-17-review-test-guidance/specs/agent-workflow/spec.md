# Spec Delta

## ADDED Requirements

### Requirement: Tests earn their maintenance cost

The agent SHALL select cases by affected behavior and structure tests for ease of maintenance. Reuse existing evidence first. Extend the nearest integration or end-to-end scenario only for an uncovered outcome. Justify a new fixture or unit test by the remaining risk. Preserve required access, integrity, duplicate-effect, cleanup and regression checks. If costly recovery or testing has uncertain value, the agent SHALL ask the user during planning.

#### Scenario: Extra structure obscures a simple test
- **WHEN** a single Go case needs no grouping or two short setups are clearer inline
- **THEN** the agent may omit the subtest or shared setup helper

#### Scenario: Only the error message changes
- **WHEN** an async hook changes only the message shown on failure
- **THEN** the agent checks that message without adding unrelated lifecycle cases

#### Scenario: One assertion is sufficient
- **WHEN** the existing restore journey can read back a known record but checks only completion
- **THEN** the agent adds the record assertion there and omits the duplicate fixture

#### Scenario: A rare failure is safe to retry
- **WHEN** a speculative read failure already has an actionable error and safe retry, and a costly simulation has uncertain value
- **THEN** the plan explains the cost, likely harm and missing evidence for the user to decide before building it
