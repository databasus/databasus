# storages Specification

## Purpose
Defines the storages of a workspace: how a storage is created, changed, tested, moved to another workspace and deleted, how its secrets are kept, and who may test settings that are not saved yet.

## Requirements

### Requirement: A saved storage is returned without its secrets

Creating a storage SHALL answer `201` with the storage as it was saved: its ID, workspace, name, type and settings. Reading a storage, listing storages, creating one and changing one SHALL never return a secret, neither in clear text nor encrypted. The secrets are the S3 access key and secret key, the NAS password, the Azure Blob connection string and account key, the FTP password, the SFTP password and private key. Every other setting SHALL be returned as it was saved.

#### Scenario: Creating an S3 storage

- **WHEN** a member of a workspace creates an S3 storage with a bucket, a region, an access key and a secret key
- **THEN** the response is `201` with the storage's ID, name, type, bucket and region, and the body contains neither key in any form

#### Scenario: Listing storages with secrets

- **WHEN** a member lists the storages of a workspace that has an SFTP storage with a password and a private key
- **THEN** the list shows the SFTP storage with its host, port, user name and path, and without the password and the private key

### Requirement: Changing a storage keeps the secrets the request leaves out

Changing a storage SHALL replace its name and settings with those in the request, except a secret the request leaves out, which SHALL keep its stored value, unless the request changes the storage's resource address as the `secret-handling` spec describes. For SFTP, this preservation SHALL apply only to credentials included in the explicitly submitted authentication-method set; excluded credentials SHALL be removed. A selected SFTP credential missing from both the request and stored settings SHALL cause `400` with `code` `invalid_request` and SHALL change nothing. The S3 and Azure Blob prefixes SHALL be fixed when the storage is created, because every stored file is named under them: an update with another prefix SHALL get `400` with `code` `invalid_request` and SHALL change nothing.

#### Scenario: Renaming an S3 storage

- **WHEN** a member changes the name of an S3 storage and sends its bucket and region without the keys
- **THEN** the storage has the new name, and the next backup to it authenticates with the stored keys

#### Scenario: Changing the S3 prefix

- **WHEN** a member changes a saved S3 storage and sends another prefix
- **THEN** the response is `400` with `code` `invalid_request`, and the storage keeps its prefix

#### Scenario: Renaming a key-based SFTP storage without secrets

- **WHEN** a member renames an SFTP storage, retains private-key authentication and omits the private key
- **THEN** the name changes and the stored private key remains unchanged
- **AND** reading the storage reports private-key authentication without returning the key

#### Scenario: Switching SFTP authentication to a password

- **WHEN** a member selects password authentication, excludes private-key authentication and supplies a password or already has one stored
- **THEN** saving retains or replaces the selected password and removes the private key
- **AND** a subsequent read reports only password authentication

#### Scenario: Switching SFTP authentication to a private key

- **WHEN** a member selects private-key authentication, excludes password authentication and supplies a private key or already has one stored
- **THEN** saving retains or replaces the selected private key and removes the password
- **AND** a subsequent read reports only private-key authentication

#### Scenario: A newly selected credential is missing

- **WHEN** a member selects a method without supplying its credential and that credential is not already stored
- **THEN** the response is `400` with `code` `invalid_request`, and all stored settings and credentials remain unchanged

#### Scenario: An SFTP storage moved to another host without its credential

- **WHEN** a member changes the host of an SFTP storage, retains private-key authentication and omits the private key
- **THEN** the response is `400` with `code` `invalid_request`, and the storage keeps its host and its private key

### Requirement: A saved storage keeps its type

A storage's type SHALL be fixed when it is created. Changing a storage with settings of another type SHALL get `400` with `code` `invalid_request` and SHALL change nothing. The edit form SHALL show the type of a saved storage without letting the user change it. A user who needs another kind of storage SHALL create a new storage and point the backup configs at it.

#### Scenario: Local storage sent with S3 settings

- **WHEN** a member changes a saved local storage and sends S3 settings
- **THEN** the response is `400` with `code` `invalid_request`, and the storage is still the same local storage

#### Scenario: Editing a saved storage in the form

- **WHEN** a member opens the edit form of a saved S3 storage
- **THEN** the form shows the type S3 and offers no way to choose another type

### Requirement: Invalid settings are refused without a change

Creating or changing a storage with an empty name, a missing required setting or a setting its provider rejects SHALL get `400` with `code` `invalid_request` and SHALL change nothing. The provider rules that exist today SHALL keep applying: an S3 storage needs a bucket and both keys; NAS, FTP and SFTP storages need a host, a port between 1 and 65535 and a user name, NAS also a share, NAS and FTP a password, SFTP a password or a private key; an Azure Blob storage needs a container and, by its authentication method, a connection string or an account name with an account key.

#### Scenario: S3 storage without a bucket

- **WHEN** a member creates an S3 storage without a bucket
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Invalid change of a saved storage

- **WHEN** a member changes an FTP storage and sends the port `70000`
- **THEN** the response is `400` with `code` `invalid_request`, and the storage keeps its previous port

### Requirement: Storages are listed per workspace in name order

The storages of a workspace SHALL be listed in pages, ordered by name and then by ID. A page SHALL hold at most the requested number of storages and SHALL point to the next page while more storages remain. Listing SHALL need the workspace's ID.

#### Scenario: Workspace with more storages than one page

- **WHEN** a workspace has three storages named `b`, `a` and `c`, and a member lists them two per page
- **THEN** the first page holds `a` and `b` and points to a next page, and the next page holds `c` and points to none

### Requirement: A connection test only reports its outcome

Testing a saved storage with its applicable preconditions met SHALL run its provider's connection check with the stored settings, and SHALL answer `200` with the outcome: connected, or not connected together with the error the storage gave. Local storage SHALL check only its destination. Other providers SHALL keep their checks, including probe writes and removal for S3 and Azure Blob. A viewer of the workspace SHALL be allowed to test a saved storage. A test SHALL change nothing in the saved storage, its secrets included. A storage recovered from a Databasus backup SHALL be tested like any other storage, and the test SHALL NOT be a precondition for using it.

For saved S3 tests the client SHALL supply the `probeRevision` returned with the displayed storage, even when explicit protection is disabled. After authorization, an omitted revision SHALL return 400 `invalid_request` with a field error on `probeRevision`. A stale revision SHALL return 409 `storage_test_changed`. Neither case SHALL contact the provider. The test SHALL use the exact settings snapshot that matched the revision. Other providers SHALL require no revision.

#### Scenario: Test of a working storage

- **WHEN** a viewer tests a saved local storage whose destination is writable
- **THEN** the response is `200` and reports the storage as connected without changing the saved storage

#### Scenario: Test of a storage that refuses the write

- **WHEN** a member supplies the current revision when testing a saved S3 storage whose bucket does not exist
- **THEN** the response is `200` and reports the storage as not connected with an error that names the missing bucket

#### Scenario: Test of a recovered local storage

- **WHEN** an editor tests a local storage right after a Databasus recovery
- **THEN** the response reports the outcome of the ordinary check and no column of the storage changes

#### Scenario: An instance temporary folder error does not describe a local destination

- **WHEN** a member tests a saved local storage with a writable destination while the instance temporary folder is unavailable
- **THEN** the response is `200` and reports the storage as connected

#### Scenario: The saved destination or minimum changes

- **WHEN** an editor changes the bucket, enables protection or increases the minimum after a viewer loads the settings
- **THEN** testing the stale view returns 409 without a provider call
- **AND** the interface reloads the storage and requires a fresh action before a new test

#### Scenario: A client omits the revision

- **WHEN** an authorized client tests a saved S3 storage without sending the revision
- **THEN** the request returns 400 with a field error on `probeRevision` and makes zero provider calls

### Requirement: Unsaved settings can be tested before saving

Testing settings that are not saved yet SHALL run the same connection check with the request's settings and SHALL answer with the outcome, like a test of a saved storage. When the request names a saved storage of the same workspace, a secret the request leaves out SHALL be taken from that storage, unless the request changes the storage's resource address as the `secret-handling` spec describes. For SFTP, this fallback SHALL apply only to credentials included in the explicitly submitted authentication-method set; excluded credentials SHALL NOT be taken from the named storage or tried during the test. A selected SFTP credential missing from both the request and stored settings SHALL cause `400` with `code` `invalid_request` before connecting. When it names a storage that does not exist or belongs to another workspace, the test SHALL get `404` with `code` `not_found`, and nothing SHALL leave the backend. When it names a storage of another type than the request's settings, or an S3 or Azure Blob storage with another prefix, the test SHALL get `400` with `code` `invalid_request`, and nothing SHALL leave the backend, so the stored secrets of one storage never reach settings that a save of it would refuse. Such a test SHALL change no saved storage. Settings that a save would refuse SHALL get `400` with `code` `invalid_request`, and nothing SHALL leave the backend. The existing requirement that only users allowed to change storages can test unsaved settings SHALL remain in force.

#### Scenario: New storage tested from the form

- **WHEN** a member fills in an FTP storage in the form and tests it before saving
- **THEN** the backend connects to the entered FTP server with the entered user name, and the workspace has no new storage

#### Scenario: Edited storage tested with its stored secret

- **WHEN** a member edits the path of a saved SFTP storage, retains password authentication and tests the form without entering the password
- **THEN** the backend signs in to the SFTP server with the stored password and creates the new path there, and the saved storage keeps its old path

#### Scenario: Saved storage tested at another address

- **WHEN** a member tests unsaved NAS settings that name a saved NAS storage of the workspace and another host, without a password
- **THEN** the response is `400` with `code` `invalid_request`, and no connection reaches that host

#### Scenario: Storage of another workspace named in the test

- **WHEN** a member of one workspace tests unsaved NAS settings without a password and names a NAS storage of another workspace
- **THEN** the response is `404` with `code` `not_found`, and no connection leaves the backend

#### Scenario: Storage of another type named in the test

- **WHEN** a member tests unsaved FTP settings without a password and names a saved SFTP storage of the same workspace
- **THEN** the response is `400` with `code` `invalid_request`, and no connection leaves the backend

#### Scenario: Excluded SFTP credential is already stored

- **WHEN** a member submits a private-key-only test against a storage with a saved password
- **THEN** the saved password is not used, and the test uses a supplied or retained private key or rejects a missing key before connecting
- **AND** the saved credentials remain unchanged

### Requirement: Only a user who may change storages tests unsaved settings

