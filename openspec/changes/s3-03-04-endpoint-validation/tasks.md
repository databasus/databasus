# Tasks

## 1. Validate S3 addresses

- [ ] 1.1 Document endpoint syntax, HTTP and HTTPS, AWS discovery, region constraints, combined field errors and saved probe outcomes in backend/api/openapi.yaml. Run `mise run generate-api` and `mise run backend:lint`.
- [ ] 1.2 Share validation across settings and client construction. Extend the tests in tests.md and document upgrade precautions in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run '^Test(S3.*|StorageFileCleanup.+|TestStorageProtection|UpdateStorageSecrets)$'`, `go -C backend test -count=1 ./internal/modules/storages -run '^TestStorageFileCleanup$/^keeps_retrying_beyond_five_failures'`, `go -C backend test -count=1 ./internal/modules/storages -run '^Test(TestStorage|TestStorageSettings|ChangeResourceAddress|StorageSecretsLifecycle|CreateStorage|CreateInvalidStorage)$/(?i)s3'` and `mise run backend:lint`.
