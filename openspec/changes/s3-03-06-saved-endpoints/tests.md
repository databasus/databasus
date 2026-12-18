# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved credentials | Upgrade suite | Create a reachable MinIO storage under the previous image. Verify the upgraded saved connection with the current probe revision and original credentials. Compare the nonempty encrypted S3 access key, secret key and SFTP private key byte for byte by storage ID before and after upgrade. Report only field names on mismatch. Keep values out of logs, assertion output and snapshots. Preserve existing snapshot checks. |

## Not selected

- Draft-specific checks run in 03.05. API validation tests run in 03.04. No engine behavior changes.

## Selection

```tests
suite upgrade
```
