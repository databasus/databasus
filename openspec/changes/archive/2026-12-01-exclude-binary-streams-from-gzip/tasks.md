# Tasks

## 1. Reproduce the corruption

- [x] 1.1 Add `TestVerificationBackupStream` to the verification module's agent API tests in `backend/internal/modules/verification`, with a scenario where an unencrypted backup's stored file is replaced through `DamageLocalBackup` with bytes that start with `0x1f 0x8b` and are larger than one copy buffer. The scenario reads the backup stream with an explicit `Accept-Encoding: gzip` and asserts no `Content-Encoding` and a body equal to the stored file. Verify that `go -C backend test -count=1 -run 'TestVerificationBackupStream$' ./internal/modules/verification/` fails on the unfixed code because the body differs from the file.
- [x] 1.2 Extend the success scenarios of `TestDownloadInstanceBackup` and `TestCreateMasterKeyExport` in `backend/internal/modules/instancebackups` to send `Accept-Encoding: gzip` and assert no `Content-Encoding` with unchanged bytes. Verify that `go -C backend test -count=1 -run 'TestDownloadInstanceBackup|TestCreateMasterKeyExport' ./internal/modules/instancebackups/` fails on the unfixed code because both responses arrive gzipped.

## 2. Derive the exclusions from the contracts

- [x] 2.1 Add `GetBinaryOperationPathRegexs(contract []byte) ([]string, error)` to `backend/internal/lib/httpserver`; it loads a contract and returns an anchored path regex for every operation with a binary `2xx` media type, built from the single server URL and the path template. It rejects a contract without exactly one server URL. Add `TestGetBinaryOperationPathRegexs` in `binary_operation_paths_test.go` with an inline contract: paths with a binary `application/zip` or mixed binary success response are listed with parameters as `[^/]+`; JSON, `+json`, `text/*` and `204`-only operations are not, and a binary error response does not count; a contract without exactly one server URL is rejected. `TestCompress` keeps covering how excluded paths, query strings included, bypass gzip. Verify with `go -C backend test -count=1 -run 'TestGetBinaryOperationPathRegexs|TestCompress' ./internal/lib/httpserver/`.
- [x] 2.2 In `backend/internal/app`, compute the merged exclusions of `contract.OpenAPI` and `contract.Agent` once per process in `loadCompressionExcludedPathRegexs`, pass them to `httpserver.Compress`, return the error from `newRouter`, update `TestNewRouter` for that signature, and delete the hand-written list from `server.go`. Verify with `go -C backend test -count=1 -run 'TestNewRouter|TestRouter|TestServe' ./internal/app/`. Also verify that the scenarios from 1.1 and 1.2 now pass with the commands from those tasks, and that the existing binary download tests still pass: `go -C backend test -count=1 -run 'TestDownloadLogicalBackup$' ./internal/modules/backups/`, `go -C backend test -count=1 -run TestDownloadPhysicalRestoreSet ./internal/modules/backups/physicalapitests/restoring/` and `go -C backend test -count=1 -run TestSystemAgentDownload ./internal/app/apptest/`.
- [x] 2.3 Add `TestGetRecoveryScript` to `backend/internal/modules/backups/physicalapitests/restoring` with a scenario that requests the physical recovery script with `Accept-Encoding: gzip` and asserts `Content-Encoding: gzip`, `Vary: Accept-Encoding` and a body that decompresses to the script. Verify with `go -C backend test -count=1 -run TestGetRecoveryScript ./internal/modules/backups/physicalapitests/restoring/`.

## 3. Contract descriptions

- [x] 3.1 Add to the descriptions of `streamVerificationBackup` in `backend/api/agent.yaml` and of `downloadInstanceBackup` and `downloadMasterKey` in `backend/api/openapi.yaml` that the operation streams without HTTP gzip even when the client accepts gzip. Run `mise run generate-api` and verify with `mise run backend:lint` and `pnpm --dir frontend typecheck`.

## 4. Checks

- [x] 4.1 Run `mise run backend:format` and `mise run backend:lint` and verify that both finish without changes or errors.
