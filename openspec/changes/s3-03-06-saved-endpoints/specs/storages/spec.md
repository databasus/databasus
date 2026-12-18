# Spec Delta

## MODIFIED Requirements

### Requirement: An upgrade keeps every storage's secrets

Upgrading Databasus SHALL preserve every supported storage's saved secrets, including encrypted values. Storages with valid settings SHALL continue to read and write with their original credentials. An invalid S3 address SHALL remain unusable until corrected.

#### Scenario: S3 keys and SFTP key after the upgrade

- **WHEN** an instance with a valid path-style S3 endpoint, encrypted S3 keys and an encrypted SFTP private key is upgraded
- **THEN** all stored values remain unchanged
- **AND** a saved connection test with the current probe revision authenticates with the original S3 keys without re-entry
