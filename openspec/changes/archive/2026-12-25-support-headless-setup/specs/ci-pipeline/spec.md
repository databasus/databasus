# Spec Delta

## ADDED Requirements

### Requirement: Server image checks confirm CLI token issuance

The existing Docker CLI check on both amd64 and arm64 SHALL issue a token for the administrator it registered. It SHALL require a successful exit and one token with a `dbs_` prefix and a nonempty value. It SHALL keep the credential out of reports, including failure diagnostics.

#### Scenario: An image cannot issue a token

- **WHEN** the command fails or its output does not contain exactly one token
- **THEN** the image check fails without printing the captured output
