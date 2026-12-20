# Tasks

## 1. AWS policy evidence

- [x] 1.1 Reproduce the AWS failures, then recognize unset policies before the missing-version fallback. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages -run 'TestCheckDeletion|TestDeleteFile|TestStorageFileCleanupProtection|TestSaveFileCompliance'` and the [AWS check](tests.md#development-verification).

## 2. Concurrent Neon uploads

- [x] 2.1 Reproduce the overlap in the TLS fixture. Replace the foreign-upload rejection case and allow neighbors only on verified Neon multipart pages without a prefix. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages -run 'TestCheckDeletion|TestDeleteFile|TestStorageFileCleanup(Uploads|Listing|MalformedListing)'`, the [Neon check](tests.md#development-verification) and `mise run backend:lint`.
