# backup-copies Specification

## Purpose
Describes how a database's logical backup is kept in several storages at once: how copies appear and are copied, what statuses they have, what happens when a storage is added to or removed from the list, and which copy a backup is read from.

## Requirements

### Requirement: A logical config holds an ordered list of storages

A logical config SHALL hold an ordered list of storages of the database's workspace, and the list MAY be empty. The first storage of the list SHALL be the primary storage. A storage SHALL appear in the list at most once; a duplicate SHALL get 400 with code `invalid_request`, and the config SHALL stay unchanged. Saving the list with the same storages in the same order SHALL NOT create new work.

#### Scenario: Saving three storages

- **WHEN** a member saves a logical config with storages A, B and C in that order
- **THEN** the response is 200, the config lists A, B and C in the same order, and A is the primary storage

#### Scenario: A storage is repeated

- **WHEN** a member saves a logical config that names storage A twice
- **THEN** the response is 400 with code `invalid_request`, and the config does not change

### Requirement: A backup is written to the primary storage and succeeds after that write

The dump of a logical backup SHALL be streamed to the primary storage, as before. A backup SHALL become `COMPLETED` as soon as its file is published in the primary storage, without waiting for the copies. A failed write to the primary storage SHALL fail the backup, as before; another storage of the list SHALL NOT take the primary storage's place for the write.

#### Scenario: A secondary storage is unavailable

- **WHEN** a database has storages A and B, B is unavailable, and the backup has been written to A
- **THEN** the backup is `COMPLETED`, its copy in A is stored, and its copy in B is waiting

#### Scenario: The primary storage is unavailable

- **WHEN** a database has storages A and B, and A does not accept data
- **THEN** the backup is `FAILED` with the error of storage A, and nothing is written to B

### Requirement: A completed backup is copied to every other storage of the list

When a backup becomes `COMPLETED`, a waiting copy SHALL appear for every other storage of the list. Databasus SHALL copy the file in the background from a stored copy to the target storage, without writing the backup data to its own disk. The copy SHALL hold the same bytes as the primary copy and SHALL decrypt with the same key.

#### Scenario: A copy appears in the second storage

- **WHEN** a database has storages A and B, and a backup has completed
- **THEN** the copy in B is soon stored, and the backup can be restored from B while A is unavailable

#### Scenario: An encrypted backup

- **WHEN** an encrypted backup has been copied from A to B
- **THEN** a restore from B decrypts it and restores the data

### Requirement: A failed copy is retried without limit

A failed copy attempt SHALL be retried with a growing pause until the copy is stored, its storage is removed from the list or the backup is deleted. A copy that has had a failed attempt SHALL have the status `FAILING` until a later attempt stores it, including while a retry is running. A copy without failed attempts SHALL have the status `PENDING`. A copy failure SHALL NOT change the backup's status, its primary copy or its copies in other storages.

#### Scenario: A storage is unavailable for several hours

- **WHEN** storage B is unavailable for three hours and then becomes available again
- **THEN** throughout that time, including during retries, the copy in B has the status `FAILING`, and the backup stays `COMPLETED`
- **AND** once B is back, the copy is stored without any action from the user

#### Scenario: One of two secondary storages is broken

- **WHEN** a database has storages A, B and C, and C rejects writes
- **THEN** the copy in B is stored, and the copy in C stays `FAILING`

### Requirement: A copy is stored only in a storage that is still in the list

A copy SHALL become stored only if its storage is still in the config's list and has not been removed and added again since the copying started. If the storage has been removed, the written file SHALL go to the deletion queue, and the copy SHALL NOT appear in the backup. A Databasus restart during copying SHALL return the copy to waiting, and the partly written file SHALL be deleted.

#### Scenario: The storage is removed during copying

- **WHEN** copying to B is running, and the user saves the config without B
- **THEN** the backup has no copy in B, and the file already written to B is deleted

#### Scenario: Restart during copying

- **WHEN** Databasus stops while the copy in B is being written, and starts again
- **THEN** the copy in B is waiting again, the partly written file is deleted, and the next attempt writes a new file

#### Scenario: Databasus is recovered from a snapshot taken during copying

- **WHEN** Databasus is recovered from a backup of itself taken while the copy in B was being written
- **THEN** after the recovery, the copy in B is waiting and is copied again as a new file

### Requirement: Clearing the list during copying returns the copy to waiting

If the list is cleared during copying, the copying SHALL stop, and the written file SHALL go to the deletion queue. The copy SHALL stay in the backup with the status `PENDING` and SHALL be copied again as a new file when that storage is assigned again.

#### Scenario: The list is cleared during copying

- **WHEN** copying a backup to B is running, and the user saves an empty list
- **THEN** the backup lists the copy in B as `PENDING`, and the file already written to B is deleted
- **AND** after the user assigns B again, the copy in B is stored as a new file

