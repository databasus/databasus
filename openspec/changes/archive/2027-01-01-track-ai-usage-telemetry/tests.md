# Test plan

## Impact

| Changed | Tests it can break | What to check |
|---|---|---|
| Installation and upgrade | `TestNew` | Check installation alone on a fresh marked server and issuance alone on an older schema with a token. Reopen each database without the marker and check the same flags. |
| Daily report | `TestTelemetry` | Reuse the empty report to check all four explicit false values. In the disabled case, issue a token and check that no row or report appears. |
| Personal token, REST and MCP | `TestTelemetry/reports_token_usage`, `TestRemoteMCP` | Issue a token, make an unmarked request and submit an invalid MCP write. Only issuance counts. Call `api_read` and check that only the MCP flag changes. Delete the token with a marked REST call and check that the next report retains all three facts. |
| CLI and Desktop settings | `TestRunConsoleCommand`, `TestDesktopSettings` | Add one issuance assertion to the existing token case and check the console opt-out in the existing settings table. |
| Agent guides | `TestRouter` | Check the served skill. Website lint and build run once in task 2.3. |
| Startup recovery | `TestStartupRecovery`, `TestStartupRecoveryRefusesUserState` | The automatic row must allow recovery while user data still blocks it. |

## Not selected

- Full upgrade and recovery suites disable telemetry. The startup tests exercise the new data directly.
- Browser, packaging, engine and verification suites: the change uses shared backend paths and leaves those clients and jobs unchanged.
- No extra fixtures for settings transitions, interrupted startup, storage failures or combinations of credentials and headers. The plan covers ordinary use and disabled collection.

## Selection

```tests
backend ./internal/app -run ^(TestNew|TestRouter|TestRemoteMCP)$
backend ./internal/app -run ^TestRunConsoleCommand$/^issues_a_personal_token
backend ./internal/app/apptest -run ^TestTelemetry$/^(reports_empty_arrays|sends_nothing|delivers_anonymous|reports_token_usage)
backend ./internal/lib/config -run ^TestDesktopSettings$
backend ./internal/modules/instancebackups/internal/recovery -run ^(TestStartupRecovery|TestStartupRecoveryRefusesUserState)$
```
