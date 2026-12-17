# Tasks

## 1. Exercise Garage

- [ ] 1.1 Pin the image in the catalog. Compare both recorded digests to the linux/amd64 and linux/arm64 entries from `docker buildx imagetools inspect --raw dxflrs/garage:v2.6.0`. Check `mise run verify-deps` separately for catalog validity.
- [ ] 1.2 Start an isolated Garage server in the test harness. Run TestGarageObjectStorage locally on the host architecture, report any untested native architecture and reuse the shared file cycle, check scoped teardown on failure and document the mandatory test in docs/testing.md. Verify with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -p=1 -parallel=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'`, `mise run verify-deps` and `mise run backend:lint`.
