# Spec Delta

## MODIFIED Requirements

### Requirement: Check the Windows installer before release

After the Ubuntu build succeeds, release CI MUST run the Windows check independently of Linux installation checks. On a disposable Namespace Windows x64 runner, it MUST install the latest published Windows release, upgrade it while running to the candidate installer from that build, remove and reinstall the candidate, and verify installed CLI commands, retained profile data, S3 backup preservation and clean second-user recovery. An empty, excluded or mismatched run MUST fail.

#### Scenario: The build or Debian test fails

- **WHEN** the Ubuntu build or Debian 12 x64 check fails or is skipped
- **THEN** release remains blocked
- **AND** if the build succeeded, Windows and the other Linux checks still run
- **AND** if the build failed or was skipped, the installer checks cannot start

#### Scenario: Supplied installer is stale

- **WHEN** the candidate Windows installer was built from a different commit than the one CI is checking, or the baseline release installer does not match the latest published release tag
- **THEN** the Windows check fails without substituting a new build and release stays blocked

### Requirement: Require the complete Linux package matrix

Release CI MUST provide the latest published GitHub Release package paired with the current run's strictly higher-versioned candidate package per supported format and architecture to all matching systems. Both triggers MUST require a distinct successful full recovery and installed CLI check for each of the 21 supported combinations. Each result MUST identify the revision, distribution, release, architecture, format, package versions, duration and outcome without exposing secrets.

#### Scenario: Check coverage before release

- **WHEN** a required combination is missing, duplicated in place of another, skipped, cancelled, timed out or unsuccessful
- **THEN** the verification fails and version selection and publication stay blocked
- **AND** an independent installation failure does not cancel other systems

#### Scenario: A package is unavailable

- **WHEN** the current run cannot supply both the latest published release package and the candidate package for a required system
- **THEN** the affected check fails without a replacement build

### Requirement: Release application images are checked natively on both architectures

Every CI and Release workflow run SHALL build and check the application image natively on amd64 and arm64, including manual runs on `develop`. Image checks SHALL not wait for unrelated lint results. Each built architecture SHALL receive the same smoke checks, registered-administrator CLI checks (listing administrators and rotating the password with verified login) and image vulnerability scan before publication. A failure on either SHALL prevent release version selection and publication. A critical image vulnerability with an available fix SHALL fail the check; high vulnerabilities alone SHALL NOT fail it. Manual runs SHALL remain verification-only.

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

#### Scenario: ARM has a fixable critical image vulnerability

- **WHEN** the arm64 image scan finds a critical vulnerability with an available fix
- **THEN** the check fails and no release image is published

#### Scenario: The image has only high vulnerabilities

- **WHEN** an image scan finds high vulnerabilities without a fixable critical vulnerability
- **THEN** those findings do not fail the image check