### Requirement: An added storage receives every existing backup

When a storage is added to the list, every `COMPLETED` backup of the database without a copy in it SHALL get a waiting copy for that storage in the same transaction as the save. Saving the list again while the storage was already in it SHALL NOT create new copies.

#### Scenario: Syncing existing backups

- **WHEN** a database has 10 completed backups in A, and the user adds B
- **THEN** all 10 backups get a waiting copy in B, and over time all of those copies are stored

#### Scenario: The storage was already in the list

- **WHEN** the user saves the config again, and B was already in the list
- **THEN** no new copies in B are created

### Requirement: A storage removed from the list loses its copies

Saving the list without a storage that was in it SHALL delete the backup copies in that storage and queue their files for deletion in one transaction with the config save. A `COMPLETED` backup left without a stored copy SHALL be removed from the backup list. A running backup SHALL NOT be removed by this rule, since its primary copy is not stored yet. If the primary storage is removed, the next storage SHALL become primary. Deletion requests SHALL address each copy's actual storage.

#### Scenario: Sync has finished

- **WHEN** every backup is stored in A and B, and the user removes B
- **THEN** the response is 200, every backup stays in the list with its copy in A, and the files in B are queued for deletion

#### Scenario: Sync has not finished

- **WHEN** two backups are stored only in B, the rest in A and B, and the user removes B
- **THEN** those two backups disappear from the list, the rest stay, and the files in B are queued for deletion

#### Scenario: The primary storage is removed

- **WHEN** the list is A, B, C, and the user saves B, C
- **THEN** the next backup is written to B, and the copies in A are deleted

### Requirement: Removing a storage does not wait for it and changes nothing when the write fails

Removing a storage from the list SHALL NOT contact the removed storage or wait for its files to be deleted. Deletion runs in the background, and its failure after commit SHALL NOT roll back or fail the save. If deleting the copy and backup records or writing the deletion obligations fails, the save SHALL get 500 with code `internal` and SHALL leave the config, backups, copies and deletion obligations unchanged.

#### Scenario: The removed storage is unavailable

- **WHEN** storage B is unavailable, and the user removes B from the list
- **THEN** the response is 200 without waiting for B, the copies in B disappear from the backups, and their files wait in the deletion queue until B becomes available

#### Scenario: The removal cannot be written

- **WHEN** removing B fails to write the obligations to delete its files
- **THEN** the response is 500 with code `internal`, the list still contains B, the backups keep their copies in B, and there are no new deletion obligations

### Requirement: Removing a storage from the list does not interrupt work that uses it

Removing a storage that holds copies SHALL get 409 with code `in_use` and SHALL change nothing while the dump of a running backup is being written to that storage or while a restore of any backup of the database is running. A running backup whose dump goes to another storage SHALL NOT block the removal. Adding storages and changing their order SHALL NOT be refused because of running work. Copying to the storage being removed SHALL NOT block the save; that copying is stopped.

#### Scenario: A restore is running

- **WHEN** a restore of the database's backup is running, and the user removes B, which holds copies
- **THEN** the response is 409 with code `in_use`, and the list does not change

#### Scenario: The dump is written to the storage being removed

- **WHEN** a backup is running with its dump written to A, and the user saves the list without A
- **THEN** the response is 409 with code `in_use`, and the list does not change

#### Scenario: Adding a storage during a backup

- **WHEN** a backup to A is running, and the user adds B
- **THEN** the response is 200, and the completed backup gets a copy in B

#### Scenario: Removing a secondary storage during a backup

- **WHEN** a backup is running with its dump written to A, and the user saves the list A without B
- **THEN** the response is 200, and the backup continues and ends `COMPLETED` in A
- **AND** this backup has no copy in B

### Requirement: Clearing the list keeps the copies until the next assignment

Saving an empty list SHALL keep every copy and backup and SHALL NOT create new deletion work. The next save of a non-empty list SHALL delete the copies in storages missing from it, following the rules for a removed storage. While the list is empty, new backups SHALL NOT start, and waiting copies SHALL NOT be copied.

#### Scenario: Clearing and assigning again

- **WHEN** a database has backups in A, the user clears the list and later assigns B
- **THEN** after the clearing the backups stay in the list; after B is assigned, their copies in A are deleted, and the backups without a copy in B disappear

### Requirement: A backup is read from its first stored copy

Restore, download and restore verification SHALL read a backup from its first stored copy in the order of the current storage list. If the storage of that copy cannot be opened, the next stored copy SHALL be used. A copy in a storage outside the list SHALL be read after the copies in the list. A backup without a stored copy SHALL NOT be available for reading.

