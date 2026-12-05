# Spec Delta

## MODIFIED Requirements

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
