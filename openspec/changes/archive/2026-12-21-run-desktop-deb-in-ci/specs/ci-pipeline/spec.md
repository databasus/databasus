# Spec Delta

## MODIFIED Requirements

### Requirement: Publishing and release require the lint and every test group

CI SHALL select a release version, publish an image or create a release only after lint, security, image checks and all required jobs pass for the same commit. For matrix jobs, every configured architecture, group and shard MUST pass. The release gate does not detect entries removed from the matrix.

#### Scenario: Lint fails on main

- **WHEN** backend lint fails on main despite all tests passing
- **THEN** version selection and publication remain blocked

#### Scenario: One group fails on main

- **WHEN** one configured arm64 physical shard fails
- **THEN** version selection and publication remain blocked

#### Scenario: The upgrade test fails on main

- **WHEN** the upgrade check fails on either configured architecture
- **THEN** version selection and publication remain blocked

#### Scenario: A required check is cancelled or skipped

- **WHEN** a configured required check is cancelled, skipped, missing or times out
- **THEN** version selection and publication remain blocked

#### Scenario: Only x64 passes

- **WHEN** all amd64 checks pass but a configured arm64 check has yet to pass
- **THEN** the commit remains ineligible for release

### Requirement: Browser end-to-end verification gates release

CI SHALL run the main browser end-to-end suite in its own `test-e2e-browser` checks on both required architectures for automatic `main` runs and manual `develop` runs, with no develop exemption. These checks SHALL run the suite's unit checks and complete real-application scenario suite. Three separate `test-e2e-browser-lifecycle` groups, `failures`, `interruption` and `isolation`, SHALL cover the applicable lifecycle probes on each architecture. Every lifecycle probe SHALL belong to exactly one group under the same execution environment. New tests and test files SHALL join a group automatically; existing image-dependent exclusions SHALL remain the same as for the complete local lifecycle command.

All checks SHALL use documented local entry points, repository-pinned tools and committed lockfiles against the matching candidate image of the commit, without rebuilding the application image. Each main-scenario and lifecycle check SHALL start after candidates are available, independently of backend lint, backend-group results and the other browser checks. Release version selection and publication SHALL require successful results from every configured main-scenario and lifecycle matrix entry in addition to existing prerequisites. A failed, cancelled, skipped, missing or timed-out result for a configured entry SHALL prevent these operations. A browser failure SHALL NOT cancel unrelated checks, and diagnostics SHALL mask secrets.

The complete local lifecycle command SHALL continue to run every applicable probe when no group is selected. Explicit group selection SHALL preserve failure reporting, signal handling, cleanup and isolation guarantees. Invalid groups or a selected group with no collected cases SHALL fail rather than report a successful empty run.

#### Scenario: Browser end-to-end verification fails on the release branch

- **WHEN** ordinary frontend and browser UI tests pass but real-backend browser verification fails on either architecture
- **THEN** version selection and publication do not proceed

#### Scenario: Backend lint fails while browser verification runs

- **WHEN** backend lint fails
- **THEN** the main browser checks and every lifecycle group continue and report their own results

#### Scenario: CI prepares the real-API browser check

- **WHEN** CI starts either architecture's browser end-to-end check
- **THEN** it uses the documented entry point, matching candidate, pinned tools and isolated state

#### Scenario: The check loses its image

- **WHEN** any main-scenario or lifecycle check has no matching candidate image
- **THEN** it fails before any scenario and does not build an application image of its own

#### Scenario: A lifecycle probe fails in CI

- **WHEN** a lifecycle probe fails on either architecture
- **THEN** that architecture and group's lifecycle check fails and release version selection cannot proceed

#### Scenario: Lifecycle groups cover the complete applicable suite

- **WHEN** the three lifecycle group selections are combined under the same candidate-image environment
- **THEN** their collected cases match the complete local lifecycle suite without omissions or duplicates
- **AND** a newly added test or test file joins exactly one group automatically

#### Scenario: Main scenarios finish before lifecycle verification

- **WHEN** all configured main-scenario checks pass while one lifecycle group is still running
- **THEN** publication remains blocked until every configured lifecycle check passes

#### Scenario: A required lifecycle result is unavailable

- **WHEN** the main scenarios and other lifecycle groups pass but a configured lifecycle check is cancelled, skipped, missing or times out
- **THEN** version selection and publication remain blocked

#### Scenario: A developer runs the complete lifecycle suite

- **WHEN** the local lifecycle command is invoked without a group
- **THEN** it executes the complete applicable probe suite with its existing cleanup and isolation guarantees

#### Scenario: A lifecycle selection is invalid or empty

- **WHEN** a developer selects an unknown group or a group collects no cases
- **THEN** the command fails with a diagnostic instead of reporting successful verification

### Requirement: Release CI tests both supported architectures natively

Release CI SHALL run the Debian 12 Desktop E2E on native amd64 only. All other required suites MUST run on native amd64 and arm64, including every backend group and shard, agent and browser suites, frontend, repository scripts, filesystems and upgrades. Architecture-independent checks need no duplication. Review hooks and standalone lifecycle interruption checks remain local.

#### Scenario: An automatic main run starts

- **WHEN** a push to main starts release CI
- **THEN** all required checks run and identify their architecture and applicable group or shard

#### Scenario: A maintainer verifies develop

- **WHEN** a maintainer starts release CI manually on develop
- **THEN** the same checks run without selecting a version or publishing artifacts

#### Scenario: One architecture fails

- **WHEN** a required check fails
- **THEN** the other checks continue and release remains blocked

#### Scenario: An architecture's check is missing

- **WHEN** a configured required job, including the amd64 Debian E2E, has no successful result for the commit
- **THEN** version selection and publication remain blocked
