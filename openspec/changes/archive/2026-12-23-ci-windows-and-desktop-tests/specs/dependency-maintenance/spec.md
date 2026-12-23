# Spec Delta

## ADDED Requirements

### Requirement: Offline dependency verification covers Windows x64 mise bootstrap
`tools/dependencies/mise-bootstrap.json` SHALL record exact SHA-256 checksums for `linux-x64`, `linux-arm64`, and `windows-x64`. The composite action `./.github/actions/read-mise-bootstrap` SHALL resolve the matching checksum on Linux and Windows runners, and `mise run verify-deps` SHALL reject missing or malformed `windows-x64` bootstrap entries.

#### Scenario: Windows runner resolves mise bootstrap identity
- **WHEN** a Windows x64 CI job invokes `./.github/actions/read-mise-bootstrap`
- **THEN** the action outputs the pinned `mise` version and the `windows-x64` SHA-256 checksum without requiring preinstalled Linux paths

#### Scenario: The Windows mise bootstrap checksum is missing or malformed
- **WHEN** `tools/dependencies/mise-bootstrap.json` omits `windows-x64` or holds a non-hex SHA-256 digest
- **THEN** `mise run verify-deps` fails offline with an actionable error
