# Spec Delta

## MODIFIED Requirements

### Requirement: A database has one backup config of its method

Every database SHALL have exactly one backup config, of the backup method its type implies: a logical config for a PostgreSQL, MySQL, MariaDB, MongoDB, SQLite or Files database, and a physical config for a physical PostgreSQL database. Both methods SHALL hold whether backups run, the storage, the encryption and the notification triggers, the backup outcomes that send a notification. A logical config SHALL also hold one schedule, a retention policy (a time period, a number of backups, or grandfather-father-son) and whether a failed backup is retried and how many times. A physical config SHALL also hold the schedule of full backups, the schedule of incremental backups, the chain and full-backup retention, and the WAL lag threshold. Saving a config of the other method SHALL get `400` with `code` `invalid_request`.

#### Scenario: A logical database is saved with a physical config

- **WHEN** a member saves a physical config for a MySQL database
- **THEN** the response is `400` with `code` `invalid_request`, and the database's config is unchanged

#### Scenario: A SQLite database's default config

- **WHEN** a member reads the config of a SQLite database whose config was never saved
- **THEN** the response is `200` with the default logical config, and nothing is stored

#### Scenario: A physical config for a SQLite database

- **WHEN** a member saves a physical config for a SQLite database
- **THEN** the response is `400` with `code` `invalid_request`, and the database's config still reads as the default logical config

#### Scenario: A Files database's default config

- **WHEN** a member reads the config of a Files database whose config was never saved
- **THEN** the response is `200` with the default logical config, and nothing is stored

#### Scenario: A physical config for a Files database

- **WHEN** a member saves a physical config for a Files database
- **THEN** the response is `400` with `code` `invalid_request`, and the database's config still reads as the default logical config
