# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting an artifact deletes all its copies

Retention, manual backup deletion, database deletion and cascade deletion of a chain SHALL delete the artifact from the catalog together with all its copies. In the same transaction they SHALL queue the files of every copy for deletion. Copying of a deleted artifact SHALL stop, and its partially written file SHALL stay queued until confirmed absent or cleanup is explicitly abandoned.

Manual deletion and retention SHALL check `backup-deletion-protection` before the first affected file leaves the catalog. Manual removal SHALL commit atomically. The following batch rules apply only to retention. Before the first batch commits, the removal set SHALL exclude concurrent publication into a partially removed chain. Adding a storage during removal SHALL still create missing pending rows for every remaining committed artifact in the same save. Delivery and publication of marked artifacts SHALL wait while the cascade remains active. Before each later batch, on restart and after a storage or retention policy change, Databasus SHALL recompute remaining membership and release surviving artifacts outside the removal set. Loss of the cascade root or completion SHALL retire the exclusion for every survivor. Eligible copies SHALL resume automatically. Databasus SHALL recheck protection on the entire remaining removal set before each batch. Recovery dependencies of retained backups SHALL survive. Database deletion and storage reassignment SHALL preserve deferred cleanup for dropped copies.

#### Scenario: Retention deletes an old chain

- **WHEN** retention deletes a chain whose artifacts are kept in A and B
- **THEN** the chain disappears from the list, and the files of its artifacts in A and in B are queued for deletion

#### Scenario: An artifact is deleted during copying

- **WHEN** an eligible FULL is being copied to B, and the user deletes this FULL
- **THEN** the copy in B does not become `STORED`, and its file remains queued until confirmed absent or explicit abandonment
- **AND** successful cleanup of removable files leaves no files of this FULL in B

#### Scenario: Protection outlasts the parent

- **WHEN** a policy drops a chain whose incremental, manifest or owned WAL copy has a later protection deadline than its full backup
- **THEN** the chain remains restorable without a partial first batch
- **AND** after expiry cleanup still preserves shared recovery data required by another chain

#### Scenario: A protected copy finishes between WAL batches

- **WHEN** the first batch has committed and a secondary upload for an artifact selected for removal finishes with active protection
- **THEN** the copy cannot become stored and its cleanup waits for expiry unless explicitly abandoned
- **AND** a copy published before the first batch would instead be included in the decision and prevent that batch

#### Scenario: A storage is added between WAL batches

- **WHEN** a member adds storage C while a cascade is partially committed
- **THEN** every remaining committed artifact has a copy row in C immediately after the save
- **AND** marked artifacts without an existing copy there stay pending without delivery, publication or failure while removal continues
- **AND** deleting an artifact removes its pending rows and any surviving artifact can resume delivery after the exclusion ends

#### Scenario: Retention starts keeping a partially removed chain

- **WHEN** a remaining artifact gains a hold after the first WAL batch and a policy change now retains the chain
- **THEN** the remaining artifacts stay in the catalog and automatic hold checks stop for that chain
- **AND** the policy cascade releases the surviving copies and eligible delivery resumes without waiting for hold release
- **AND** previously removed files are not recreated

#### Scenario: A storage change removes the cascade root

- **WHEN** a storage change between batches removes the last stored copy of the selected full but leaves WAL in another storage with pending delivery
- **THEN** the exclusion ends for surviving WAL and eligible deliveries resume automatically even after restart
- **AND** the old cascade cannot remove those survivors

#### Scenario: A remaining version gains protection between passes

- **WHEN** a provider adds a hold or extends a remaining artifact's deadline after the first retention WAL batch commits
- **THEN** no further catalog removal occurs until the remaining set is clear

### Requirement: Copying resumes after a restart and after the installation is recovered

After Databasus restarts, every copy that was being copied SHALL return to waiting and be copied again into a new file when eligible, and the partially written file of the interrupted attempt SHALL stay queued until confirmed absent or cleanup is explicitly abandoned. After Databasus is recovered from a snapshot taken during copying, the copies that were being copied SHALL return to waiting. A backup that the recovery marks as failed SHALL NOT keep any copies.

A persisted cascade exclusion SHALL survive restart. An excluded copy SHALL retain its prior waiting status (`FAILING` after a failed attempt, otherwise `PENDING`) and remain ineligible for delivery and publication until its artifact is deleted or the exclusion ends.

#### Scenario: Databasus restarts during a copy

- **WHEN** a FULL outside an active cascade is being copied to B, and Databasus restarts
- **THEN** after the restart the copy in B is shown as `PENDING`, and later becomes `STORED`
- **AND** the next attempt writes a new file and successful cleanup removes the interrupted file once removable

#### Scenario: Databasus is recovered from a snapshot taken during copying

- **WHEN** Databasus is recovered from a snapshot taken while a WAL segment outside an active cascade was being copied to B
- **THEN** the segment's copy in B is `PENDING`, and later becomes `STORED`

#### Scenario: Restart between WAL batches

- **WHEN** the service restarts after the first WAL batch while a marked artifact is being copied
- **THEN** the interrupted attempt cannot publish, its file stays queued until confirmed absent or explicit abandonment and its copy keeps its previous waiting status without delivery
- **AND** removal drops the pending row or release of the exclusion lets the surviving copy resume

