# Spec Delta

## ADDED Requirements

### Requirement: Release CI runs applicable Windows x64 backend groups on windows-2025 with WSL2 Docker Engine
Release CI SHALL run applicable container-backed `windows/amd64` backend groups (`other` shards, `logical`, and `storage-providers`) in parallel with `fail-fast: false` on `windows-2025` using a disposable WSL2 Linux Docker Engine on loopback `127.0.0.1:2375`. Each leg SHALL run `testplatform` preflight, prepare pinned Windows database clients, run `mise run test-group` with `-race` and `REQUIRED_TESTS`, and gate release version selection.

#### Scenario: Windows backend groups cover applicable Windows backend tests once
- **WHEN** the `windows/amd64` backend CI groups (`other` shards, `logical`, and `storage-providers`) are combined
- **THEN** every backend package and test applicable to `windows/amd64` runs once without duplicating or silently dropping tests
- **AND** Linux-only groups (`physical`, `patroni`, `cnpg`, `physical-api`, `agent-e2e`, `upgrade`) are not scheduled on Windows

#### Scenario: One Windows backend group fails
- **WHEN** a test or data race fails in one Windows backend shard or group
- **THEN** the remaining Windows and Linux checks continue to completion
- **AND** release version selection and publication remain blocked

### Requirement: Windows backend CI preserves Neon and Cloud S3 secret exposure boundaries
On Windows backend CI, `TEST_NEON_DATABASE_URL` and `TEST_IS_NEON_REQUIRED` SHALL be exposed only to the Go test step of the `logical` group, and Cloud S3 secrets and `TEST_IS_CLOUD_S3_REQUIRED` SHALL be exposed only to the Go test step of the `storage-providers` group, with the same `REQUIRED_TESTS` assertions as Linux and no exposure to earlier steps, other groups, outputs, or artifacts.

#### Scenario: Workflow inspection confirms Windows secret scoping
- **WHEN** automated CI tests inspect `.github/workflows/ci-release.yml` for `test-backend-windows`
- **THEN** Neon secrets appear only in the Go test step conditioned on `matrix.group == 'logical'`
- **AND** Cloud S3 secrets appear only in the Go test step conditioned on `matrix.group == 'storage-providers'`
- **AND** `other` shards receive neither Neon nor Cloud S3 secrets

### Requirement: Release CI runs native Desktop Electron tests on all three target platforms
Release CI SHALL run `mise run test-group desktop` on native `linux/amd64`, `linux/arm64`, and `windows/amd64` runners (`test-desktop-app-linux` and `test-desktop-app-windows`) using the unpacked application built by `build-desktop` for the same commit via `DATABASUS_DESKTOP_APP`. The legs MUST run independently with `fail-fast: false`, MUST NOT rebuild Desktop, and MUST gate release version selection and publication.

#### Scenario: All three platforms run from one Desktop build
- **WHEN** release CI completes `build-desktop` for a commit
- **THEN** `build-desktop` publishes separate unpacked build artifacts for `linux-x64`, `linux-arm64`, and `win32-x64`
- **AND** each native Desktop check downloads only its matching artifact, validates its platform and commit via `DATABASUS_DESKTOP_APP`, and runs both `desktop` and `desktop-offline` through `mise run test-group desktop`

#### Scenario: One native Desktop platform fails
- **WHEN** one native Desktop leg fails while the other platforms are still running
- **THEN** the remaining legs continue to completion and report their own results
- **AND** release version selection and publication remain blocked

#### Scenario: Windows native Desktop check runs in an interactive non-elevated session
- **WHEN** `test-desktop-app-windows` starts on a Namespace Windows Server 2022 runner
- **THEN** it runs `mise run test-group desktop` in an interactive Explorer session under a temporary non-elevated local user without WSL2 or Docker
- **AND** cleanup removes the temporary scheduled task, local account, profile, and temporary files after completion or failure

## MODIFIED Requirements

### Requirement: CI keeps backend test durations

Every Linux backend test check (`test-backend`) SHALL keep, as an artifact named by its architecture and its matrix group, including any shard suffix, the duration of each test it ran. The check SHALL keep it when its tests pass and when they fail. Keeping it SHALL NOT change which tests run or the check's result. Windows backend checks (`test-backend-windows`) need not upload duration artifacts because shard weight refreshes consume only Linux `arm64` durations.

#### Scenario: A backend shard passes

- **WHEN** a Linux backend shard finishes its tests successfully on either architecture
- **THEN** the run holds an artifact for that architecture and shard with the duration of every top-level test and subtest it ran

#### Scenario: A backend shard fails

- **WHEN** a test fails in a Linux backend shard
- **THEN** the shard still keeps its artifact with the durations of the tests that finished
- **AND** the shard reports the failure as before
