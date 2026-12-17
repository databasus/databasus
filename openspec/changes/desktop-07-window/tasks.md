# Tasks

## 1. Open the existing workspace

- [ ] 1.1 Replace the package fixture entry for real builds with the launcher and sandboxed window. Wire service startup, ordered shutdown and tray actions first. Add `pnpm --dir desktop build linux x64` and `pnpm --dir desktop test:window`. Verify registration, key download, tray hide, repeat launch and signed-in reopen after changing the port in one packaged journey.
- [ ] 1.2 Complete diagnostics, session isolation and external link restrictions. Extend that journey with a real foreign listener, service exit and Quit. Document Electron ownership of the window and service lifetime, isolation and stable origin in docs/architecture.md. Explain how browser storage survives a port change while Go still authenticates the session. Document development and offline launch, opt-out, package markers and separate Desktop checks in desktop/README.md and docs/testing.md. Verify with `pnpm --dir desktop test:window` and `mise run lint`.
