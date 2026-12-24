# Spec Delta

## MODIFIED Requirements

### Requirement: Browser end-to-end verification gates release

CI SHALL run the main browser end-to-end suite in its own `test-e2e-browser` checks on both required architectures for automatic `main` runs and manual `develop` runs, with no develop exemption. These checks SHALL run the suite's unit checks and complete real-application scenario suite. Separate `test-e2e-browser-lifecycle` entries covering `failures`, `interruption` and `isolation` SHALL cover the applicable lifecycle probes on each architecture, with `arm64` splitting each group into two shards via the suite's shard selector so every probe runs exactly once per architecture. New tests and test files SHALL join a group and shard automatically; existing image-dependent exclusions SHALL remain the same as for the complete local lifecycle command.

All checks SHALL use documented local entry points, repository-pinned tools and committed lockfiles against the matching candidate image of the commit, without rebuilding the application image. Each main-scenario and lifecycle check SHALL start after candidates are available, independently of backend lint, backend-group results and the other browser checks. Release version selection and publication SHALL require successful results from every configured main-scenario and lifecycle matrix entry in addition to existing prerequisites. A failed, cancelled, skipped, missing or timed-out result for a configured entry SHALL prevent these operations. A browser failure SHALL NOT cancel unrelated checks, and diagnostics SHALL mask secrets.

The complete local lifecycle command SHALL continue to run every applicable probe when no group is selected. Explicit group and shard selection SHALL preserve failure reporting, signal handling, cleanup and isolation guarantees. Invalid groups or shards, or a selected entry with no collected cases, SHALL fail rather than report a successful empty run.

#### Scenario: Browser end-to-end verification fails on the release branch

- **WHEN** ordinary frontend and browser UI tests pass but real-backend browser verification fails on either architecture
- **THEN** version selection and publication do not proceed

#### Scenario: Backend lint fails while browser verification runs

- **WHEN** backend lint fails
- **THEN** the main browser checks and every lifecycle check continue and report their own results

#### Scenario: CI prepares the real-API browser check

- **WHEN** CI starts either architecture's browser end-to-end check
- **THEN** it uses the documented entry point, matching candidate, pinned tools and isolated state

#### Scenario: The check loses its image

- **WHEN** any main-scenario or lifecycle check has no matching candidate image
- **THEN** it fails before any scenario and does not build an application image of its own

#### Scenario: A lifecycle probe fails in CI

- **WHEN** a lifecycle probe fails on either architecture
- **THEN** that architecture and group or shard's lifecycle check fails and release version selection cannot proceed

#### Scenario: Lifecycle groups cover the complete applicable suite

- **WHEN** the lifecycle selections for amd64 or the sharded lifecycle selections for arm64 are combined under the same candidate-image environment
- **THEN** their collected cases match the complete local lifecycle suite without omissions or duplicates
- **AND** a newly added test or test file joins exactly one entry automatically

#### Scenario: Main scenarios finish before lifecycle verification

- **WHEN** all configured main-scenario checks pass while one lifecycle entry is still running
- **THEN** publication remains blocked until every configured lifecycle check passes

#### Scenario: A required lifecycle result is unavailable

- **WHEN** the main scenarios and other lifecycle entries pass but a configured lifecycle check is cancelled, skipped, missing or times out
- **THEN** version selection and publication remain blocked

#### Scenario: A developer runs the complete lifecycle suite

- **WHEN** the local lifecycle command is invoked without a group
- **THEN** it executes the complete applicable probe suite with its existing cleanup and isolation guarantees

#### Scenario: A lifecycle selection is invalid or empty

- **WHEN** a developer selects an unknown group, an invalid shard or an entry that collects no cases
- **THEN** the command fails with a diagnostic instead of reporting successful verification

### Requirement: Release application images are checked natively on both architectures

Every CI and Release workflow run SHALL build the candidate application image once per architecture (`amd64` and `arm64`) in `build-docker-image` and run the native smoke, CLI and image vulnerability checks (`e2e-docker-image`) alongside all other image-consuming checks (`test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-upgrade`, `test-filesystems`) from that same candidate artifact, including manual runs on `develop`. Image builds and checks SHALL not wait for unrelated lint results. Each built architecture SHALL receive the same smoke checks, registered-administrator CLI checks and image vulnerability scan before publication. A failure on either SHALL prevent release version selection and publication. A critical image vulnerability with an available fix SHALL fail the check; high vulnerabilities alone SHALL NOT fail it. Manual runs SHALL remain verification-only.

#### Scenario: The ARM image fails its smoke checks

- **WHEN** amd64 image checks pass but arm64 smoke checks fail
- **THEN** CI selects no release version and publishes no image

#### Scenario: A manual develop run checks both images

- **WHEN** a maintainer starts the workflow manually on `develop`
- **THEN** both native image checks run without selecting a release version or publishing images

#### Scenario: A manual main run checks both images

- **WHEN** a maintainer starts the workflow manually on `main`
- **THEN** both native image checks run and the run remains verification-only

#### Scenario: A bundled client is broken on ARM

- **WHEN** the arm64 image starts but a bundled client cannot run
- **THEN** the arm64 image check fails

#### Scenario: Container CLI lists the administrator and rotates the password

- **WHEN** the smoke check registers an initial administrator on the running container, lists administrators and sets a new password through the container CLI
- **THEN** the administrator list contains that account's email
- **AND** authentication succeeds with the new password and fails with the old password

#### Scenario: Image checks and E2E suites share one native build per architecture

- **WHEN** CI builds the candidate image for an architecture
- **THEN** the smoke/vulnerability check and every Docker E2E suite for that architecture consume that same candidate artifact without rebuilding the image a second time

#### Scenario: ARM has a fixable critical image vulnerability

- **WHEN** the arm64 image scan finds a critical vulnerability with an available fix
- **THEN** the check fails and no release image is published

#### Scenario: The image has only high vulnerabilities

- **WHEN** an image scan finds high vulnerabilities without a fixable critical vulnerability
- **THEN** those findings do not fail the image check
