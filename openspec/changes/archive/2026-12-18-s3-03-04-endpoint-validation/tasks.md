# Tasks

## 1. Validate S3 addresses

- [x] 1.1 Document endpoint syntax, HTTP and HTTPS, AWS discovery, region constraints, combined field errors and saved probe outcomes in backend/api/openapi.yaml. Run `mise run generate-api` and `mise run backend:lint`.
- [x] 1.2 Share validation across settings and client construction. Extend the tests in tests.md and document upgrade precautions in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run '^Test(S3.*|StorageFileCleanup.+|TestStorageProtection|UpdateStorageSecrets)$'`, `go -C backend test -count=1 ./internal/modules/storages -run '^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures'`, `go -C backend test -count=1 ./internal/modules/storages -run '^Test(TestStorage|TestStorageSettings|ChangeResourceAddress|StorageSecretsLifecycle|CreateStorage|CreateInvalidStorage)$/(?i)s3'` and `mise run backend:lint`.

## Verification on Linux amd64

- `mise run generate-api` regenerated the Go and TypeScript clients successfully.
- `mise run backend:format` completed and `mise run backend:lint` reported zero issues.
- All four Go test commands in task 1.2 passed individually.
- `mise run test-change s3-03-04-endpoint-validation` passed all 362 tests across the four selectors in tests.md.
