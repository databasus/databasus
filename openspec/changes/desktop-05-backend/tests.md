# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed child, pipe, command dispatch and launcher documentation and glossary | TestDesktopProfile, command tests and test:backend | Wrong invocation or bind handling can admit another listener |
| Composition, readiness and drain | TestServe, environment, shutdown and telemetry tests | Startup and accepted work share a lifetime |
| Probe diagnostics | clienttools and app checks | Health must reuse client results |

Run `pnpm --dir desktop test:backend` against the real installed child and the disposable cluster. A listener occupying the HTTP port must receive zero connections. Expect a bind error and no readiness. Hold startup at an external dependency, check the launcher deadline and require bounded exit on channel closure before readiness.

In the same fixture check standalone refusal, a missing client and two health reads with one version probe per required command observed at the process boundary. Lose the channel while a real request is draining. Require a competing launch to fail while held, then verify the persisted outcome, bounded backend exit and successful profile acquisition.

## Not selected

No changes to client versions or engine SQL. Go fixtures cover command handling and Docker behavior. The child integration check runs separately.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/app -run '^(TestServe|TestLoadEnvironment|TestCheckClientTools|TestHealthClientTools|TestInstanceHealth|TestProbeStorage|TestWalStreamTimings|TestDesktopTelemetry|TestTelemetryShutdown|TestInstallationType|TestInstallationTypeContract)$'
backend ./internal/engines/clienttools -run '^(TestCheck|TestGetHealthError)$'
backend ./internal/lib/shutdown
```