Testing unsaved storage settings SHALL need the right to change the workspace's content. A test with the ID of a saved storage uses that storage's stored secrets with the other settings the request names, and a test without an ID makes the backend connect wherever the request points, so a user who may only view the workspace SHALL get `403` with `code` `permission_denied`, and no connection SHALL leave the backend.

#### Scenario: Viewer tests settings with a saved storage's ID

- **WHEN** a viewer of a workspace tests NAS settings that name a host of the viewer's choice and the ID of a saved NAS storage of the workspace, without a password
- **THEN** the response is `403` with `code` `permission_denied`, and no connection reaches that host

### Requirement: A storage that backups use cannot be deleted

After the ordinary permission check, deletion SHALL first check whether it removes the last Databasus backup destination, and only then database-backup references and unfinished cleanup. For a workspace, `workspace_not_empty` comes before this check, as `workspace-deletion` describes. A deletion removes the last destination when there were destinations before it and the storage or workspace being deleted holds all of them. Such a deletion SHALL get 409 with code `databasus_backup_in_use` and change nothing, even if database backups also use the storage. If there are no destinations at all, this check does not stop the deletion.

After a refusal, the interface SHALL explain the reason. For a storage this means: a Databasus backup goes to it, there are no other destinations, and first another destination is needed or root admin must turn off Databasus backups to this storage. In every-storage mode, any new storage becomes another destination. For a workspace this means: its storages hold all Databasus backup destinations, and first root admin must turn off backups to them or add a destination outside this workspace. In both cases root admin gets a direct route to the Databasus backups section.

If the storage being deleted is one of several destinations, the deletion SHALL succeed under the ordinary permissions and with the ordinary deletion confirmation, without a separate confirmation about the Databasus backup and without root admin. The storage leaves the manual selection and the exclusions in the same transaction as the deletion. If the deletion is refused for another reason, the destinations and settings SHALL remain unchanged. When the deletion does not remove the last destination, any of three SHALL give 409 with code `in_use`: the storage is in the storage list of a database's backup config, it holds a logical backup copy, or it holds a physical backup artifact copy. Either copy counts in any status (`PENDING`, `STORED` or `FAILING`). A physical backup artifact is a full or incremental backup with its manifest, a WAL segment or a timeline history file.

A deletion SHALL NOT remove the last destination that an already committed settings change or another deletion left. Root admin can still save settings that leave zero destinations: that stops protection under the rules of `databasus-backup-alerts`. Databasus archives in the deleted storage are not erased, and its entries in the Databasus backup history become unavailable. Deleting a storage without other references SHALL follow the cleanup confirmation rules of `storage-file-cleanup`: queued files require explicit abandonment of cleanup, and a successful deletion answers 204. Abandoning cleanup SHALL NOT override either the remaining references or the protection of the last destination.

#### Scenario: Storage used by a backup config

- **WHEN** a member deletes a storage that is in the storage list of the backup config of a database of this workspace, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, the storage stays in the list and remains a destination if it was one

#### Scenario: Storage holds only copies

- **WHEN** a member deletes a storage that is in no storage list but still holds a stored copy of a logical backup, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, and the storage and the copy remain

#### Scenario: Storage holds only physical copies

- **WHEN** a member deletes a storage that is in no storage list but still holds a pending copy of a WAL segment of a physical database whose storage list is cleared, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, and the storage and the copy remain

#### Scenario: Unused storage

- **WHEN** a member deletes a storage that nothing references, that has no files in the deletion queue, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 204, and the storage is no longer in the list

#### Scenario: Storage is deleted after a storage write incident

- **WHEN** a storage write incident was open for a database and storage B, the user removed B from the database's storage list, B holds neither copies nor files in the deletion queue, and deleting B does not remove the last Databasus backup destination
- **THEN** the response is 204, because removing B from the list already closed the incident

#### Scenario: Storage is deleted while Databasus backup has no destinations

- **WHEN** every-storage mode is off, the manual selection is empty, and a member deletes a storage that nothing references
- **THEN** the response is 204

#### Scenario: One of several Databasus backup destinations is deleted

- **WHEN** a workspace editor who is not root admin deletes a storage that is one of three Databasus backup destinations and is used by nothing else
- **THEN** the interface shows only the ordinary storage deletion confirmation, without a separate confirmation about the Databasus backup, the API answers 204, and the two other storages remain destinations
- **AND** the Databasus archives in the deleted storage are not erased

#### Scenario: Selected Databasus backup destination

- **WHEN** a user with edit permission deletes a storage that is the only Databasus backup destination
- **THEN** the response is 409 with code `databasus_backup_in_use`, nothing changes, and the interface explains that root admin must first turn off Databasus backups to this storage

#### Scenario: Databasus backup history remains after deselection

- **WHEN** root admin turned off Databasus backups to a storage, and later an editor deletes it with no other references and no cleanup queue
- **THEN** the deletion succeeds, Databasus backup objects are not erased automatically, and the Databasus backup history no longer offers this storage as accessible

#### Scenario: Excluded storage is deleted

- **WHEN** every-storage mode is on, and a user deletes an excluded storage that is used by nothing else
- **THEN** the response is 204, and the storage disappears from the exclusions

#### Scenario: Workspace holds every destination

- **WHEN** a user deletes a workspace whose storages hold all Databasus backup destinations
- **THEN** the response is 409 with code `databasus_backup_in_use`, and nothing changes
- **AND** the interface explains that this workspace's storages hold all Databasus backup destinations, and root admin gets a route to the Databasus backups section

#### Scenario: Storage has both database and Databasus backup uses

- **WHEN** an editor deletes the only Databasus backup destination, which has a database backup config, retained database backups and a cleanup queue
- **THEN** the response is 409 with code `databasus_backup_in_use` regardless of cleanup abandonment, and nothing changes
- **AND** after root admin turns off Databasus backups to this storage, another attempt gets `in_use` while the database-backup references remain

#### Scenario: Two last destinations are deleted at once

- **WHEN** the Databasus backup has two destinations, and two users delete both at the same time
- **THEN** one deletion succeeds, the other gets 409 with code `databasus_backup_in_use`, and one destination remains

#### Scenario: Deletion races destination selection

- **WHEN** there are two destinations, A and B, root admin saves an exclusion of A, and another user deletes B at the same time
- **THEN** if the save is committed first, the deletion of B gets 409 with code `databasus_backup_in_use`, and B remains the only destination
- **AND** if the deletion of B is committed first, the save of the exclusion of A succeeds, no destinations remain, and a stopped-protection incident opens immediately

### Requirement: A storage moves to another workspace only with its databases

Transferring a storage SHALL require the right to change content in both the storage's workspace and the target workspace. A transfer SHALL get `409` with `code` `in_use` and SHALL change nothing while the storage is in the storage list of the backup config of a database outside the target workspace, or holds a logical backup copy or a physical backup artifact copy of such a database in any status. Transferring a database together with its storages SHALL move the database and every storage of its list, and SHALL leave the database's storage list unchanged.

#### Scenario: Unused storage to another workspace

- **WHEN** a user who is a member of two workspaces transfers an unused storage from the first to the second
- **THEN** the storage is listed in the second workspace and no longer in the first

#### Scenario: Storage still used in its workspace

- **WHEN** a member transfers a storage that is in the storage list of the backup config of a database of its current workspace, in any position of the list
- **THEN** the response is `409` with `code` `in_use`, and the storage stays in its workspace

#### Scenario: Storage holds only copies of a database

- **WHEN** a member transfers to another workspace a storage that is in no storage list but holds a logical backup copy of a database of its current workspace
- **THEN** the response is `409` with `code` `in_use`, and the storage and the copy stay in their workspace

#### Scenario: Storage holds only physical copies of a database

- **WHEN** a member transfers to another workspace a storage that is in no storage list but holds a stored copy of a full physical backup of a database of its current workspace whose storage list is cleared
- **THEN** the response is `409` with `code` `in_use`, and the storage and the copy stay in their workspace

#### Scenario: Target workspace where the user is a viewer

- **WHEN** a member of the storage's workspace who is only a viewer of the target workspace transfers the storage
- **THEN** the response is `403` with `code` `permission_denied`, and the storage stays in its workspace

#### Scenario: Database transferred with its storage

- **WHEN** a member transfers a database to another workspace and asks to take its storages along
- **THEN** the database and every storage of its list are in the target workspace, and the database's backup config still lists them

### Requirement: An upgrade keeps every storage's secrets

Upgrading Databasus SHALL keep every stored secret of every supported storage as it was, encrypted values included, so each storage reads and writes with the secrets saved before the upgrade.

#### Scenario: S3 keys and SFTP key after the upgrade

- **WHEN** an instance has an S3 storage with encrypted keys and an SFTP storage with an encrypted private key, and it is upgraded to this release
- **THEN** all stored values are unchanged, and a connection test of the S3 storage authenticates with the keys saved before the upgrade

### Requirement: Storage secrets stay encrypted and untouched by tests

Every secret of a storage SHALL be stored encrypted with the instance's master key, whether it was entered by the user or produced by the backend. No operation SHALL write a storage's secret to the database in clear text.

Connection tests SHALL preserve all saved settings and secrets, including their encrypted representations. They SHALL NOT persist credentials changed in memory during a probe or rewrite any storage or provider-settings column.

#### Scenario: Connection test writes nothing

- **WHEN** a member tests a saved S3 storage and then a saved local storage
- **THEN** no column of either storage or of its provider settings changes, so no test can store a credential that the backend changed in memory

### Requirement: S3 storage classes are provider-defined settings

Creating, reading, changing and testing an S3-compatible storage SHALL accept a storage class supplied by the user without restricting it to the application's suggested classes. The application SHALL preserve and pass that value to the storage service exactly. An omitted or empty class SHALL select the bucket's default. The edit form SHALL allow a custom class and SHALL preserve an existing custom class when another field changes.

A remote service's rejection of an unsupported class SHALL be reported through the normal connection-test or backup failure outcome; it SHALL NOT be silently retried with a different class.

#### Scenario: Saving a custom class

- **WHEN** a member creates an otherwise valid S3 storage with class COLD
- **THEN** creation succeeds and reading the storage returns COLD

#### Scenario: Editing another field

- **WHEN** a member renames a storage whose class is DEEP_ARCHIVE without changing that class
- **THEN** the saved storage still uses DEEP_ARCHIVE

#### Scenario: Default class

- **WHEN** a member saves an S3 storage without a class or with an empty class
- **THEN** writes leave the class choice to the bucket

#### Scenario: Provider rejects the class

- **WHEN** the storage service rejects the configured class during a connection test
- **THEN** the test reports the provider failure and the saved class stays unchanged

### Requirement: SFTP settings declare their authentication methods without revealing credentials

