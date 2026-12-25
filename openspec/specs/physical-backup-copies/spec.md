# physical-backup-copies Specification

## Purpose
Keeps every physical backup artifact of PostgreSQL in all storages of the config's list, so that losing one storage does not take away the database's point-in-time recovery. An artifact is a FULL or INCR together with its `.manifest`, a WAL segment or a timeline history file.

## Requirements

### Requirement: Every physical backup artifact is copied to the other storages after it is committed in the primary storage

A physical backup artifact SHALL first be committed in the storage that was primary, that is, first in the config's list, when its attempt started, as long as that storage stays in the list. The commit transaction SHALL queue a pending copy in every other storage of the list. Databasus SHALL then copy the same encrypted bytes to each of them. A FULL or INCR SHALL count as copied only when both the archive and its `.manifest` are stored there.

#### Scenario: A FULL in a config with two storages

- **WHEN** the physical config's list holds storages A and B, and a FULL completes
- **THEN** the FULL is shown as completed at once, its copy in A is `STORED`, and its copy in B is `PENDING`
- **AND** later B holds the FULL archive and its `.manifest` with the same bytes as in A, and the copy in B is `STORED`

#### Scenario: A restart right after the commit

- **WHEN** a WAL segment is committed in A, and Databasus stops before any copy starts
- **THEN** after the restart the segment's copy in B is `PENDING`, and later `STORED`

### Requirement: A failed copy does not affect the primary chain

An unavailable or failing secondary storage SHALL NOT delay WAL receiving, the local WAL queue, or the start and publication of FULL and INCR backups. A segment SHALL leave the local queue as soon as it is committed in the storage its upload started writing to. A failed copy SHALL be retried with a growing pause and without a limit on the number of attempts, as long as its storage stays in the list.

#### Scenario: A secondary storage is unavailable for a day

- **WHEN** storage B of the list is unavailable for 24 hours while the database writes WAL
- **THEN** the local queue does not grow because of B, WAL receiving does not pause, and backups to the primary storage A complete
- **AND** after the first failed attempt the copies in B are shown as `FAILING` and stay `FAILING` while retries continue
- **AND** when B returns, every copy becomes `STORED`, and B holds every artifact that retention keeps

### Requirement: An unavailable primary storage creates no copies

When the primary storage is unavailable, WAL receiving and backups SHALL behave the same as when the only storage is unavailable. No copy SHALL be created for an artifact that is not committed in the primary storage.

#### Scenario: The primary storage is unavailable

- **WHEN** the primary storage A is unavailable while the database writes WAL, and B is available
- **THEN** the local queue grows, and backpressure triggers the same way as with A alone
- **AND** B receives no copies of segments that A did not commit

### Requirement: A failure of the primary storage does not switch writing by itself

Databasus SHALL NOT move writing to another storage by itself when the primary storage is unavailable. The user SHALL be able to put another storage first or remove the unavailable one. Then the segments of the local queue that the unavailable storage did not accept SHALL be committed in the new primary storage. Uploads stuck on the unavailable storage SHALL NOT delay the streamer of the new primary storage.

#### Scenario: The primary storage fails and the user puts B first

- **WHEN** the primary storage A of the list A, B is unavailable, the local queue holds 20 segments, and the user saves the list B, A
- **THEN** the streamer restarts on B, all 20 segments are committed in B without a gap, and the next WAL goes to B
- **AND** the copies of new artifacts in A are `FAILING`, and after A returns each of them becomes `STORED`

#### Scenario: The user removes the unavailable primary storage, and the chain is in B

- **WHEN** the primary storage A is unavailable, every FULL, INCR and WAL segment of the chain is `STORED` in B, the local queue holds 20 segments, and the user removes A from the list
- **THEN** all 20 segments are committed in B without a gap, and the next INCR continues the chain in B

#### Scenario: The latest segments were only in A

- **WHEN** the primary storage A is unavailable, the chain's FULL and INCR are `STORED` in B, the last 5 committed segments are stored only in A, and the user removes A from the list
- **THEN** these 5 segments leave the catalog, and the recoverable ranges show a gap in their place
- **AND** the queued segments are committed in B, and the next INCR continues the chain in B

