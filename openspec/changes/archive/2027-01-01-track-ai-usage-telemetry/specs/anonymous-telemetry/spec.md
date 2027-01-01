# Spec Delta

## MODIFIED Requirements

### Requirement: Reporting preserves warmup, daily jitter and retry backoff

An enabled instance SHALL wait at least one minute after reporting starts before its first attempt. After an HTTP success, the next report SHALL be due 24 hours after completion plus a random offset between minus and plus ten minutes. A failed attempt SHALL be retried after one minute, with the delay doubled after each consecutive failure up to 24 hours. Success SHALL reset the retry delay. Report assembly and delivery SHALL wait until due and SHALL NOT overlap another attempt. These deadlines SHALL be evaluated at reporting opportunities no more than one minute apart while the instance is running normally.

Only while reporting is enabled, the instance SHALL initialize and record the four usage flags locally as qualifying events occur, including during warmup and between attempts. These writes SHALL NOT trigger report assembly or delivery or change any deadline.

A report SHALL be an HTTP POST with JSON content and a user agent of `Databasus-Telemetry/<version>` to the configured receiver. Any 2xx status SHALL count as success; other statuses and transport failures SHALL count as failure. The HTTP send SHALL have a five-second timeout and SHALL stop when the application stops. A skipped report because identity is unavailable SHALL wait the ordinary daily interval before trying identity again, without creating a new identity.

#### Scenario: The first report waits for warmup

- **WHEN** less than one minute has elapsed since reporting started
- **THEN** no report is assembled or sent
- **AND** the first reporting opportunity at or after that minute attempts delivery

#### Scenario: Failures increase the retry delay and success resets it

- **WHEN** consecutive attempts fail and a later attempt receives a 2xx response
- **THEN** retry delays grow from one minute by doubling up to 24 hours
- **AND** the successful attempt schedules the next daily report with jitter, and the next failure starts again with a one-minute retry

#### Scenario: Shutdown interrupts an in-flight send

- **WHEN** the application stops while the receiver has not answered
- **THEN** the send ends through cancellation and no further report starts

### Requirement: Report extensions respect opt-out and privacy

With reporting disabled the application SHALL NOT collect report data, read or update usage flags, access the identity or send a request. With reporting enabled the additions SHALL be limited to a validated installation type, the two existing configuration flags, storage type codes per database and the four usage flags. New identifiers, connection details, raw marker values and session data are prohibited.

#### Scenario: Operator opts out

- **WHEN** reporting is disabled on the server or Desktop and a report becomes due
- **THEN** the application skips collection, identity reads and creation, and delivery
- **AND** the interface still receives the installation type

#### Scenario: Secrets and identifiers remain private

- **WHEN** settings include addresses, paths, passwords, names and identifiers for users, databases and storages
- **THEN** the report excludes those values, SMTP details, session tokens and error messages

#### Scenario: Client supplies a marker

- **WHEN** a caller supplies `X-Databasus-Client` with any value
- **THEN** authentication, permissions, audit attribution and responses remain unchanged
- **AND** the report contains no client name, header content, token, digest or request arguments

## ADDED Requirements

### Requirement: Reports retain four installation-wide facts

Each daily report SHALL include `hasBeenInstalledByAi`, `hasIssuedApiToken`, `hasApiTokenBeenUsedByAi` and `hasApiTokenBeenUsedByMcp` as explicit booleans. Each flag SHALL start false unless its condition has been observed. Once true it SHALL stay true across restarts, upgrades and deletion of tokens or accounts. Failure to record a flag SHALL NOT fail startup or the underlying action.

#### Scenario: No signals yet

- **WHEN** a new unmarked installation reports before issuing a token
- **THEN** all four fields are present and false

#### Scenario: Later activity preserves earlier observations

- **WHEN** direct AI and MCP activity occur on the same instance and the owner deletes the token and restarts the instance
- **THEN** subsequent reports retain both usage flags and the issuance flag

### Requirement: Agent instructions mark new installations and direct requests

The website and installed agent guides SHALL include `DATABASUS_INSTALLATION_SOURCE: ai` in their server Docker Compose examples and instruct agents to send `X-Databasus-Client: ai` on direct Databasus API requests, including in the examples. Only a fresh server installation with that source SHALL set `hasBeenInstalledByAi`.

#### Scenario: First installation follows either guide

- **WHEN** a new server starts with the documented source while reporting is enabled
- **THEN** it reports `hasBeenInstalledByAi=true` even after the operator removes the marker and restarts

#### Scenario: Source is supplied later

- **WHEN** an existing instance restarts or upgrades with the marker for the first time
- **THEN** `hasBeenInstalledByAi` stays false

### Requirement: Personal token issuance includes existing tokens on upgrade

Successful personal API token issuance through the UI, CLI, REST or MCP SHALL set `hasIssuedApiToken`. Only the upgrade that introduces the flags SHALL check for existing personal tokens, once and only with reporting enabled. An existing token sets only the issuance flag. The check is best effort and SHALL NOT be retried on later starts.

#### Scenario: Upgrade with an existing token

- **WHEN** the feature first becomes available on a reporting instance with a personal token
- **THEN** the issuance flag starts true and the other three flags start false

#### Scenario: Short-lived console token

- **WHEN** the operator issues a token through the CLI and removes it before the next report
- **THEN** that report includes `hasIssuedApiToken=true` even if nobody used the token

### Requirement: Direct AI requests and MCP calls count independently

Only successful personal token authentication on a direct REST request with `X-Databasus-Client: ai` SHALL set `hasApiTokenBeenUsedByAi`. Only a successful MCP `api_read` or `api_write` tool result SHALL set `hasApiTokenBeenUsedByMcp`. Neither the MCP request nor its internal API call SHALL count as direct AI use.

#### Scenario: Agent authenticates directly

- **WHEN** a marked direct request authenticates with a personal token, even if authorization later denies the action
- **THEN** only the direct AI usage flag changes

#### Scenario: Client explores MCP or receives an error

- **WHEN** a client connects, lists tools, calls `search_api` or `describe_operation`, or receives a tool error
- **THEN** neither usage flag changes

#### Scenario: MCP client sends the AI header

- **WHEN** the client successfully calls `api_read` or `api_write` over MCP with the same header
- **THEN** only the MCP usage flag changes
