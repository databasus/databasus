# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Launcher fixture and signup journey | test:backend | A prepared database would hide a failed first launch |
| Server lifecycle and startup guidance | TestDesktopProfile, TestDesktopToServer, TestBinary, TestServeUntilStopped, TestStartupRecoveryRefusal, TestServerLifecycle | Desktop and Docker share startup ordering, recovery and cancellation |
| PostgreSQL maintenance | TestInternalDatabase, test:backend | Creation must target the selected cluster and preserve existing databases |

Run `pnpm --dir desktop test:backend` separately on Linux x64 with the bundled PostgreSQL 17 tools. Reuse both shutdown variants in desktop/backend.test.js.

- Start one with a fresh profile. For the other, start PostgreSQL, publish settings, create only `databasus_other` and stop before launching the backend. Both launches must reach readiness and accept signup without a precreated `databasus`.
- Keep the existing shutdown, launcher death, account persistence, bind conflict and stalled connection checks.

In `TestDesktopProfile`, use `restartWithOptOut` for readiness, sign-in with the saved account and unchanged master key bytes on reopen. Keep the accepted and unconfirmed recovery cases. In `checkDesktopConnection`, assert that each failed connection's captured output contains no `desktop: ready` report. Retain the exit, diagnostic, fallback and credential checks.

## Not selected

No changes to user database engines, migration logic, key storage, UI or Docker scripts. The launcher test has no test plan selector.

## Selection

```tests
backend ./cmd/databasus -run '^(TestDesktopProfile|TestDesktopToServer|TestBinary|TestServeUntilStopped|TestStartupRecoveryRefusal)$'
backend ./internal/app -run '^TestServerLifecycle$'
backend ./internal/engines/postgresql/internaldb -run '^TestInternalDatabase$'
```
