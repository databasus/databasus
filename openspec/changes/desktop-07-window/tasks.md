# Tasks

## 1. Open the existing workspace

- [ ] 1.1 Replace the package fixture entry for real builds with the launcher and sandboxed window. Wire service startup, ordered shutdown and tray actions first. Build with `mise run desktop:build` and add `pnpm --dir desktop test:window`. Verify registration, key download, tray hide, repeat launch and signed-in reopen after changing the port in one packaged journey.
- [ ] 1.2 Show safe errors with the log path when available. Isolate the session and restrict external links. Check package marker forwarding, a real foreign listener, service exit and Quit in `pnpm --dir desktop test:window`. Document window and service lifetime, isolation and how a stable origin preserves storage across port changes while Go authenticates sessions in docs/architecture.md. Cover development and offline launch, opt-out, package markers and separate Desktop checks in docs/testing.md. Run `mise run lint`.
