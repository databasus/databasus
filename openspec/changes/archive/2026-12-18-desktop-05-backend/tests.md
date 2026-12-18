# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed child, pipe, command dispatch and launcher documentation and glossary | TestDesktopProfile, command tests and test:backend | Wrong invocation or bind handling can admit another listener |
| Composition, readiness and drain | TestServe, environment, shutdown and telemetry tests | Startup and accepted work share a lifetime |
| Database connection and launcher mode | TestOpen, TestDesktopSettings and test:backend | Initial ping must respect cancellation and console selection must stay independent |
| Probe diagnostics | clienttools and app checks | Health must reuse client results |

On Linux x64 build the tools with `python3 scripts/desktop_tools.py`. Run `pnpm --dir desktop test:backend` separately with the real child and a disposable cluster with the databasus database already created. Confirm readiness for the selected address. On orderly reopen, verify the account with `--list-admins` and make the log unwritable. Occupy the port after selection and require a safe bind error, no readiness and zero connections to the competing listener. Stall startup at an external dependency. Check the launcher deadline, channel closure, bounded child exit without readiness and profile reacquisition.

Hold an accepted request and use a separate launcher process. Measure both exit deadlines from the shutdown request or launcher death, including time spent draining. The test runner must hold no lock descriptor.

- Request orderly shutdown. Confirm the backend stops accepting work while PostgreSQL remains available. Release the request and verify its outcome commits before backend exit, followed by PostgreSQL shutdown. Check persistence after reopening.
- Kill the launcher and confirm its exit. Require a second launch to fail on the profile lock during drain. Release the request, verify its persisted outcome and bounded child exit, then reacquire the profile.

In checkDesktopLauncher, omit mode and pipe separately with intact clients. Require launcher guidance and zero connections. In checkStartupClients, run existing Desktop failures under managed launch and check the exact stage and tool on marked launcher messages on stderr for missing or broken clients. Keep console logs on stdout.

In checkDesktopHealth, retain orderly closure. Have the Linux wrapper and Windows stub record the executable path relative to the tools root in each version marker. At readiness require exactly one record per required executable from bundles.GetRequirements, including each major version. Verify unchanged counts after each of two health reads.

## Not selected

TestNativeClient runs only on Windows and is not exercised on Linux. No changes to client versions or engine SQL. Go fixtures cover command handling and Docker behavior. The child integration check runs separately.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/app -run '^(TestServe|TestNew|TestLoadEnvironment|TestCheckClientTools|TestHealthClientTools|TestInstanceHealth|TestProbeStorage|TestWalStreamTimings|TestDesktopTelemetry|TestTelemetryShutdown|TestInstallationType|TestInstallationTypeContract)$'
backend ./internal/engines/clienttools -run '^(TestCheck|TestGetHealthError|TestNativeClient|TestShippedBundles|TestClientRequirements)$'
backend ./internal/lib/config -run '^TestDesktopSettings$'
backend ./internal/lib/database -run '^TestOpen$'
backend ./internal/lib/shutdown
```