SFTP create, update and unsaved-test requests SHALL contain `authMethods`, a nonempty set drawn from `PASSWORD` and `PRIVATE_KEY`. Duplicate, unsupported, empty or absent method sets, empty supplied credentials and credentials supplied for an excluded method SHALL get `400` with `code` `invalid_request`. Reading, listing, creating and changing a storage SHALL report the methods represented by its persisted credentials without returning either credential. The interface SHALL display and edit password-only, private-key-only and dual-credential settings without inferring the method from secret fields. Existing role and workspace access rules SHALL remain in force.

#### Scenario: Reading a password-only storage

- **WHEN** a member reads an SFTP storage with a stored password and no private key
- **THEN** its settings report only `PASSWORD`, and neither secret is present

#### Scenario: Reading a key-only storage

- **WHEN** a member reads an SFTP storage with a stored private key and no password
- **THEN** its settings and interface report only `PRIVATE_KEY`, and neither secret is present

#### Scenario: Reading a dual-credential storage

- **WHEN** a member reads an SFTP storage that already has both credentials
- **THEN** both methods are reported and displayed, without exposing or removing either credential

#### Scenario: A caller omits the method set

- **WHEN** a create, update or unsaved-test request omits SFTP `authMethods`
- **THEN** it receives `400` with `code` `invalid_request`, no credential is inferred and no connection leaves the backend

#### Scenario: A credential contradicts the selected methods

- **WHEN** a request selects only password authentication but supplies a private key
- **THEN** it receives `400` with `code` `invalid_request`, changes nothing and connects nowhere

### Requirement: SFTP testing uses the exact credentials that saving would select

An unsaved SFTP test SHALL resolve each selected method from its supplied credential or, unless the request changes the storage's resource address as the `secret-handling` spec describes, the named storage's corresponding stored credential. It SHALL NOT try an excluded method or use one method's credential to satisfy another. An invalid selection SHALL be rejected before connecting. Testing SHALL NOT remove, replace or persist any credential, even when the connection succeeds. Saved-storage tests SHALL retain the exact persisted method set. Existing permissions and checks on the named storage's workspace and type SHALL continue to apply before any connection.

#### Scenario: Testing a switch before saving

- **WHEN** a member tests private-key-only settings against a password-based saved storage and supplies a private key
- **THEN** the connection uses only that key
- **AND** the saved password and saved method set remain unchanged

#### Scenario: An excluded password would make the test pass

- **WHEN** a storage has a valid saved password but a private-key-only test supplies a key that the server rejects
- **THEN** the test reports failure without trying the saved password

#### Scenario: Testing a retained credential

- **WHEN** a member tests a new path while retaining the saved method set and omitting its credentials
- **THEN** the test uses those selected saved credentials and changes no stored path or secret

#### Scenario: Testing at another host without a selected credential

- **WHEN** a member tests settings that name a saved SFTP storage and another host, retains the saved method set and omits its credentials
- **THEN** the response is `400` with `code` `invalid_request`, and no connection reaches that host

### Requirement: SFTP upgrades and unrelated edits preserve existing credentials

Upgrading SHALL derive authentication methods from the existing stored credentials without rewriting or deleting them. Changing the name, path or other settings outside the resource address and the credentials while retaining the reported method set SHALL preserve every encrypted credential value, including a storage with both credentials. Supplying one selected credential SHALL replace only that credential; another selected credential that is omitted SHALL remain unchanged, unless the request changes the storage's resource address as the `secret-handling` spec describes. Only a successful explicit method change SHALL remove an excluded credential.

#### Scenario: A dual-credential storage is renamed after upgrade

- **WHEN** an existing storage with both credentials is read and renamed with both methods selected and neither secret supplied
- **THEN** both encrypted values remain unchanged and a subsequent read reports both methods

#### Scenario: One credential is replaced

- **WHEN** a member retains both methods and supplies a replacement password without a private key
- **THEN** only the password is replaced and both methods remain selected

#### Scenario: One credential is replaced at another host

- **WHEN** a member retains both methods, changes the host and supplies a password without a private key
- **THEN** the response is `400` with `code` `invalid_request` and a field error for the private key, and the host and both credentials stay unchanged

### Requirement: The storage form asks for a secret again after an address change

While the resource address of a saved storage in the edit form differs from the saved one, as the `secret-handling` spec defines it, the form SHALL require each secret that the settings in the form use before it offers the test and the save, and SHALL show under each such empty field a message that the address changed and the secret must be entered again. The SFTP form SHALL NOT show its saved-credential text for such a field. When the address returns to the saved value, the message SHALL disappear, the secret SHALL stop being required and the SFTP form SHALL show its saved-credential text again. A value the user typed SHALL stay in the field and be sent in the request. A secret that the settings in the form do not use SHALL stay optional.

#### Scenario: Endpoint changed in the form

- **WHEN** a member changes the endpoint of a saved S3 storage in the form and leaves the keys empty
- **THEN** the message appears under both key fields, and the test and save controls are unavailable

#### Scenario: Endpoint returned to the saved value

- **WHEN** a member changes the endpoint of a saved S3 storage in the form and then restores its saved value
- **THEN** the address-change messages disappear and stored keys can be reused
- **AND** the test control is available only if the settings are valid, so restoring an invalid saved endpoint keeps testing disabled

#### Scenario: Address returned after a secret was typed

- **WHEN** a member changes the host of a saved FTP storage, types a password and then restores the saved host
- **THEN** the password stays in the field, and the test request carries it

#### Scenario: A change outside the address in the form

- **WHEN** a member changes the path of a saved FTP storage in the form and leaves the password empty
- **THEN** the test control is available, and the request omits the password

#### Scenario: NAS host changed in the form

- **WHEN** a member changes the host of a saved NAS storage in the form and leaves the password empty
- **THEN** the message appears under the password field, and the test control is unavailable

#### Scenario: SFTP host changed with one method selected

- **WHEN** a member changes the host of a saved SFTP storage with both credentials, selects only private-key authentication and leaves the private key empty
- **THEN** the message appears under the private key field, no saved-credential text is shown, no password is required, and the test control is unavailable

#### Scenario: Azure address changed with account key authentication

- **WHEN** a member changes the endpoint or the account name of a saved Azure Blob storage with account key authentication and leaves the account key empty
- **THEN** the message appears under the account key field, and the test control is unavailable

#### Scenario: Azure address changed with a connection string

- **WHEN** a member changes the endpoint of a saved Azure Blob storage that uses a connection string and leaves the connection string empty
- **THEN** no secret is required, and the test control is available

### Requirement: Skipping SFTP host key verification has a visible security warning

Whenever the SFTP host key verification option is visible in the storage editor, the interface SHALL show adjacent explanatory text warning that skipping verification reduces security. The warning SHALL be visible without hovering, focusing or enabling the option, SHALL be available as the checkbox's accessible description and SHALL use the selected interface language in each of the six supported languages.

#### Scenario: Reviewing the option before enabling it

- **WHEN** a user opens the SFTP editor with host key verification enabled and expands the advanced settings
- **THEN** the unchecked option to skip verification has a visible warning that skipping verification reduces security
- **AND** assistive technology can read that warning as the checkbox's description

#### Scenario: Editing settings that already skip verification

- **WHEN** a user opens the SFTP editor with the option to skip host key verification already enabled
- **THEN** the advanced settings show the checked option and its security warning immediately

#### Scenario: Displaying the warning in each supported language

- **WHEN** a user views the SFTP host key verification option in any of the six supported interface languages
- **THEN** the visible warning and the checkbox's accessible description use that language

### Requirement: Only a storage editor can abandon its cleanup

Abandoning cleanup SHALL require an authenticated actor with permission to edit the storage's workspace. The acknowledgement SHALL NOT bypass authentication, workspace isolation or storage-in-use restrictions. Refusals SHALL reveal no queue contents, paths or provider information. An instance administrator SHALL retain the existing workspace-access privileges.

#### Scenario: No session acknowledges abandonment

- **WHEN** an unauthenticated request deletes a storage with explicit abandonment
- **THEN** the response is 401 with code `unauthenticated`, and nothing changes

#### Scenario: Another workspace acknowledges abandonment

- **WHEN** a non-admin without membership in the storage's workspace requests explicit deletion
- **THEN** the response is 404 with code `not_found`, revealing no cleanup information

#### Scenario: A viewer acknowledges abandonment

- **WHEN** a workspace viewer without editing permission requests explicit deletion
- **THEN** the response is 403 with code `permission_denied`, and the storage and its work remain

#### Scenario: An administrator deletes an unused storage

- **WHEN** an instance administrator without workspace membership explicitly deletes an unused storage with pending work
- **THEN** deletion is authorized under the existing administrator privileges and follows the same abandonment audit rules

### Requirement: Built-in Google Drive storage is unavailable

The supported built-in storage types SHALL be local, S3-compatible, NAS, Azure Blob, FTP and SFTP. The public API SHALL NOT advertise or accept `GOOGLE_DRIVE` settings. Creating, updating or testing unsaved settings with that type SHALL return 400 with code `invalid_request`, SHALL change nothing and SHALL make no request to Google. The interface SHALL offer no Google Drive storage option, editor, details or storage authorization flow. Visiting the retired storage callback SHALL follow ordinary unknown-route behavior without exchanging an authorization code or creating or changing a storage. Google account sign-in SHALL retain its existing behavior.

#### Scenario: A caller submits retired settings

- **WHEN** a caller submits `GOOGLE_DRIVE` settings to storage creation, update or the unsaved connection test
- **THEN** the response is 400 with code `invalid_request`, nothing changes and no request reaches Google

#### Scenario: A user chooses storage

- **WHEN** a user chooses a storage provider in the storage list or the editor opened from backup settings
- **THEN** Google Drive is absent and the remaining supported providers are available under their existing permissions

#### Scenario: An old storage callback arrives

- **WHEN** a browser visits the retired Google Drive storage callback with an authorization code
- **THEN** the application follows its ordinary unknown-route behavior without exchanging the code or mutating storage

#### Scenario: Google account sign-in remains available

- **WHEN** a user signs in through a configured Google identity provider
- **THEN** the existing account sign-in flow continues to work independently of storage support

### Requirement: Public materials no longer offer Google Drive storage

The website and README in every supported language SHALL contain no Google Drive storage mentions, setup instructions, provider links or images. Retired setup addresses SHALL have no dedicated page or redirect and SHALL return the website's ordinary not-found response. Navigation, search-engine metadata, structured data, machine-readable page listings and language alternatives SHALL contain no links to those retired pages. Public materials SHALL continue to describe supported storage providers accurately.

