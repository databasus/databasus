# Spec Delta

## MODIFIED Requirements

### Requirement: The restore set and the recovery script are public but reveal nothing else

The restore set download and the recovery script SHALL be the only physical operations that need no user authentication under `api-http-server`. The recovery script SHALL be the same for every caller and SHALL hold no address of the instance, no token and no credential. A restore token SHALL NOT appear in the server's request log, which records the path of a request without its query.

#### Scenario: Getting the recovery script

- **WHEN** a client without user credentials gets the recovery script
- **THEN** the response is `200` with a shell script that takes the restore set URL or path and the output directory as arguments

#### Scenario: The same script for every caller

- **WHEN** a signed-in user issues a restore token and then gets the recovery script, and a client without user credentials gets it too
- **THEN** both responses have the same body, and it contains neither the instance's address nor the issued token

#### Scenario: Downloading leaves no token in the request log

- **WHEN** a client downloads a restore set with its token
- **THEN** the request log records the path of the download without the query, so the token is not in it

#### Scenario: Listing without a session

- **WHEN** a client with neither a valid session nor a valid personal token lists the physical backups of a database
- **THEN** the response is `401` with `code` `unauthenticated`
