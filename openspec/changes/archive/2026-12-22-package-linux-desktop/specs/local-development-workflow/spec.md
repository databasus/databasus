# Spec Delta

## MODIFIED Requirements

### Requirement: Run the Debian Desktop E2E

On Linux x64 and arm64, `mise run test-group desktop-e2e-debian-12` SHALL run the installed Desktop scenario. The local default and native Desktop groups MUST leave it opt-in.

#### Scenario: Finish or interrupt the run

- **WHEN** the group succeeds, fails or is interrupted
- **THEN** it releases its own resources and preserves supplied builds and unrelated data

## ADDED Requirements

### Requirement: Reproduce a Linux package check locally

Every registered Linux release SHALL have an opt-in `mise run test-group desktop-e2e-<distribution>` check. A local replay of a CI result MUST use the same pinned system image, native architecture, package format, baseline and candidate revisions and versions. Developers MAY build packages locally or supply the matching unpacked candidate without downloading CI artifacts. The default local run and native Desktop group MUST omit these checks.

#### Scenario: Repeat one failed installation

- **WHEN** a developer selects `desktop-e2e-fedora-45` on Linux arm64
- **THEN** the runner uses the arm64 RPM pair for Fedora 45 and reports both recovery outcomes
- **AND** the runner preserves supplied applications and packages

#### Scenario: Reject packages from another build

- **WHEN** a locally built or supplied package installs a build with the wrong target, version or revision
- **THEN** the check fails before launching that build, even if the package filename matches
- **AND** the runner checks the pinned revision for the baseline and the current checkout revision for the candidate

#### Scenario: Check two releases together

- **WHEN** a single change plan selects Debian 12 and Debian 13 on the same host
- **THEN** both runs use the same package pair and each completes both restores with independent databases, storage and profiles

#### Scenario: Release resources between distributions

- **WHEN** an installation check finishes, fails or is interrupted
- **THEN** the runner removes that check's containers, network, volumes and private files before the next distribution starts or the run exits
- **AND** shared packages remain available to later checks and unrelated resources stay intact
- **AND** a cleanup error fails the run and prevents subsequent installations
- **AND** the runner still attempts cleanup by root run ID on exit

#### Scenario: Unsupported

- **WHEN** the developer requests an unknown distribution or a required CI group cannot run on this host
- **THEN** preparation fails before installation without substituting a different system or using emulation
