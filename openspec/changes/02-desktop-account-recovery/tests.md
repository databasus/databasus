# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Go validation and architecture guidance | TestRun, TestSelectCommand, TestBinary | Help, argument priority or normal console execution could change |
| Desktop command validation | TestDesktopProfile isolation and failed connection cases | Direct commands must still select the right profile without UI resources and refuse invalid profile settings without falling back |
| Command dispatch and usage guide | Packaged account and window tests | Arguments can select the wrong profile, expose secrets or activate the window |
| Profile and service ownership checks | Desktop profile, PostgreSQL, backend, window and offline tests | Shared checks can reject the right process, accept another listener or disrupt ordinary launch |

Follow `docs/testing.md` on the current host. On Ubuntu x64 build with `mise run desktop:build`, inspect all targets, run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` and repeat with `test:offline`. Only the native Windows x64 runner executes the PowerShell checks in `pnpm --dir desktop test` with its matching package. Record actual runs separately.

1. With Desktop hidden in the tray, create a user. Verify the window stays hidden, then reopen it and sign in. Check default and explicit profile isolation. An unknown address must fail without changing accounts or stopping services.
2. With the window open, list administrators and reset the selected password. Verify the same service PIDs and settings, no extra window or refocus, old password rejection and a successful new sign-in after the required second factor. Verify ordinary relaunch still focuses the window.
3. Require authenticator apps for the installation and enroll two accounts. Run `--reset-2fa` for one. Verify that password sign-in prompts that account to enroll again and the other to supply an app code. Leave setup unconfirmed. Run `--disable-2fa` and start fresh UI sign-ins. The reset account must reach its workspace with the password alone, while the linked account still requires an app code.
4. Select an unreadable profile. Require help to print usage and exit 0, `--reset-2fa` without email to report only the missing address and exit 1, and valid listing to fail safely. Verify invalid input leaves a stopped cluster untouched. Check PowerShell output and status for success and failure.
5. With Desktop closed, request a reset. Require nonzero status, instructions to start Desktop, unchanged settings and no new services. Reopen and verify the original password. Also refuse a stopped explicit profile while the default is open, and a profile with only a surviving PostgreSQL process.
6. Exercise a conflicting listener on each service port separately. Require refusal, unchanged settings, zero accepted connections and a still-running listener after command exit. Keep credentials out of diagnostics and logs.

## Not selected

Desktop tests run directly. The Go change ends before settings load. Account services, frontend code and engine behavior stay unchanged. Linux arm64 is build-only.

## Selection

```tests
backend ./cmd/databasus -run '^Test(Run|SelectCommand|Binary)$'
backend ./cmd/databasus -run '^TestDesktopProfile$/^(isolates_the_default_and_explicit_profiles_across_restarts_and_console_commands|refuses_a_failed_profile_connection)$'
```
