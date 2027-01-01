# anonymous-telemetry Specification

## Purpose

Defines the anonymous usage report an instance sends, the information it excludes, its persistent identity, and when reporting is enabled or retried.

## Requirements

### Requirement: Telemetry reports only anonymous usage facts

The report SHALL contain the instance identifier, application version, operating system, architecture, installation date when available, a positive user count when there are users, and arrays of active databases, storage types, notifier types and verification-agent capacities. Each array SHALL contain at most 200 entries. Storage and notifier types SHALL be sorted and SHALL preserve duplicates.

A database entry SHALL contain its engine type, version and whether an SSH tunnel is enabled. The entry of a SQLite or Files database SHALL have an empty string in `version`, and its SSH tunnel SHALL be marked as not enabled, because its SSH connection is not a tunnel. It SHALL include the physical backup mode when applicable, positive raw and compressed sizes from its latest completed logical backup or latest completed physical full backup, and its enabled verification schedule when one exists. Positive sizes SHALL be rounded up to whole megabytes; zero or unavailable sizes SHALL be omitted. Verification schedules after a backup SHALL omit the interval; interval schedules SHALL include it. Agent capacities SHALL contain CPU, memory in megabytes, disk in gigabytes and maximum concurrent jobs, without agent identity.

#### Scenario: A report describes the configured instance

- **WHEN** an instance with users, active databases, duplicate storage and notifier types, and verification agents sends a report
- **THEN** the receiver gets the facts above, including duplicate type entries and agent capacities in their declared units
- **AND** an array with more than 200 entries contributes only its first 200 entries

#### Scenario: Database sizes come from the appropriate backup

- **WHEN** a logical database has a completed logical backup and a physical database has a completed full backup
- **THEN** each reported database uses its own backup's sizes, with a positive size below one megabyte reported as one
- **AND** a database without the appropriate completed backup has no size fields

#### Scenario: A SQLite database in the report

- **WHEN** an instance with an active SQLite database that has a completed logical backup sends a report
- **THEN** the database's entry contains the SQLite type, an empty string in `version`, a disabled SSH tunnel and the sizes of its latest completed logical backup

#### Scenario: A Files database in the report

- **WHEN** an instance with an active Files database that has a completed logical backup sends a report
- **THEN** the database's entry contains the Files type, an empty string in `version`, a disabled SSH tunnel and the sizes of its latest completed logical backup

### Requirement: Telemetry excludes identifying and secret configuration

The report SHALL NOT contain account emails or names, workspace names or identifiers, database names or identifiers, connection addresses, ports, credentials, storage paths or addresses, paths to database files, paths and exclusion patterns of Files databases, notifier destinations, agent names or tokens, backup content, or error text. Its persistent instance identifier SHALL be the only identifier used to correlate installations.

#### Scenario: Configuration contains sensitive values

- **WHEN** the instance sends a report for objects whose configuration contains names, hostnames, paths, passwords and tokens
- **THEN** none of those configuration values appears in the report
- **AND** the report contains only the declared anonymous facts

#### Scenario: The path to a SQLite file

- **WHEN** an instance with a SQLite database in the file `/srv/vaultwarden/db.sqlite3` sends a report
- **THEN** neither the path nor the name of that file appears in the report

#### Scenario: The paths of a Files database

- **WHEN** an instance with a Files database that lists `/srv/vaultwarden` and excludes `/srv/vaultwarden/icon_cache` sends a report
- **THEN** neither the paths nor the pattern appears in the report

### Requirement: Only active databases contribute to telemetry

A database with an availability status SHALL be included only when that status is available. A database without an availability status SHALL be included only when it has a sufficiently recent backup. For a logical database, this means a successful backup created at or after seven days before collection. For a physical database, its recorded last backup time SHALL be later than seven days before collection. All comparisons SHALL use the same current time for the report.

#### Scenario: Availability decides inclusion

- **WHEN** two databases have availability statuses available and unavailable
- **THEN** the report includes the available database and excludes the unavailable database

#### Scenario: Backup recency decides inclusion without an availability status

- **WHEN** databases without an availability status have recent, old or no backups
- **THEN** only those meeting the seven-day rule are reported

### Requirement: An installation keeps its telemetry identity

The instance SHALL retain its existing telemetry identifier and installation date across upgrades and restarts. A missing identity SHALL be created once with a random identifier and the current UTC installation date, and its persistent file SHALL be readable and writable only by its owner. An existing identity that is unreadable, invalid or missing its identifier SHALL NOT be overwritten or replaced by a temporary identifier. Failure to read or persist identity SHALL skip reporting without preventing the application from serving requests.

#### Scenario: Restart preserves an existing installation

- **WHEN** an instance with a saved identity restarts and sends another report
- **THEN** it reports the same identifier and installation date

#### Scenario: The identity cannot be read or written

- **WHEN** the saved identity is corrupt or the instance cannot persist a new identity
- **THEN** no telemetry request is sent and the application keeps serving requests
- **AND** a corrupt existing identity remains unchanged

### Requirement: Operators can disable anonymous reporting

When `IS_DISABLE_ANONYMOUS_TELEMETRY` is enabled, the instance SHALL send no report and SHALL neither create nor read its telemetry identity. Disabling reporting SHALL NOT make instance health fail or prevent other background work.

#### Scenario: Reporting is disabled

- **WHEN** the instance starts with anonymous telemetry disabled and reporting opportunities pass
- **THEN** the receiver gets no request, no telemetry identity is created or read, and other application work continues

### Requirement: Reporting preserves warmup, daily jitter and retry backoff

