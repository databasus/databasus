# Spec Delta

## ADDED Requirements

### Requirement: Garage exercises the ordinary S3 lifecycle in release checks

The required provider suite SHALL check Garage 2.6.0 compatibility exclusively through the shared file cycle on an isolated local Garage server with ordinary S3 settings and no cloud credentials. It SHALL check actual bytes, multipart completion, interrupted uploads and absence after cleanup before fixture teardown.

#### Scenario: An unversioned Garage bucket holds a backup

- **WHEN** the connection check, small file, multipart file and cancellation run on Garage
- **THEN** both files read back intact and no backup objects or uploads survive cleanup
- **AND** test teardown removes any isolated connection probes and the disposable server even after failure

#### Scenario: The real Garage check cannot complete

- **WHEN** Garage cannot start or backup deletion reports an error even though a subsequent listing is empty
- **THEN** the required check fails even if every simulated S3 failure scenario passes
