# Spec Delta

## ADDED Requirements

### Requirement: Reports identify the running installation type

Each report SHALL include the same `installationType` as the running API. The formats of `os` and `arch`, existing fields, selection rules, array limits and reporting schedule SHALL remain unchanged. Reporting runs independently of user sessions.

#### Scenario: Server without an open interface

- **WHEN** a report is due on Linux amd64 with the updated Helm chart setting `DATABASUS_INSTALLATION_METHOD=helm` and nobody has signed in
- **THEN** the receiver gets `installationType=server-x64-helm`, `os=linux` and `arch=amd64`

#### Scenario: Deployment method changes

- **WHEN** the same image and volume with a saved identity move from Compose to the updated Helm chart
- **THEN** the next report reflects the new method and retains the instance ID and installation date

### Requirement: Each active database reports its selected storage types

Each database entry SHALL include `storageTypes`, a sorted array using the codes from `storages`. Each selected storage, including the primary, contributes one entry. The report SHALL preserve duplicates and omit a separate count. Current logical and physical backup settings determine the selection regardless of schedule, copy history or delivery outcome.

#### Scenario: Each database has its own selection

- **WHEN** an active logical database selects S3 and local storage with scheduling off and an active physical database selects NAS and FTP with the latest FTP delivery failing
- **THEN** their entries contain `storageTypes=["LOCAL","S3"]` and `storageTypes=["FTP","NAS"]` respectively
- **AND** reordering either selection leaves both arrays unchanged

#### Scenario: Two storages of the same type

- **WHEN** an active database selects two distinct S3 storages
- **THEN** its entry contains `storageTypes=["S3","S3"]`

#### Scenario: Missing configuration or empty selection

- **WHEN** three available databases have no saved configuration, an empty selection and only local storage respectively
- **THEN** their entries contain `storageTypes=[]`, `storageTypes=[]` and `storageTypes=["LOCAL"]`
- **AND** the empty arrays appear explicitly in JSON and never as `null`

#### Scenario: Assignments change

- **WHEN** an active database replaces local storage with SFTP while keeping S3 and a health check marks a second database with three destinations unavailable
- **THEN** the next report contains `storageTypes=["S3","SFTP"]` for the first database even if older copies remain and omits the second database

#### Scenario: Independent collection limits

- **GIVEN** 200 logical PostgreSQL databases precede one SQLite database among 201 active databases ordered by name and ID
- **WHEN** the instance has 201 local storages and one S3 storage and every database selects only S3
- **THEN** the report contains 200 `POSTGRES_LOGICAL` entries with `storageTypes=["S3"]` and no `SQLITE` entry
- **AND** the sorted instance array `storages` contains the first 200 `LOCAL` values

### Requirement: Reports indicate whether Databasus backups are enabled

Every report SHALL include the instance boolean `isInstanceBackupEnabled`. It is true when automatic selection is on or the manual selection contains at least one storage. Otherwise it is explicitly false. Delivery outcomes have no effect. The report SHALL omit the selection mode, count and list of Databasus backup destinations.

#### Scenario: Automatic selection

- **WHEN** automatic selection is on, even with no storages or all storages excluded
- **THEN** the report contains `isInstanceBackupEnabled=true`

#### Scenario: Manual selection

- **WHEN** automatic selection is off and one or more storages are selected manually
- **THEN** the report contains `isInstanceBackupEnabled=true` even after failed delivery

#### Scenario: Databasus backups disabled

- **WHEN** automatic selection is off and the manual list is empty
- **THEN** the report contains `isInstanceBackupEnabled=false` even if database destinations and older Databasus backups remain

#### Scenario: Settings change between reports

- **WHEN** the root admin switches from automatic selection to one manual destination and later clears the list
- **THEN** the first report after the switch retains `true` and the first after clearing contains `false`

### Requirement: Read failures prevent delivery of the current report

If collection cannot read assignments, resolve every assigned type or determine whether Databasus backups are enabled, it SHALL fail the attempt without an HTTP request and retry with the existing backoff. A failed read cannot stand in for an empty selection or a disabled setting.

#### Scenario: Assignments or backup settings temporarily unavailable

- **GIVEN** an active database selects local storage and S3 and Databasus backups have one manual destination
- **WHEN** the first attempt fails to read assignments, storage types, automatic mode or manual selection
- **THEN** no partial report reaches the receiver and the next attempt is due in one minute
- **WHEN** that retry also fails
- **THEN** no request is sent and the delay increases to two minutes
- **WHEN** access returns, SFTP is added and the retry becomes due
- **THEN** the receiver gets one fresh report with `storageTypes=["LOCAL","S3","SFTP"]` and `isInstanceBackupEnabled=true` and success restores the regular schedule

### Requirement: Reports indicate system mail configuration

The report SHALL include the boolean `isEmailConfigured` from instance settings independently of email notifiers. Collection SHALL neither connect to SMTP nor send test mail.

#### Scenario: No system mail server

- **WHEN** system SMTP is unconfigured, with or without an `EMAIL` notifier
- **THEN** the report explicitly includes `isEmailConfigured=false`

#### Scenario: System mail configured

- **WHEN** system SMTP is configured, with or without an email notifier
- **THEN** the report contains `isEmailConfigured=true` regardless of server availability

### Requirement: Report extensions respect opt-out and privacy

With reporting disabled the application SHALL NOT collect report data, access the identity or send a request. With reporting enabled the additions SHALL be limited to a validated installation type, two flags and storage type codes per database. New identifiers, connection details and session data are prohibited.

#### Scenario: Operator opts out

- **WHEN** reporting is disabled on the server or Desktop and a report becomes due
- **THEN** the application skips collection, identity reads and creation, and delivery
- **AND** the interface still receives the installation type

#### Scenario: Secrets and identifiers remain private

- **WHEN** settings include addresses, paths, passwords, names and identifiers for users, databases and storages
- **THEN** the report excludes those values, SMTP details, session tokens and error messages
