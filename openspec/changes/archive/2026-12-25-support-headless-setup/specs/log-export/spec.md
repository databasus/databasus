# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Every log record goes to stdout, a log file and an optional collector`
- TO: `### Requirement: Every log record goes to the console, a log file and an optional collector`

## MODIFIED Requirements

### Requirement: Every log record goes to the console, a log file and an optional collector

Databasus SHALL write every log record to a rotating file in its data volume and to the console. The console stream SHALL be stdout except for `--create-api-token`, which SHALL use stderr for logs and reserve stdout for the token. When the operator configures an OpenTelemetry endpoint, Databasus SHALL also export every record there over OTLP. When the endpoint is unreachable, Databasus SHALL drop the records meant for it and SHALL NOT delay requests or backups.

#### Scenario: Collector configured

- **WHEN** the operator configures an OTLP endpoint and a backup runs
- **THEN** the backup's log records arrive at the endpoint and also appear in stdout and in the log file

#### Scenario: Collector down

- **WHEN** the configured endpoint stops answering
- **THEN** requests and backups continue at their usual speed
- **AND** the selected console stream and the log file keep receiving every record

#### Scenario: An operator captures token output

- **WHEN** the operator runs `--create-api-token` with logging enabled
- **THEN** startup, audit and diagnostic records stay out of stdout even on failure
- **AND** stderr, the log file and any configured collector receive no token secret

### Requirement: Secrets never reach a log sink

Databasus SHALL mask passwords, tokens, keys, authorization headers, cookies and email addresses in log records before any sink receives them.

#### Scenario: Error that contains a connection password

- **WHEN** an error message includes a database password
- **THEN** the selected console stream, the log file and the collector receive the record with the password masked
