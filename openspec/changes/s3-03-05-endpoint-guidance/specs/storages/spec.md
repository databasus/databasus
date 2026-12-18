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

#### Scenario: The server rejects a locally valid test or save

- **WHEN** the server returns `invalid_request` for `settings.s3Endpoint` or `settings.s3Region` for the current draft
- **THEN** the editor sees a localized correction beside the affected field without submitted values or provider details and retains the draft
- **AND** correction clears that error and allows a new test and subsequent save
- **AND** unrelated failures retain their usual handling

#### Scenario: A save fails after a newer edit

- **WHEN** a rejected test or save belongs to an earlier settings revision
- **THEN** its field errors cannot invalidate the current settings or replace newer feedback

#### Scenario: Only virtual hosting prevents a gateway connection

- **WHEN** an editor enables virtual hosting on a saved, valid HTTPS gateway path
- **THEN** the form immediately directs the editor to turn off virtual hosting in Advanced settings
- **AND** reverting that option without changing the saved endpoint allows testing with the stored keys

#### Scenario: A saved endpoint is hidden

- **WHEN** an editor opens settings for a flagged storage
- **THEN** the form requires an explicit valid address and both keys before testing and a successful test before saving
- **AND** a successful correction restores the ordinary AWS guidance even after a later save with the default address
