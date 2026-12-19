# desktop-wal-recovery Specification

## Purpose

Define how Desktop starts its internal database when PostgreSQL cannot replay its write-ahead log (WAL).

## Requirements

### Requirement: Attempt one WAL reset when the internal database cannot open

On Linux, Desktop MUST first open the initialized, stopped internal cluster in single-user mode for ordinary recovery. If that open fails and the cluster is confirmed idle, Desktop MUST log the risk of data loss, force one WAL reset and start the server once if the reset succeeds. Desktop MUST exclude competing launches until the reset exits.

#### Scenario: Windows recovery
- **WHEN** Windows Desktop starts an initialized, idle cluster
- **THEN** let PostgreSQL perform ordinary recovery during server startup without a single-user probe or forced WAL reset
- **AND** if startup fails, leave settings unchanged, report the error with the database log path and do not start the backend

#### Scenario: Ordinary recovery succeeds
- **WHEN** on Linux, PostgreSQL can replay the WAL after a crash
- **THEN** preserve committed changes and start without a reset

#### Scenario: Single-user recovery was interrupted
- **WHEN** on Linux, the next launch confirms that the interrupted process exited and the cluster is idle
- **THEN** try ordinary recovery even if the interrupted process left its PID file behind

#### Scenario: A required WAL segment is missing
- **WHEN** on Linux, PostgreSQL cannot open the cluster and the reset succeeds
- **THEN** continue normal startup on the same cluster with the existing password, without a confirmation prompt or a recovery copy

#### Scenario: Recovery fails
- **WHEN** on Linux, the reset or the subsequent server start fails
- **THEN** report startup failure and stop before starting the backend
- **AND** keep the same cluster and make no further reset attempt in this launch

#### Scenario: The failure occurs outside database opening
- **WHEN** on Linux, setup fails, ownership is uncertain, the probe cannot start, is cancelled or times out, or the server cannot bind a port
- **THEN** report the failure without triggering a WAL reset

#### Scenario: The reset is still running at the deadline or on Quit
- **WHEN** on Linux, the reset has not exited within one minute or the user quits during reset
- **THEN** report uncertain completion and stop startup without killing the reset

#### Scenario: The launcher exits during reset
- **WHEN** on Linux, another launch tries to open the profile while the reset is still running
- **THEN** refuse access until the reset exits
