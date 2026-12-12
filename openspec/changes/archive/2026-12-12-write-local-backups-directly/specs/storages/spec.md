# Spec Delta

## MODIFIED Requirements

### Requirement: A connection test only reports its outcome

Testing a saved storage SHALL run its provider's connection check with the stored settings, and SHALL answer `200` with the outcome: connected, or not connected together with the error the storage gave. Local storage SHALL check only its destination. Other providers SHALL keep their checks, including probe writes and removal for S3 and Azure Blob. A viewer of the workspace SHALL be allowed to test a saved storage. A test SHALL change nothing in the saved storage, its secrets included. A storage recovered from a Databasus backup SHALL be tested like any other storage, and the test SHALL NOT be a precondition for using it.

#### Scenario: Test of a working storage

- **WHEN** a viewer tests a saved local storage whose destination is writable
- **THEN** the response is `200` and reports the storage as connected without changing the saved storage

#### Scenario: Test of a storage that refuses the write

- **WHEN** a member tests a saved S3 storage whose bucket does not exist
- **THEN** the response is `200` and reports the storage as not connected with an error that names the missing bucket

#### Scenario: Test of a recovered local storage

- **WHEN** an editor tests a local storage right after a Databasus recovery
- **THEN** the response reports the outcome of the ordinary check and no column of the storage changes

#### Scenario: An instance temporary folder error does not describe a local destination

- **WHEN** a member tests a saved local storage with a writable destination while the instance temporary folder is unavailable
- **THEN** the response is `200` and reports the storage as connected
