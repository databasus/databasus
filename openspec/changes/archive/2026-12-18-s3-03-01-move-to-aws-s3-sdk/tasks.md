# Tasks

## 1. Preserve existing storage behavior

- [x] 1.1 Pin legacy layouts, missing versus unreadable manifests, credential isolation, batch deletion outcomes and checkpoint fingerprints in existing provider journeys before replacement. Run `go -C backend test ./internal/modules/storages/internal/providers/s3`.
- [x] 1.2 Review dependency dates and security notices, update the Go manifests and switch client creation, region discovery, transfers, probes, inspection and cleanup together. Remove the minio-go workarounds in the [replacement table](design.md#replacement-boundaries). Test rejection of base paths before dispatch and refusal to follow redirects to a second server. Verify the single manifest GET or record why HEAD remains necessary. Record `mise run verify-deps` and `go -C backend mod verify` results alongside the dependency review. Run `go -C backend test ./internal/modules/storages/internal/providers/s3`.
- [x] 1.3 Adapt protocol fixtures and cross-client reads. Run `go -C backend test ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage'` and `go -C backend test ./internal/modules/storages/internal/providers -run '^TestFileOperations$/^S3$'`. Confirm `go -C backend list -deps ./cmd/databasus` includes AWS S3 and excludes minio-go. Verify with `mise run backend:lint`.
