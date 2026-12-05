# file-backups Specification

## Purpose
Describes Files databases, which Databasus backs up by reading files and directories from the user's server over SFTP: their settings and connection test, paths and exclusion patterns, the archive a backup produces, unreadable and changing files, read-only access to the server and the healthcheck.

## Requirements

### Requirement: A Files database reaches its server over SFTP

The settings of a Files database SHALL consist of an SSH host, a port, a user name, a sign-in method (a password, or a private key with an optional passphrase), one to 50 paths and up to 100 exclusion patterns. The SSH connection SHALL have no disabled state. A missing host or no paths SHALL get `400` with `code` `invalid_request` naming the field, without connecting anywhere. The `secret-handling` spec decides when the sign-in secret is required.

#### Scenario: Creation without paths

- **WHEN** a member creates a Files database with an SSH host, a user and a password, and an empty list of paths
- **THEN** the response is `400` with `code` `invalid_request` and an error on the paths field, the database is not created, and no SSH connection is opened

#### Scenario: Sign-in with a private key and a passphrase

- **WHEN** a member tests Files settings with a private key protected by a passphrase and the correct passphrase
- **THEN** the test signs in to the server with the key and reports a successful connection

#### Scenario: An account restricted to SFTP

- **WHEN** the SSH user may only use SFTP, has no shell and sees a chroot directory as its root, and a member gives paths as that user sees them
- **THEN** the connection test passes, and the backup contains the files under those paths

### Requirement: Settings outside their limits are refused

More than 50 paths, more than 100 exclusion patterns, a missing user name or a port outside 1–65535 SHALL get `400` with `code` `invalid_request` and an error that names the field, without connecting anywhere.

#### Scenario: Too many paths

- **WHEN** a member creates a Files database with 51 paths
- **THEN** the response is `400` with `code` `invalid_request` and an error on the paths field, the database is not created, and no SSH connection is opened

#### Scenario: Too many exclusion patterns

- **WHEN** a member creates a Files database with 101 exclusion patterns
- **THEN** the response is `400` with `code` `invalid_request` and an error on the exclusion patterns field

#### Scenario: A port out of range

- **WHEN** a member creates a Files database with the SSH port 70000
- **THEN** the response is `400` with `code` `invalid_request` and an error on the port field

### Requirement: Each path is an absolute, distinct location

Every path SHALL start with `/`, SHALL contain no empty, `.` or `..` segment, no trailing `/` except the path `/` itself and no control character, and SHALL be at most 4096 bytes long. No path SHALL repeat another or lie inside another listed path. A path that breaks one of these rules SHALL get `400` with `code` `invalid_request` and an error that names the path, without connecting anywhere.

#### Scenario: A relative path

- **WHEN** a member creates a Files database with the path `srv/app`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names `srv/app`, and no SSH connection is opened

#### Scenario: A path inside another path

- **WHEN** a member creates a Files database with the paths `/srv/app` and `/srv/app/uploads`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names `/srv/app/uploads`

#### Scenario: A path with a parent segment

- **WHEN** a member creates a Files database with the path `/srv/app/../etc`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names that path

#### Scenario: A path with spaces and quotes

- **WHEN** the files lie in the directory `/srv/my app/'data'`, and a member gives that path
- **THEN** the connection test and the backup work with that directory

### Requirement: Databasus decides by itself whether a path is a file or a directory

A backup SHALL archive a regular file at a listed path as that one file, and a directory with everything inside it, without the user saying which one it is. A listed symbolic link SHALL be followed, and its target archived under the listed path. A listed path that is, or leads to, a socket, a FIFO or a device file SHALL fail the connection test with the class `FILE_NOT_READABLE` and SHALL fail a backup, each time naming the path.

#### Scenario: A file and a directory in one database

- **WHEN** a Files database lists the file `/etc/nginx/nginx.conf` and the directory `/srv/app/uploads`, and a backup runs
- **THEN** the archive contains `etc/nginx/nginx.conf` and every file and subdirectory of `srv/app/uploads`

