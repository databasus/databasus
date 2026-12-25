# Spec Delta

## MODIFIED Requirements

### Requirement: A saved config is validated and audited

Saving a healthcheck config SHALL replace every editable value: whether checks are switched on, whether notifications are sent, the interval in minutes, the number of failed attempts before the database counts as unavailable and the number of days attempts are kept. The interval, the number of attempts and the number of days SHALL each be at least 1; a request that breaks this SHALL get `400` with `code` `invalid_request` and SHALL change nothing. A successful save SHALL answer with the config as saved and SHALL add an event to the workspace's audit log that names the database, in the same step as the save. Config reads, saves and attempt lists SHALL use the user authentication rules of `api-http-server`.

#### Scenario: Saving new values

- **WHEN** a member saves a config with an interval of 5 minutes, 2 failed attempts, 30 days of retention and notifications switched off
- **THEN** the response is `200` with those values, a later read returns them, and the workspace's audit log has an event naming the database

#### Scenario: A value below 1

- **WHEN** a member saves a config with an interval of 0 minutes
- **THEN** the response is `400` with `code` `invalid_request`, and the stored config is unchanged

#### Scenario: No session

- **WHEN** a request with neither a valid session nor a valid personal token reads or saves a healthcheck config, or lists attempts
- **THEN** the response is `401` with `code` `unauthenticated`
