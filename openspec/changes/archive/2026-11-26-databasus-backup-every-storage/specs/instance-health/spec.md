## MODIFIED Requirements

### Requirement: Local dependencies and stale agents determine health

Instance health SHALL fail in the following cases:

- the data volume's usage cannot be read, or the used space has reached 95 percent of the total;
- the internal database does not answer a connectivity check;
- a required client tool bundle is unusable;
- active verification agents have not contacted the server for longer than the allowed five minutes;
- a Databasus backup incident of the "failure", "partial protection" or "overdue" kind is open, that is, the "no more than a third" threshold from `databasus-backup-alerts` is reached.

For an agent that never sent a heartbeat, the age SHALL be measured from its creation. Deleted agents are not counted. A failure of the agent freshness query itself fails this check. A client tool bundle marked nonessential SHALL NOT by itself fail instance health.

The `DATABASUS_BACKUPS` check fails with code `DESTINATIONS_FAILING` while such an incident is open. If the open incident could not be read, it fails with code `QUERY_FAILED`. When there is no incident, and also during a stopped-protection incident, the check passes. The check SHALL NOT disclose names of storages or workspaces or error texts. This check does not change the container's Docker healthcheck.

#### Scenario: Disk usage reaches the threshold

- **WHEN** data-volume usage reaches 95 percent
- **THEN** health answers 503, and the disk check names the threshold failure

#### Scenario: A local dependency is unavailable

- **WHEN** the disk check fails, the internal database does not answer, or a required client tool is missing or unusable
- **THEN** health answers 503 and names the corresponding check without disclosing the internal error

#### Scenario: An agent becomes stale

- **WHEN** the last contact of an active agent, or its creation if it never contacted the server, is more than five minutes old
- **THEN** health answers 503 and reports the number of stale agents
- **AND** deleting this agent removes its contribution to the check

#### Scenario: A new agent has not sent a heartbeat

- **WHEN** an agent was created less than five minutes ago and has not sent a heartbeat yet
- **THEN** it does not make instance health fail

#### Scenario: Two of three Databasus backup destinations are overdue

- **WHEN** a monitor without a session requests health, one of three Databasus backup destinations is healthy, two are overdue, and a partial-protection incident is open
- **THEN** the response is 503 with code `instance_unhealthy`, and the `DATABASUS_BACKUPS` check fails with code `DESTINATIONS_FAILING`
- **AND** the response contains no names of storages or workspaces and no error text

#### Scenario: One of three Databasus backup destinations is overdue

- **WHEN** two of three destinations are healthy, one is overdue, there is no incident, and the other checks pass
- **THEN** health answers 200, and the `DATABASUS_BACKUPS` check passes

#### Scenario: Databasus backups are not configured or stopped

- **WHEN** there are no destinations because there are no storages yet or root admin stopped the backup
- **THEN** the `DATABASUS_BACKUPS` check passes

#### Scenario: The Databasus backup incident cannot be read

- **WHEN** reading the open Databasus backup incident fails
- **THEN** the response is 503 with code `instance_unhealthy`, the `DATABASUS_BACKUPS` check fails with code `QUERY_FAILED`, and the response contains no error text

#### Scenario: The Docker container keeps running

- **WHEN** the `DATABASUS_BACKUPS` check fails, and health answers 503
- **THEN** the `databasus healthcheck` command still prints `healthcheck ok`, and Docker does not restart the container
