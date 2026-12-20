# Tasks

## 1. Safe S3 responses

- [x] 1.1 Simplify inspection error handling and isolate the Smithy hook as described in the [design](design.md#decisions). Exercise contradictory inspection evidence, wrong response types and partial batch failures. Preserve protection and pending cleanup with `go -C backend test ./internal/modules/storages/internal/providers/s3 -run 'TestDeleteFile|TestCheckDeletion'`.
- [x] 1.2 Cover returned errors, provider logs and persisted copy failures. Preserve retry and protection classification in the shared AWS client. Run `go -C backend test ./internal/modules/storages/internal/providers/s3`, `go -C backend test ./internal/modules/backups -run '^TestLogicalBackupCopyErrorRedaction$'` and `mise run backend:lint`.
