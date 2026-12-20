# Proposal

## Why

The window must distinguish its own server from an unrelated listener and stop it on exit.

## What Changes

- **BREAKING** Remove standalone Desktop server startup. Require the internal Electron launch mode and a control pipe. Report readiness and stop on channel loss.
- Apply after `desktop-04-postgres`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Launcher-only server startup and shutdown.

## Impact

Change baseline: 27bd7c1c99d6ca78a16112b116bb8123cc2f3fd2

Owned paths:
- backend/README.md
- backend/cmd/databasus/client_startup_test.go
- backend/cmd/databasus/desktop.go
- backend/cmd/databasus/desktop_connection_test.go
- backend/cmd/databasus/desktop_health_test.go
- backend/cmd/databasus/desktop_isolation_test.go
- backend/cmd/databasus/desktop_process_linux_test.go
- backend/cmd/databasus/desktop_process_windows_test.go
- backend/cmd/databasus/desktop_test.go
- backend/cmd/databasus/main.go
- backend/internal/app/client_tools.go
- backend/internal/app/environment.go
- backend/internal/app/server.go
- backend/internal/engines/clienttools/bin_dir.go
- backend/internal/engines/clienttools/checker.go
- backend/internal/lib/config/desktop.go
- backend/internal/lib/database/database.go
- backend/internal/lib/toolstub/testdata/desktop.go
- desktop/backend-cluster.js
- desktop/backend-launcher.js
- desktop/backend.js
- desktop/backend.test.js
- desktop/build.js
- desktop/package.json
- docs/architecture.md
- docs/glossary.md

Go command, application composition, Desktop child process and existing backend fixtures. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Estimated 255 implementation, 105 test and 20 documentation lines. Measured 191 implementation, 299 test and 9 documentation lines. Count all handwritten additions, including replacements, fixtures and guidance. Split before exceeding 500. Deletions give no credit.

Size rationale: Reuse the Go server lifecycle, client probes and installed backend fixture. Linux passes the existing profile lock. The shutdown tests share a held signup and a disposable installation. The separate launcher fixture lets the test kill the parent while observing the child and PostgreSQL independently. The remaining work spans both processes because only the child can confirm its listener and only a real launcher crash can prove that the profile stays locked after the parent exits.

**Out of scope**
- Parent authentication, database creation, a second client checker or changes to Docker startup.
