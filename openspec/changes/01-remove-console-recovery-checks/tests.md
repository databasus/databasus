# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Binary dispatch and console tests | TestBinary, TestRun, TestStartupRecoveryRefusal, TestDesktopProfile | Shared initialization can change command errors, isolation, migration order or startup recovery |
| Application lifecycle and architecture guidance | TestServerLifecycle, TestRunConsoleCommand | Removing the console entry point must preserve account effects, audit and server setup |
| Recovery module and mixed publisher tests | TestInterruptedPublication, TestPublishedState, TestStartupRecovery | Server restart still needs the journal and must reject a mismatched key |

Keep the running-server password reset, all account operations and the Desktop profile and restart journeys. Inspect the diff for deletion of all `CheckConsoleStartup` references and the nine console-only cases. Keep server assertions for confirmed and unconfirmed imports, key identity, cleanup and single publication. Remove the console refusal from the Desktop journey without removing the simulated crash.

## Not selected

No overlap test remains. Operators own that sequencing. The other Desktop journeys exercise tools, health, telemetry or server launch outside console startup. Engine versions, HTTP handlers, Electron and mounted-file import mechanics are unchanged. Existing startup tests exercise the shared boundary.

## Selection

```tests
backend ./cmd/databasus -run '^(TestBinary|TestRun|TestStartupRecoveryRefusal)$'
backend ./cmd/databasus -run '^TestDesktopProfile$/^(resumes_only_a_confirmed_recovery|isolates_the_default_and_explicit_profiles_across_restarts_and_console_commands|refuses_a_failed_profile_connection)$'
backend ./internal/app -run '^Test(ServerLifecycle|RunConsoleCommand)$'
backend ./internal/modules/instancebackups/internal/recovery -run '^Test(InterruptedPublication|PublishedState|StartupRecovery)$'
```
