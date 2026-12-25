# Spec Delta

## ADDED Requirements

### Requirement: Installed Desktop checks confirm CLI token issuance

Each supported Linux and Windows installation check SHALL use the installed CLI as the ordinary user on the default profile to issue a token for the recovered administrator. The check SHALL require a successful exit and one token with a `dbs_` prefix and a nonempty value. Reports and failure diagnostics SHALL exclude the token.

#### Scenario: The installed CLI issues a token after recovery

- **WHEN** the default-profile check requests a token by the administrator's email
- **THEN** the check fails on a nonzero exit, missing token or malformed output without printing the captured output
