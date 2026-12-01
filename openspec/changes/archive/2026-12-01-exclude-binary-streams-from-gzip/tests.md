# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Compression middleware and the new derivation of excluded paths in `internal/lib/httpserver` | `TestGetBinaryOperationPathRegexs`, `TestCompress` and the rest of the `internal/lib/httpserver` package | the derivation is new, the middleware now takes its paths, and the package's other tests share its contract loading |
| Router wiring in `internal/app`: exclusions loaded once per process, `newRouter` returns an error, the hand-written list is deleted | `TestNewRouter`, `TestRouter` and `TestServe` in `internal/app`; `TestSystemAgentDownload` in `internal/app/apptest`, which also checks that the neighboring version JSON stays compressed; every test that builds the application | `TestNewRouter` calls `newRouter` directly and changes with its signature, and the other two build the router through the same wiring; a broken contract or derivation fails every application start; the agent binary must stay uncompressed with its exact length, and its JSON neighbor must stay compressed |
| Exclusion of the logical backup file | `TestDownloadLogicalBackup` in `internal/modules/backups` | its path now comes from the contract instead of the list; the test checks no gzip, exact length and a neighboring JSON operation |
| Exclusion of the physical restore set | `TestDownloadPhysicalRestoreSet` in `internal/modules/backups/physicalapitests/restoring` | its `application/x-tar` type must count as binary |
| Verification backup stream | `TestVerificationBackupStream` and `TestVerificationBackupStreamFailure` in `internal/modules/verification` | the new regression scenario, and the failure answer of the same operation, which must stay a `Problem` |
| Databasus backup and master key downloads | `TestDownloadInstanceBackup` and `TestCreateMasterKeyExport` in `internal/modules/instancebackups` | both become uncompressed, and the success scenarios assert it |
| The physical recovery script, a `text/x-shellscript` contract operation | `TestGetRecoveryScript` in `internal/modules/backups/physicalapitests/restoring` | a text response must stay compressed under the media type rule |
| The test helper `apptest.WithAcceptEncoding`, which replaces inline request editors | `TestSystemAgentDownload`, `TestDownloadLogicalBackup`, `TestDownloadPhysicalRestoreSet` and the new or extended scenarios above | these tests now set `Accept-Encoding` through the helper; a wrong header would hide or fake compression |
| Contract descriptions in `backend/api/agent.yaml` and `backend/api/openapi.yaml`, regenerated code | the packages above that call the regenerated clients | only description strings change, so no generated signature changes |
| What the verification agent receives from the backup stream | `TestVerifyBackup` in `internal/agent/e2e`, the oldest and the newest PostgreSQL version | the real agent now reads an uncompressed stream instead of a gzipped one and must restore the backup as before |

## Not selected

- The other `TestVerifyBackup` scenarios and the other agent end-to-end tests: the agent's code does not change, and the stream's transfer encoding does not depend on the PostgreSQL version, TimescaleDB or the disk budget.
- The rest of the `verification` and `instancebackups` packages: their JSON operations keep the same compression, which `TestGetBinaryOperationPathRegexs`, `TestCompress` and the neighboring JSON checks cover.
- The other tests that build the application: every selected package builds it the same way, so a startup failure from the derivation fails the selected tests too. The rest of those tests do not depend on which paths are compressed.
- The frontend: the regenerated types change only description comments.
- Backup engines and the backup pipeline: the bytes a stream reads from storage do not change.

## Selection

```tests
backend ./internal/lib/httpserver
backend ./internal/app -run TestNewRouter|TestRouter|TestServe
backend ./internal/app/apptest -run TestSystemAgentDownload
backend ./internal/modules/backups -run TestDownloadLogicalBackup$
backend ./internal/modules/backups/physicalapitests/restoring -run TestDownloadPhysicalRestoreSet|TestGetRecoveryScript
backend ./internal/modules/verification -run TestVerificationBackupStream
backend ./internal/modules/instancebackups -run TestDownloadInstanceBackup|TestCreateMasterKeyExport
backend ./internal/agent/e2e -run TestVerifyBackup/completes_with_an_encrypted_backup_on_postgres_(12|19)$
```