Current project documentation SHALL contain no explanations about historical Google Drive support, its removal or upgrade recovery. Recovery guidance SHALL remain in startup and migration diagnostics, with its behavior and regression coverage defined by the internal-database-migrations and upgrade-test specifications.

#### Scenario: Reading public materials in any language

- **WHEN** a reader opens the home page, storage documentation, installation instructions, comparison pages or README in any supported language
- **THEN** no content offers or refers to Google Drive storage and the remaining provider descriptions and links are valid

#### Scenario: Reading current project documentation

- **WHEN** a reader opens the architecture, testing or other current project documentation
- **THEN** it contains no explanation of historical Google Drive support, its removal or upgrade recovery
- **AND** an upgrade blocked by a Google Drive storage still gives the recovery diagnostic required by the internal-database-migrations specification

#### Scenario: Opening retired setup addresses

- **WHEN** a reader requests either former Google Drive setup address or a former localized setup page
- **THEN** the website returns its ordinary not-found response without a Google Drive guide or redirect

#### Scenario: Discovering documentation pages

- **WHEN** a consumer reads the website's navigation, sitemap, machine-readable page listing or language alternatives
- **THEN** none points to a retired Google Drive page

### Requirement: Rclone storage is unavailable

The supported storage types SHALL be local, S3-compatible, NAS, Azure Blob, FTP and SFTP. The public API SHALL NOT advertise or accept `RCLONE` settings. An authenticated caller with permission to edit the workspace submitting that type to storage creation, update or the unsaved connection test SHALL receive `400` with code `invalid_request`, even if the caller is an instance admin. The request SHALL change nothing and SHALL make no storage connection or read any local file named by the supplied configuration. The interface SHALL offer no rclone storage option, editor, details or configuration documentation link, including when storage creation is opened from backup settings. Supported types SHALL retain their validation, secret handling, connection tests and permissions.

#### Scenario: An instance admin submits rclone settings

- **WHEN** an instance admin submits `RCLONE` settings to storage creation, update or the unsaved connection test
- **THEN** the response is `400` with code `invalid_request`, nothing changes and no configured destination or local file is accessed

#### Scenario: A workspace member submits rclone settings

- **WHEN** a member allowed to edit workspace content submits `RCLONE` settings
- **THEN** the response rejects the unsupported type with `400 invalid_request` rather than treating it as an admin-only provider

#### Scenario: A user chooses a storage provider

- **WHEN** a user opens storage creation from the storage list or backup settings
- **THEN** local, S3-compatible, NAS, Azure Blob, FTP and SFTP are available and rclone is absent

### Requirement: Public storage descriptions offer only supported destinations

The website and README in every supported language SHALL contain no rclone or Dropbox storage offers, configuration instructions, provider images, provider links or claims of access to more than 70 providers. This SHALL include visible text, provider comparisons, search metadata, structured data and machine-readable page listings. Prominent home-page and README storage summaries SHALL replace unsupported destinations with supported ones such as SFTP, FTP or Azure Blob Storage, keeping approximately their existing text length and preserving surrounding markup. The result SHALL remain readable at narrow and wide viewport sizes without clipped or overflowing text.

Current project documentation and code comments SHALL describe current behavior without historical rclone support, removal notices or upgrade recovery explanations. Recovery guidance SHALL remain in startup and migration diagnostics and its behavioral specifications. Historical migrations and focused refusal and recovery tests SHALL remain available; OpenSpec history SHALL NOT be rewritten to remove historical references.

#### Scenario: Reading public materials in any language

- **WHEN** a reader opens a home page, database-backup page, storage documentation, security page, comparison page or README in any supported language
- **THEN** storage descriptions offer supported destinations without rclone, Dropbox or the broad provider-count claim

#### Scenario: A machine reads website metadata

- **WHEN** a consumer reads page metadata, structured data or the machine-readable documentation listing
- **THEN** none advertises rclone or Dropbox support

#### Scenario: A prominent summary is rendered at different widths

- **WHEN** a home-page or README summary is rendered after replacing unsupported storage names
- **THEN** the surrounding structure is preserved and its text remains readable without clipping or overflow

#### Scenario: Reading current project documentation and comments

- **WHEN** a reader consults current architecture, glossary or code comments
- **THEN** they describe current behavior without explaining that rclone once existed or how its removal was implemented
- **AND** an operator blocked by existing storages still receives actionable runtime recovery guidance

### Requirement: S3 and Azure Blob uploads outlast temporary provider refusals

Saving a file to S3 or Azure Blob SHALL retry temporary refusals of repeatable requests. A temporary refusal is a request timeout (`408`), too many requests (`429`), any server error (`5xx`) or a network failure before the provider answers. The upload SHALL send the refused request again with the same content, after a delay that starts at one second, doubles with each further refusal of the same request and never exceeds 30 seconds. It SHALL give up on that request after ten such repeats, and the save SHALL then fail. These repeats SHALL come in addition to any short retries the storage client library makes. Each request gets a fresh budget once the provider accepts it, so refusals spread across a long upload never add up to a failure.

For S3 storage this SHALL cover every request of an upload that is safe to send twice: each piece of a file split into pieces, the start of each multipart object, a file stored as one object and the manifest of a file split into pieces. The request that completes a multipart object is not repeated by the upload. For Azure Blob storage it SHALL cover every request of an upload.

With an explicit S3 protection minimum, a single-object or manifest write SHALL be repeated after a temporary refusal only if the provider conclusively did not commit it. An uncertain commit, including a lost response, SHALL fail the upload with explicit Object Lock without replay at any layer. Multipart completion SHALL be sent only once for an object with explicit Object Lock. Ordinary S3 writes and multipart starts and pieces retain the retry rules above.

A save that fails after the repeats SHALL report which request failed and how many attempts it took. It SHALL leave the storage as any other failed save does, with no file published under the requested name.

#### Scenario: A piece is refused for longer than the storage client library retries

- **WHEN** an S3 storage answers the first several uploads of one piece of a large backup with `503 Service Unavailable` and accepts it within the repeat budget
- **THEN** the backup is saved, and reading it back returns exactly the bytes that were written

#### Scenario: A small file is refused for a while

- **WHEN** an S3 storage without an explicit minimum answers a WAL segment that fits in one piece with `503` several times and then accepts it
- **THEN** the WAL segment is saved and reads back intact

#### Scenario: An Azure Blob piece is throttled

- **WHEN** an Azure Blob storage answers uploads of one piece of a large backup with `503 Server Busy` more times than the storage client library retries, and then accepts it within the repeat budget
- **THEN** the backup is saved and reads back intact

#### Scenario: Refusals spread over a long upload

- **WHEN** different pieces of one upload are each refused a few times, and the total exceeds ten
- **THEN** the upload succeeds, because each piece has its own budget

#### Scenario: The provider stays unavailable

- **WHEN** the storage keeps answering one piece with `503` after ten repeats
- **THEN** the save fails with an error that names the piece and the number of attempts, and no file is published under the requested name

#### Scenario: An upload with explicit Object Lock is conclusively refused

- **WHEN** a provider temporarily rejects a single-object or manifest write with explicit Object Lock before committing it and accepts a retry within budget
- **THEN** the upload retries, verifies the committed version and succeeds

#### Scenario: An object with explicit Object Lock may have been committed

- **WHEN** the response is lost after a single-object write, manifest write or multipart completion with explicit Object Lock
- **THEN** the provider receives exactly one such request, the file remains unpublished and cleanup covers the uncertain result

### Requirement: Permanent refusals and cancellation end an upload at once

A refusal that is not temporary SHALL fail the save on its first occurrence, without a repeat by the upload. Examples are access denied, a missing bucket or container, and an invalid storage class. Cancelling a save SHALL end it promptly, both while a request is in flight and while the upload waits before a repeat.

#### Scenario: Access is denied

- **WHEN** an S3 storage answers the first piece of an upload with `403 AccessDenied`
- **THEN** the save fails after that single request, and nothing is left under the file's name

#### Scenario: Cancelled while waiting

- **WHEN** a backup is cancelled while its upload waits before repeating a refused piece
- **THEN** the save ends without waiting out the delay and reports the cancellation

### Requirement: Upload repeats are visible in the logs without exposing credentials

Every repeat after a temporary refusal SHALL produce a warning in the application log. The warning SHALL identify the stored file, the refused request and its piece number where there is one, the attempt number, the attempt limit and the provider's error. It SHALL contain no access key, secret key, connection string, account key, signature or request body.

#### Scenario: A refused piece is logged

- **WHEN** an upload repeats a piece after a `503`
- **THEN** the log has a warning with the object name, the piece number, the attempt and the limit, so an operator sees the struggling provider before any backup fails

#### Scenario: The warning carries no secrets

- **WHEN** an upload to an S3 storage with an access key and a secret key repeats a refused piece
- **THEN** neither key nor the request signature appears in the warning

### Requirement: Databasus backup selection does not elevate storage edit or transfer restrictions

Being a Databasus backup destination SHALL NOT change the ordinary permissions and checks for changing a storage's name, address or keys, or for transferring it between workspaces. A destination remains a reference to the same storage and follows a permitted transfer. Only root admin SHALL change the mode, the manual selection and the exclusions. An ordinary user affects the destinations only by creating and deleting storages under the ordinary permissions. A workspace editor SHALL NOT get access through the Databasus API to the full Databasus backup file or to the key. Choosing the membership of a shared workspace and the external storage account remains the owner's responsibility.

#### Scenario: Workspace editor changes a selected storage

- **WHEN** an ordinary workspace editor with the required permissions sends a valid change of a destination storage's settings
- **THEN** the change succeeds, and the next Databasus backup uses the current settings

#### Scenario: Workspace editor tries to change exclusions

- **WHEN** a workspace editor or an instance administrator who is not root admin sends a change of the Databasus backup mode, manual selection or exclusions
- **THEN** the response is 403 with code `permission_denied`, and the settings do not change

### Requirement: S3 objects stay within 5 GiB

Every object Databasus writes to an S3 storage SHALL be no larger than 5 GiB (5 × 1024³ bytes), whatever the size of the saved file and whichever S3-compatible provider holds the bucket. A file larger than that SHALL be stored as several objects described by a manifest, as large files already are. Files saved before this rule, whose objects may be larger, SHALL still read back intact and delete completely.

#### Scenario: A large backup is saved

- **WHEN** a backup of about 12 GiB is saved to an S3 storage
- **THEN** it is stored as several objects, none larger than 5 GiB, and reads back byte for byte

