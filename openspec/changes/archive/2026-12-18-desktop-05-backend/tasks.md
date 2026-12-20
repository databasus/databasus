# Tasks

## 1. Bind the backend to the launcher

- [x] 1.1 Require managed Desktop server startup, propagate cancellation, report readiness or safe failures and reuse client probes and shutdown. Check launcher refusal in checkDesktopLauncher and client diagnostics in checkStartupClients. Track probes per bundle and command in checkDesktopHealth on Linux and Windows. Run `go -C backend test ./cmd/databasus -run '^(TestBinary|TestDesktopProfile)$'` and `go -C backend test ./internal/app -run '^(TestServe|TestHealthClientTools)$'`.
- [x] 1.2 Connect the Electron child adapter with bounded waits and the inherited Linux profile lock. Add and run `pnpm --dir desktop test:backend` for readiness, port conflict, startup timeout and both shutdown paths. Verify backend exit before PostgreSQL stops on orderly shutdown and profile exclusion after launcher death.
- [x] 1.3 Define Managed Desktop backend and Desktop backend readiness in docs/glossary.md. Distinguish readiness from ongoing health. Document launcher-only startup and shutdown in backend/README.md and docs/architecture.md. Run `mise run lint`.

## Verification

Both Go commands in 1.1 passed on Linux x64. The final `mise run test-change desktop-05-backend` passed all 158 tests, including those cases. All three `pnpm --dir desktop test:backend` scenarios and `mise run lint` passed. The backend cross-compiled for Windows x64 and Linux ARM64. Runtime checks covered Linux x64 only.
