# Spec Delta

## MODIFIED Requirements

### Requirement: Release CI tests both supported architectures natively

Release CI SHALL run each supported Linux Desktop installation on its native architecture and Windows Desktop on native Windows x64. All other required suites MUST run on native amd64 and arm64, including every backend group and shard, agent and browser suites, frontend, repository scripts, filesystems and upgrades. Architecture-independent checks need no duplication. Review hooks and standalone lifecycle interruption checks remain local.

#### Scenario: An automatic main run starts

- **WHEN** a push to main starts release CI
- **THEN** all required checks run and identify their architecture and applicable group or shard

#### Scenario: A maintainer verifies develop

- **WHEN** a maintainer starts release CI manually on develop
- **THEN** the same checks run, including transfer of the installer to the Windows job, without selecting a version or publishing release artifacts

#### Scenario: One architecture fails

- **WHEN** a required check fails
- **THEN** independent checks continue and release remains blocked

#### Scenario: An architecture's check is missing

- **WHEN** a configured required job, including any installed Desktop check, has no successful result for the commit
- **THEN** version selection and publication remain blocked

### Requirement: Check the Windows installer before release

After the Ubuntu build succeeds, release CI MUST run the Windows check independently of Linux installation checks. On a disposable Namespace Windows x64 runner, it MUST install Desktop, remove it and reinstall it using one installer from that build, then verify workspace recovery and database restore. An empty, excluded or mismatched run MUST fail.

#### Scenario: The build or Debian test fails

- **WHEN** the Ubuntu build or Debian 12 x64 check fails or is skipped
- **THEN** release remains blocked
- **AND** if the build succeeded, Windows and the other Linux checks still run
- **AND** if the build failed or was skipped, the installer checks cannot start

#### Scenario: Supplied installer is stale

- **WHEN** the Windows installer was built from a different commit than the one CI is checking
- **THEN** the Windows check fails without substituting a new build and release stays blocked

## ADDED Requirements

### Requirement: Require the complete Linux package matrix

Release CI MUST provide one baseline and candidate pair per supported format and architecture from the current run to all matching systems. Both triggers MUST require a distinct successful full recovery result for each of the 21 supported combinations. Each result MUST identify the revision, distribution, release, architecture, format, package versions, duration and outcome without exposing secrets.

#### Scenario: Check coverage before release

- **WHEN** a required combination is missing, duplicated in place of another, skipped, cancelled, timed out or unsuccessful
- **THEN** the verification fails and version selection and publication stay blocked
- **AND** an independent installation failure does not cancel other systems

#### Scenario: A package is unavailable

- **WHEN** the current run cannot supply both packages for a required system
- **THEN** the affected check fails without a replacement build