#### Scenario: The primary storage is unavailable

- **WHEN** a backup is stored in A and B, and A is unavailable
- **THEN** the restore reads the backup from B and completes

#### Scenario: The copy is not stored yet

- **WHEN** a backup is stored only in A, its copy in B is waiting, and the user downloads the backup
- **THEN** the file is read from A

### Requirement: Deleting a backup deletes all its copies

Manual deletion and retention SHALL first satisfy `backup-deletion-protection`. Database deletion remains independent of that check. Successful removal SHALL delete the backup and its copy records and queue cleanup of their files in one transaction. It SHALL stop active copying. Any registered unfinished file SHALL remain queued until confirmed absent or cleanup is explicitly abandoned under `storage-file-cleanup`.

#### Scenario: Retention deletes a backup with three copies

- **WHEN** retention clears a backup stored in A, B and C for removal
- **THEN** the backup disappears from the list, and the files in A, B and C are queued for deletion

#### Scenario: Deletion during copying

- **WHEN** a user deletes a backup whose stored copies pass the check while another copy is being written to B
- **THEN** the response is 204, the backup disappears and copying stops
- **AND** cleanup removes the unfinished file once protection permits deletion

### Requirement: The backup list shows the copies of each backup

Each backup in the list SHALL list its copies: the storage and the status `PENDING`, `STORED` or `FAILING`. `PENDING` SHALL mean waiting or copying without failed attempts, and for the primary copy of a running backup it SHALL mean the dump is being written. A failed or canceled backup SHALL NOT list copies. A completed backup SHALL have a copy in every storage of the current list.

#### Scenario: A partly copied backup

- **WHEN** a backup is stored in A, its copy in B is waiting, and its copy in C is failing
- **THEN** the backup lists A as `STORED`, B as `PENDING` and C as `FAILING`

### Requirement: A running backup lists only its primary copy

While a backup is running, it SHALL list only its primary copy, with the status `PENDING`. Copies for the other storages of the list SHALL appear with the status `PENDING` when the backup completes.

#### Scenario: A running backup

- **WHEN** a database has the list A, B, and its backup is still writing the dump to A
- **THEN** the backup lists only the copy in A as `PENDING`
- **AND** after completion it lists A as `STORED` and B as `PENDING`

### Requirement: The config shows a sync summary for each storage

The logical config response SHALL hold, for each storage of the list, the number of completed backups with a copy in it in the statuses `STORED`, `PENDING` and `FAILING`, and the total number of the database's completed backups. On a member's request, Databasus SHALL report how many `COMPLETED` backups removing a given set of storages would delete: those whose stored copies all lie in those storages.

#### Scenario: Summary after adding a storage

- **WHEN** a database has 10 completed backups, B has been added, 4 copies are already stored, and one is failing
- **THEN** the summary for B is 4 stored, 5 waiting, 1 failing, 10 backups in total

#### Scenario: Estimating the removal of two storages

- **WHEN** the list is A, B, C, one backup is stored only in B and C, the rest are also stored in A, and a member asks for an estimate of removing B and C
- **THEN** the response is 200, and the number of backups to delete is 1

### Requirement: The state of copies reveals no secrets and follows access to the database

Copy statuses, the sync summary and the removal estimate SHALL require user authentication under `api-http-server` and the right to view the database, like reading its config and backups. A copy error SHALL NOT appear in API responses, and in the log it SHALL NOT contain storage credentials, signed URLs or headers.

#### Scenario: A member of another workspace

- **WHEN** a non-admin who is not a member of the database's workspace reads its backups or sync summary
- **THEN** the response is 404 with code `not_found`, and nothing about the copies is revealed

#### Scenario: A copy error with a signed URL

- **WHEN** a provider returns an error whose text contains a signed URL or an access key
- **THEN** neither the API response nor the log entry contains that URL or key

### Requirement: A copy is written only to a storage in the database's current list

Copying SHALL write a backup file only to a storage that is currently in the list of this database's logical config. The rules for transferring storages and databases keep such a storage in the database's workspace, so a copy SHALL NOT reach a storage of another workspace. A storage removed from the list, or left in the previous workspace after a database transfer that changes storage, SHALL NOT receive new copy files, and a write already started to it SHALL NOT be published.

#### Scenario: The storage is removed before copying starts

- **WHEN** a backup's copy in B is waiting, and the user removes B from the list
- **THEN** no new files of this backup appear in B

#### Scenario: The database is transferred with a storage change

- **WHEN** a backup's copy in B is waiting, and the database is transferred to another workspace with target storage T
- **THEN** no new copy files appear in B, which stays in the previous workspace

### Requirement: A backup row shows a dot for each storage of the list

