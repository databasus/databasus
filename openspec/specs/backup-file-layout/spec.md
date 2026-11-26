# backup-file-layout Specification

## Purpose

Defines which files a database backup leaves in storage and where a restore finds the decryption parameters that the catalog of the Databasus internal database does not hold.

## Requirements

### Requirement: A backup stores only its data files in storage

A logical backup SHALL write one dump file to storage. A physical FULL or INCR SHALL write its archive and its `.manifest`. A WAL segment and a timeline history file SHALL each be written as one file. Service objects of a storage provider, such as the list of parts of a split file in S3, are outside this rule. Decryption and restore parameters SHALL be kept in the Databasus internal database or in the header of the file itself.

#### Scenario: Completed logical backup

- **WHEN** a logical backup of a database completes successfully
- **THEN** storage holds exactly one file of that backup, its dump file

#### Scenario: Completed physical FULL or INCR

- **WHEN** a physical FULL or INCR completes successfully
- **THEN** storage holds exactly two files of that backup: the archive and its `.manifest`
- **AND** a history file published during that backup, if any, is stored as one file under the name its history row records

#### Scenario: Archived WAL segment and published history

- **WHEN** a WAL segment is archived and a timeline history file is published
- **THEN** each of them is stored as exactly one file

### Requirement: Restore detects history encryption from the file header

A physical restore SHALL tell whether a timeline history file is encrypted from its first bytes: an encrypted stream starts with the signature of the Databasus encrypted format. The salt and nonce of an encrypted file SHALL come from its header, and the key SHALL be derived from the master key and the ID of the history row in the catalog.

#### Scenario: Encrypted history

- **WHEN** a user restores a physical backup whose chain crosses a promotion and whose history file is encrypted
- **THEN** the restore stream ends without an error
- **AND** the restore set contains that history file, byte for byte equal to the published source

#### Scenario: Plain history

- **WHEN** a restore reads a history file written without encryption
- **THEN** the restore stream ends without an error
- **AND** the restore set contains that history file, byte for byte equal to the published source

#### Scenario: History file shorter than a header

- **WHEN** a plain history file is shorter than 64 bytes
- **THEN** the restore stream ends without a malformed header error
- **AND** the restore set contains that history file, byte for byte equal to the published source

### Requirement: Deleting a backup leaves `.metadata` files written before the upgrade

Deleting a backup manually, by retention, together with its database or on a storage change SHALL request the deletion of its data files only: the dump file of a logical backup, the archive and `.manifest` of a physical FULL or INCR, the file of a WAL segment or history. A `.metadata` file that earlier Databasus releases wrote next to a backup file SHALL NOT be deleted and SHALL stay in storage.

#### Scenario: A backup made before the upgrade is deleted

- **WHEN** a member deletes a logical backup whose file has a `.metadata` written by an earlier release next to it in storage
- **THEN** deletion is requested for exactly one file, the file of that backup
- **AND** after the deletion pass the backup file is gone from storage and its `.metadata` remains

### Requirement: A substituted encrypted history file is refused

A restore SHALL refuse a history file that starts with the signature of the encrypted format but does not decrypt or fails authentication with the key derived from the master key and the ID of the history row. A restore SHALL NOT put the content of such a file into the restore set. The refusal SHALL end the restore stream with an error rather than skip the file.

#### Scenario: A history file is replaced with a file of another backup

- **WHEN** storage holds, in place of an encrypted history file, an encrypted file written for another catalog row, such as the history file of another backup
- **THEN** the restore stream ends with a decryption error
- **AND** the content of the substituted file does not reach the restore set