#### Scenario: The user removes the unavailable primary storage, and B has no chain

- **WHEN** the primary storage A is unavailable, no chain is stored in B, and the user removes A from the list
- **THEN** the physical history is reset, the local queue is deleted, and the next backup is a FULL in B

### Requirement: A physical config catches up with a storage after it returns

When an unavailable storage becomes available again, Databasus SHALL, without any user action, commit in it the segments that waited in the local queue and store all pending copies. If the source fails in the middle of copying, the attempt SHALL NOT succeed, and the partially written file SHALL be deleted. The next attempt SHALL open the sources in list order and, while the first one does not open, read the artifact from the next stored copy.

#### Scenario: The primary storage returns after a long failure

- **WHEN** the primary storage A is unavailable while 50 segments accumulate in the local queue, the queue does not overflow, and then A is available again
- **THEN** every queued segment is committed in A without a gap, and then its copy in B becomes `STORED`

#### Scenario: Both storages are unavailable

- **WHEN** A and B of the list A, B are unavailable, then B returns first, and A later
- **THEN** while A is unavailable, the queue grows, and B receives no new segment
- **AND** after A returns, the queue drains into A, and the copies in B become `STORED`

#### Scenario: The source fails in the middle of copying a FULL

- **WHEN** a FULL is stored in A and B, its copy in C is read from A, and A fails in the middle of the transfer and stays unavailable
- **THEN** the attempt fails, and the partially written file in C is deleted
- **AND** the next attempt reads the FULL from B, because A does not open, and stores the copy in C

### Requirement: The status of a physical copy follows the statuses of logical copies

Every copy of a physical backup artifact SHALL have in the API one of the `PhysicalBackupCopyStatus` statuses: `PENDING`, `STORED` or `FAILING`, with the meaning `backup-copies` gives to the statuses of logical copies. A copy that waits or is being copied and has had no failed attempts is `PENDING`. A copy whose last finished attempt failed and that has not been stored since is `FAILING`, including while a retry runs. A stored copy is `STORED`.

#### Scenario: A retry after a failure

- **WHEN** the first attempt to copy a FULL to B failed, and the second one is running
- **THEN** the copy in B is shown as `FAILING`
- **AND** when the second attempt succeeds, the copy is shown as `STORED`

### Requirement: An added storage receives every kept artifact

Adding a storage to a physical config's list SHALL, in the same save, move the database's copies that already exist in this storage to the new list row. The same save SHALL queue a pending copy of every completed FULL and INCR, every committed WAL segment and every history file of the database that has no copy in this storage yet. The save SHALL NOT ask anything about existing artifacts. An artifact committed while the storage is in the list SHALL have a copy in this storage in some status.

#### Scenario: A storage is added to a database with two chains

- **WHEN** the database keeps two chains in A, and the user adds storage C
- **THEN** every artifact of both chains has a copy in C with the status `PENDING`
- **AND** later each of them is `STORED` in C

#### Scenario: A storage is added during a backup

- **WHEN** a FULL is being written to A, and the user adds B
- **THEN** the FULL completes in A, and its copy in B is queued on completion

### Requirement: Saving the list again creates no copies

Saving a list that already held a storage SHALL NOT create new copies in it.

#### Scenario: The list is saved again unchanged

- **WHEN** the list is A, B, all artifacts are stored in both, and the user saves the config with the same list
- **THEN** no artifact gets a new copy, and all copies stay `STORED`

### Requirement: Copying does not overload one storage

Physical copying to one target storage SHALL run at most one copy of a FULL or INCR and at most three copies of WAL segments or history at a time, across all databases. In one target storage, copies of history and of FULL or INCR SHALL be taken before WAL copies, and WAL copies SHALL be taken in the order the segments were received.

#### Scenario: Two databases sync into one storage

- **WHEN** two databases add storage B, and each has a kept FULL and thousands of WAL segments
- **THEN** B never receives from physical copying more than one FULL or INCR copy and three WAL or history copies at a time

