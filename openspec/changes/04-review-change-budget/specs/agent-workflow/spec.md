# Spec Delta

## ADDED Requirements

### Requirement: Small independently verifiable changes

Before proposing or splitting work, the agent SHALL simplify the whole solution and stop if existing behavior suffices. Preserve agreed guarantees. Plan and estimate one independently verifiable outcome per change. Prefer one capability and up to 100 lines with no minimum. Justify 301–500 and coupled deltas. Split remaining work above 500 unless the user preapproved a behavior-preserving refactor. Number parts 01-, 02- and so on in dependency order with prerequisites.

#### Scenario: An existing operation meets the request
- **WHEN** an existing action already delivers the requested outcome with all agreed guarantees
- **THEN** the agent shows how to use it and proposes no changes

#### Scenario: Two small unrelated fixes
- **WHEN** a restore fix and a scheduling fix together need fewer than 100 lines
- **THEN** the agent plans each separately with its own verification

#### Scenario: An oversized feature
- **WHEN** a feature still needs 501 lines including translations after removing unnecessary work
- **THEN** each numbered part builds and verifies its own outcome in dependency order, separating refactoring, backend and frontend when useful

#### Scenario: A coupled change
- **WHEN** two linked contracts need 350 lines and splitting would leave an unusable intermediate state
- **THEN** the plan explains both the size and the need for both deltas

### Requirement: Measure the entire change

The agent SHALL isolate the patch. Both reviews SHALL report additions from the recorded revision and owned paths regardless of staging. Replacements count once. Deletions give no credit. Exclude only main specs, change artifacts, generated output and dependency locks. Report binaries separately. Block 301–500 without rationale and over 500 unless declared a behavior-preserving refactor. The agent SHALL split oversized refactors unless it verifies prior user consent in chat.

#### Scenario: A shared file
- **WHEN** another change adds 20 lines to a file where this change adds 490
- **THEN** the agent rejects the mixed comparison until the 20 lines are in the baseline or outside the submitted patch

#### Scenario: Several requests and commits
- **WHEN** 250 committed replacements and 250 additions including staged, unstaged and new files survive alongside 2,000 deletions and regenerated output
- **THEN** both entry points report 500 lines and require a size rationale

#### Scenario: A change exceeds its estimate
- **WHEN** a bug fix estimated at 290 lines reaches 350 without justification or grows to 501 despite a rationale
- **THEN** both reviews require a rationale at 350 and reject 501 even with a rationale. Simplify first and split only if still oversized.

#### Scenario: An oversized refactor
- **WHEN** a proposal declares a 501-line behavior-preserving refactor
- **THEN** automatic and manual review both report 501 without checking consent or blocking on size
- **AND** the agent proceeds only if it verifies explicit user approval before work began. Otherwise it splits the refactor.
