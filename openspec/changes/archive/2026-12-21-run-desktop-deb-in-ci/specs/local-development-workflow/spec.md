# Spec Delta

## ADDED Requirements

### Requirement: Run the Debian Desktop E2E

On Linux x64, `mise run test-group desktop-e2e-debian-12` SHALL run the installed Desktop scenario. The local default and native Desktop groups MUST leave it opt-in.

#### Scenario: Finish or interrupt the run

- **WHEN** the group succeeds, fails or is interrupted
- **THEN** it releases its own resources and preserves supplied builds and unrelated data
