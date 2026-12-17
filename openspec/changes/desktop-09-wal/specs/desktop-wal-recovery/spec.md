## Purpose

Defines when Desktop can recover its own database automatically after a loss of power and how users can find the preserved copy.

## ADDED Requirements

### Requirement: Reset only after confirmed loss

Desktop MUST try ordinary startup first. Only a stopped, fully initialized private cluster with confirmed checkpoint or required REDO damage may undergo automatic write-ahead log reset.

#### Scenario: Ordinary recovery works
- **WHEN** PostgreSQL can replay its log
- **THEN** retain committed data without resetting or creating a pre-reset cluster copy

#### Scenario: The cause is uncertain
- **WHEN** the current failure and control information disagree, or setup or shutdown is uncertain
- **THEN** report failure without resetting

### Requirement: Preserve the installation before a reset

Desktop MUST save a complete, independent and private pre-reset cluster copy and a durable warning before reset. Competing launches MUST remain excluded until reset exits. Retain the pre-reset cluster copy after every attempt. Warn about loss or inconsistency with copy and log locations until acknowledged, including after failure or interruption.

#### Scenario: Preparation fails
- **WHEN** saving the copy or pending warning fails
- **THEN** preserve the original log and report the failed stage without starting a reset

#### Scenario: Confirmed damage
- **WHEN** ordinary recovery fails, damage is confirmed and preparation succeeds without cancellation
- **THEN** attempt one automatic reset and, on success, one restart unless quitting
- **AND** never reset again in that launch or repeat an unresolved attempt on a subsequent launch

#### Scenario: Failure or interruption
- **WHEN** reset or the next startup fails, times out or is interrupted
- **THEN** preserve the unacknowledged warning across launches and report the failed stage when possible
- **AND** bound the wait without killing an active reset, report uncertain completion and skip further startup on Quit
#### Scenario: An earlier Databasus recovery lost its database switch
- **WHEN** after reset the active database does not match the latest completed Databasus recovery
- **THEN** refuse access and scheduled work, preserve the pre-reset cluster copy and report the inconsistent installation
