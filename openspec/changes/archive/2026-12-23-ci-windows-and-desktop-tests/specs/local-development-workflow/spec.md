# Spec Delta

## REMOVED Requirements

### Requirement: Native test data isolation

**Reason**: Databasus Desktop targets a single Windows user, so the separate elevated Windows second-user NTFS check (`TestPrivateFileAccess`, `reader_supervisor_windows_test.go`, and `DATABASUS_READER_REPORTS`) is removed. Replaced by `Native single-user test data isolation` without host elevation.

**Migration**: Run native Windows backend tests without UAC elevation or temporary account management; profile and process-tree isolation remain covered by `Native single-user test data isolation`.

## ADDED Requirements

### Requirement: Native single-user test data isolation

Desktop startup checks in local runs SHALL use a separate profile and local cluster per independent scenario. Each run SHALL preserve user and neighboring run data, protect temporary secrets and omit them from reports, without the test runner requesting host elevation or creating temporary local Windows accounts.

#### Scenario: Both profile selection methods

- **WHEN** tests start Desktop with no arguments and with an explicit profile while the parent environment sets Docker mode
- **THEN** both processes use their prepared settings, data and keys
- **AND** the user's real profile stays intact

#### Scenario: Interrupted client operation

- **WHEN** a developer interrupts a Windows run after a client and its descendant start
- **THEN** the entire process tree stops and the run removes its temporary profiles and containers
- **AND** a concurrent direct test and shared test PostgreSQL server keep running