#### Scenario: A file saved with larger objects is read

- **WHEN** a member restores a backup that an earlier version stored as one object of about 15 GiB
- **THEN** the restore reads it back intact, and deleting the backup removes all its objects

### Requirement: Neon Object Storage is offered as an S3 storage choice

The storage type list of the storage form SHALL offer Neon Object Storage next to the storage types. Choosing it SHALL create an ordinary S3 storage: the saved storage's type SHALL be S3 and its settings SHALL be S3 settings, with path-style addressing and no storage class unless the member sets them. The Neon choice SHALL show the S3 fields with Neon examples, an endpoint of the form `https://br-<branch>.storage.<cell>.<region>.aws.neon.tech` and the region `us-east-2`, and a link to the Neon Object Storage guide in the interface language. Switching a new storage between S3 and Neon Object Storage SHALL keep the values already entered.

#### Scenario: Creating a Neon Object Storage storage

- **WHEN** a member chooses Neon Object Storage, fills the bucket, region, keys and a Neon endpoint, and saves
- **THEN** the saved storage has type S3 with exactly those settings, path-style addressing and no storage class

#### Scenario: Neon examples are shown

- **WHEN** a member chooses Neon Object Storage for a new storage
- **THEN** the empty endpoint and region fields show the Neon endpoint form and `us-east-2` as examples

#### Scenario: Switching between S3 and Neon

- **WHEN** a member enters a bucket under S3 and then chooses Neon Object Storage
- **THEN** the bucket stays filled

#### Scenario: The guide is linked

- **WHEN** a member views the Neon Object Storage form in Russian
- **THEN** the form links to the Russian page of the Neon Object Storage guide

### Requirement: Neon credentials can be pasted from the clipboard

The Neon Object Storage form SHALL offer to read the credentials block that Neon Console gives for object storage from the clipboard, above an "or enter the details manually" divider and the S3 fields. The block holds lines of the form `NAME="value"`, with or without quotes and with comment lines. Reading it SHALL fill the endpoint from `AWS_ENDPOINT_URL_S3`, the region from `AWS_REGION`, the access key from `AWS_ACCESS_KEY_ID` and the secret key from `AWS_SECRET_ACCESS_KEY`, and SHALL leave the bucket and the other fields as they were. A successful read SHALL confirm that the credentials were filled. When the block holds no endpoint at Neon, the form SHALL report that the text is not a Neon credentials block and change nothing. When the block lacks either key or holds a placeholder instead of it, the form SHALL fill what the block holds, leave that key's field as it was and warn that a credential has to be generated in Neon Console. When the browser does not offer the clipboard API, the form SHALL offer a field to paste the text into instead; when the API exists but reading is refused, the form SHALL report that the clipboard could not be read.

#### Scenario: A complete block is pasted

- **WHEN** a member pastes a block with a Neon endpoint, a region and both keys
- **THEN** the endpoint, region, access key and secret key fields hold the block's values and the bucket field is unchanged

#### Scenario: The block has no generated keys

- **WHEN** a member pastes a block that holds the endpoint and the region but placeholders instead of the keys
- **THEN** the endpoint and region are filled, both key fields are unchanged and the form warns that a credential has to be generated

#### Scenario: Unrelated text is pasted

- **WHEN** a member pastes text that holds no Neon endpoint
- **THEN** the form reports that the text is not a Neon credentials block and every field is unchanged

#### Scenario: The clipboard API is unavailable

- **WHEN** the browser does not offer the clipboard API and the member pastes the block into the offered field
- **THEN** the fields are filled as if the clipboard had been read

#### Scenario: Reading the clipboard is refused

- **WHEN** the browser offers the clipboard API but refuses to read it
- **THEN** the form reports that the clipboard could not be read and every field is unchanged

### Requirement: Pasted Neon credentials stay in the form

Reading the Neon credentials block SHALL happen in the browser and SHALL send no request; the credentials SHALL leave the browser only when the member tests or saves the storage, as any typed credential does. The secret key SHALL stay masked in its field after the paste, and no notification or error message SHALL show either key's value.

#### Scenario: A block is pasted

- **WHEN** a member pastes a complete Neon credentials block
- **THEN** no request is sent, the secret key field is masked, and the confirmation names no key value

### Requirement: A saved Neon Object Storage storage opens with the Neon form

When a member opens a saved S3 storage whose endpoint host is `neon.tech` or ends with `.neon.tech`, the form SHALL show the Neon credentials paste and the Neon guide link, as for a new Neon Object Storage storage. The storage's type SHALL still show as S3. A saved S3 storage with any other endpoint, or without one, SHALL open with the plain S3 form.

#### Scenario: Opening a Neon storage

- **WHEN** a member opens a saved S3 storage whose endpoint is `https://br-example.storage.c-9.us-east-2.aws.neon.tech`
- **THEN** the form shows the Neon credentials paste and the Neon guide link

#### Scenario: Opening another S3 storage

- **WHEN** a member opens a saved S3 storage whose endpoint is at Cloudflare R2
- **THEN** the form shows the plain S3 fields without the Neon paste

### Requirement: Public materials describe Neon Object Storage setup

The website SHALL publish a Neon Object Storage guide at `/storages/neon-object-storage` in every supported language. The guide SHALL walk through creating a bucket and a credential in Neon Console and adding the storage in Databasus, with screenshots, in plain steps without S3 protocol details, and SHALL advise keeping backups in a different Neon project than the databases they protect, because deleting a project removes both. Its title, description and headings SHALL target the search phrasing for backing up to Neon Object Storage in each language, and the page SHALL carry step-by-step structured data that matches its visible steps. The storages page, the documentation navigation, the Neon database guide, the sitemap, the language alternates and the machine-readable page listing SHALL link to it. The README in every supported language SHALL name Neon Object Storage as plain text, without a link, at the end of its list of cloud storage destinations, after Cloudflare R2.

#### Scenario: Reading the guide in any language

- **WHEN** a reader opens `/storages/neon-object-storage` or its translated page in any supported language
- **THEN** the page shows the setup steps with screenshots in that language

#### Scenario: A machine reads the guide

- **WHEN** a search engine or answer engine reads the page
- **THEN** it finds a translated title and description, language alternates for every locale, and step-by-step structured data whose steps match the visible text

#### Scenario: Finding the guide

- **WHEN** a reader opens the storages page, the documentation navigation, the Neon database guide, the sitemap or the machine-readable page listing in any supported language
- **THEN** each links to the Neon Object Storage guide

#### Scenario: Reading the README

- **WHEN** a reader opens the README in any supported language
- **THEN** its cloud storage list ends with Cloudflare R2 and Neon Object Storage, named without a link

### Requirement: A local storage can keep its files in a sub-path of the data folder

Creating a local storage SHALL accept an optional sub-path, a folder relative to the data folder of the instance, `/databasus-data/backups` in the container. Reading and listing SHALL return the saved sub-path. A local storage without a sub-path, existing ones included, SHALL keep its files directly in the data folder.

#### Scenario: Local storage created with a sub-path

- **WHEN** a member creates a local storage with the sub-path `nfs/team-a`
- **THEN** the response is `201` with the sub-path `nfs/team-a`, and the next backup to that storage is stored in `/databasus-data/backups/nfs/team-a`

#### Scenario: Local storage created without a sub-path

- **WHEN** a member creates a local storage without a sub-path
- **THEN** the response is `201` without a sub-path, and the next backup to that storage is stored directly in `/databasus-data/backups`

#### Scenario: Local storage saved before the sub-path existed

- **WHEN** the instance is upgraded while it holds a local storage
- **THEN** that storage has no sub-path, and its backups are still read from and written to `/databasus-data/backups`

### Requirement: A local storage sub-path is fixed when the storage is created

Changing a local storage SHALL keep its sub-path: an update with another sub-path SHALL get `400` with `code` `invalid_request` and SHALL change nothing. Testing unsaved settings that name a saved local storage with another sub-path SHALL get `400` with `code` `invalid_request` and SHALL touch no folder. A user who needs another folder SHALL create a new storage.

#### Scenario: Changing the sub-path of a saved local storage

- **WHEN** a member changes a saved local storage with the sub-path `team-a` and sends the sub-path `team-b`
- **THEN** the response is `400` with `code` `invalid_request`, and the storage keeps the sub-path `team-a`

#### Scenario: Renaming a local storage with a sub-path

- **WHEN** a member renames a saved local storage and sends its saved sub-path
- **THEN** the storage has the new name and the same sub-path

#### Scenario: Testing another sub-path of a saved local storage

- **WHEN** a member tests unsaved local settings with the sub-path `team-b` that name a saved local storage with the sub-path `team-a`
- **THEN** the response is `400` with `code` `invalid_request`, and no folder `team-b` is created

### Requirement: A local storage sub-path cannot reach outside the data folder

Creating, changing or testing a local storage SHALL refuse with `400` and `code` `invalid_request` a sub-path that is absolute, has an empty, `.` or `..` segment, a character other than a Latin letter, a digit, `.`, `_`, `-` or `/`, or more than 255 characters, or that names the local WAL queue or a folder inside it. A refusal SHALL create and remove no file or folder.

#### Scenario: Sub-path climbing out of the data folder

- **WHEN** a member creates a local storage with the sub-path `../secret.key` or `team/../../temp`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Absolute sub-path

- **WHEN** a member creates a local storage with the sub-path `/etc`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Sub-path inside the local WAL queue

- **WHEN** a member creates a local storage with the sub-path `wal-queue/backups`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Refused sub-path in a test of unsaved settings

- **WHEN** a member tests unsaved local settings with the sub-path `../../etc`
- **THEN** the response is `400` with `code` `invalid_request`, and no file or folder is created or removed anywhere, the temporary folder included

### Requirement: Local storage files never leave the data folder through a symbolic link

A save, read, deletion or connection test of a local storage SHALL fail when its storage folder resolves outside the data folder through a symbolic link. The error SHALL say that the path escapes the data folder, and nothing SHALL be written, read or removed at the link's target.

#### Scenario: Backup to a storage folder linked outside the data folder

- **WHEN** the host administrator replaces the folder of a local storage's sub-path with a symbolic link to a folder outside `/databasus-data/backups`, and a backup to that storage runs
- **THEN** the backup is recorded as failed with a failure message that says the path escapes the data folder
- **AND** no file is created in the link's target folder

#### Scenario: Connection test of a storage folder linked outside the data folder

- **WHEN** a member tests a saved local storage whose sub-path folder is a symbolic link to a folder outside `/databasus-data/backups`
- **THEN** the response is `200` and reports the storage as not connected with an error that says the path escapes the data folder
- **AND** no file is created in the link's target folder

