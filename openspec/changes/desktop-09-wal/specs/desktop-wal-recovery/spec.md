## Purpose

Defines when Desktop can recover its own database automatically after a loss of power and how users can find the preserved copy.

## ADDED Requirements

### Requirement: Require an explicit WAL error from the current startup

Desktop MUST try ordinary startup first. It MAY reset the write-ahead log only for a stopped, fully initialized private cluster when that startup fails. Messages from that attempt MUST explicitly report a missing or invalid checkpoint or required REDO record to authorize a reset.

#### Scenario: Ordinary recovery works
- **WHEN** PostgreSQL can replay its log
- **THEN** retain committed data without resetting or creating a pre-reset cluster copy

#### Scenario: The current startup does not establish WAL damage
- **WHEN** the current attempt's messages cannot be isolated or contain no eligible WAL error
- **THEN** report startup failure without resetting, even if earlier entries in the same log report WAL damage

#### Scenario: Recovery would be unsafe
- **WHEN** setup or shutdown is uncertain, or the current attempt reports a permission or I/O error
- **THEN** refuse reset even if the log also reports a checkpoint or REDO error

### Requirement: Preserve the installation before a reset

Desktop MUST save a complete, independent and private pre-reset cluster copy and a durable warning before reset. Competing launches MUST remain excluded until reset exits. Retain the pre-reset cluster copy after every attempt. Warn about loss or inconsistency with copy and log locations until acknowledged, including after failure or interruption.

#### Scenario: Preparation fails
- **WHEN** saving the copy or pending warning fails
- **THEN** preserve the original log and report the failed stage without starting a reset

#### Scenario: The current startup reports WAL damage
- **WHEN** ordinary recovery fails with an eligible WAL error and preparation succeeds without cancellation
- **THEN** attempt one automatic reset and, on success, one restart unless quitting
- **AND** never reset again in that launch or repeat an unresolved attempt on a subsequent launch

#### Scenario: Resolve a reset attempt
- **WHEN** a reset attempt is pending
- **THEN** only confirmed successful application startup resolves it, even if the reset itself succeeded
- **AND** acknowledgement dismisses only the warning and never authorizes another reset

#### Scenario: Failure or interruption
- **WHEN** reset or the next startup fails, times out or is interrupted
- **THEN** preserve the unacknowledged warning across launches and report the failed stage when possible
- **AND** bound the wait without killing an active reset, report uncertain completion and skip further startup on Quit

#### Scenario: An earlier Databasus recovery lost its database switch
- **WHEN** after reset the active database does not match the latest completed Databasus recovery
- **THEN** refuse access and scheduled work, preserve the pre-reset cluster copy and report the inconsistent installation
