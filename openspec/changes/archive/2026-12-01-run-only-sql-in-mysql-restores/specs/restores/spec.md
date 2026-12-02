# Spec Delta

## ADDED Requirements

### Requirement: A MySQL or MariaDB restore runs only the SQL of the backup file

A MySQL or MariaDB restore SHALL send the backup file's content to the target server as SQL. It SHALL NOT run a command of the client tool from the file, and SHALL NOT send a file of the Databasus host to the server, whatever the file or the server asks. Content that tries either SHALL end the restore as `FAILED` with the error that rejected it. This is a security rule: whoever can write to a backup's storage can replace its file.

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
