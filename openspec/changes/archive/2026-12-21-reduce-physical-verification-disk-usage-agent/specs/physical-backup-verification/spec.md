# Spec Delta

## ADDED Requirements

### Requirement: The agent uses staged recovery for physical verification

The agent SHALL declare staged cleanup alongside physical support and stream each physical download into a fresh measured workspace. It SHALL preserve the existing idle timeout, cancellation and five-attempt download limit. It SHALL start recovery only after a complete transfer. Local staging, checksum I/O and cleanup failures SHALL remain retryable agent failures. Disk exhaustion SHALL retain the assigned disk limit diagnostic.

#### Scenario: Automatic verification of an encrypted chain

- **WHEN** automatic verification follows a second incremental and more WAL arrives before download
- **THEN** the agent recovers the selected chain through the assigned WAL target and reports its database and page checksum checks

#### Scenario: Stream ends before its checksum list

- **WHEN** the stream stops after delivering a file but before the final checksum list
- **THEN** the agent treats the download as interrupted and retries from a clean directory
- **AND** only files from the successful download enter recovery, even when the new set has fewer incrementals
- **AND** a successful local retry leaves the verification's attempt count unchanged

#### Scenario: Recovery fails after the archives were released

- **WHEN** recovery reaches its disk limit after assembly
- **THEN** the agent reports a retryable disk failure and discards the container
- **AND** the original artifacts remain available for another download subject to normal retention

#### Scenario: The agent cannot read a staged file

- **WHEN** a local I/O error prevents generation or comparison of transfer checksums
- **THEN** the agent reports a retryable failure without a backup exit code or server startup