### Requirement: Copying to a failing storage probes it with one attempt and resumes at once

While the last finished copy attempt to a storage has failed, at most one physical copy SHALL run into that storage at a time. After a successful copy to the storage, every pending copy into it SHALL become ready to run at once, regardless of its own pause before the retry.

#### Scenario: A storage returns after a failure

- **WHEN** B was unavailable for 6 hours and is available again, and its next attempt succeeds
- **THEN** the other pending copies into B start without waiting for their pause before the retry
- **AND** the WAL copies into B start in the order the segments were received

### Requirement: An artifact is available while it has a stored copy

An artifact SHALL count as available when at least one of its copies is `STORED`. The timeline line, the restore set selection, the WAL gap search, PITR coverage, retention and the verdict of the Monitoring tab SHALL follow this rule. History and WAL after the fork point SHALL NOT be required to be in the same storage as the chain's FULL.

#### Scenario: History only in a secondary storage

- **WHEN** a FULL is kept in A and B, the history of the promoted timeline is kept only in B, and the WAL after the fork point only in A
- **THEN** a target after the fork point is reachable, and the restore set is assembled from A and B

#### Scenario: The copy is not stored yet

- **WHEN** a WAL segment is committed in A, and its copy in B is `PENDING`
- **THEN** the segment is available through its copy in A

### Requirement: A restore reads the first stored copy in list order

A restore set download SHALL read each artifact from its first stored copy in the order of the current list, then from stored copies in storages outside the list. If the storage of this copy does not open, or the file is missing in it before the artifact's transfer starts, the restore SHALL move to the next stored copy. An error after the artifact's transfer has started SHALL fail the download. An INCR SHALL read its parent's `.manifest` by the same rule.

#### Scenario: The primary storage is unavailable during a restore

- **WHEN** every artifact of the chain is kept in A and B, A does not respond, and the user downloads the restore set
- **THEN** the archive is assembled from the copies in B and restores the database to the target

#### Scenario: A cleared list

- **WHEN** a chain is kept in A, and the user clears the physical config's list
- **THEN** the chain stays in the backup list, and the restore set is assembled from the copies in A

### Requirement: A restore without an openable copy of an artifact fails

If no stored copy of an artifact opens, the restore set stream SHALL fail and SHALL NOT end as a complete archive. The log entry SHALL name the unavailable artifact.

#### Scenario: No copy of a segment opens

- **WHEN** a WAL segment of the restore set is kept in A and B, and neither A nor B returns its file
- **THEN** the stream fails, and the received archive does not end as a complete one
- **AND** the log entry names this segment

### Requirement: A copy keeps the encryption of the original

A copy SHALL contain the same encrypted bytes as the original and SHALL decrypt with the same key, salt and IV. Databasus SHALL NOT write decrypted data to a secondary storage.

#### Scenario: An encrypted backup in two storages

- **WHEN** the physical config encrypts backups, and a FULL is copied from A to B
- **THEN** the FULL file in B starts with the encrypted stream header and is byte-for-byte equal to the file in A

### Requirement: Changing secondary storages does not require a new FULL

Adding, removing and reordering secondary storages SHALL NOT reset the physical backup history, cancel a running backup, restart the WAL streamer or require a new FULL. Publication to the primary storage SHALL continue without interruption. A removal that leaves no available chain, or that deletes the parent of a running INCR, is governed by `backup-storage-assignment`.

#### Scenario: A secondary storage is added

- **WHEN** WAL streams to A, an INCR is running, and the user adds storage B to the end of the list
- **THEN** the INCR completes in A in the same chain, the streamer does not restart, and the next backup does not have to be a FULL

### Requirement: Changing the primary storage continues the chain

When another storage becomes first in the list, new artifacts SHALL be committed in it, and the WAL streamer SHALL restart on it without losing the local WAL queue. A backup already writing to the former primary storage SHALL complete there, as long as that storage stays in the list. A WAL segment whose upload is rejected because of the change SHALL stay in the local queue and then be committed in the new primary storage. A new FULL SHALL NOT be required while an available chain remains.

#### Scenario: The primary storage moves to second place

