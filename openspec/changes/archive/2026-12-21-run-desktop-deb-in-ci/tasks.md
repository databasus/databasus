# Tasks

## 1. Run locally and in CI

- [x] 1.1 Register the opt-in group. Check platform selection with `go -C backend test ./internal/lib/testplatform` and runner behavior with `mise run test-group scripts`.
- [x] 1.2 Run `mise run test-group desktop-e2e-debian-12` with parts 01 and 02. Check cleanup on success, failure and interruption.
- [x] 1.3 Require the result before release. Check the workflow with `mise run lint-workflows` and reproduce the CI run as described in tests.md.
