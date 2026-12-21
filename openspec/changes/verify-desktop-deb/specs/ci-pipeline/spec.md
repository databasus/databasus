# Spec Delta

## MODIFIED Requirements

### Requirement: Release CI tests both supported architectures natively

Every automatic release-workflow run on a push to `main` and every manual release-workflow run on `develop` SHALL execute every required test suite on native amd64 and arm64 runners except the Debian 12 x64 Desktop package check, which SHALL run on native amd64 only. These suites SHALL include every backend group and shard, verification agent unit tests and Docker and Podman end-to-end tests, frontend unit and screen tests, browser UI tests, real-backend browser end-to-end tests and their unit and lifecycle checks, repository script tests, all filesystem test groups and the upgrade suite. Architecture-independent lint and security scans need not be duplicated. The review-hook suite and standalone browser lifecycle-interruption suite remain outside this requirement.

Each test check SHALL identify its architecture and, where applicable, its group and shard. A failure on one architecture SHALL NOT cancel the other architecture or unrelated test checks. A supported suite SHALL NOT be skipped, allowed to fail or run through processor emulation to obtain an architecture's successful result. Manual runs SHALL NOT select a release version or publish release artifacts.

#### Scenario: An automatic main run starts

- **WHEN** a push to `main` starts release CI
- **THEN** the Debian 12 x64 Desktop package check runs on native amd64 only and every other required suite runs on native amd64 and arm64 runners
- **AND** each reported result identifies the architecture

#### Scenario: A maintainer verifies develop

- **WHEN** a maintainer starts release CI manually on `develop`
- **THEN** the Debian 12 x64 Desktop package check runs on native amd64 only
- **AND** every other required suite runs on both architectures, including real-backend browser end-to-end tests
- **AND** the run selects no release version and publishes no release artifacts

#### Scenario: One architecture fails

- **WHEN** an arm64 test check fails while amd64 checks and other arm64 checks are running
- **THEN** those checks continue and report their own outcomes

#### Scenario: An architecture's check is missing

- **WHEN** the release workflow loses the amd64 Debian Desktop check or any other required suite or shard on either architecture
- **THEN** the repository's automated workflow checks fail without needing a hosted run

## ADDED Requirements

### Requirement: Debian Desktop verification gates release

Every release workflow run SHALL require the installed Debian 12 x64 scenario on native Linux x64. CI SHALL build the unpacked candidate once for that target and supply it to the same group command used locally. The group SHALL prepare the pinned earlier application and package each application once. Release version selection and publication SHALL require its successful result for the same commit in addition to all existing checks.

#### Scenario: Exercise one candidate throughout

- **WHEN** the workflow tests a commit
- **THEN** the upgrade, reinstall and direct clean install all use the same temporary candidate DEB
- **AND** the run reports the versions, source revisions and outcome without retaining test packages or publishing a Desktop release

#### Scenario: No successful Debian result

- **WHEN** the required group fails, is cancelled, skipped, missing or times out
- **THEN** CI selects no release version and publishes no release, image or chart for that commit

#### Scenario: Manual verification

- **WHEN** the workflow runs manually and all checks pass
- **THEN** the Debian result is available and the workflow publishes nothing
