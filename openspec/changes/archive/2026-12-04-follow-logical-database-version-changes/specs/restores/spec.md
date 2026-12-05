# Spec Delta

## MODIFIED Requirements

### Requirement: A failed version comparison is not reported as a too-old target

When a PostgreSQL, MySQL, MariaDB or MongoDB restore cannot compare the version the backup was taken from with the target's, starting it SHALL answer `500` with `code` `internal`, close the connection to the target and create no restore. The answer SHALL NOT say that the target's version is lower than the backup's.

#### Scenario: The recorded version of the backup's database cannot be read

- **WHEN** a member starts a restore of a PostgreSQL, MySQL, MariaDB or MongoDB backup whose own version, the one it was taken from, cannot be read, into a reachable target of that engine
- **THEN** the response is `500` with `code` `internal`, no restore is created, and the response does not say the target is too old

#### Scenario: The target is older than the backup

- **WHEN** a member starts a restore of a PostgreSQL, MySQL, MariaDB or MongoDB backup into a target of that engine that is older than the version the backup was taken from
- **THEN** the response is still `400` with `code` `invalid_request` and names both versions
