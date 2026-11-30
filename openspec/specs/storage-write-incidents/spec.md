# storage-write-incidents Specification

## Purpose
Tells workspace members when a storage of a config's list stops accepting a database's backups, and when it starts accepting them again. The rule is the same for logical and physical backups: every storage of the list must work, and when one does not, someone must know about it.

## Requirements

### Requirement: A long storage write failure opens an incident

A database's write into a storage SHALL count as failed when that storage, as the target, refused a copy of a logical backup or physical backup artifact, or an upload of a WAL segment or timeline history. The clock SHALL start at the first failure after which the database had no successful write into this storage. When 15 minutes have passed since that failure, Databasus SHALL open a storage write incident for this pair, even if no new attempts happened in that time.

#### Scenario: Copies to a secondary storage do not go through

- **WHEN** a logical config has the list A, B, and B refuses every copy attempt for 15 minutes in a row
- **THEN** an incident opens for the database and B, and the notification is sent once

#### Scenario: The primary storage does not accept WAL

- **WHEN** the primary storage A of a physical config refuses every WAL upload for 15 minutes in a row
- **THEN** an incident opens for the database and A, and the notification is sent once

#### Scenario: A short failure

- **WHEN** B refuses attempts for 10 minutes, and then a copy in B is stored
- **THEN** no incident opens, and no notification is sent

#### Scenario: One failure without new attempts

- **WHEN** the only copy attempt to B failed, and the next attempt is scheduled more than 15 minutes later
- **THEN** the incident for the database and B opens 15 minutes after that failure

### Requirement: Only a refusal by the target storage counts as a failure

An attempt cancelled by a stop, by removing the storage from the list, by deleting the artifact or by a fence SHALL NOT count as a failure. A stale attempt that the copy's attempt counter rejected SHALL NOT count as a failure either. A failure to open or read the copy's source, including a read that breaks off mid-transfer, SHALL NOT count as a failure of the target storage: the copy stays `FAILING`, and the incident for the target neither opens nor extends.

#### Scenario: The copy's source is unavailable

- **WHEN** a backup is stored only in A, A is unavailable for 15 minutes, and every copy attempt to B cannot read A
- **THEN** no incident opens for the database and B, and the copy in B is `FAILING`

#### Scenario: The artifact is deleted during an attempt

- **WHEN** retention deletes a backup while an attempt to copy it to B is running, and the attempt is interrupted because of that
- **THEN** the interrupted attempt neither starts nor extends an incident for B

### Requirement: An incident sends a notification

When an incident opens, Databasus SHALL send the database's notifiers one notification of category `BACKUP_FAILED` if the config has the `BACKUP_FAILED` trigger enabled. The notification SHALL name the database, the workspace, the storage by name, the time of the first failure and what is not being written: backup copies, WAL or timeline history. While the failure continues, Databasus SHALL repeat the notification once every 24 hours. The trigger SHALL be checked at send time.

#### Scenario: The failure lasts more than two days

- **WHEN** B refuses all of the database's writes for 49 hours, and the `BACKUP_FAILED` trigger is enabled
- **THEN** three notifications arrive: 15 minutes after the first failure, a day after the first notification, and another day later

#### Scenario: The trigger is disabled

- **WHEN** the database's config has the `BACKUP_FAILED` trigger disabled, and B refuses writes for 15 minutes in a row
- **THEN** no notification is sent, while the copy dots and the sync summary still show the failure

#### Scenario: The trigger is enabled during an incident

- **WHEN** the `BACKUP_FAILED` trigger was disabled, B has refused writes for 30 minutes, and the user enables the trigger
- **THEN** the incident notification arrives on the next check, no later than a minute afterwards

### Requirement: A recovered write closes the incident with a notification

The database's first successful write into a storage with an open incident SHALL close the incident. If an incident notification was already sent, Databasus SHALL send one notification of category `BACKUP_SUCCESS` under the same `BACKUP_FAILED` trigger. It SHALL name the database, the workspace, the storage and the time since which writes were failing. If no incident notification was sent, the recovery SHALL NOT send a notification.

