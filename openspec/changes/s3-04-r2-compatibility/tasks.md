# Tasks

## 1. Verify the R2 account boundary

- [ ] 1.1 Reproduce both failures with a local TLS endpoint and the real S3 client. Exercise short and multipart files, cancellation and nested keys. Confirm the new regression fails with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Centralize Garage, Neon and R2 evidence rules using the full endpoint from 03. Share versioning decisions across probes and cleanup. Check per-write ownership separately. Use `auto` only for an omitted verified R2 region. Assert signature scope, no R2 location request, explicit region preservation and ordinary S3 discovery. Assert zero object DELETE requests for both R2 keys after successful readback of both uploads and on replacement, cancellation, second upload failure or verification failure. Count scoped multipart aborts separately. Test disabled TLS verification, wrong hosts, non-root paths, nondefault ports, changing evidence, 403, bad XML and protected uploads. Check each issued ID before key readback. Deny the second version read and forbid fallback. Reject a different InvalidArgument parameter or 501 code without key reads, ordinary deletes or proof of absence. Preserve the Garage and Neon boundaries. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.

## 2. Check both entry points

- [ ] 2.1 Cover saved and draft probes and worker completion, including failure on a replacement and mandatory version scans. Document the evidence boundary in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.