- **WHEN** the list A, B becomes B, A, and the chain's FULL and INCR are kept in both
- **THEN** the next INCR continues the chain, is committed in B and reads the parent's `.manifest` from B
- **AND** WAL after the save is committed in B and copied to A

#### Scenario: WAL is uploading at the moment of the change

- **WHEN** four WAL segments are uploading to A while the list A, B becomes B, A
- **THEN** each of the four segments is committed once, in A or in B, and the WAL archive has no gap at them

#### Scenario: A running FULL survives the reordering

- **WHEN** a FULL is being written to A, and the list A, B becomes B, A
- **THEN** the FULL completes in A, and its copy in B is queued on completion

#### Scenario: The new primary storage is not synced yet

- **WHEN** storage C is added to the start of the list A, B, and the chain's copies in C are still `PENDING`
- **THEN** the next INCR continues the chain, reads the parent's `.manifest` from A and is committed in C

### Requirement: Databasus reports what removing storages will lose

On a member's request, Databasus SHALL report what removing a set of storages from a physical config's list would delete under the rules of `backup-storage-assignment`. The removal loss report SHALL count the FULL and INCR backups to be deleted, including the cascade, and the WAL segments to be deleted. It SHALL give up to 10 of the newest ranges of lost WAL, each continuous on one timeline and bounded by receive time. `PENDING` and `FAILING` copies SHALL NOT prevent the loss.

#### Scenario: Sync has not finished

- **WHEN** a member asks about removing the primary storage A, and the 2 newest INCR backups of the chain and the 240 WAL segments of the last hour are not yet stored in the remaining storage B
- **THEN** the report answers 200: 0 FULL, 2 INCR, 240 WAL segments and one WAL range for that hour

#### Scenario: A lost INCR takes its children with it

- **WHEN** the FULL and INCR 1, 2 and 3 are kept in A and B, except INCR 2, which exists only in A, and the user asks about removing A
- **THEN** the report counts 0 FULL and 2 INCR

#### Scenario: Two separate losses

- **WHEN** one segment from yesterday and the segments of the last hour are kept only in A, and the user asks about removing A
- **THEN** the report gives two WAL ranges, not one range from yesterday to now

#### Scenario: A synced storage

- **WHEN** every artifact is kept in A and B, and a member asks about removing B
- **THEN** the report answers 200: zero FULL, zero INCR and no WAL range

### Requirement: The interface warns before a storage is removed from a physical config

Before saving a physical config's list without a storage it held, the interface SHALL read the removal loss report and show the removal confirmation from `backup-copies`. When something will be lost, the confirmation SHALL name the number of FULL and INCR backups and the lost WAL ranges, and say that sync has not finished.

#### Scenario: A storage is removed before sync finishes

- **WHEN** the 2 newest INCR backups of the chain and the WAL of the last hour are kept only in A, and the user removes A
- **THEN** before the submission the confirmation says that sync has not finished and that 2 backups and the WAL for that hour will be deleted

#### Scenario: A synced storage is removed

- **WHEN** every artifact is kept in A and B, and the user removes B
- **THEN** the interface shows the ordinary removal confirmation without losses

#### Scenario: The user cancels the confirmation

- **WHEN** the user cancels the removal confirmation
- **THEN** the config is not submitted, and the form keeps the entered list

### Requirement: Lost timeline history is published again from the source database

When the catalog keeps WAL or backups on a timeline above 1 without published history, for any reason, Databasus SHALL fetch that history again from the source database while the WAL stream runs. It SHALL publish the history to the primary storage, from where it is copied to the other storages of the list. Until then the history SHALL count as unpublished. If the source database can no longer return it, the history SHALL stay missing under the existing rules for unpublished history.

#### Scenario: The only copy of history leaves with its storage

- **WHEN** the history of timeline 2 was kept only in A, the user removes A from the list A, B, and the source database is available
- **THEN** within a minute the history of timeline 2 is published in B again
- **AND** a restore target on timeline 2 is reachable again without a new FULL

#### Scenario: The fence rejected a history upload