### Requirement: The local storage form shows where its files go

The local storage form SHALL offer the sub-path in its advanced settings. While the user types, a hint SHALL show the resulting folder, `/databasus-data/backups/<sub-path>`, and a note that files meant for another disk need it mounted at that folder and otherwise stay on the Databasus disk. The advanced settings SHALL start open when a sub-path is set. A saved storage's sub-path SHALL be shown read-only in the form and in the details.

#### Scenario: Typing a sub-path

- **WHEN** a member opens the advanced settings of a new local storage and types `nfs/team-a`
- **THEN** the hint shows `/databasus-data/backups/nfs/team-a` and the note about mounting another disk at that folder

#### Scenario: Empty sub-path

- **WHEN** a member opens the advanced settings of a new local storage and leaves the sub-path empty
- **THEN** the hint shows `/databasus-data/backups` and the same note about mounting another disk

#### Scenario: Editing a saved local storage with a sub-path

- **WHEN** a member opens the edit form of a saved local storage with the sub-path `team-a`
- **THEN** the advanced settings are open, and the sub-path field shows `team-a` and cannot be changed

#### Scenario: Details of a local storage with a sub-path

- **WHEN** a member opens the details of a local storage with the sub-path `team-a`
- **THEN** the details show the sub-path `team-a`

#### Scenario: Details of a local storage without a sub-path

- **WHEN** a member opens the details of a local storage without a sub-path
- **THEN** the details show no sub-path row

### Requirement: S3 storage can request a fixed compliance period

S3 settings SHALL accept an optional positive integer `objectLockDays` on create, replacement and unsaved tests and return it when configured. Omission SHALL disable explicit retention, including on upgrade. The editor SHALL explain the irreversible minimum protection before saving. Only COMPLIANCE SHALL be offered or requested.

#### Scenario: Enable and then disable protection

- **WHEN** an editor saves 30 days, reads the storage and later clears the setting
- **THEN** the saved storage first reports 30 and later omits the field
- **AND** clearing the setting leaves earlier uploads protected and new uploads subject to provider defaults

#### Scenario: Invalid request

- **WHEN** a caller supplies zero, a negative number, a fraction, a duration that would produce an unrepresentable deadline or an explicit mode
- **THEN** the operation returns 400 with `invalid_request` before contacting the provider

### Requirement: Protection applies when data first reaches storage

With an explicit minimum, Databasus SHALL request COMPLIANCE at creation and verify the mode and minimum days from initiation using each object's returned immutable version ID before publication. This covers single objects, independently stored chunks and manifests, including copies, WAL, history and Databasus archives. A missing or literal `null` ID SHALL prevent publication and preserve durable cleanup.

#### Scenario: A large file streams across a day boundary

- **WHEN** the bucket has no default and Databasus uploads several multipart objects and a final manifest across a day boundary and the uploads finish at different times
- **THEN** Databasus requests protection when it creates each object and verifies protection on each committed version
- **AND** the file's effective deadline is the latest verified retention deadline across those versions

#### Scenario: The object cannot be identified

- **WHEN** a single object, a completed chunk or the manifest returns no version ID or the replaceable `null` ID during an upload with explicit Object Lock
- **THEN** the copy is not published, the current object cannot substitute for the written version and cleanup remains queued

#### Scenario: A commit response is lost

- **WHEN** an object with explicit Object Lock might have been committed but the writer lost the response
- **THEN** the writer does not repeat the ambiguous commit or publish the copy and the original cleanup request covers any committed versions

#### Scenario: A service ignores the request

- **WHEN** a provider accepts bytes without confirming the requested lock
- **THEN** the copy is not published as successful and any uploaded data stays subject to durable cleanup

### Requirement: Explicit protection requires a compatible bucket

With a minimum set, Databasus SHALL check immediately before each creation attempt, including retries, for Object Lock enabled with no default retention. Any observed default or unreadable configuration SHALL prevent that attempt. Databasus SHALL NOT change the bucket, grant permissions or request a bypass. The editor SHALL explain that leaving the minimum empty uses bucket rules without verifying a minimum at upload.

#### Scenario: A default appears during a write

- **WHEN** an administrator adds a default after a verified chunk or before a safe retry
- **THEN** the next check prevents the next creation request, including multipart initiation or manifest creation
- **AND** the copy stays unpublished and cleanup still covers previously written versions

#### Scenario: Even a longer bucket default prevents explicit protection

- **WHEN** the bucket applies 30 or 90 days of COMPLIANCE and the requested minimum is 30 days
- **THEN** uploads and both connection tests fail before object creation
- **AND** clearing the minimum allows an ordinary upload under the bucket's rules without a duration check

#### Scenario: Only individual retention is writable

- **WHEN** the bucket allows Object Lock without a default and denies changes to its settings
- **THEN** Databasus requests and verifies the configured COMPLIANCE minimum without changing the bucket

#### Scenario: Shorter COMPLIANCE or GOVERNANCE defaults

- **WHEN** the minimum is 30 days and the bucket defaults to seven days of COMPLIANCE or 90 days of GOVERNANCE
- **THEN** uploads and both connection tests report incompatible protection without initiating multipart uploads or writing any object, including a probe

#### Scenario: Protection cannot be established

- **WHEN** Object Lock is disabled or its configuration is inaccessible, incomplete or ambiguous
- **THEN** an upload or test with explicit Object Lock fails before any object creation request

### Requirement: A verified deadline belongs to the stored file

Databasus SHALL keep the latest verified retention deadline across each file's objects, including after publication, restart or a failed upload awaiting cleanup. A settings change SHALL NOT shorten it. A missing or elapsed deadline SHALL NOT establish that removal is safe. Upgrades SHALL NOT infer deadlines from current settings.

#### Scenario: An archive fails before its manifest starts

- **WHEN** a physical backup queues both planned names after the archive upload fails before manifest registration
- **THEN** cleanup takes the existing archive registration and creates no obligation for the unstarted manifest
- **AND** a missing destination for an existing obligation still prevents deletion

#### Scenario: A later chunk fails

- **WHEN** two chunks have different verified deadlines and a third fails verification
- **THEN** the copy remains unpublished and cleanup still honors the later verified deadline after restart

#### Scenario: The minimum is cleared

- **WHEN** an editor clears the minimum after publishing a protected copy
- **THEN** that copy keeps its verified deadline even after restart

### Requirement: Ordinary writes defer protection checks

Without an explicit minimum, Databasus SHALL leave bucket rules in effect and send no Object Lock configuration, retention or legal hold requests during upload. It SHALL bind the original destination without inferring a deadline. Protection checks SHALL run when removal is considered, even if the storage settings have changed.

#### Scenario: The bucket protects ordinary uploads

- **WHEN** an ordinary upload inherits retention or a legal hold and the writer cannot inspect protection
- **THEN** the upload can succeed with no protection lookup or invented deadline
- **AND** removal follows the restricted policy rules in `storage-file-cleanup` and stops on any known active protection

### Requirement: Evidence identifies the original destination

New files SHALL bind evidence and cleanup to the write destination without credentials. Legacy files and pending requests without a recorded address SHALL use the destination at migration. Only subsequent address changes can be detected. A different endpoint, bucket or prefix SHALL NOT prove absence or receive a deletion meant for the original destination.

#### Scenario: Address changed before upgrade

- **WHEN** a legacy request originally concerned A but settings already name B at upgrade
- **THEN** migration records B before the first worker pass and cannot infer A
- **AND** the upgrade guidance warns that matching versions at B could be removed and leftovers in A require manual reconciliation

#### Scenario: The address changes again before cleanup

- **WHEN** a legacy obligation was bound to B at migration and an editor switches to C before the first worker pass
- **THEN** cleanup stays pending for B and sends no request to C even when C has matching keys

#### Scenario: An editor changes the bucket during a lock

- **WHEN** the current bucket is empty and differs from the bucket of the protected file
- **THEN** verification stays unresolved and cleanup stays pending until the original destination is available again or cleanup is explicitly abandoned

### Requirement: S3 writes set the storage class only at creation

For backups, copies and connection tests, Databasus SHALL send a configured nonempty `x-amz-storage-class` unchanged on PutObject and CreateMultipartUpload. It SHALL omit the header on UploadPart and CompleteMultipartUpload. With no class or an empty class it SHALL omit the header throughout.

#### Scenario: An S3 service rejects creation headers on completion

- **WHEN** a backup or copy with class `GLACIER_IR` reaches a service that accepts that class but rejects it on completion
- **THEN** every multipart object starts with that class and completes without the header
- **AND** the final manifest uses the selected class and the file reads back intact

#### Scenario: The bucket chooses the class

- **WHEN** the class is absent or empty for a multipart backup or connection test
- **THEN** no request overrides the bucket's choice

### Requirement: S3 connection tests exercise both upload methods

Each saved or draft S3 test SHALL create one fresh `connection-test-{uuid}/` prefix under the configured prefix. It SHALL verify a small ordinary write to `single` then a small multipart upload to `multipart` with the same settings and no ownership token. Success SHALL require matching both reads and satisfying `storage-file-cleanup`, including with no class specified. The first failed write or verification SHALL stop the test and return the failure through the existing connection result.

#### Scenario: Both uploads succeed

- **WHEN** the service accepts both writes and returns the correct content with any requested protection verified
- **THEN** the test checks cleanup before reporting success
- **AND** both keys share the same run UUID and every subsequent or concurrent test uses a different UUID
- **AND** it creates no backup, manifest or additional test object

#### Scenario: The single write or its verification fails

- **WHEN** the first write is rejected or its content cannot be verified
- **THEN** the test reports the failure without starting a multipart upload or substituting a class

#### Scenario: Only multipart fails

- **WHEN** the ordinary check succeeds but multipart initiation, part transfer, completion or readback fails
- **THEN** the test returns `isConnected=false` and reports the failure even with the default class
- **AND** the HTTP 200 result identifies the failed stage in `multipartStage` as `INITIATE`, `UPLOAD_PART`, `COMPLETE` or `READ_BACK`, respectively, and includes the safe provider diagnostic in `error`
- **AND** both views show translated guidance for that stage, with the diagnostic separate from the guidance and no claim that the storage was unreachable
- **AND** it preserves saved settings and secrets and never falls back to the ordinary check

#### Scenario: The result has no multipart failure

- **WHEN** a check succeeds, fails on the ordinary probe or tests another provider
- **THEN** the result omits `multipartStage`

#### Scenario: A multipart probe is interrupted

