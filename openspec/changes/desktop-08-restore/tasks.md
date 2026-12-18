# Tasks

## 1. Finish Databasus recovery on reopen

- [ ] 1.1 Extend TestDesktopProfile through Apply, exit and reopen before checking port protection and manifest cleanup. Check one publication, matching key, restored workspace and rejected old session. Persist drain failure before cleanup even when Quit wins. Verify release and bundle digest only before switching. Test mismatches, compatible reopen and interrupted completion. Preserve Docker coverage. Run `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'`.
- [ ] 1.2 Handle the drained recovery exit in Electron. Verify launcher behavior with `pnpm --dir desktop test:backend` and the notice, reopening and restored sign-in with a real archive in `pnpm --dir desktop test:window`. Document restart behavior in docs/architecture.md. Check `mise run lint`.
