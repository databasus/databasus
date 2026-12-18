# Spec Delta

## ADDED Requirements

### Requirement: S3 endpoint validation prevents unsafe submissions

The server SHALL enforce endpoint rules before contact. Validation errors and logs SHALL omit the submitted address and its secrets. Validate both configured and derived addresses. Signed request parameters remain supported.

#### Scenario: The endpoint could change the destination

- **WHEN** an explicit endpoint has no host, has a scheme other than HTTP or HTTPS, includes user information (even a username alone), a query or a fragment (even an empty `?` or `#`), or a base path uses virtual hosting, an empty interior segment, dot or double-dot segment, escapes, backslashes, other reserved characters or repeated trailing slashes
- **THEN** the server rejects use before contact, including for previously saved invalid addresses
- **AND** direct create, update and draft test requests return HTTP 400 `invalid_request` for `settings.s3Endpoint` without creating or changing storage

#### Scenario: The endpoint defaults to AWS

- **WHEN** the endpoint is empty
- **THEN** an absent or empty Region uses HTTPS at `s3.amazonaws.com` for region discovery
- **AND** a nonempty Region selects only `https://s3.<region>.amazonaws.com` with a single 1–63 character ASCII DNS label containing letters, digits or internal hyphens
- **AND** an invalid label rejects create, update and draft tests with HTTP 400 `invalid_request` on `settings.s3Region` before contact or persistence, including drafts using stored keys

#### Scenario: An invalid address change also lacks keys

- **WHEN** an editor submits an invalid new endpoint without keys in an update or a draft test of a saved storage
- **THEN** the same 400 response identifies `settings.s3Endpoint` and each missing key field
- **AND** the stored address and credentials stay intact and no connection is made

#### Scenario: Correcting a legacy root URL changes a saved cleanup checkpoint's destination hash

- **GIVEN** cleanup saved a checkpoint requiring version inspection before an operator corrected a previously accepted root URL
- **WHEN** the worker retries after restart and the normalized destination matches but the checkpoint hash differs
- **THEN** it SHALL record the destination mismatch and keep the request pending with the original checkpoint and mandatory version checks intact
- **AND** it SHALL stop before inspection or deletion on each retry

### Requirement: Hidden S3 endpoints require explicit correction in the editor

When the saved endpoint is hidden the interface SHALL prevent rename submission and saved connection tests. It SHALL require a valid explicit endpoint and both keys for a draft test and a successful test before saving.

#### Scenario: A member views a storage with a hidden endpoint

- **WHEN** a member opens the storage details
- **THEN** a single localized notice directs editors to Storage settings and tells viewers to ask a workspace editor to correct the S3 address

#### Scenario: The editor opens flagged settings

- **WHEN** the response indicates a hidden endpoint
- **THEN** the editor can open Storage settings and receives a correction prompt without advice to leave Endpoint blank
- **AND** normal AWS defaults become available again after a successful correction

## MODIFIED Requirements

### Requirement: A saved storage is returned without its secrets

Creation SHALL return 201 with the saved ID, workspace, name, type and settings. Create, read, list and update responses SHALL omit plaintext and encrypted S3 keys, NAS passwords, Azure Blob connection strings and account keys, FTP passwords, SFTP passwords and private keys. For a rejected S3 address omit `s3Endpoint`, omit any region causing an invalid derived address and set `hasInvalidS3Endpoint=true`. Otherwise omit the flag. Keep other settings unchanged.

#### Scenario: Creating an S3 storage

- **WHEN** a member of a workspace creates an S3 storage with a bucket, a region, an access key and a secret key
- **THEN** the response is `201` with the storage's ID, name, type, bucket and region, and the body contains neither key in any form

#### Scenario: Listing storages with secrets

- **WHEN** a member lists the storages of a workspace that has an SFTP storage with a password and a private key
- **THEN** the list shows the SFTP storage with its host, port, user name and path, and without the password and the private key

#### Scenario: Reading a rejected endpoint after upgrade

- **WHEN** a viewer or editor reads or lists a storage with a rejected S3 endpoint
- **THEN** the response flags the invalid address without revealing it or embedded secrets
- **AND** a valid default AWS configuration omits both endpoint and flag

#### Scenario: An invalid saved region determines the AWS address

- **WHEN** a viewer or editor reads or lists a storage with an empty endpoint and an invalid saved AWS region
- **THEN** the response sets `hasInvalidS3Endpoint=true` and omits both `settings.s3Endpoint` and `settings.s3Region`
- **AND** the editor must supply a valid explicit endpoint, both keys and either a clean region or an empty region for discovery
- **AND** testing the replacement leaves the original settings hidden until an update saves the replacement and discards the old region

### Requirement: An upgrade keeps every storage's secrets

