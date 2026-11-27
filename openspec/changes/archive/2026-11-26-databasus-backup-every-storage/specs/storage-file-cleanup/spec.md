## MODIFIED Requirements

### Requirement: Deleting a storage reports the files it leaves behind

After the ordinary permission check, a deletion that would remove the last Databasus backup destination SHALL return 409 with code `databasus_backup_in_use` before the checks of database-backup references and cleanup, even if those also block it. A deletion removes the last destination when there were destinations before it and none would remain after it. If there are no destinations at all, this check does not stop the deletion. Otherwise a database backup config or a retained database backup SHALL give 409 with code `in_use`. None of these refusals SHALL change anything, even if the request explicitly abandons cleanup. Retained references also protect these configs and backup records from an accidental cascading deletion. Historical Databasus backup copies do not block deletion either: their reference to the storage is detached and marked unavailable, and the remote files are not erased automatically.

For a storage without other references, the server SHALL check all unresolved file obligations on deletion, including deferred, failed and already claimed ones. Without explicit abandonment of cleanup, unresolved work gives 409 with code `cleanup_pending`. The storage, its keys and the obligations are kept, and the provider receives no deletion calls. A stale earlier read SHALL NOT override this check.

After such a refusal, the interface SHALL explain that cleanup is still running, recommend waiting and warn that deleting now stops automatic cleanup and the remaining files will have to be removed by hand. It offers "Wait" and "Delete anyway". Only an explicit "Delete anyway" confirms the abandonment of cleanup. "Wait" keeps the storage and the cleanup work.

A permitted deletion with `shouldAbandonCleanup=true` SHALL atomically delete the storage without other references and all its unresolved obligations, and answer 204. No final cleanup happens at the provider, and the external bucket or folder is not deleted. A readable audit log SHALL record the abandonment of cleanup, the number of unresolved files and their names up to a fixed limit, without claiming that these files certainly existed or were deleted. A failed transaction keeps the storage and all obligations. A deletion without queued files succeeds without abandonment of cleanup.

Queue registration and storage deletion SHALL be ordered so that a new obligation either reaches the server's check or cannot be registered for a deleted storage. An attempt already in progress may finish, but its late response SHALL NOT restore a cancelled obligation, cancel the storage deletion or start another attempt for this storage.

#### Scenario: Storage is deleted while backups still reference it

- **WHEN** a user deletes a storage that database-backup records still reference, and this deletion does not remove the last Databasus backup destination, with or without abandonment of cleanup
- **THEN** the response is 409 with code `in_use`, all records and obligations remain, and the request deletes no file

#### Scenario: Storage is deleted while a backup configuration uses it

- **WHEN** a user explicitly abandons cleanup while deleting a storage that a database backup config uses, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, and the config, the storage and the obligations remain

#### Scenario: Storage row deleted directly in the database

- **WHEN** a storage is deleted directly in the database while a database backup config or a retained database backup references it
- **THEN** the retained references refuse the deletion rather than cascade-erasing the records through which its files are found

#### Scenario: Storage with reachable pending cleanup is deleted

- **WHEN** a storage without other references has unresolved files, and the deletion does not confirm abandonment of cleanup
- **THEN** the response is 409 with code `cleanup_pending`, a warning is offered, nothing changes, and the provider is not called

#### Scenario: User chooses to wait

- **WHEN** the user chooses "Wait" in the cleanup warning
- **THEN** the warning closes without a deletion request with abandonment, and background cleanup continues

#### Scenario: User explicitly deletes during cleanup

- **WHEN** a user with permissions chooses "Delete anyway" for a storage without other references that has queued files
- **THEN** the storage and its obligations are deleted together, the response is 204, and the abandonment of cleanup is recorded in the audit log
- **AND** the request does not finish cleaning up the files and does not delete the external bucket or folder

#### Scenario: Storage with an unreachable provider is deleted

- **WHEN** the provider is unavailable, and the user confirms abandonment of cleanup
- **THEN** the deletion succeeds without waiting for the provider, and the audit records the unresolved work

#### Scenario: A previously empty queue receives work

- **WHEN** an obligation is registered after the client read an empty queue but before its ordinary deletion request is checked
- **THEN** the deletion returns `cleanup_pending` and does not lose the new work

#### Scenario: A worker returns after abandonment

- **WHEN** an attempt claimed at the provider responds after the explicit deletion is committed
- **THEN** it does not restore its queue record and does not schedule another attempt

#### Scenario: Storage deletion fails after removing obligations

- **WHEN** the storage deletion transaction fails after changing its obligations
- **THEN** the storage, the keys, the obligations and the absence of an audit event about a successful abandonment are restored together

#### Scenario: An unused storage has no obligations

- **WHEN** a user deletes a storage without other references and with an empty queue, without confirming abandonment of cleanup
- **THEN** the deletion returns 204 without contacting the provider

#### Scenario: Storage is deleted while a write to it is still running

- **WHEN** a storage without other references has a protected write, and the user asks to delete it
- **THEN** a deletion without explicit abandonment of cleanup returns `cleanup_pending` and does not touch the file
- **AND** a deletion with explicit confirmation can delete the storage and its obligations, warning that the files of this write may remain

#### Scenario: Workspace containing such a storage is deleted

- **WHEN** a workspace without databases, without database-backup references and without the last Databasus backup destination is deleted, and one of its storages has unresolved cleanup
- **THEN** the whole deletion returns `cleanup_pending`, without implicitly abandoning the files and without showing a raw constraint error

#### Scenario: Databasus destination and database references both prevent deletion

- **WHEN** an editor deletes the only Databasus backup destination, which has retained database backups and a cleanup queue
- **THEN** the response is 409 with code `databasus_backup_in_use`, no record changes, and the provider is not called
- **AND** after root admin turns off Databasus backups to this storage, it stops being a destination, and the database-backup references still give `in_use` before the cleanup check

#### Scenario: A non-last destination with queued cleanup is deleted

- **WHEN** a user deletes one of several Databasus backup destinations that nothing else references but that has files in the cleanup queue, without abandonment of cleanup
- **THEN** the response is 409 with code `cleanup_pending`, and the storage remains a destination
