# Tasks

## 1. Installation and daily reporting

- [x] 1.1 Create `telemetry` with a schema-only migration. When enabled, initialize one row using `appliedMigrations`. Check `DATABASUS_INSTALLATION_SOURCE=ai` on fresh servers and ask `users` about existing tokens only on the introducing upgrade. Verify those two starts in `TestNew`.
- [x] 1.2 Treat `public.telemetry` as automatic state in startup recovery. Include the row in the existing initialized target in `TestStartupRecovery` and keep `TestStartupRecoveryRefusesUserState` passing.
- [x] 1.3 Send all four booleans in the daily report. Update the field allowlist and extend the empty and disabled cases in `TestTelemetry` to check false values and disabled collection.

## 2. Token issuance and use

- [x] 2.1 Record issuance after commit in the shared API and CLI path. Reuse the Desktop opt-out check without console warnings. Check the flag in the token case of `TestRunConsoleCommand` and the console setting in `TestDesktopSettings`.
- [x] 2.2 Record marked REST authentication before authorization and successful MCP `api_read` or `api_write` results independently. Verify both channels in one `TestTelemetry` scenario. Run `mise run backend:lint`.
- [x] 2.3 Add the Compose marker and direct REST header to both `SKILL.MD` guides and their examples. Check the served guide with `TestRouter` and run `pnpm --dir website lint` and `pnpm --dir website build` once.