- **WHEN** the fence rejected the upload of the history of timeline 2 to A, because A was removed from the list A, B before publication, and WAL of timeline 2 is already in the catalog
- **THEN** within a minute the history of timeline 2 is published in B

### Requirement: Deleting an artifact deletes all its copies

Retention, manual backup deletion, database deletion and cascade deletion of a chain SHALL delete the artifact from the catalog together with all its copies. In the same transaction they SHALL queue the files of every copy for deletion. Copying of a deleted artifact SHALL stop, and its partially written file SHALL be deleted.

#### Scenario: Retention deletes an old chain

- **WHEN** retention deletes a chain whose artifacts are kept in A and B
- **THEN** the chain disappears from the list, and the files of its artifacts in A and in B are queued for deletion

#### Scenario: An artifact is deleted during copying

- **WHEN** a FULL is being copied to B, and the user deletes this FULL
- **THEN** the copy in B does not become `STORED`, and after cleanup no files of this FULL remain in B

### Requirement: A copy is published only while its list row exists

Storing a copy SHALL check, in the publishing transaction, that the list row under which the copy was queued still exists. A storage removed from the list and added again SHALL get a new list row. When the row is gone because the storage was removed, the copy SHALL NOT become `STORED`, and its file SHALL be queued for deletion.

#### Scenario: A storage is removed during copying

- **WHEN** a FULL is being copied to B, and the user removes B from the list before copying ends
- **THEN** the copy in B does not become `STORED`, and the written file is deleted

#### Scenario: A storage is removed and added again at once

- **WHEN** the user removes B and adds it again while the old FULL copy in B is still being written
- **THEN** the old copy does not become `STORED`, and its file is queued for deletion
- **AND** the FULL gets a new copy in B with the status `PENDING`, which later becomes `STORED`

### Requirement: Clearing the list returns the copy to waiting

When the list is cleared, a running copy SHALL return to waiting without counting a failure. The file it has already written SHALL be queued for deletion, and pending copies SHALL NOT be copied while the list is empty.

#### Scenario: The list is cleared during copying

- **WHEN** a FULL is being copied to B, and the user clears the list
- **THEN** the copy returns to `PENDING` without becoming `FAILING`, and copying does not resume while the list is empty
- **AND** the file the attempt already wrote to B is deleted

### Requirement: Copies left after the list is cleared are copied again after the next assignment

When a storage that holds copies of the cleared list is assigned again, its copies SHALL move to the new list row in the same save. Its pending copies SHALL then be copied as new files.

#### Scenario: The list is assigned again after being cleared during copying

- **WHEN** a FULL was being copied to B, the user cleared the list A, B, and later assigned A, B again
- **THEN** the copy in B becomes `STORED`, and no second copy of this FULL appears in B

### Requirement: Copying resumes after a restart and after the installation is recovered

After Databasus restarts, every copy that was being copied SHALL return to waiting and be copied again into a new file, and the partially written file of the interrupted attempt SHALL be deleted. After Databasus is recovered from a snapshot taken during copying, the copies that were being copied SHALL return to waiting. A backup that the recovery marks as failed SHALL NOT keep any copies.

#### Scenario: Databasus restarts during a copy

- **WHEN** a FULL is being copied to B, and Databasus restarts
- **THEN** after the restart the copy in B is shown as `PENDING`, and later becomes `STORED`
- **AND** the partially written file in B is deleted, and the next attempt writes a new file

#### Scenario: Databasus is recovered from a snapshot taken during copying

- **WHEN** Databasus is recovered from a snapshot taken while a WAL segment was being copied to B
- **THEN** the segment's copy in B is `PENDING`, and later becomes `STORED`

### Requirement: Physical backup rows show a dot for each storage of the list

When the list holds more than one storage, the physical backup list SHALL show one dot for each storage of the current list, in its order. The dots SHALL appear on every row of a completed FULL and INCR and on every WAL range row, in the table and in the mobile cards. The dots SHALL follow the display rules of `backup-copies`, and the dot of a WAL range SHALL show the rolled-up status from `physical-backup-wal-ranges`. Incomplete backups and rows of a list with one storage SHALL NOT show dots.

