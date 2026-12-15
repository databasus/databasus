# Spec Delta

## MODIFIED Requirements

### Requirement: A MySQL or MariaDB restore runs only the SQL of the backup file

A MySQL or MariaDB restore SHALL send the backup file's content to the target server as SQL, except for the MariaDB note settings specified below. It SHALL NOT run a command of the client tool from the file, and SHALL NOT send a file of the Databasus host to the server, whatever the file or the server asks. Content that tries either SHALL end the restore as `FAILED` with the error that rejected it. This is a security rule: whoever can write to a backup's storage can replace its file.

#### Scenario: A backup file with a shell command line

- **WHEN** a member restores a MySQL or MariaDB backup whose stored file was replaced with `\! touch /tmp/marker` followed by `SELECT 1;`
- **THEN** the restore ends as `FAILED`, its fail message reports `\!` as an unknown command, and `/tmp/marker` does not exist on the Databasus host

#### Scenario: A backup file with a long-form client command

- **WHEN** a member restores a MySQL or MariaDB backup whose stored file was replaced with `system touch /tmp/marker` followed by `SELECT 1;`
- **THEN** the restore ends as `FAILED`, its fail message holds the server's SQL syntax error, and `/tmp/marker` does not exist on the Databasus host

#### Scenario: A backup file that loads a host file

- **WHEN** a member restores a MySQL or MariaDB backup whose stored file was replaced with `LOAD DATA LOCAL INFILE '<a file on the Databasus host>' INTO TABLE <a table of the target>`, into a target server that allows local files
- **THEN** the restore ends as `FAILED`, and the target's table holds none of the host file's content

#### Scenario: A backup that Databasus wrote

- **WHEN** a member restores a completed MySQL or MariaDB backup into a reachable target of a supported version, and the backed-up database holds text with a line break, a carriage return and a backslash, a stored procedure and a trigger whose bodies contain `;`
- **THEN** the restore ends as `COMPLETED`, the target holds that text unchanged, and the procedure and the trigger work on the target

## ADDED Requirements

### Requirement: MariaDB restores tolerate missing note verbosity support

For existing and new MariaDB backups, Databasus SHALL omit each recognized `NOTE_VERBOSITY` directive independently on every target. Databasus SHALL stream SQL with bounded read-ahead and memory use independent of dump and line length. Only complete standalone statements in the header and footer forms below qualify. Databasus SHALL pass all other SQL through unchanged, including oversized or unrecognized forms, and report any resulting server error. The stored file SHALL remain unchanged.

#### Scenario: The dump tool sets note verbosity in the header

- **WHEN** the initial dump preamble contains `/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;` immediately after the session SQL mode setup, with the entire line including its terminator within the bounded header inspection range
- **THEN** the restore skips that statement and preserves the line ending

#### Scenario: The dump tool restores note verbosity in the footer

- **WHEN** the final session cleanup contains `/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;` immediately after restoring the connection collation, with that collation line and everything following it within the bounded footer inspection range
- **AND** only whitespace and an optional `-- Dump completed` comment with an optional timestamp follow the directive
- **THEN** the restore skips that statement and preserves any line ending

#### Scenario: The tool varies the formatting

- **WHEN** either qualifying statement varies only in the six-digit MariaDB guard, SQL keyword or identifier case, spaces or tabs between tokens, LF or CRLF line endings, or the absence of a final newline
- **THEN** the restore still skips that statement

#### Scenario: An unrecognized statement reaches the server

- **WHEN** the header or footer cannot be recognized in full within the corresponding range, or a directive contains an extra assignment
- **THEN** the restore passes the affected statement through unchanged
- **AND** if MariaDB 11.1.2 rejects it, the restore ends as `FAILED` with error 1193

#### Scenario: An existing backup returns to MariaDB 11.1.2

- **WHEN** a member restores a valid backup made with a newer dump client on MariaDB 11.1.2 into an empty database on the same server and both statements meet the header and footer conditions above
- **THEN** the restore ends as `COMPLETED` with the original rows and working stored routines
- **AND** the backup remains available for download with both statements intact

#### Scenario: A new backup returns to a server that supports the variable

- **WHEN** a member backs up MariaDB 11.4 and restores the backup on the same server
- **THEN** the restore ends as `COMPLETED` and the target holds the original data

#### Scenario: The dump body mentions the same setting

- **WHEN** a MariaDB backup contains the text of a guarded statement mentioning `NOTE_VERBOSITY` in a row or stored procedure
- **THEN** the restored row or procedure retains that text

#### Scenario: A binary value contains the dump tool's statements

- **WHEN** a member backs up and restores a MariaDB table whose `BLOB` contains every byte from `0x00` through `0xFF` and the literal text of both guarded `NOTE_VERBOSITY` statements
- **THEN** the restore ends as `COMPLETED` and the restored value matches the original byte for byte, including both statements
- **AND** the same result holds with backup encryption enabled or disabled

#### Scenario: Another executable comment assigns a value used in a row

- **WHEN** the body of a dump restored on 11.1.2 contains `/*M!100616 SET @NOTE_VERBOSITY_MARKER=42 */;` followed by `INSERT INTO markers (value_seen) VALUES (@NOTE_VERBOSITY_MARKER);` for an existing empty table
- **THEN** the restore ends as `COMPLETED` and the only row in `markers` has `value_seen` equal to `42`

#### Scenario: The backup has no note verbosity statements

- **WHEN** a member restores a valid MariaDB backup without these header and footer statements
- **THEN** the restore loads the original SQL unchanged and ends as `COMPLETED`

#### Scenario: A different statement fails

- **WHEN** the server rejects an SQL statement in the body of a MariaDB dump with error 1193
- **THEN** the restore ends as `FAILED` and reports the server error
