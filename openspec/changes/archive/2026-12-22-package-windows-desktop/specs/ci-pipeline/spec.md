# Spec Delta

## MODIFIED Requirements

### Requirement: Release CI tests both supported architectures natively

Release CI SHALL run the Debian 12 and Windows Desktop E2Es on their respective native x64 hosts only. All other required suites MUST run on native amd64 and arm64, including every backend group and shard, agent and browser suites, frontend, repository scripts, filesystems and upgrades. Architecture-independent checks need no duplication. Review hooks and standalone lifecycle interruption checks remain local.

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

- **WHEN** a configured required job, including either installed Desktop E2E, has no successful result for the commit
- **THEN** version selection and publication remain blocked

## ADDED Requirements

### Requirement: Check the Windows installer before release

After the Ubuntu build and Debian Desktop test pass, release CI MUST use one installer from that job to install Desktop, remove it and reinstall it on a disposable Namespace Windows x64 runner. The Windows job MUST verify workspace recovery and database restore. An empty, excluded or mismatched run MUST fail.

#### Scenario: The build or Debian test fails

- **WHEN** the Ubuntu job fails or is skipped
- **THEN** the Windows job does not run and release remains blocked

#### Scenario: Supplied installer is stale

- **WHEN** the Windows installer was built from a different commit than the one CI is checking
- **THEN** the Windows check fails without substituting a new build and release stays blocked
