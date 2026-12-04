# Spec Delta

## ADDED Requirements

### Requirement: A logical backup is verified on the major it was taken from

A verification of a logical PostgreSQL backup SHALL restore it on the PostgreSQL major the backup was taken from, not on the major currently recorded for its database. A TimescaleDB backup SHALL use the image of its extension version for that major. This SHALL hold for scheduled, after-backup and manual verifications. Every completed logical backup has the version it was taken from, as the `database-version-support` spec states, so a verification always has a major to restore on.

#### Scenario: An earlier backup after an upgrade

- **WHEN** a backup was taken while the database ran PostgreSQL 18, the database now runs PostgreSQL 19, and a member starts a manual verification of that backup
- **THEN** the agent restores the backup on the PostgreSQL 18 minor its release names

#### Scenario: A newer backup after a downgrade

- **WHEN** a backup was taken while the database ran PostgreSQL 19, the database was then downgraded to 18, and the backup is verified
- **THEN** the claimed assignment names major 19, and the agent restores the backup on the PostgreSQL 19 minor its release names

#### Scenario: A TimescaleDB backup after an upgrade

- **WHEN** a TimescaleDB backup was taken while the database ran PostgreSQL 16 with a TimescaleDB version that has no build for PostgreSQL 17, the database now runs PostgreSQL 17, and the backup is verified
- **THEN** the agent requests the image of the backup's TimescaleDB version for PostgreSQL 16
