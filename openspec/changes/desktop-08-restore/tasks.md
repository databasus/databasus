# Tasks

## 1. Finish Databasus recovery on reopen

- [ ] 1.1 Extend the existing Desktop recovery integration test through Apply, exit and reopen. Reopen before checking port protection and manifest cleanup in the two existing Desktop Apply scenarios. Check one publication, matching key, restored workspace and rejected old session. Record failed drains even on concurrent Quit. Verify exact release and schema before a pending switch and preserve the journal on mismatch. Extend TestInterruptedPublication with incompatible and matching reopen attempts. Preserve Docker coverage. Run `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'`.
- [ ] 1.2 Handle the drained recovery exit in Electron. Extend `pnpm --dir desktop test:window` to confirm the notice, reopening and restored sign-in with a real archive. Document restart behavior in desktop/README.md and docs/architecture.md. Check `mise run lint`.