#### Scenario: A listed path that is a FIFO

- **WHEN** a member tests Files settings whose only path is a FIFO
- **THEN** the test reports a failure with the class `FILE_NOT_READABLE`, its error text names the path, and the test does not wait on the FIFO

#### Scenario: A listed path that is a symbolic link

- **WHEN** the listed path `/opt/app/data` is a symbolic link to `/mnt/disk/data`, and a backup runs
- **THEN** the archive contains the files of `/mnt/disk/data` under `opt/app/data`

### Requirement: Exclusion patterns leave out matching entries inside the paths

A pattern without `/` SHALL match the name of a file or directory at any depth. A pattern that starts with `/` SHALL match the whole absolute path. In both, `*` SHALL match any characters within one name and `?` one character; `**` in a whole-path pattern SHALL match any number of segments. Matching SHALL be case-sensitive. An excluded directory SHALL be left out with everything inside it. A pattern SHALL NOT exclude a listed path itself.

#### Scenario: A name pattern

- **WHEN** a Files database lists `/srv/app` with the exclusion patterns `node_modules` and `*.log`, and a backup runs
- **THEN** the archive contains no `node_modules` directory at any depth, nothing inside one, and no file whose name ends with `.log`

#### Scenario: A whole-path pattern

- **WHEN** a Files database lists `/srv` with the exclusion pattern `/srv/*/cache`, and a backup runs
- **THEN** the archive contains neither `srv/app/cache` nor `srv/web/cache` nor anything inside them, and still contains `srv/app/data/cache`

#### Scenario: Any number of segments

- **WHEN** a Files database lists `/srv` with the exclusion pattern `/srv/**/tmp`, and a backup runs
- **THEN** the archive contains neither `srv/tmp` nor `srv/app/a/b/tmp` nor anything inside them

#### Scenario: A pattern that matches a listed path

- **WHEN** a Files database lists `/var/log/app` with the exclusion pattern `app`, and a backup runs
- **THEN** the archive contains the files of `/var/log/app`, and a directory named `app` deeper inside it is left out

### Requirement: Invalid exclusion patterns are refused

