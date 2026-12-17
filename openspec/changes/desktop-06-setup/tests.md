# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| First-launch mode, settings, console refusal, glossary and guides | TestDesktopProfile, TestDesktopSettings, test:backend | The launch mode controls permission to initialize |
| Maintenance connection, migration history and startup order | internal database, lifecycle, TestInstallationType and initialization integration tests | Reopening must preserve data and resume accepted recovery first |
| Key access | privatefiles and crypto tests | The key must survive missing or redirected storage |

Extend `pnpm --dir desktop test:backend` to initialize through the launcher and compare rows, master key and ports on reopen. Restore the unfinished marker and leave a temporary credential. Both --list-admins and relaunch must refuse without database contact, preserve the profile and explain keeping it and starting fresh. Only launcher cleanup removes the temporary credential.

In TestDesktopProfile, supply a journal with an unfinished operation during first setup and require refusal with no creation or journal changes. Reopen an established profile with a pending migration. Remove the master key, then substitute a linked one. For each refusal compare recorded versions, affected schema and surviving key bytes without displaying secrets. Restore the key and remove migration history alone. Require refusal without reinitializing the database or replacing the key.

## Not selected

Use only the internal PostgreSQL 17 fixture. No user database or UI changes. The launcher integration runs separately.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/lib/config -run '^TestDesktopSettings$'
backend ./internal/app -run '^(TestNew|TestServe|TestLoadEnvironment|TestServerLifecycle|TestProbeStorage|TestWalStreamTimings|TestDesktopTelemetry|TestInstallationType)$'
backend ./internal/engines/postgresql/internaldb
backend ./internal/lib/database -run '^(TestOpen|TestReadRecordedMigrationVersions|TestMigrate)$'
backend ./internal/lib/crypto
backend ./internal/lib/privatefiles
```
