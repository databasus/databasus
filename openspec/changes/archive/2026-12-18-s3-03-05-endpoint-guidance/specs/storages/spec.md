# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
