# Tasks

## 1. Bind the backend to the launcher

- [ ] 1.1 Extend TestDesktopProfile using the existing installed backend fixture. Verify standalone refusal before connection, readiness on the chosen listener, safe client/bind errors and bounded exit after channel loss. Check the existing TestServe drain scenario with live work.
- [ ] 1.2 Connect the Go server and Electron child adapter. Keep managed startup cancellation and profile locking through shutdown, reusing client probes. Define Managed Desktop backend and Desktop backend readiness in docs/glossary.md, distinguishing startup from ongoing health. Update backend/README.md and docs/architecture.md. Verify `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'`, `pnpm --dir desktop test:backend`, `pnpm --dir desktop lint` and `mise run backend:lint`.