An enabled instance SHALL wait at least one minute after reporting starts before its first attempt. After an HTTP success, the next report SHALL be due 24 hours after completion plus a random offset between minus and plus ten minutes. A failed attempt SHALL be retried after one minute, with the delay doubled after each consecutive failure up to 24 hours. Success SHALL reset the retry delay. Report assembly and delivery SHALL wait until due and SHALL NOT overlap another attempt. These deadlines SHALL be evaluated at reporting opportunities no more than one minute apart while the instance is running normally.

Only while reporting is enabled, the instance SHALL initialize and record the four usage flags locally as qualifying events occur, including during warmup and between attempts. These writes SHALL NOT trigger report assembly or delivery or change any deadline.

A report SHALL be an HTTP POST with JSON content and a user agent of `Databasus-Telemetry/<version>` to the configured receiver. Any 2xx status SHALL count as success; other statuses and transport failures SHALL count as failure. The HTTP send SHALL have a five-second timeout and SHALL stop when the application stops. A skipped report because identity is unavailable SHALL wait the ordinary daily interval before trying identity again, without creating a new identity.

#### Scenario: The first report waits for warmup

- **WHEN** less than one minute has elapsed since reporting started
- **THEN** no report is assembled or sent
- **AND** the first reporting opportunity at or after that minute attempts delivery

#### Scenario: Failures increase the retry delay and success resets it

- **WHEN** consecutive attempts fail and a later attempt receives a 2xx response
- **THEN** retry delays grow from one minute by doubling up to 24 hours
- **AND** the successful attempt schedules the next daily report with jitter, and the next failure starts again with a one-minute retry

#### Scenario: Shutdown interrupts an in-flight send

- **WHEN** the application stops while the receiver has not answered
- **THEN** the send ends through cancellation and no further report starts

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

With reporting disabled the application SHALL NOT collect report data, read or update usage flags, access the identity or send a request. With reporting enabled the additions SHALL be limited to a validated installation type, the two existing configuration flags, storage type codes per database and the four usage flags. New identifiers, connection details, raw marker values and session data are prohibited.

#### Scenario: Operator opts out

- **WHEN** reporting is disabled on the server or Desktop and a report becomes due
- **THEN** the application skips collection, identity reads and creation, and delivery
- **AND** the interface still receives the installation type

#### Scenario: Secrets and identifiers remain private

- **WHEN** settings include addresses, paths, passwords, names and identifiers for users, databases and storages
- **THEN** the report excludes those values, SMTP details, session tokens and error messages

#### Scenario: Client supplies a marker

- **WHEN** a caller supplies `X-Databasus-Client` with any value
- **THEN** authentication, permissions, audit attribution and responses remain unchanged
- **AND** the report contains no client name, header content, token, digest or request arguments

### Requirement: Reports retain four installation-wide facts

Each daily report SHALL include `hasBeenInstalledByAi`, `hasIssuedApiToken`, `hasApiTokenBeenUsedByAi` and `hasApiTokenBeenUsedByMcp` as explicit booleans. Each flag SHALL start false unless its condition has been observed. Once true it SHALL stay true across restarts, upgrades and deletion of tokens or accounts. Failure to record a flag SHALL NOT fail startup or the underlying action.

#### Scenario: No signals yet

- **WHEN** a new unmarked installation reports before issuing a token
- **THEN** all four fields are present and false

#### Scenario: Later activity preserves earlier observations

- **WHEN** direct AI and MCP activity occur on the same instance and the owner deletes the token and restarts the instance
- **THEN** subsequent reports retain both usage flags and the issuance flag

### Requirement: Agent instructions mark new installations and direct requests

The website and installed agent guides SHALL include `DATABASUS_INSTALLATION_SOURCE: ai` in their server Docker Compose examples and instruct agents to send `X-Databasus-Client: ai` on direct Databasus API requests, including in the examples. Only a fresh server installation with that source SHALL set `hasBeenInstalledByAi`.

#### Scenario: First installation follows either guide

- **WHEN** a new server starts with the documented source while reporting is enabled
- **THEN** it reports `hasBeenInstalledByAi=true` even after the operator removes the marker and restarts

#### Scenario: Source is supplied later

- **WHEN** an existing instance restarts or upgrades with the marker for the first time
- **THEN** `hasBeenInstalledByAi` stays false

### Requirement: Personal token issuance includes existing tokens on upgrade

Successful personal API token issuance through the UI, CLI, REST or MCP SHALL set `hasIssuedApiToken`. Only the upgrade that introduces the flags SHALL check for existing personal tokens, once and only with reporting enabled. An existing token sets only the issuance flag. The check is best effort and SHALL NOT be retried on later starts.

#### Scenario: Upgrade with an existing token

- **WHEN** the feature first becomes available on a reporting instance with a personal token
- **THEN** the issuance flag starts true and the other three flags start false

#### Scenario: Short-lived console token

- **WHEN** the operator issues a token through the CLI and removes it before the next report
- **THEN** that report includes `hasIssuedApiToken=true` even if nobody used the token

### Requirement: Direct AI requests and MCP calls count independently

Only successful personal token authentication on a direct REST request with `X-Databasus-Client: ai` SHALL set `hasApiTokenBeenUsedByAi`. Only a successful MCP `api_read` or `api_write` tool result SHALL set `hasApiTokenBeenUsedByMcp`. Neither the MCP request nor its internal API call SHALL count as direct AI use.

#### Scenario: Agent authenticates directly

- **WHEN** a marked direct request authenticates with a personal token, even if authorization later denies the action
- **THEN** only the direct AI usage flag changes

#### Scenario: Client explores MCP or receives an error

- **WHEN** a client connects, lists tools, calls `search_api` or `describe_operation`, or receives a tool error
- **THEN** neither usage flag changes

#### Scenario: MCP client sends the AI header

- **WHEN** the client successfully calls `api_read` or `api_write` over MCP with the same header
- **THEN** only the MCP usage flag changes