#### Scenario: Three storages

- **WHEN** the list is A, B, C, and a FULL is stored in A, waiting in B and failing in C
- **THEN** the FULL row shows a green, a blue and a red dot, and the tooltip of each dot names its storage and state

#### Scenario: One storage

- **WHEN** the list holds only A
- **THEN** the rows of FULL, INCR and WAL ranges show no dots

### Requirement: The Storage section shows the sync of a physical config

The physical config's response SHALL contain, for each storage of the list, the number of completed FULL and INCR backups whose copy in it is `STORED`, `PENDING` or `FAILING`, and the total number of completed FULL and INCR backups of the database. The Storage section of the physical settings SHALL mark the primary storage and show this sync summary under the rules of `backup-copies`. WAL segments SHALL NOT count in the summary.

#### Scenario: Sync is running

- **WHEN** the database has 10 completed FULL and INCR backups, B is added, 4 copies in B are stored and 1 is failing
- **THEN** B shows "Copied 4 of 10" and that one copy is failing

### Requirement: The statistics say how far each storage can restore

The WAL stream statistics SHALL give, for each storage of the list, the latest recovery point reachable only from the copies in it, and its lag behind the overall point. The calculation SHALL follow the rules of the overall point, but a backup, a history and a WAL segment SHALL count only if they have a `STORED` copy in this storage. A segment without one SHALL break the range, like a gap. If this storage alone cannot restore the database, both values SHALL be empty.

#### Scenario: A secondary storage lags behind

- **WHEN** the overall latest recovery point is 12:00 and is reachable from A, and the copies in B restore only up to 11:40
- **THEN** the statistics give 11:40 for B and a lag of 1200 seconds

#### Scenario: A storage without a stored FULL

- **WHEN** storage C has just been added, and no FULL is stored in C yet
- **THEN** the statistics give no point for C

### Requirement: The Monitoring tab shows the recovery point of each storage

When the list holds more than one storage, the Monitoring tab SHALL show, next to the overall point, the recovery point of each storage and how far it lags behind. It SHALL say this in plain language under the rules of `physical-backups/wal-stream-monitoring`. For a storage that alone cannot restore the database yet, the tab SHALL say so.

#### Scenario: A secondary storage lags behind on the tab

- **WHEN** the statistics give 11:40 for B, 20 minutes behind the overall point
- **THEN** the tab says that B can restore up to 11:40 and lags 20 minutes behind, without the word "lag"

#### Scenario: A storage that cannot restore yet

- **WHEN** the statistics give no point for C
- **THEN** the tab says that C alone cannot restore the database yet

### Requirement: The state of physical copies is available only to those who can see the database

This is a security rule. The copy statuses in the physical backup list, the sync summary, the per-storage values in the WAL stream statistics and the removal loss report SHALL require user authentication under `api-http-server` and the right to view the database, the same as reading its physical backup list.

#### Scenario: A user outside the database's workspace

- **WHEN** a non-administrator who is not a member of the database's workspace reads its physical backups, WAL stream statistics, sync summary or removal loss report
- **THEN** the response is 404 with the code `not_found`, and nothing about the copies is revealed

### Requirement: Copying writes only to the database's storages and reveals no secrets

This is a security rule. A copy SHALL be written only to a storage that is in the current list of the database's config at the moment of publication, and so belongs to the database's workspace. A copy error SHALL NOT appear in API responses, because the API shows only the status. The log entry about the error SHALL name the cause and SHALL NOT contain the storage's credentials, signed URLs or headers.

#### Scenario: A storage is transferred to another workspace

- **WHEN** storage B is removed from the database's list and transferred to another workspace while a FULL copy in B is still being written
- **THEN** the copy in B does not become `STORED`, the written file is queued for deletion, and no new copies go to B

#### Scenario: A copy fails because authorization is denied

- **WHEN** a copy to the S3 storage B fails because authorization is denied, and the provider's error text contains an access key or a signed URL
- **THEN** the physical backup list shows `FAILING` for B without the error text
- **AND** the log entry names the authorization denial and contains neither the access key nor the signed URL