#### Scenario: The storage is back

- **WHEN** an incident is open for the database and B with its notification sent, and the next copy in B is stored
- **THEN** one notification arrives saying that B accepts the database's backups again, and the incident is closed

#### Scenario: A failure again after recovery

- **WHEN** after the incident closed, B refuses writes again for 15 minutes in a row
- **THEN** a new incident opens with its own first-failure time

#### Scenario: Recovery with the trigger disabled

- **WHEN** the `BACKUP_FAILED` trigger is disabled, an incident without a notification is open for the database and B, and the next copy in B is stored
- **THEN** the incident is closed, and no recovery notification is sent

### Requirement: A failed backup names the storage

A failure of the backup itself SHALL be reported by the failed-backup notification, not by an incident. This covers a logical dump that was not written to the primary storage, and a FULL or INCR that was not written to its storage or could not read its parent from it. The message of such a notification SHALL name the storage by name together with the error it returned.

#### Scenario: A dump was not written to the primary storage

- **WHEN** a logical dump failed because the primary storage A refused the upload
- **THEN** the failed-backup notification names A and the error of A, and no incident opens for A

#### Scenario: A FULL was not written

- **WHEN** a physical FULL failed because storage A refused to write the archive
- **THEN** the failed-backup notification names A and the error of A

#### Scenario: An INCR could not read its parent

- **WHEN** the primary storage is B, the parent of the next INCR is stored only in the unavailable A, and the INCR fails
- **THEN** the failed-backup notification names A and the error of reading from A

### Requirement: An incident lives while its list row remains

An incident SHALL belong to a row of the database's storage list. Reordering the list and saving it again SHALL keep the incident. Removing the storage from the list, clearing the list and deleting the database SHALL close its incidents without a recovery notification. A Databasus restart SHALL NOT repeat the notification or move the first-failure time. A Databasus recovery from a snapshot SHALL close all incidents without notifications.

#### Scenario: A restart before the incident opens

- **WHEN** B refuses writes for 10 minutes, Databasus restarts, and B keeps refusing
- **THEN** the incident opens 15 minutes after the first failure before the restart

#### Scenario: A restart during an incident

- **WHEN** the incident notification for B was sent, and Databasus restarts while B still refuses
- **THEN** after the restart, the second notification arrives no earlier than 24 hours after the first

#### Scenario: The list is reordered during an incident

- **WHEN** an incident is open for the database and B with its notification sent, and the user saves the list A, B as B, A
- **THEN** the incident stays open with the same first-failure time, and no new notification arrives

#### Scenario: The failing storage is removed from the list

- **WHEN** an incident is open for the database and B, and the user removes B from the list
- **THEN** the incident is closed, and neither a recovery notification nor a repeated incident notification arrives

#### Scenario: The database is deleted during an incident

- **WHEN** an incident is open for the database and B, and a member deletes the database
- **THEN** the incident is closed without notifications, and the database deletion succeeds

#### Scenario: Databasus is recovered from a snapshot

- **WHEN** the Databasus snapshot holds an open incident for the database and B, and the instance is recovered from that snapshot
- **THEN** after the recovery there is no incident, and if B still refuses, a new incident opens 15 minutes after the first new failure

### Requirement: Storage failure notifications do not reveal secrets

This is a security rule. The incident and recovery notifications SHALL name the storage only by name and SHALL NOT contain the provider's error text. The failed-backup notification SHALL pass on the storage's error only after redaction. None of them SHALL contain credentials, signed URLs or request headers. A notification SHALL go only to the notifiers of the database whose incident or backup it is.

#### Scenario: An error with an access key

- **WHEN** a copy to the S3 storage B fails because authorization is refused, and the provider's error text contains an access key and a signed URL
- **THEN** the notification names B and says that copies are not being written, but contains neither the key nor the URL

#### Scenario: A failed dump with an access key in the error

- **WHEN** a logical dump was not written to the primary S3 storage A, and the provider's error text contains an access key, a signed URL and an `Authorization` header
- **THEN** the failed-backup notification names A and the error, but contains neither the key, nor the URL, nor the header
