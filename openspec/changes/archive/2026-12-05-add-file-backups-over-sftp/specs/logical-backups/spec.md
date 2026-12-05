# Spec Delta

## MODIFIED Requirements

### Requirement: A logical backup download announces its exact file length

A successful logical backup file download SHALL include `Content-Length` equal to the byte count of the complete downloaded file. For every engine except SQLite, the length SHALL describe the decrypted file in its existing compression format, including when the backup is encrypted in storage. A backup of a SQLite database SHALL download decrypted and decompressed, as a ready database file with the `.db` extension, and its length SHALL equal the size of that file recorded at backup time. A backup of a Files database SHALL download decrypted, as the gzip-compressed tar archive with the `.tar.gz` extension that it was stored as. The server SHALL begin streaming without first reading the complete file into memory or staging another copy. The announced length SHALL be exact rather than an estimate rounded to megabytes.

#### Scenario: Unencrypted backup download

- **WHEN** a client downloads a completed logical backup of an engine other than SQLite stored without encryption
- **THEN** `Content-Length` equals the number of file bytes the response delivers
- **AND** the file retains its existing compression format and download name

#### Scenario: Encrypted backup download

- **WHEN** a client downloads a completed logical backup encrypted in storage
- **THEN** the delivered file is decrypted and `Content-Length` equals its byte count
- **AND** encryption overhead in storage is not included in the announced length

#### Scenario: Download size is not a whole megabyte

- **WHEN** a client downloads a completed logical backup whose file size is not an exact multiple of a megabyte
- **THEN** `Content-Length` equals the exact delivered byte count without rounding to a whole megabyte

#### Scenario: Client accepts gzip

- **WHEN** a client downloads a completed logical backup with `Accept-Encoding: gzip`
- **THEN** the response has no `Content-Encoding` header and its `Content-Length` equals the delivered file byte count

#### Scenario: Stored file is truncated

- **WHEN** a completed logical backup's stored file has been truncated and a client downloads it
- **THEN** the announced length remains the complete backup's recorded byte count, allowing the client to detect the incomplete response
- **AND** the download does not change the backup's stored completed status

#### Scenario: SQLite backup download

- **WHEN** a client downloads a completed backup of a SQLite database, stored with or without encryption
- **THEN** the downloaded file is a SQLite database with the `.db` extension, which SQLite opens without decompressing or decrypting it
- **AND** `Content-Length` equals the size of that database in bytes, recorded at backup time

#### Scenario: File backup download

- **WHEN** a client downloads a completed backup of a Files database, stored with encryption
- **THEN** the downloaded file has the `.tar.gz` extension, and `tar -xzf` extracts it without decrypting it first
- **AND** `Content-Length` equals the byte count of that archive, and the response has no `Content-Encoding` header

## ADDED Requirements

### Requirement: The backup list calls a file backup's raw size its raw size

A Files backup records the bytes of the archived files rather than a database size. The backup list SHALL label that second size as the raw size, and the size column's tooltip SHALL explain that it is the size of the files before compression. Other engines SHALL keep the database size label.

#### Scenario: A completed Files backup in the list

- **WHEN** the list shows a completed backup of a Files database that archived 40 MB of files
- **THEN** the second line of its size reads `40 MB raw` in English, and the list does not call it a database size

### Requirement: Sizes of 100 or more in their unit have no fraction

Every size the interface formats in bytes, kilobytes, megabytes, gigabytes or terabytes SHALL show a value of 100 or more in its unit as a whole number, because a fraction there only adds length. A smaller value SHALL keep its fraction. This covers the logical and physical backup lists, the file scan, WAL monitoring, instance backups, the recovery archive picker and the verification agents. Totals keep their own rounding from `backup-usage`.

#### Scenario: A backup of about 100 MB

- **WHEN** a backup file is 100.81 MB and its raw size is 100.8 MB
- **THEN** the list shows `101 MB` and `101 MB raw`

#### Scenario: A large backup in gigabytes

- **WHEN** a backup file is 150.4 GB
- **THEN** the list shows `150 GB`

#### Scenario: A size below 100

- **WHEN** a size is 99.5 MB
- **THEN** it is shown as `99.5 MB`
