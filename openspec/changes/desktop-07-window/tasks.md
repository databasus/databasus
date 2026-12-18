# Tasks

## 1. Open the existing workspace

- [ ] 1.1 Replace the package entry stub with the launcher, sandboxed window and tray. Start and stop services in order. Forward the package marker only in installed builds. Build with `mise run desktop:build`. Add and run `pnpm --dir desktop test:window` to verify read-only startup, tray actions, repeat launch and signed-in workspace recovery after a port change.
- [ ] 1.2 Isolate the session, restrict external links and show safe errors with the log path when available. Check isolation, service failure and Quit in `pnpm --dir desktop test:window`. Document service lifetime, isolation, stable origin and backend authentication in docs/architecture.md. Cover development launch, telemetry opt-out, package markers and separate Desktop checks in docs/testing.md. Run `mise run lint`.