- **WHEN** a test has an upload ID and fails or times out before confirmed completion
- **THEN** Databasus makes a bounded attempt to abort that specific upload without replaying completion
- **AND** an abort failure does not hide the original error or authorize deleting any object by key

### Requirement: Probe writes do not replay uncertain commits

Each S3 test SHALL send each probe creation, part and completion request at most once, including when no minimum is requested. A lost commit response SHALL fail the check without any automatic replay or speculative removal.

#### Scenario: A versioned bucket commits the ordinary probe and drops the reply

- **WHEN** a versioned bucket with default retention stores the ordinary PUT and loses its response during a test without an explicit minimum
- **THEN** the check fails after one PUT, only one version remains and no multipart upload or removal starts

### Requirement: S3 cleanup requires consistent protection evidence

A successful response of the wrong kind SHALL NOT count as version or protection evidence. A contradictory header and body SHALL NOT establish that Object Lock is absent.

#### Scenario: Inspection is inconclusive

- **WHEN** a gateway accepts signed requests but cannot prove the bucket has never been versioned
- **THEN** cleanup stays pending unless a complete version inventory permits safe version-specific removal

#### Scenario: A gateway ignores query parameters

- **WHEN** version or lock inspection returns a normal object listing or file bytes with status 200
- **THEN** that response proves neither absence nor protection and cannot authorize deletion
- **AND** enabled or suspended versioning still requires complete version checks

#### Scenario: The lock response contradicts itself

- **WHEN** a header claims Object Lock is absent but the document disagrees or is malformed, or the document claims absence but a header disagrees
- **THEN** cleanup checks protection on every relevant version and defers the file if any check is inconclusive

### Requirement: S3 failures omit signed addresses and secrets

Databasus SHALL keep credentials, signatures and signed addresses out of errors, persisted diagnostics and logs. A redirect SHALL NOT forward credentials. Safe error classification and retry behavior SHALL remain available.

#### Scenario: An operation fails

- **WHEN** a read, write, probe or deletion returns a refusal or redirect that echoes secrets, including gateway credentials
- **THEN** the API, stored errors and logs exclude the sensitive values and signed URL
- **AND** the error still distinguishes temporary refusal, denied access and failed protection verification

#### Scenario: A successful GET fails during streaming

- **WHEN** a malformed trailer interrupts a manifest or object read
- **THEN** the read error and any retry logs omit the trailer content

#### Scenario: HTTP success contains a failure

- **WHEN** a multipart completion returns an error document or a batch contains a failed deletion under HTTP 200
- **THEN** the affected operation fails with a sanitized cause
- **AND** a multipart probe preserves the standard S3 completion error code when available
- **AND** a partial deletion remains pending

### Requirement: Multipart diagnostics protect secrets

Saved and unsaved results SHALL identify the failed stage and preserve the provider diagnostic when safe. Diagnostics and logs SHALL exclude credentials, request headers and signed URLs. If no safe provider message exists, the result SHALL give a safe reason for the failure. Failures to establish requested protection SHALL keep `OBJECT_LOCK_VERIFICATION_FAILED` and the existing protection guidance.

#### Scenario: The provider echoes a credential during completion

- **WHEN** a completion error contains a signed request or credentials
- **THEN** the result still identifies `COMPLETE` and provides a safe diagnostic without exposing the sensitive data to the caller, screen or logs

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL verify requested protection first. Try each issued ID first. Each read SHALL match the written bytes. Only probes with neither a requested minimum nor known version history may pass without confirming an issued non-null ID. Unverifiable requested protection SHALL fail the test. Without a minimum, confirmed removal of both probes can substitute for unverifiable inherited retention.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection and returns no ID
- **THEN** read by key and require matching content
- **AND** if protection is requested instead, a missing or literal `null` write ID fails before readback

#### Scenario: A gateway cannot report versioning

- **WHEN** an unprotected test receives no IDs and bucket inspection is unsupported, denied or inconclusive
- **THEN** each read by key can pass with matching bytes, but unknown history at cleanup fails the test without deleting either key
- **AND** different bytes fail the check

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the bucket omits a probe ID and Databasus has confirmed that versioning is enabled or suspended
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test sends no retention headers and requires no bucket lock configuration lookup
- **AND** the test accepts inherited COMPLIANCE or GOVERNANCE only with a future retention deadline on each confirmed immutable version

#### Scenario: Inherited protection cannot be verified

- **GIVEN** no minimum was requested
- **WHEN** either probe lacks a confirmed immutable ID or its retention is absent, expired, unreadable or ambiguous
- **THEN** neither a bucket default nor protection on a different version establishes active retention for that probe
- **AND** the test can pass only through confirmed removal of both probes

#### Scenario: Retention inspection is denied but removal succeeds

- **GIVEN** no minimum was requested and retention inspection is denied for both exact versions
- **WHEN** both deletions succeed and a single complete listing confirms the run prefix is empty
- **THEN** saved and draft tests report success

#### Scenario: Only one probe remains protected

- **WHEN** only one probe has verified active inherited retention
- **THEN** the test leaves that version untouched and attempts removal of the other probe only if safe
- **AND** the test fails with a cleanup error without confirmation listings

#### Scenario: A protected test object

- **WHEN** both exact versions have verified active retention, whether requested or inherited
- **THEN** both operations succeed without listing or deleting either version
- **AND** an explicit minimum still requires verified COMPLIANCE for at least that period on each version and a bucket without a default

#### Scenario: The service lacks Object Lock

- **WHEN** a saved or unsaved test requests protection on a service without Object Lock, with any retention default or with unreadable configuration
- **THEN** the result is HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` and saved settings stay unchanged

#### Scenario: A newer version with identical content exists

- **WHEN** the returned version lacks the requested protection and only a newer version with identical bytes has it
- **THEN** verification of the original returned version fails and the newer version remains untouched

#### Scenario: Only the second file lacks the requested protection

- **WHEN** the ordinary probe passes but the multipart object lacks an immutable ID or the required verified retention
- **THEN** the saved or unsaved test returns `isConnected=false` with `OBJECT_LOCK_VERIFICATION_FAILED` without replay or bypass
- **AND** the result identifies the second verification with `multipartStage=READ_BACK` and provides a safe diagnostic separately from the lock guidance
- **AND** the first file's version and retention cannot establish protection for the second file
- **AND** the test makes no attempt to delete the protected first version

#### Scenario: Another writer replaces the multipart probe

- **WHEN** another writer overwrites the unversioned multipart key with identical bytes before readback
- **THEN** readback cannot distinguish the replacement and the usual key deletion rules apply

#### Scenario: A suspended bucket returns the literal `null` ID

- **WHEN** a suspended bucket returns the literal `null` ID for an unprotected probe and the read by ID matches its content
- **THEN** readback can pass, but the replaceable version stays untouched and the test fails
- **AND** any returned version header must match the requested ID exactly once

#### Scenario: A version read appears successful

- **WHEN** a successful read by ID returns a version header
- **THEN** it must contain exactly one nonempty ID matching the requested ID and the response body must match the written bytes
- **AND** an empty, repeated or conflicting header fails verification without another read or removal

#### Scenario: A version read returns 200 without a version header

- **WHEN** a service such as Garage returns HTTP 200 without a version header for an issued non-null ID
- **THEN** matching bytes suffice for readback if protection was not requested and versioning is absent or unknown
- **AND** use that response once without reading again by key or treating the ID as verified

#### Scenario: A service issues an ID it cannot read

- **WHEN** a service such as R2 returns a structured HTTP 501 `NotImplemented` on an unprotected read by ID with no known history
- **THEN** read that key once and require the bytes of that write
- **AND** each probe must try its own issued ID regardless of how the other probe passed, without replaying either upload

#### Scenario: A version must be confirmed

- **WHEN** a probe has an issued non-null ID and either protection was requested or versioning is known to be enabled or suspended
- **THEN** a missing response ID or unsupported version read fails without a key read or removal of that probe
- **AND** unverifiable requested protection returns `OBJECT_LOCK_VERIFICATION_FAILED`
- **AND** a structured HTTP 501 refusal on multipart readback retains the safe `NotImplemented` diagnostic

#### Scenario: An exact read fails for another reason

- **WHEN** a read is denied, times out, returns a malformed error, another code or different bytes
- **THEN** verification fails without reading the latest object or deleting that probe

### Requirement: Protected probe failures have a stable outcome

For both saved and unsaved tests, failure to establish the requested protection before or after a probe write SHALL return HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED`. A protected probe requires an immutable version ID. An ambiguous commit SHALL fail without replay.

#### Scenario: The probe write succeeds without verifiable protection

- **WHEN** the provider ignores the lock, returns no immutable ID, reports too short a period or denies retention inspection
- **THEN** both operations return the same lock failure outcome without changing saved settings
- **AND** a missing or replaceable ID causes no object read or deletion

### Requirement: S3 tests run directly from the displayed settings

Both S3 test actions SHALL start the test without a warning about test files or a confirmation dialog, regardless of the minimum. Both views SHALL translate lock failures by code. The editor SHALL show them by the test action. Unsaved probes SHALL use the current draft. Editing the settings SHALL invalidate an earlier successful test.

#### Scenario: Enter a protection period

- **WHEN** an editor types `23d` into the optional days field in Advanced settings
- **THEN** the field shows `23` and aligns with the other settings
- **AND** the field accepts only digits and can be cleared to use bucket rules

#### Scenario: Invalid protection period

- **WHEN** an editor tries to collapse Advanced settings while the duration is invalid
- **THEN** the disclosure is disabled and the field and validation error remain visible

#### Scenario: Refresh stale settings

- **WHEN** a saved probe is rejected because the settings changed
- **THEN** a neutral status explains that settings are refreshing, then the refreshed settings show a neutral notice and the user can test them again
- **AND** a failed refresh offers Retry and prevents testing and editing until the settings load
- **AND** during a retry the refresh status replaces the previous error and Retry button
- **AND** the settings editor cannot open during a saved S3 test
- **AND** an open rename cannot be saved while the S3 test is pending, keeps its draft name through a conflict and saves it with the refreshed settings

#### Scenario: A viewer tests a protected storage

- **WHEN** a viewer tests a saved storage with a 30-day minimum
- **THEN** one click starts the test using the displayed settings revision

#### Scenario: The draft changes before submission

- **WHEN** an editor starts a test for bucket A and changes the bucket or the duration before dispatch
- **THEN** the stale request is cancelled and the editor must test the new draft before saving

### Requirement: Downloadable Databasus backups in S3

S3 and compatible destinations SHALL store new encrypted Databasus backups up to and including 5 GiB as a single .dbbackup object. The stored size must match the prepared archive.