When the list holds more than one storage, the interface SHALL show, under the status of each completed backup, one dot for each storage of the current list, in its order. A green dot SHALL mean a stored copy, a pulsing blue dot waiting or copying, and a red dot a copy failure. A dot's tooltip SHALL name the storage and the state in words, so the meaning does not rest on color alone. A backup that has not completed SHALL NOT have dots.

#### Scenario: Three storages

- **WHEN** a database has the list A, B, C, and a backup is stored in A, waiting in B and not copied to C because of an error
- **THEN** the row shows a green, a blue and a red dot, and each dot's tooltip names its storage

#### Scenario: Reduced motion

- **WHEN** reduced motion is turned on in the system, and the copy in B is waiting
- **THEN** the dot for B is blue and does not pulse

#### Scenario: The status changes without a reload

- **WHEN** the copy in B is stored while the backup list is open
- **THEN** the dot for B turns green without a page reload

### Requirement: A single storage shows no dots

If the list holds one storage, a backup row SHALL show only the backup status, without dots.

#### Scenario: One storage

- **WHEN** a database has only A in its list, and a backup is stored in A
- **THEN** the row shows only the status "Successful", without a dot

### Requirement: The Storage section shows the sync of each storage

The Storage section of the logical config settings SHALL show each storage of the list with its name and a primary storage mark. While a storage lacks some completed backups, the section SHALL show "Copied N of M", with an indicator while copies are waiting, and the number of failing copies while that number is not zero. The summary SHALL refresh without a reload while there are waiting or failing copies. A failed refresh SHALL keep the last known value and offer a retry.

#### Scenario: Sync in progress

- **WHEN** B has 4 of 10 copies stored, and 1 is failing
- **THEN** B shows "Copied 4 of 10" and that one copy is failing

#### Scenario: Everything is copied

- **WHEN** all 10 completed backups are stored in A
- **THEN** A has no summary, only its name and the primary storage mark

### Requirement: The interface warns about losing backups

When the user saves the list without a storage that was in it, the interface SHALL show a confirmation before sending. If the removal would delete backups, the confirmation SHALL give their number and say that sync has not finished.

#### Scenario: Removing a storage before sync finishes

- **WHEN** two backups are stored only in B, and the user removes B
- **THEN** the confirmation says that sync has not finished and two backups will be deleted

#### Scenario: The user cancels the confirmation

- **WHEN** the user cancels the removal confirmation
- **THEN** the config is not sent, and the form keeps the entered list

### Requirement: A logical config keeps working when a storage fails

A failure of one storage of a logical config's list SHALL NOT prevent work with the others. While the primary storage is unavailable, dumps SHALL fail with a failed-backup notification, and copies to it SHALL wait. The user SHALL be able to put another storage first or remove the unavailable one, and the following dumps SHALL be written to the new primary storage. After the storage returns, every waiting copy SHALL be stored without any user action.

#### Scenario: The primary storage is down, and the user puts B first

- **WHEN** the primary storage A of the list A, B is unavailable, and the user saves the list B, A
- **THEN** the next dump is written to B and completes, and its copy in A is `FAILING` after the first attempt
- **AND** after A returns, every copy in A becomes `STORED`, including the copies of backups taken during the failure

#### Scenario: The user removes the unavailable primary storage

- **WHEN** the primary storage A is unavailable, a dump to A is still running, and the user removes A from the list A, B
- **THEN** the save gets 409 with code `in_use` while the dump to A is running
- **AND** after that dump fails, removing A succeeds, the backups that were only in A leave the list, and the next dump is written to B

#### Scenario: The primary storage returns after a long failure

- **WHEN** the primary storage A stays unavailable over three scheduled runs, the three scheduled dumps fail, the config has the `BACKUP_FAILED` trigger enabled and the database has a notifier, and then A is available again
- **THEN** each failed dump produced a failed-backup notification that names A, as "A failed backup names the storage" in `storage-write-incidents` requires
- **AND** the next dump is written to A and completes, and its copy in B becomes `STORED`

#### Scenario: Both storages are unavailable

- **WHEN** the list A, B has a backup stored only in A with a `PENDING` copy in B, then A and B become unavailable, B returns first, and A returns later
- **THEN** while A is unavailable, dumps fail, and this backup's copy in B stays `FAILING` even after B returns, because there is nothing to read it from
- **AND** after A returns, this backup's copy in B becomes `STORED`, the next dump completes in A, and its copy in B also becomes `STORED`

#### Scenario: The copy's source fails mid-copy

- **WHEN** a backup is stored in A and B, its copy to C is read from A, and A fails mid-transfer and stays unavailable
- **THEN** the copy attempt to C fails, and the partially written file in C is deleted
- **AND** the next attempt opens the sources in list order, reads the backup from B because A does not open, and stores the copy in C
