# Tasks

## 1. Verify both writes

- [ ] 1.1 Extend the existing probe and TLS gateway scenarios with missing and unsupported IDs on R2 and an unrelated host. Reproduce the readback failures with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Verify each eligible read by key. Require matching response ID, bytes and owner before exact removal. Cover ignored version parameters with identical replacements. Check ownership, replacement, cancellation, partial failure, denial, known history and Object Lock with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run TestTestConnection`.

## 2. Verify backup cleanup independently

- [ ] 2.1 Default the R2 region and verify the paired errors leave cleanup pending. Preserve Garage and Neon rules. Run the boundary, signing, transfer and recovery cases in tests.md with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 2.2 Cover saved and draft checks alongside worker decisions. Document both boundaries in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.