### Requirement: A physical config catches up with a storage after it returns

When an unavailable storage becomes available again, Databasus SHALL, without any user action, commit in it the segments that waited in the local queue and store all eligible pending copies. If the source fails in the middle of copying, the attempt SHALL NOT succeed, and the partially written file SHALL stay queued until confirmed absent or cleanup is explicitly abandoned. The next attempt SHALL open the sources in list order and, while the first one does not open, read the artifact from the next stored copy.

An artifact marked for removal by an active cascade SHALL remain excluded from catch-up until the cascade removes it or releases the exclusion. Exclusions SHALL NOT block ordinary copies to the same storage.

#### Scenario: The primary storage returns after a long failure

- **WHEN** the primary storage A is unavailable while 50 segments accumulate in the local queue, the queue does not overflow, and then A is available again
- **THEN** every queued segment is committed in A without a gap, and then its copy in B becomes `STORED`

#### Scenario: Both storages are unavailable

- **WHEN** A and B of the list A, B are unavailable, then B returns first, and A later
- **THEN** while A is unavailable, the queue grows, and B receives no new segment
- **AND** after A returns, the queue drains into A, and the copies in B become `STORED`

#### Scenario: The source fails in the middle of copying a FULL

- **WHEN** a FULL is stored in A and B, its copy in C is read from A, and A fails in the middle of the transfer and stays unavailable
- **THEN** the attempt fails and the partially written file in C is queued for cleanup
- **AND** successful cleanup removes it once removable
- **AND** the next attempt reads the FULL from B, because A does not open, and stores the copy in C

#### Scenario: A destination returns between WAL batches

- **WHEN** B becomes available between batches with pending copies for an active cascade and for a surviving chain
- **THEN** the surviving chain resumes copying automatically and the marked copies remain pending without a delivery attempt
- **AND** only surviving copies released from the exclusion may resume

### Requirement: Copying to a failing storage probes it with one attempt and resumes at once

While the last finished copy attempt to a storage has failed, at most one physical copy SHALL run into that storage at a time. After a successful copy to the storage, every eligible pending copy into it SHALL become ready to run at once, regardless of its own pause before the retry.

A pending or previously failing copy of an artifact marked by an active cascade SHALL NOT serve as the recovery probe or become eligible because a different copy succeeds. A successful probe SHALL preserve the exclusion even after a restart.

#### Scenario: A storage returns after a failure

- **WHEN** B was unavailable for 6 hours and is available again, and its next attempt succeeds
- **THEN** the other eligible pending copies into B start without waiting for their pause before the retry
- **AND** the eligible WAL copies into B start in the order the segments were received

#### Scenario: An unrelated copy succeeds during a cascade

- **WHEN** the service restarts between batches and an eligible copy succeeds at the recovering destination
- **THEN** other eligible copies resume immediately in their usual order
- **AND** marked pending copies receive no delivery or publication and accrue no failure

### Requirement: Copies left after the list is cleared are copied again after the next assignment

When a storage that holds copies of the cleared list is assigned again, its copies SHALL move to the new list row in the same save. Its eligible pending copies SHALL then be copied as new files.

Reassignment SHALL keep an active cascade exclusion in force. Only surviving copies released from that exclusion SHALL resume delivery.

#### Scenario: The list is assigned again after being cleared during copying

- **WHEN** a FULL outside an active cascade was being copied to B, the user cleared the list A, B, and later assigned A, B again
- **THEN** the copy in B becomes `STORED`, and no second copy of this FULL appears in B

#### Scenario: A marked artifact is reassigned

- **WHEN** a destination holding a pending copy is reassigned during an active cascade
- **THEN** the row moves to the new assignment and the copy remains pending without starting an upload

### Requirement: A failed copy does not affect the primary chain

An unavailable or failing secondary storage SHALL NOT delay WAL receiving, the local WAL queue, or the start and publication of FULL and INCR backups. A segment SHALL leave the local queue as soon as it is committed in the storage its upload started writing to. A failed copy SHALL be retried with a growing pause and without a limit on the number of attempts, while its storage stays in the list and the artifact is eligible for delivery.

While an active removal cascade marks the artifact, retries SHALL pause even after restart or a successful copy to that destination. A previously failed copy SHALL remain `FAILING` with its existing diagnostics and attempt count. Removing the artifact SHALL discard its copy row. Releasing the exclusion on a surviving artifact SHALL restore ordinary retry eligibility.

#### Scenario: A secondary storage is unavailable for a day

- **WHEN** storage B of the list is unavailable for 24 hours while the database writes WAL
- **THEN** the local queue does not grow because of B, WAL receiving does not pause, and backups to the primary storage A complete
- **AND** after the first failed attempt the copies in B are shown as `FAILING` and stay `FAILING` while retries continue
- **AND** when B returns, eligible copies become `STORED` and previously failed copies of marked artifacts remain `FAILING` without retries

#### Scenario: A failing copy is marked before its storage returns

- **WHEN** two attempts to B for different artifacts fail, a cascade marks only the first artifact and B recovers between batches
- **THEN** the eligible copy retries and becomes `STORED`, while the excluded copy makes no further attempt and remains `FAILING`
- **AND** neither the successful probe nor a restart clears the exclusion