An exclusion pattern SHALL be refused with `400` with `code` `invalid_request` and an error that names the pattern, without connecting anywhere, when it is empty, contains a control character, is longer than 1024 bytes, contains `[` or `\`, contains `/` without starting with it, or uses `**` as anything but a whole segment of a whole-path pattern. The same pattern listed twice SHALL also be refused.

#### Scenario: A relative pattern with a slash

- **WHEN** a member creates a Files database with the exclusion pattern `app/cache`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names `app/cache`, and no SSH connection is opened

#### Scenario: A misplaced double star

- **WHEN** a member creates a Files database with the exclusion pattern `/srv/**cache`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names that pattern

### Requirement: A Files connection test names the step that failed

A test of a Files database SHALL go through these steps in order: the SSH sign-in; the start of SFTP; for each path, its existence and the right to read it, which for a directory means the right to list it. The test SHALL NOT read the content below a directory. A failed test SHALL report the class of the step that failed and the error text, which for a path step SHALL contain the path.

#### Scenario: The server refuses the password

- **WHEN** a member tests Files settings with a wrong password
- **THEN** the test reports a failure with the class `BAD_CREDENTIALS`

#### Scenario: SFTP is switched off on the server

- **WHEN** the SSH sign-in succeeds, but the server does not offer the SFTP subsystem
- **THEN** the test reports a failure with the class `SFTP_UNAVAILABLE`

#### Scenario: A path does not exist

- **WHEN** a member tests Files settings with the paths `/etc/nginx` and `/srv/missing`, and the server has no `/srv/missing`
- **THEN** the test reports a failure with the class `FILE_NOT_FOUND`, and the error text contains `/srv/missing`

#### Scenario: A directory the user cannot list

- **WHEN** a listed directory exists, but the SSH user has no right to read it
- **THEN** the test reports a failure with the class `FILE_NOT_READABLE`, and the error text contains the path

#### Scenario: An unreadable file deep inside a directory

- **WHEN** a listed directory can be listed, but a file three levels below it cannot be read by the SSH user
- **THEN** the connection test passes, and the backup reports that file as the requirement "A file that cannot be read fails the backup" states

### Requirement: Databasus only reads on the user's server

Databasus SHALL reach a Files server only through SFTP requests that read. It SHALL NOT run a command on the server, and SHALL NOT create, change, rename or delete a file or directory there, during a test, a scan, a backup or a healthcheck. Paths and patterns SHALL reach the server only as values of those requests. Databasus SHALL NOT raise the privileges of the SSH user. This is a security rule.

#### Scenario: A path that tries to run a command

- **WHEN** a member tests Files settings with the path `/srv/app; touch /tmp/pwned`
- **THEN** the test looks for a file with that whole name and reports a failure with the class `FILE_NOT_FOUND`, and the file `/tmp/pwned` does not appear on the server

#### Scenario: Nothing changes on the server after a backup

- **WHEN** a backup of a Files database has finished
- **THEN** the SSH user's home directory and every file and directory under the listed paths have the same names, content, modes and modification times as before the backup, and no new file appears in any directory the SSH user can write to

### Requirement: A symbolic link inside a path is stored as a link

A symbolic link found below a listed directory SHALL be stored in the archive as a link with its target text, and SHALL NOT be followed, whether its target is a file, a directory, outside every listed path, or missing. The archive SHALL hold no content from outside the listed paths, except the targets of listed paths that are links. This is a security rule.

#### Scenario: A link to a secret outside the paths

- **WHEN** a listed directory holds a symbolic link `secret` to `/etc/shadow`, and a backup runs
- **THEN** the archive holds `secret` as a symbolic link to `/etc/shadow`, and does not hold the content of `/etc/shadow`

#### Scenario: A broken link

- **WHEN** a listed directory holds a symbolic link whose target does not exist, and a backup runs
- **THEN** the backup completes, and the archive holds that link with its target text

### Requirement: A file backup is one tar archive compressed with gzip

A file backup SHALL be one tar archive compressed with gzip that GNU `tar` and `bsdtar` extract. An entry SHALL be named by its absolute path without the leading `/`. Directories, empty ones included, regular files and symbolic links SHALL keep their mode bits, numeric owner and group and modification time. Names in UTF-8 and paths longer than 255 bytes SHALL be kept exactly.

#### Scenario: Extraction restores the tree

- **WHEN** a backup of `/srv/app` is downloaded and extracted as root with `tar -xzf` into an empty directory
- **THEN** the extracted `srv/app` has the same files, content, empty directories, symbolic links, modes, numeric owners and modification times as `/srv/app` on the server had

#### Scenario: bsdtar extracts the same tree

- **WHEN** a backup of `/srv/app` is extracted once with GNU `tar` and once with `bsdtar`
- **THEN** both extracted trees have the same files, content, symbolic links, modes and modification times

#### Scenario: A name in Cyrillic and a long path

- **WHEN** a listed directory holds the file `отчёт.txt` and a file whose path is 300 bytes long, and a backup runs
- **THEN** the extracted archive holds both files with exactly those names

### Requirement: Special files and system directories are skipped

Sockets, FIFOs and device files found below a listed path SHALL be skipped without failing the backup, because they hold no data to archive, and a FIFO SHALL never be read. The directories `/proc`, `/sys`, `/dev` and `/run` SHALL be skipped with everything in them, and a listed path equal to one of them or inside one SHALL get `400` with `code` `invalid_request`.

#### Scenario: A socket in a directory

- **WHEN** a listed directory holds a Unix socket and a FIFO that no process writes to, and a backup runs
- **THEN** the backup completes without waiting on the FIFO, and the archive holds neither of them

#### Scenario: The whole file system

- **WHEN** a Files database lists `/` and excludes `/var`, `/usr` and `/home`, and a backup runs
- **THEN** the archive holds nothing from `/proc`, `/sys`, `/dev` and `/run`

#### Scenario: A path inside a system directory

- **WHEN** a member creates a Files database with the path `/proc/1`
- **THEN** the response is `400` with `code` `invalid_request` and an error that names `/proc/1`

### Requirement: A file that cannot be read fails the backup

When the SSH user cannot read a listed path or a file below it, or cannot list such a directory, the backup SHALL go on through the remaining paths and then end as `FAILED`. Its fail message SHALL name the number of such entries and at most 20 of their paths, and its file SHALL be deleted the way the file of any failed backup is deleted. A file or directory that disappears between being listed and being read SHALL be left out without failing the backup.

#### Scenario: Two unreadable files

- **WHEN** a listed directory holds the files `/srv/app/a.key` and `/srv/app/b.key`, which the SSH user cannot read, and a backup runs
- **THEN** the backup is recorded as `FAILED`, its fail message contains `2`, `/srv/app/a.key` and `/srv/app/b.key`, and its file is deleted from the storage

#### Scenario: Many unreadable files

- **WHEN** a listed directory holds 50 files that the SSH user cannot read, and a backup runs
- **THEN** the backup is recorded as `FAILED`, and its fail message contains `50` and exactly 20 of those paths

#### Scenario: A listed path became unreadable

- **WHEN** the listed directory `/srv/secrets` exists, but the SSH user lost the right to read it after the connection test, and a backup of it and `/srv/app` runs
- **THEN** the backup archives `/srv/app`, is recorded as `FAILED`, and its fail message contains `1` and `/srv/secrets`

#### Scenario: A temporary file disappears

- **WHEN** an application deletes a file of a listed directory after the backup listed that directory and before it read the file
- **THEN** the backup completes, and the archive does not hold that file

#### Scenario: A listed path is gone

- **WHEN** a listed path no longer exists when a backup starts
- **THEN** the backup is recorded as `FAILED`, and its fail message contains that path

### Requirement: A file that changes during the backup is archived as it was opened, or fails it

A file SHALL be archived with the size it had when the backup opened it. A file that grew while it was read SHALL be archived with its first bytes up to that size. A file that became shorter before the backup read that size SHALL stop the backup at once and fail it, and the fail message SHALL name the file. The archive SHALL NOT hold bytes that were not in the file.

#### Scenario: A log grows during the backup

- **WHEN** an application appends to a file of a listed directory while the backup reads it
- **THEN** the backup completes, and the archived file equals the first bytes of the file up to its size when the backup opened it

#### Scenario: A log is truncated during the backup

- **WHEN** an application truncates a file of a listed directory to zero bytes while the backup reads it
- **THEN** the backup is recorded as `FAILED`, and its fail message contains the path of that file

### Requirement: An incomplete archive never becomes a successful backup

A file backup SHALL end as `COMPLETED` only when every entry below every listed path was archived or left out by a rule of this spec, and the archive was written to its end. A lost connection or an SFTP error SHALL end the backup as `FAILED` with a reason, and its file SHALL be deleted. A completed backup SHALL record as its raw size the sum of the sizes of the archived files.

#### Scenario: A lost connection

- **WHEN** the network between Databasus and the server disappears in the middle of a backup
- **THEN** the backup is recorded as `FAILED` with a reason that names the lost connection, and the next backup starts under the config's retry rules

#### Scenario: The raw size

- **WHEN** a backup archives two files of 3 MB and 5 MB and completes
- **THEN** the backup's raw size is 8 MB

### Requirement: A Files healthcheck only checks that the paths exist

The healthcheck of a Files database SHALL record an attempt with the result `AVAILABLE` when the SSH sign-in succeeded, SFTP started and every listed path exists, and with the result `UNAVAILABLE` otherwise. It SHALL NOT read the content of a file or list a directory.

#### Scenario: A listed directory was deleted

- **WHEN** one of the listed directories was deleted from the server, and a healthcheck runs
- **THEN** the attempt is recorded with the result `UNAVAILABLE`

#### Scenario: All paths exist

- **WHEN** the server accepts the sign-in and every listed path exists, and a healthcheck runs
- **THEN** the attempt is recorded with the result `AVAILABLE`

### Requirement: A file scan counts what a backup would hold

Starting a scan with Files settings SHALL answer `202` with the scan in `RUNNING`. The scan SHALL walk the paths with the exclusion and skip rules of a backup and SHALL NOT read file content. Reading it SHALL return the files, directories and bytes a backup would hold, the same totals before exclusions, the elapsed time and the directory being read. The counters SHALL grow while it runs. It SHALL end `COMPLETED`, `FAILED` with a reason, or `CANCELED`.

#### Scenario: A finished scan

- **WHEN** the listed directory `/srv/app` holds 10 files of 1 MB and a `node_modules` directory with 90 files of 1 MB, the exclusion pattern is `node_modules`, and a scan runs to its end
- **THEN** the scan is `COMPLETED` with 10 files, 1 directory and 10 MB to back up, out of 100 files, 2 directories and 100 MB under the paths

#### Scenario: Progress while running

- **WHEN** a scan of a large tree is read twice, one second apart, while it runs
- **THEN** both answers are `RUNNING`, the second has counters no smaller than the first, and each names the directory being read

#### Scenario: Settings of another type

- **WHEN** a member starts a scan with MySQL settings
- **THEN** the response is `400` with `code` `invalid_request`, and no connection is opened

### Requirement: A file scan fails where a backup would stop

A scan SHALL end `FAILED` with a reason when the server cannot be reached or refuses the sign-in, when the connection is lost, and when a listed path is missing or is, or leads to, a socket, a FIFO or a device file; the reason SHALL name that path. An unreadable entry SHALL NOT fail the scan; it SHALL be reported as the requirement "A file scan finds unreadable and skipped entries before a backup does" states.

#### Scenario: A server that cannot be reached

- **WHEN** a member starts a scan, and the SSH server refuses the connection
- **THEN** the scan ends `FAILED` with a reason that names the refused connection

#### Scenario: A missing listed path

- **WHEN** a scan runs with the paths `/srv/app` and `/srv/missing`, and the server has no `/srv/missing`
- **THEN** the scan ends `FAILED` with a reason that names `/srv/missing`

### Requirement: A file scan shows what each exclusion pattern leaves out

A scan SHALL report, for each exclusion pattern in the given order, the files, directories and bytes it left out, zero included. An entry that several patterns match SHALL count for the first of them. Everything inside an excluded directory SHALL count for the pattern that excluded the directory. A directory below an excluded one that cannot be listed SHALL count once for that pattern, its content SHALL add nothing to the sums, and it SHALL NOT be reported as unreadable.

#### Scenario: A pattern that matches nothing

- **WHEN** a scan runs with the exclusion patterns `node_modules` and `.svn`, and the tree has no `.svn`
- **THEN** the scan reports the size of the `node_modules` directories for the first pattern, and zero files, directories and bytes for `.svn`

#### Scenario: Two patterns match the same directory

- **WHEN** a scan runs with the exclusion patterns `cache` and `/srv/app/cache`, and `/srv/app/cache` holds 5 MB
- **THEN** the 5 MB count for `cache`, and `/srv/app/cache` reports zero

#### Scenario: A file inside an excluded directory

- **WHEN** a scan runs with the exclusion patterns `*.log` and `/srv/app/logs`, `/srv/app/logs/a.log` is 5 MB and `/srv/app/b.log` is 1 MB
- **THEN** the 5 MB of `a.log` count for `/srv/app/logs`, because its directory is excluded first, and the 1 MB of `b.log` counts for `*.log`

### Requirement: A file scan finds unreadable and skipped entries before a backup does

A scan SHALL report the number of entries a backup would include but the SSH user cannot read or list, with at most 20 of their paths. Entries below an excluded directory SHALL NOT count. The scan SHALL check that a file opens without reading from it, and SHALL never open a socket, a FIFO or a device file. It SHALL report the numbers of skipped sockets, FIFOs and device files.

#### Scenario: Unreadable files before the first backup

- **WHEN** `/srv/app` holds `config/master.key`, which the SSH user cannot read, and a socket, and a scan runs
- **THEN** the scan is `COMPLETED`, reports one unreadable entry with the path `/srv/app/config/master.key` and one skipped socket

#### Scenario: An unreadable file inside an excluded directory

- **WHEN** `/srv/app/node_modules/x/secret` cannot be read by the SSH user, and a scan runs with the exclusion pattern `node_modules`
- **THEN** the scan reports no unreadable entry, and the size of `secret` counts for `node_modules`

### Requirement: Starting a file scan follows the rules of a connection test

Starting a scan SHALL follow the access rules of testing unsaved settings, the use of a saved database's stored secrets at its resource address included. Settings whose type offers no scan SHALL get `400` with `code` `invalid_request`. A refused start SHALL create no scan and open no connection.

#### Scenario: A viewer starts a scan

- **WHEN** a viewer of a workspace starts a scan with Files settings
- **THEN** the response is `403` with `code` `permission_denied`, and no connection is opened

#### Scenario: A scan at another address reaches nothing

- **WHEN** a member starts a scan that names a saved Files database with another SSH host and leaves out the password
- **THEN** the response is `400` with `code` `invalid_request`, no scan is created, and no connection reaches that host

### Requirement: A file scan belongs to the user who started it, in its workspace

Reading or cancelling a scan SHALL get `404` with `code` `not_found` when the caller did not start it. For its starter, the workspace of the scan SHALL then be authorized as for testing unsaved settings, so a starter who left the workspace gets `404` and one without the right to change its content gets `403`. A user SHALL have at most one running scan: starting another SHALL cancel the previous one.

#### Scenario: Another member reads the scan

- **WHEN** a member reads a scan another member of the same workspace started
- **THEN** the response is `404` with `code` `not_found`

#### Scenario: The starter left the workspace

- **WHEN** the user who started a scan is removed from its workspace and then reads the scan
- **THEN** the response is `404` with `code` `not_found`, and nothing of the scan is returned

#### Scenario: A second scan

- **WHEN** a user starts a scan while their previous scan is still running
- **THEN** the previous scan ends `CANCELED`, and the new one is `RUNNING`

### Requirement: A file scan is bounded in time

Cancelling a running scan SHALL answer `200` with the scan in `CANCELED` and close its SSH connection. Cancelling a scan that has already ended SHALL answer `200` with the scan unchanged. A scan SHALL end `FAILED` with a reason that names the limit after 30 minutes. A finished scan SHALL stay readable for 10 minutes, then reading it SHALL get `404` with `code` `not_found`. A restart of Databasus SHALL forget every scan.

#### Scenario: Cancelling a scan

- **WHEN** the user who started a running scan cancels it
- **THEN** the response is `200` with the scan in `CANCELED`, and the server has no SFTP session of that scan left

#### Scenario: Cancelling a finished scan

- **WHEN** the user who started a scan cancels it after it ended `COMPLETED`
- **THEN** the response is `200` with the scan still `COMPLETED` and its counters unchanged

#### Scenario: The time limit

- **WHEN** a scan is still running 30 minutes after it started
- **THEN** it ends `FAILED` with a reason that names the 30-minute limit, and its SSH connection is closed

#### Scenario: A finished scan expires

- **WHEN** a scan finished more than 10 minutes ago, and its user reads it
- **THEN** the response is `404` with `code` `not_found`

#### Scenario: A restart

- **WHEN** Databasus restarts, and the user reads a scan started before the restart
- **THEN** the response is `404` with `code` `not_found`
