# Spec Delta

## MODIFIED Requirements

### Requirement: An encrypted backup is unreadable without the instance's master key

When a backup config has encryption turned on, Databasus SHALL encrypt every backup file before the first byte leaves for the storage. The key of each file SHALL be derived from the instance's master key, the file's own backup ID and a random salt stored with the backup, so no two files share a key. The stored file SHALL NOT contain any part of the dumped data in clear text. Only the instance holding the master key SHALL be able to decrypt the file. Decryption SHALL reproduce the exact bytes supplied to encryption.

#### Scenario: The stored file hides the data

- **WHEN** the dump of a database contains the text `encryption-marker-7f3a`, and it is backed up with encryption turned on
- **THEN** the backup file in the storage does not contain `encryption-marker-7f3a`
- **AND** decryption and any decompression recover the complete original dump, marker included
- **AND** the restore tool receives that dump unchanged except for the recognized MariaDB statements defined by the `restores` requirement "MariaDB restores tolerate missing note verbosity support"

#### Scenario: An encrypted MariaDB dump contains both note verbosity statements

- **WHEN** a member restores an encrypted MariaDB backup with both recognized statements and a row containing `encryption-marker-7f3a`
- **THEN** decryption recovers the original compressed bytes and decompression recovers both statements and the row
- **AND** only after decompression does Databasus omit the two statements, preserving their line endings and every other byte sent to the restore tool, including the marker

#### Scenario: Two backups of the same data

- **WHEN** the same unchanged dump is backed up twice with encryption turned on
- **THEN** the two stored files differ, and so do the salts in their headers