Upgrading Databasus SHALL preserve every supported storage's saved secrets, including encrypted values. Valid endpoints SHALL continue to authenticate with the saved credentials. A rejected legacy S3 endpoint SHALL remain unusable until corrected. Changing the endpoint URL or correcting a rejected setting SHALL require both keys again, even if the URL text is unchanged.

#### Scenario: S3 keys and SFTP key after the upgrade

- **WHEN** an instance with a valid S3 endpoint, encrypted S3 keys and an encrypted SFTP private key is upgraded
- **THEN** all stored values remain unchanged and a saved S3 test authenticates with the original keys

#### Scenario: A saved test cannot use the legacy endpoint

- **WHEN** an authorized member tests a flagged storage with its current `probeRevision`
- **THEN** the response is HTTP 200 with `isConnected=false`, a safe error and no provider contact

#### Scenario: Correcting a hidden legacy endpoint

- **WHEN** an editor omits or empties the endpoint in a rename, update or draft test for a flagged storage
- **THEN** the server returns 400 `invalid_request` on `settings.s3Endpoint` without AWS fallback, contact or changes to name, settings or secrets

#### Scenario: Testing an explicit replacement

- **WHEN** an editor tests a valid explicit replacement with both keys
- **THEN** the draft test uses the supplied credentials and returns only the test outcome
- **AND** saved settings, credentials and the hidden endpoint flag remain unchanged

#### Scenario: Saving an explicit replacement

- **WHEN** the editor successfully updates the storage with a valid explicit endpoint and both keys
- **THEN** the response and later reads contain the replacement address without the flag and saved probes use the replacement keys

### Requirement: Changing a storage keeps the secrets the request leaves out

Changing a storage SHALL replace its name and settings with those in the request, except a secret the request leaves out, which SHALL keep its stored value, unless the resource address changes or the saved S3 address is flagged as invalid, as defined by `secret-handling`.

For SFTP, this preservation SHALL apply only to credentials included in the explicitly submitted authentication-method set; excluded credentials SHALL be removed. A selected SFTP credential missing from both the request and stored settings SHALL cause `400` with `code` `invalid_request` and SHALL change nothing. The S3 and Azure Blob prefixes SHALL be fixed when the storage is created, because every stored file is named under them: an update with another prefix SHALL get `400` with `code` `invalid_request` and SHALL change nothing.

#### Scenario: Renaming an S3 storage

- **WHEN** a member changes the name of a valid, unflagged S3 storage and sends its bucket and region without the keys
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

### Requirement: Unsaved settings can be tested before saving

Testing settings that are not saved yet SHALL run the same connection check with the request's settings and SHALL answer with the outcome, like a test of a saved storage. When the request names a saved storage of the same workspace, a secret the request leaves out SHALL be taken from that storage, unless the resource address changes or the saved S3 address is flagged as invalid, as defined by `secret-handling`.

For SFTP, this fallback SHALL apply only to credentials included in the explicitly submitted authentication-method set; excluded credentials SHALL NOT be taken from the named storage or tried during the test. A selected SFTP credential missing from both the request and stored settings SHALL cause `400` with `code` `invalid_request` before connecting. When it names a storage that does not exist or belongs to another workspace, the test SHALL get `404` with `code` `not_found`, and nothing SHALL leave the backend. When it names a storage of another type than the request's settings, or an S3 or Azure Blob storage with another prefix, the test SHALL get `400` with `code` `invalid_request`, and nothing SHALL leave the backend, so the stored secrets of one storage never reach settings that a save of it would refuse. Such a test SHALL change no saved storage. Settings that a save would refuse SHALL get `400` with `code` `invalid_request`, and nothing SHALL leave the backend. The existing requirement that only users allowed to change storages can test unsaved settings SHALL remain in force.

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

### Requirement: The storage form asks for a secret again after an address change

For an ordinary address change under `secret-handling`, the form SHALL require all used secrets before testing or saving and explain the address change under each missing secret. SFTP SHALL hide saved-credential text for those fields. For flagged S3 settings the form SHALL instead require both keys with a single correction prompt, even for an identical URL. It SHALL omit address-change notices while flagged.

When the address returns to a valid, unflagged saved value, the message SHALL disappear, the secret SHALL stop being required and the SFTP form SHALL show its saved-credential text again. A value the user typed SHALL stay in the field and be sent in the request. A secret that the settings in the form do not use SHALL stay optional.

#### Scenario: Endpoint changed in the form

- **WHEN** a member changes the endpoint of an unflagged S3 storage in the form and leaves the keys empty
- **THEN** the message appears under both key fields, and the test and save controls are unavailable

#### Scenario: The hidden URL is submitted again

- **WHEN** an editor enters the same gateway URL with corrected addressing but leaves either key empty for a flagged storage
- **THEN** the form shows one correction prompt, no address-change notices and no available test or save action

#### Scenario: Endpoint returned to the saved value

- **WHEN** a member changes the endpoint of a valid, unflagged S3 storage in the form and then restores its saved value
- **THEN** the message disappears, and the test control is available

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
