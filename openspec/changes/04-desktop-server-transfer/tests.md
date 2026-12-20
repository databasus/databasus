# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Desktop transfer and archive selection | TestDesktopToServer, TestDesktopProfile | A premature archive can omit the S3 copy or select the wrong storage |
| Shared PostgreSQL and workspace fixtures | TestDesktopProfile, TestDockerDumpEnvironment | The shared fixture serves PostgreSQL 17 and the PostgreSQL 18 TLS case. New rows, schema assertions or storage setup can break existing callers |

1. Before creating any storage, set manual mode with no selected destinations. Create only the S3 storage in a unique workspace using a private MinIO test bucket. Seed multiple distinct PostgreSQL 17 rows with a primary key. Capture column definitions, constraints, count and a checksum of the complete rows in key order.
2. Require a completed encrypted logical backup with a successful S3 copy. Only then select the bucket through `waitForDesktopBackup`. Require the first completed archive to have a successful copy on that storage and download it. Keep the master key separately.
3. Stop Desktop and make its test profile unavailable. Confirm both installations use the same release including patch. Import on a clean server and sign in with the original account. Retain the workspace and Desktop-to-server type checks before and after authentication.
4. Verify the recovered storage ID, bucket, endpoint and region plus the logical backup ID and copy. Restore using saved credentials into an empty database. Require completion and compare the schema, count and ordered checksum.

## Not selected

The transfer uses PostgreSQL 17. TestDesktopProfile also covers PostgreSQL 18 through the shared TLS fixture. Select all users of the shared workspace setup, including remote reader and port protection. The remaining Desktop journeys, other PostgreSQL versions, provider-specific checks and packaged Electron do not use the affected fixtures. Use existing MinIO support without changing shared storage drivers.

## Selection

```tests
backend ./cmd/databasus -run '^Test(DesktopToServer|DockerDumpEnvironment)$'
backend ./cmd/databasus -run '^TestDesktopProfile$/^(restores_every_logical_engine_with_packaged_clients|resumes_only_a_confirmed_recovery|sends_the_remote_reader|protects_the_profile_port_after_recovery)$'
```