#### Scenario: Multipart upload

- **WHEN** a Databasus archive exceeds 16 MiB and fits the limit
- **THEN** downloading the object directly yields the same archive as downloading from history

#### Scenario: Larger archives

- **WHEN** a Databasus backup exceeds 5 GiB
- **THEN** keep numbered parts and the .parts manifest, with existing read and deletion behavior

### Requirement: S3 endpoints can include a base path

With path-style addressing Databasus SHALL use the configured HTTP or HTTPS base path exactly once before the bucket for saved and draft checks, ordinary and multipart writes, reads, inspection, cancellation and deletion. Before normalization each segment SHALL be nonempty, differ from `.` and `..` and contain only ASCII letters, digits or `-._~`. One trailing slash is optional. Omitted schemes SHALL default to HTTPS for hosts and gateways. Host-only addressing stays unchanged.

#### Scenario: An editor specifies HTTP

- **WHEN** an editor uses `http://gateway.example.com:9000/s3` with path-style addressing
- **THEN** saved and draft checks, transfers and cleanup use HTTP on port 9000 with `/s3` before the bucket

#### Scenario: An editor omits the scheme

- **WHEN** an editor uses `gateway.example.com/storage/v1/s3` with path-style addressing
- **THEN** validation, saved and draft checks and transfers use the same HTTPS destination as the explicit HTTPS form
- **AND** changing the saved endpoint text still requires fresh keys

#### Scenario: An S3 gateway is mounted below the root

- **WHEN** a confirmed unversioned gateway requires a path such as `/storage/v1/s3` and verifies signatures against the full path
- **THEN** both connection checks, a small file, a multipart file and a cancelled upload complete in the configured prefix
- **AND** ordinary cleanup succeeds without a multi-object request

### Requirement: S3 gateway destinations remain isolated

Databasus SHALL honor proxy settings for both schemes and TLS verification settings for HTTPS. It SHALL isolate region lookups by full endpoint and bucket and require fresh keys for a changed endpoint. It SHALL NOT send cleanup to another path.

#### Scenario: Two paths share an authority

- **WHEN** endpoints share the host, port and bucket but have different paths and regions
- **THEN** each uses its own region and credentials and an explicit region skips discovery

#### Scenario: The path changes during cleanup

- **WHEN** a pending deletion or checkpoint belongs to a different gateway path
- **THEN** the request remains pending without contacting the replacement, even for region discovery
- **AND** existing inventory, cursors and mandatory checks remain intact

### Requirement: S3 endpoint validation prevents unsafe submissions

The server SHALL enforce endpoint rules before contact. Validation errors and logs SHALL omit the submitted address and its secrets. Validate both configured and derived addresses. Signed request parameters remain supported.

#### Scenario: The endpoint could change the destination

- **WHEN** an explicit endpoint has no host, uses a single slash after a scheme, has a scheme other than HTTP or HTTPS, includes user information (even a username alone), a query or a fragment (even an empty `?` or `#`), or a base path uses virtual hosting, an empty interior segment, dot or double-dot segment, escapes, backslashes, other reserved characters or repeated trailing slashes
- **THEN** the server rejects use before contact, including for previously saved invalid addresses
- **AND** direct create, update and draft test requests return HTTP 400 `invalid_request` for `settings.s3Endpoint` without creating or changing storage

#### Scenario: The endpoint defaults to AWS

- **WHEN** the endpoint is empty
- **THEN** an absent or empty Region uses HTTPS at `s3.amazonaws.com` for region discovery
- **AND** subsequent operations use the validated regional AWS host, including when AWS supplies a region hint on redirect. The client never follows the redirect URL
- **AND** a nonempty Region selects only `https://s3.<region>.amazonaws.com` with a single 1–63 character ASCII DNS label containing letters, digits or internal hyphens
- **AND** an invalid label rejects create, update and draft tests with HTTP 400 `invalid_request` on `settings.s3Region` before contact or persistence, including drafts using stored keys

#### Scenario: An invalid address change also lacks keys

- **WHEN** an editor submits an invalid new endpoint without keys in an update or a draft test of a saved storage
- **THEN** the same 400 response identifies `settings.s3Endpoint` and each missing key field
- **AND** the stored address and credentials stay intact and no connection is made

#### Scenario: An existing storage has an invalid address

- **WHEN** a member reads a storage with an invalid endpoint or derived AWS address
- **THEN** the saved endpoint and region remain visible and the separate S3 keys remain omitted
- **AND** an authorized saved test with the current probe revision returns HTTP 200 with `isConnected=false` and a safe error before provider contact

### Requirement: S3 forms prevent unsafe submissions

The settings form SHALL independently enforce the server endpoint rules. It SHALL show one immediate localized correction beside the offending Endpoint or Region field, omit the submitted value from errors and prevent testing and saving invalid drafts.

#### Scenario: An editor tests and saves an HTTP gateway

- **WHEN** an editor enters a valid path-style endpoint such as `http://gateway.example.com:9000/s3` and supplies both keys and a bucket
- **THEN** the form allows a connection test and sends the same HTTP URL when testing and saving after success

#### Scenario: An editor enters an invalid endpoint

- **WHEN** an editor types or pastes an invalid endpoint in new or saved settings
- **THEN** the form identifies the offending part, including a missing host or unsupported scheme, without sending a test or save request
- **AND** if the default AWS address is invalid, the correction beside Region offers an example and automatic detection
- **AND** correction clears the error and preserves the draft
- **AND** changing the saved address requires both keys again and a successful retest before saving

#### Scenario: An editor corrects an address template

- **WHEN** an editor enters `https://{account}.example.com` or `https:/host`
- **THEN** the form blocks submission and asks for a server address or the correct `http://` or `https://` prefix respectively
- **AND** a valid scoped IPv6 address such as `http://[fe80::1%25eth0]:9000` can be tested unchanged

#### Scenario: An editor leaves a colon before a path

- **WHEN** an editor enters a host with an empty port before a path, such as `192.168.1.10:/s3`
- **THEN** the form requests an HTTP or HTTPS prefix and blocks submission
- **AND** adding either prefix allows testing with otherwise valid settings

#### Scenario: Only virtual hosting prevents a gateway connection

- **WHEN** an editor enables virtual hosting on a saved, valid HTTPS gateway path
- **THEN** the form immediately directs the editor to turn off virtual hosting in Advanced settings
- **AND** reverting that option without changing the saved endpoint allows testing with the stored keys

### Requirement: S3 cleanup determines connection approval

After both reads, saved and draft S3 tests SHALL return HTTP 200 with `isConnected=true` only after confirming removal of both probes without a requested minimum or protection of both versions under the rules below. Other cleanup outcomes SHALL return HTTP 200 with `isConnected=false` and a safe reason in `error`. Both views SHALL show the failure. Only a successful test of the current settings SHALL enable saving the draft. The response fields stay unchanged.

#### Scenario: An ordinary test completes

- **WHEN** no retention was requested and a single complete listing confirms the run prefix is empty after successful deletion
- **THEN** both operations report success without an error and the editor allows saving the tested draft

#### Scenario: Cleanup fails after both reads

- **WHEN** deletion is unsafe or refused, or cleanup cannot be confirmed
- **THEN** both operations report a cleanup error without a multipart stage or a protection failure code
- **AND** `error` reports one failed operation and advises checking permissions for a reported denial or checking storage for an inconclusive result before retesting
- **AND** the existing alert shows this diagnostic inline after the shared localized prefix
- **AND** the editor keeps the draft for retesting without offering Save and the saved check leaves settings unchanged

#### Scenario: Versioning inspection fails

- **WHEN** versioning cannot be confirmed before the pair of key deletes
- **THEN** the error names the versioning check and distinguishes a denied request from throttling or an outage

#### Scenario: The bucket rejects cleanup

- **WHEN** a verified probe on unversioned storage cannot be removed
- **THEN** the test fails without retrying the upload

### Requirement: Generic storage test failures

For every storage provider, saved and draft tests SHALL introduce a generic failure with the localized equivalent of `Storage test failed: {{error}}`. The diagnostic SHALL remain unchanged.

#### Scenario: A test fails after connecting

- **WHEN** the storage accepts a connection but a later operation fails with a generic test error
- **THEN** the message identifies the failed test and includes the reason without claiming that the storage was unreachable

### Requirement: Cleanup errors protect storage credentials

Cleanup diagnostics SHALL identify a failed operation, distinguish denial from uncertainty for that operation and omit provider response content, object keys, credentials and signed requests.

#### Scenario: A cleanup refusal echoes a secret

- **WHEN** a listing or deletion error contains credentials or a signed URL
- **THEN** the response and logs omit those details

### Requirement: S3 requests tolerate changes to Accept-Encoding

Databasus SHALL omit Accept-Encoding from outgoing S3 requests and from SigV4 SignedHeaders for every endpoint. It SHALL preserve the configured credentials, signing region, final host and path, all other signing, checksum and destination checks, and the original bytes of stored objects.

#### Scenario: An existing Google storage continues working after upgrade

- **WHEN** an authorized backup uses the saved Google endpoint, HMAC credentials and region `auto`, and Google changes Accept-Encoding before checking the signature
- **THEN** a small upload and a multipart upload both succeed without editing the storage or rotating keys
- **AND** the same signing rule covers connection probes, metadata, reads, listings, cleanup and repeated attempts

#### Scenario: A proxy rewrites the header

- **WHEN** a proxy adds or replaces Accept-Encoding before the storage verifies an otherwise valid request
- **THEN** location and versioning reads, connection probes, uploads, downloads and deletion remain authenticated
- **AND** the downloaded content matches the original bytes

#### Scenario: Either bucket address form is used

- **WHEN** an AWS, Google or custom endpoint uses path or virtual host addressing, including a custom host such as `storage.googleapis.com.example.org`
- **THEN** requests sign the final host and path without sending or signing Accept-Encoding

### Requirement: Google Cloud Storage reads preserve backup bytes

Databasus SHALL read existing and newly saved backups through the Google S3 endpoint without requesting automatic HTTP compression or automatically decompressing response bodies. Full and resumed reads SHALL preserve the bytes served for the requested object or range.

#### Scenario: A response carries a gzip content encoding

- **WHEN** the endpoint returns the stored compressed bytes with `Content-Encoding: gzip`
- **THEN** the backup reader receives exactly those bytes and their original length

#### Scenario: A multipart backup is read back

- **WHEN** Databasus reads the saved parts through the manifest
- **THEN** the reconstructed stream matches the original length and SHA-256 digest
